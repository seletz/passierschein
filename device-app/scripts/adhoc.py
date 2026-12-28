"""Builds the device app for the own devices: an archive and an .ipa for Ad Hoc.

Usage: ``adhoc.py [signed|unsigned]``. ``signed`` is the default. It takes the
team, the bundle ID and the name of the profile from
``device-app/Config/Local.xcconfig`` and the certificate from the keychain. It
ends before the build if one of them is missing or does not fit. ``unsigned``
needs none of them, signs nothing and stops at the archive.

The build always has the own node (TailscaleKit). Nothing goes to Apple: no
upload, no request for a profile, no login. Never add
``-allowProvisioningUpdates`` here. The results are in
``device-app/build/adhoc``, which git ignores; a good build removes the older
ones. No message of this script shows a value of the local file; the logs of
xcodebuild contain them.
"""

import datetime
import hashlib
import plistlib
import re
import shutil
import subprocess
import sys
import tempfile
import time
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
APP = ROOT / "device-app"
LOCAL = "device-app/Config/Local.xcconfig"
OUT = "device-app/build/adhoc"
KIT = APP / "build/tailscalekit-device"
PLACEHOLDER = "invalid.example.passierschein.device"
PROFILE_FOLDERS = (
    "Library/Developer/Xcode/UserData/Provisioning Profiles",
    "Library/MobileDevice/Provisioning Profiles",
)
VALUES = {
    "A38_TEAM": (r"[A-Z0-9]{10}", "ten characters from A to Z and 0 to 9"),
    "A38_BUNDLE_ID": (r"[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+", "a name such as invalid.example.app"),
    "A38_PROFILE": (r".+", "the name of the Ad Hoc profile"),
}


class Refused(Exception):
    """Why there is no build. The text never repeats a value of the user."""


def run(*args):
    """Runs a command in the repository and returns the completed process.

    :param args: command and arguments
    """
    return subprocess.run(args, cwd=ROOT, capture_output=True, check=False)


def git(*args):
    """Returns the output of git.

    :param args: arguments of git
    """
    done = run("git", *args)
    if done.returncode:
        raise Refused("git does not answer; the number of the build comes from it")
    return done.stdout.decode().strip()


def script(name, *args):
    """Runs a script of this folder and shows its output.

    :param name: name of the script
    :param args: arguments of the script
    """
    if subprocess.run(["bash", str(APP / "scripts" / name), *args], cwd=ROOT, check=False).returncode:
        raise Refused(f"{name} failed")


def local_values():
    """Reads the local file and returns its values."""
    file = ROOT / LOCAL
    if not file.is_file():
        raise Refused(f"{LOCAL} is missing; copy Local.example.xcconfig in the same folder and fill it in")
    values = dict(re.findall(r"^(\w+)[ \t]*=[ \t]*(.*?)[ \t]*$", file.read_text(encoding="utf-8"), re.MULTILINE))
    wrong = []
    for name, (form, what) in VALUES.items():
        value = values.get(name, "")
        if '"' in value:
            wrong.append(f"{name} must be without quotation marks")
        elif not re.fullmatch(form, value):
            wrong.append(f"{name} needs {what}")
        elif value == PLACEHOLDER:
            wrong.append(f"{name} is the placeholder; use the App ID of the account")
    if wrong:
        raise Refused(f"in {LOCAL}: " + ", ".join(wrong))
    return values


def installed_profiles():
    """Returns the content of each profile in the folders of Xcode."""
    found = []
    for folder in PROFILE_FOLDERS:
        for file in sorted((Path.home() / folder).glob("*.mobileprovision")):
            done = run("security", "cms", "-D", "-i", str(file))
            try:
                found.append(plistlib.loads(done.stdout))
            except Exception:  # noqa: BLE001 - not a profile; the parser has several kinds of errors
                continue
    return found


def choose_profile(values, profiles, now):
    """Returns the newest profile of that name, or says why it does not fit.

    :param values: values of the local file
    :param profiles: content of the installed profiles
    :param now: the time, UTC without a zone, as in a profile
    """
    named = [p for p in profiles if p.get("Name") == values["A38_PROFILE"]]
    if not named:
        raise Refused(f"no profile with the name of A38_PROFILE is in ~/{PROFILE_FOLDERS[0]}; load it from the account of Apple and copy it there")
    profile = max(named, key=lambda p: p["CreationDate"])
    if profile["ExpirationDate"] <= now:
        raise Refused("the profile of A38_PROFILE is expired; make it new in the account of Apple")
    if values["A38_TEAM"] not in profile.get("TeamIdentifier", []):
        raise Refused("the profile of A38_PROFILE belongs to another team than A38_TEAM")
    rights = profile.get("Entitlements", {})
    app = rights.get("application-identifier", "").partition(".")[2]
    if app != values["A38_BUNDLE_ID"] and not (app.endswith("*") and values["A38_BUNDLE_ID"].startswith(app[:-1])):
        raise Refused("the profile of A38_PROFILE is for another bundle ID than A38_BUNDLE_ID")
    if rights.get("get-task-allow") or not profile.get("ProvisionedDevices"):
        raise Refused("the profile of A38_PROFILE is not of the kind Ad Hoc")
    return profile


def choose_certificate(profile):
    """Returns the fingerprint of the certificate that signs.

    The list of the identities contains only names and fingerprints. macOS
    asks for the keychain only when codesign uses the key.

    :param profile: content of the chosen profile
    """
    listed = run("security", "find-identity", "-v", "-p", "codesigning").stdout.decode()
    here = set(re.findall(r"\b[0-9A-F]{40}\b", listed))
    for data in profile.get("DeveloperCertificates", []):
        fingerprint = hashlib.sha1(data).hexdigest().upper()
        if fingerprint in here:
            return fingerprint
    raise Refused("no certificate of the profile is in the keychain; it needs an Apple Distribution certificate with its private key")


def xcodebuild(log, *args):
    """Runs xcodebuild with its output in a file and shows only its errors.

    :param log: name of the file in the folder of the results
    :param args: arguments of xcodebuild
    """
    file = ROOT / OUT / log
    with file.open("wb") as out:
        done = subprocess.run(["xcodebuild", *args], cwd=ROOT, stdout=out, stderr=subprocess.STDOUT, check=False)
    if done.returncode:
        lines = file.read_text(encoding="utf-8", errors="replace").splitlines()
        errors = [line for line in lines if "error:" in line] or lines[-30:]
        raise Refused(f"xcodebuild failed, see {OUT}/{log}\n" + "\n".join(errors))


def check_app(app, build):
    """Checks the finished app and returns its version.

    ``check_ios_app`` in lib.sh is the check of all builds for a device: keys
    of the Secure Enclave, no software key, no test switches, own node.

    :param app: path of the app
    :param build: the expected number of the build
    """
    info = plistlib.loads((app / "Info.plist").read_bytes())
    if info.get("CFBundleVersion") != build or not info.get("CFBundleShortVersionString"):
        raise Refused(f"CFBundleVersion in the finished app is not {build}")
    checks = 'source "$1"; check_ios_app "$2" node'
    if subprocess.run(["bash", "-c", checks, "-", str(APP / "scripts/lib.sh"), str(app)], check=False).returncode:
        raise Refused("the app is not for a device; there is no .ipa")
    return info["CFBundleShortVersionString"]


def signer(program):
    """Returns the team that signed a program, or an empty text.

    :param program: path of the app or the framework
    """
    done = run("codesign", "-dvv", str(program))
    text = done.stderr.decode(errors="replace")
    team = re.search(r"^TeamIdentifier=(\S+)$", text, re.MULTILINE)
    return team[1] if team and "\nAuthority=" in "\n" + text else ""


def check_ipa(ipa, build, team):
    """Checks the app in the .ipa: content, signature and profile.

    :param ipa: path of the .ipa
    :param build: the expected number of the build
    :param team: the team that must have signed
    """
    with tempfile.TemporaryDirectory(dir=ROOT / OUT) as folder:
        # ditto keeps the modes and links of the bundle, zipfile does not.
        if not zipfile.is_zipfile(ipa) or run("ditto", "-x", "-k", str(ipa), folder).returncode:
            raise Refused("the .ipa cannot be read")
        app = Path(folder) / "Payload/DeviceApp.app"
        check_app(app, build)
        for program in (app, app / "Frameworks/TailscaleKit.framework"):
            if signer(program) != team:
                raise Refused(f"{program.name} in the .ipa does not have the signature of the team")
        if run("codesign", "--verify", "--deep", "--strict", str(app)).returncode:
            raise Refused("the signature in the .ipa is not valid")
        if not (app / "embedded.mobileprovision").is_file():
            raise Refused("the app in the .ipa has no profile")


def export(archive, build, values, profile, certificate):
    """Makes the .ipa from the archive, checks it and returns its path.

    :param archive: path of the archive
    :param build: number of the build
    :param values: values of the local file
    :param profile: content of the chosen profile
    :param certificate: fingerprint of the certificate
    """
    with tempfile.TemporaryDirectory(prefix="export-", dir=ROOT / OUT) as name:
        folder = Path(name)
        options = folder / "options.plist"
        options.write_bytes(
            plistlib.dumps(
                {
                    # The name of Xcode for Ad Hoc.
                    "method": "release-testing",
                    # On this Mac. The other value would be an upload.
                    "destination": "export",
                    "signingStyle": "manual",
                    "teamID": values["A38_TEAM"],
                    "signingCertificate": certificate,
                    "provisioningProfiles": {values["A38_BUNDLE_ID"]: profile["UUID"]},
                    "thinning": "<none>",
                }
            )
        )
        xcodebuild("export.log", "-exportArchive", "-archivePath", str(archive), "-exportPath", str(folder), "-exportOptionsPlist", str(options))
        made = list(folder.glob("*.ipa"))
        if len(made) != 1:
            raise Refused(f"xcodebuild made no .ipa, see {OUT}/export.log")
        check_ipa(made[0], build, values["A38_TEAM"])
        return made[0].replace(ROOT / OUT / f"passierschein-{build}.ipa")


def remove_older(signed, build):
    """Removes the results of earlier builds, so that nobody installs an old one.

    A build without a signature removes only archives of its own kind, never an
    .ipa. Files with another name are not from this task and stay.

    :param signed: whether the new build has a signature
    :param build: number of the new build
    """
    if signed:
        kinds, new = r"\.ipa|(-unsigned)?\.xcarchive", (f"passierschein-{build}.ipa", f"passierschein-{build}.xcarchive")
    else:
        kinds, new = r"-unsigned\.xcarchive", (f"passierschein-{build}-unsigned.xcarchive",)
    for old in sorted((ROOT / OUT).iterdir()):
        if old.name in new or not re.fullmatch(rf"passierschein-\d+({kinds})", old.name):
            continue
        if old.is_dir():
            shutil.rmtree(old)
        else:
            old.unlink()
        print(f"removed the older {old.name}")


def make(signed):
    """Builds the archive and, with a signature, the .ipa. Prints the result.

    :param signed: with the values of the owner, or without a signature
    """
    start = time.monotonic()
    settings = {"CODE_SIGNING_ALLOWED": "NO"}
    if signed:
        values = local_values()
        now = datetime.datetime.now(datetime.timezone.utc).replace(tzinfo=None)
        profile = choose_profile(values, installed_profiles(), now)
        certificate = choose_certificate(profile)
        settings = {
            "DEVELOPMENT_TEAM": values["A38_TEAM"],
            "A38_BUNDLE_ID": values["A38_BUNDLE_ID"],
            "PROVISIONING_PROFILE_SPECIFIER": profile["UUID"],
            "CODE_SIGN_STYLE": "Manual",
            "CODE_SIGN_IDENTITY": certificate,
        }
    build, commit = git("rev-list", "--count", "HEAD"), git("rev-parse", "--short", "HEAD")
    if git("status", "--porcelain"):
        print(f"adhoc.py: uncommitted changes go into the build; its number only names commit {commit}", file=sys.stderr)
    script("check-sources.sh")
    script("tailscalekit.sh", "device")
    (ROOT / OUT).mkdir(parents=True, exist_ok=True)
    archive = ROOT / OUT / f"passierschein-{build}{'' if signed else '-unsigned'}.xcarchive"
    # Start from nothing, so that an old result never passes the checks.
    shutil.rmtree(archive, ignore_errors=True)
    if signed:
        (ROOT / OUT / f"passierschein-{build}.ipa").unlink(missing_ok=True)
    xcodebuild(
        "archive.log", "archive", "-project", str(APP / "DeviceApp.xcodeproj"), "-scheme", "DeviceApp", "-configuration", "Release",
        "-derivedDataPath", str(ROOT / OUT / "derived"), "-destination", "generic/platform=iOS", "-archivePath", str(archive),
        f"CURRENT_PROJECT_VERSION={build}", f"A38_TAILSCALEKIT_DIR={KIT}", *(f"{k}={v}" for k, v in settings.items()),
    )
    app = archive / "Products/Applications/DeviceApp.app"
    version = check_app(app, build)
    if signed:
        result = export(archive, build, values, profile, certificate)
    else:
        result = archive
        if signer(app) or signer(app / "Frameworks/TailscaleKit.framework"):
            raise Refused("the archive has a signature")
    remove_older(signed, build)
    print(f"device-app {version} ({build}) of commit {commit}: {result.relative_to(ROOT)}, built in {time.monotonic() - start:.0f} s")
    if signed:
        print(f"runs on {len(profile['ProvisionedDevices'])} devices, at the longest until {profile['ExpirationDate']:%Y-%m-%d}")
        print(f"install: xcrun devicectl device install app --device <UDID> {result.relative_to(ROOT)}")
    else:
        print("not signed: no device takes it")


def main(args):
    """Runs the task and returns the exit code.

    :param args: nothing, ``signed`` or ``unsigned``
    """
    kind = args[0] if args else "signed"
    if len(args) > 1 or kind not in ("signed", "unsigned"):
        print("adhoc.py: signed or unsigned", file=sys.stderr)
        return 2
    try:
        make(kind == "signed")
    except Refused as problem:
        print(f"adhoc.py: {problem}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
