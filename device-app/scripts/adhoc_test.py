"""Tests of adhoc.py and repo-check.sh with invented values.

Each test makes a small repository in a temporary folder with its own HOME.
The programs xcodebuild, security, codesign, vtool and assetutil are stand-ins, so no
test reads the keychain, signs or talks to Apple. The real ones are not
in the way: the folder of the stand-ins is the first in PATH.
"""

import datetime
import hashlib
import json
import os
import plistlib
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
TEAM = "ABCDE12345"
BUNDLE = "invalid.example.passierschein.test"
PROFILE = "Beispielprofil Ad hoc"
CERTIFICATE = b"an invented certificate"
PRINT = hashlib.sha1(CERTIFICATE).hexdigest().upper()

STAND_IN = r'''#!@PYTHON@
import json, os, plistlib, sys, zipfile
from pathlib import Path
name, args = Path(sys.argv[0]).name, sys.argv[1:]
case = json.loads(os.environ["CASE"])
with open(os.environ["CALLS"], "a") as out:
    out.write(json.dumps([name, *args]) + "\n")

def app(folder, build):
    kit = folder / "Frameworks/TailscaleKit.framework"
    kit.mkdir(parents=True)
    icon = {"CFBundlePrimaryIcon": {"CFBundleIconName": "AppIcon"}}
    icons = {} if case.get("no icon") else {"CFBundleIcons": icon, "CFBundleIcons~ipad": icon}
    (folder / "Info.plist").write_bytes(plistlib.dumps({"CFBundleVersion": build, "CFBundleShortVersionString": "0.0.1", **icons}))
    (folder / "Assets.car").write_text("car")
    (folder / "DeviceApp").write_text(case.get("binary", "EnclaveKeys NodeTransport"))
    (kit / "TailscaleKit").write_text("kit")

if name == "xcodebuild":
    if case.get("xcodebuild fails"):
        print("x.swift:1:1: error: an invented error")
        sys.exit(65)
    if args[0] == "archive":
        build = next(a for a in args if a.startswith("CURRENT_PROJECT_VERSION=")).partition("=")[2]
        app(Path(args[args.index("-archivePath") + 1]) / "Products/Applications/DeviceApp.app", build)
    else:
        archive = Path(args[args.index("-archivePath") + 1]) / "Products/Applications"
        out = Path(args[args.index("-exportPath") + 1])
        options = Path(args[args.index("-exportOptionsPlist") + 1]).read_bytes()
        Path(os.environ["CALLS"] + ".options").write_bytes(options)
        with zipfile.ZipFile(out / "DeviceApp.ipa", "w") as ipa:
            for file in archive.rglob("*"):
                ipa.write(file, Path("Payload") / file.relative_to(archive))
            if not case.get("no profile in the app"):
                ipa.writestr("Payload/DeviceApp.app/embedded.mobileprovision", "p")
elif name == "security":
    if args[0] == "cms":
        sys.stdout.write(Path(args[-1]).read_text())
    elif args == ["find-identity", "-v", "-p", "codesigning"]:
        print('  1) %s "Apple Distribution: Beispiel"' % case.get("identity", "@PRINT@"))
    else:
        sys.exit("not expected: " + " ".join(args))
elif name == "codesign":
    if args[0] == "-dvv":
        kit = args[-1].endswith(".framework")
        if case.get("unsigned kit") and kit:
            sys.exit(1)
        if "archive" not in args[-1]:
            sys.stderr.write("Authority=Apple Distribution: Beispiel\nTeamIdentifier=@TEAM@\n")
    elif args[0] != "--verify":
        sys.exit("a test must never sign: " + " ".join(args))
elif name == "vtool":
    print(" platform IOS")
elif name == "assetutil":
    looks = [None, "UIAppearanceDark", "ISAppearanceTintable"][: case.get("looks", 3)]
    print(json.dumps([{"AssetType": "Icon Image", "Name": "AppIcon", "Idiom": idiom, "Appearance": look} for look in looks for idiom in ("phone", "pad")]))
'''


class Case(unittest.TestCase):
    """A repository with the scripts, a local file, a profile and stand-ins."""

    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        # The real path: /var is a link on macOS.
        self.top = Path(folder.name).resolve()
        self.root = self.top / "repo"
        self.app = self.root / "device-app"
        shutil.copytree(SCRIPTS, self.app / "scripts", ignore=shutil.ignore_patterns("__pycache__", "adhoc_test.py"))
        for name in ("tailscalekit.sh", "check-sources.sh"):
            (self.app / "scripts" / name).write_text(f"echo {name} $* >>\"$CALLS.scripts\"\n")
        shutil.copy(SCRIPTS.parent / ".gitignore", self.app)
        shutil.copytree(SCRIPTS.parent / "Config", self.app / "Config", ignore=shutil.ignore_patterns("Local.xcconfig"))
        shutil.copytree(SCRIPTS.parent / "DeviceApp.xcodeproj", self.app / "DeviceApp.xcodeproj", ignore=shutil.ignore_patterns("*.xcworkspace", "xcuserdata"))
        tools = self.top / "bin"
        tools.mkdir()
        text = STAND_IN.replace("@PYTHON@", sys.executable).replace("@PRINT@", PRINT).replace("@TEAM@", TEAM)
        for name in ("xcodebuild", "security", "codesign", "vtool", "assetutil"):
            (tools / name).write_text(text)
            (tools / name).chmod(0o755)
        self.profiles = self.top / "home/Library/Developer/Xcode/UserData/Provisioning Profiles"
        self.profiles.mkdir(parents=True)
        self.calls = self.top / "calls"
        self.env = {
            "HOME": str(self.top / "home"),
            "PATH": f"{tools}:/usr/bin:/bin",
            "CALLS": str(self.calls),
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
        }
        self.git("init", "-q")
        self.commit()
        self.local()
        self.profile()

    def git(self, *args):
        """Runs git in the repository of the test.

        :param args: arguments of git
        """
        subprocess.run(["git", *args], cwd=self.root, env=self.env, check=True, capture_output=True)

    def commit(self):
        """Commits all files."""
        self.git("add", "-A")
        self.git("-c", "user.name=Beispiel", "-c", "user.email=beispiel@example.invalid", "commit", "-qm", "test", "--allow-empty")

    def local(self, team=TEAM, bundle=BUNDLE, profile=PROFILE):
        """Writes the local file.

        :param team: value of A38_TEAM
        :param bundle: value of A38_BUNDLE_ID
        :param profile: value of A38_PROFILE
        """
        (self.app / "Config/Local.xcconfig").write_text(f"// A38_TEAM = no\nA38_TEAM = {team}\nA38_BUNDLE_ID = {bundle}\nA38_PROFILE = {profile}\n")

    def profile(self, file="a", **changes):
        """Writes an installed profile.

        :param file: name of the file
        :param changes: fields that differ from a good profile
        """
        now = datetime.datetime.now(datetime.timezone.utc).replace(tzinfo=None, microsecond=0)
        content = {
            "Name": PROFILE,
            "UUID": "00000000-0000-0000-0000-00000000000" + file,
            "CreationDate": now - datetime.timedelta(days=2),
            "ExpirationDate": now + datetime.timedelta(days=300),
            "TeamIdentifier": [TEAM],
            "ProvisionedDevices": ["device-1", "device-2"],
            "DeveloperCertificates": [CERTIFICATE],
            "Entitlements": {"application-identifier": f"{TEAM}.{BUNDLE}", "get-task-allow": False},
            **changes,
        }
        (self.profiles / f"{file}.mobileprovision").write_bytes(plistlib.dumps(content))

    def run_script(self, *command, **case):
        """Runs a script of the repository of the test.

        :param command: the program and its arguments
        :param case: how the stand-ins behave
        """
        return subprocess.run(command, cwd=self.root, env={**self.env, "CASE": json.dumps(case)}, capture_output=True, text=True, check=False)

    def adhoc(self, *args, **case):
        """Runs adhoc.py.

        :param args: arguments of the script
        :param case: how the stand-ins behave
        """
        return self.run_script(sys.executable, "device-app/scripts/adhoc.py", *args, **{k.replace("_", " "): v for k, v in case.items()})

    def called(self, name):
        """Returns the calls of a stand-in.

        :param name: name of the program
        """
        if not self.calls.exists():
            return []
        lines = [json.loads(line) for line in self.calls.read_text().splitlines()]
        return [line[1:] for line in lines if line[0] == name]


class AdHoc(Case):
    """adhoc.py from the values to the .ipa."""

    def refused(self, text, *args, **case):
        """Expects an end before the build that shows no value of the user.

        :param text: part of the message
        :param args: arguments of the script
        :param case: how the stand-ins behave
        """
        done = self.adhoc(*args, **case)
        self.assertEqual(done.returncode, 1, done.stdout + done.stderr)
        self.assertIn(text, done.stderr)
        for value in (TEAM, BUNDLE, PROFILE):
            self.assertNotIn(value, done.stdout + done.stderr)
        self.assertEqual(self.called("xcodebuild"), [])

    def test_signed(self):
        for _ in range(2):
            self.commit()
        self.profile("b", CreationDate=datetime.datetime(2020, 1, 1))
        done = self.adhoc()
        self.assertEqual(done.returncode, 0, done.stderr)
        self.assertTrue((self.app / "build/adhoc/passierschein-3.ipa").is_file())
        self.assertIn("device-app/build/adhoc/passierschein-3.ipa", done.stdout)
        self.assertIn("2 devices", done.stdout)
        archive, export = self.called("xcodebuild")
        for want in (
            "archive", "generic/platform=iOS", "CODE_SIGN_STYLE=Manual", f"CODE_SIGN_IDENTITY={PRINT}", f"DEVELOPMENT_TEAM={TEAM}",
            f"A38_BUNDLE_ID={BUNDLE}", "PROVISIONING_PROFILE_SPECIFIER=00000000-0000-0000-0000-00000000000a", "CURRENT_PROJECT_VERSION=3",
            f"A38_TAILSCALEKIT_DIR={self.app}/build/tailscalekit-device",
        ):
            self.assertIn(want, archive)
        self.assertEqual(export[0], "-exportArchive")
        self.assertNotIn("-allowProvisioningUpdates", archive + export)
        self.assertEqual(
            plistlib.loads(Path(f"{self.calls}.options").read_bytes()),
            {
                "method": "release-testing", "destination": "export", "signingStyle": "manual", "teamID": TEAM, "signingCertificate": PRINT,
                "provisioningProfiles": {BUNDLE: "00000000-0000-0000-0000-00000000000a"}, "thinning": "<none>",
            },
        )
        self.assertEqual(Path(f"{self.calls}.scripts").read_text(), "check-sources.sh\ntailscalekit.sh device\n")

    def test_unsigned_needs_no_values(self):
        (self.app / "Config/Local.xcconfig").unlink()
        done = self.adhoc("unsigned")
        self.assertEqual(done.returncode, 0, done.stderr)
        self.assertIn("not signed", done.stdout)
        (archive,) = self.called("xcodebuild")
        self.assertIn("CODE_SIGNING_ALLOWED=NO", archive)
        self.assertFalse([a for a in archive if a.startswith(("DEVELOPMENT_TEAM", "CODE_SIGN_IDENTITY", "A38_BUNDLE_ID"))])
        self.assertEqual(self.called("security"), [])

    def test_wrong_argument(self):
        self.assertEqual(self.adhoc("both").returncode, 2)
        self.assertEqual(self.called("xcodebuild"), [])

    def test_local_values(self):
        for change, text in (
            ({"team": ""}, "A38_TEAM needs"),
            ({"bundle": "one"}, "A38_BUNDLE_ID needs"),
            ({"bundle": "invalid.example.passierschein.device"}, "A38_BUNDLE_ID is the placeholder"),
            ({"profile": ""}, "A38_PROFILE needs"),
            ({"profile": f'"{PROFILE}"'}, "without quotation marks"),
            ({"team": f'"{TEAM}"'}, "without quotation marks"),
        ):
            with self.subTest(text):
                self.local(**change)
                self.refused(text)
        (self.app / "Config/Local.xcconfig").unlink()
        self.refused("Local.xcconfig is missing")

    def test_profile(self):
        past = datetime.datetime(2020, 1, 1)
        rights = {"application-identifier": f"{TEAM}.{BUNDLE}"}
        for change, text in (
            ({"Name": "Another"}, "no profile with the name of A38_PROFILE"),
            ({"ExpirationDate": past}, "expired"),
            ({"TeamIdentifier": ["ZZZZZ99999"]}, "another team"),
            ({"Entitlements": {"application-identifier": f"{TEAM}.invalid.example.other"}}, "another bundle ID"),
            ({"Entitlements": {**rights, "get-task-allow": True}}, "not of the kind Ad Hoc"),
            ({"ProvisionedDevices": []}, "not of the kind Ad Hoc"),
            ({"DeveloperCertificates": [b"other"]}, "no certificate of the profile"),
        ):
            with self.subTest(text):
                self.profile(**change)
                self.refused(text)

    def test_a_file_that_is_no_profile_is_passed_over(self):
        (self.profiles / "0.mobileprovision").write_text("no profile")
        self.assertEqual(self.adhoc().returncode, 0)

    def test_no_ipa_with_a_test_switch_or_a_software_key(self):
        for binary in ("EnclaveKeys NodeTransport req-demo", "EnclaveKeys NodeTransport SoftwareKeys", "EnclaveKeys", "NodeTransport"):
            with self.subTest(binary):
                self.assertEqual(self.adhoc(binary=binary).returncode, 1)
                self.assertEqual(list(self.app.glob("build/adhoc/*.ipa")), [])

    def test_no_ipa_without_the_icon(self):
        for case in ({"no_icon": True}, {"looks": 0}, {"looks": 2}):
            with self.subTest(case):
                done = self.adhoc(**case)
                self.assertEqual(done.returncode, 1, done.stdout)
                self.assertIn("icon", done.stderr)
                self.assertEqual(list(self.app.glob("build/adhoc/*.ipa")), [])

    def test_no_ipa_with_a_wrong_signature(self):
        for case, text in (("unsigned_kit", "TailscaleKit.framework"), ("no_profile_in_the_app", "no profile")):
            with self.subTest(case):
                done = self.adhoc(**{case: True})
                self.assertEqual(done.returncode, 1, done.stdout)
                self.assertIn(text, done.stderr)
                self.assertEqual(list(self.app.glob("build/adhoc/*.ipa")), [])

    def results(self):
        """Returns the names of the .ipa files, archives and own files."""
        return sorted(f.name for f in (self.app / "build/adhoc").iterdir() if f.suffix in (".ipa", ".xcarchive", ".txt"))

    def test_only_the_newest_ipa_stays(self):
        self.assertEqual(self.adhoc().returncode, 0)
        self.assertEqual(self.adhoc("unsigned").returncode, 0)
        out = self.app / "build/adhoc"
        for name in ("own.ipa", "own.txt"):
            (out / name).write_text("a file of the owner")
        before = ["own.ipa", "own.txt", "passierschein-1-unsigned.xcarchive", "passierschein-1.ipa", "passierschein-1.xcarchive"]
        self.assertEqual(self.results(), before)
        self.commit()
        # A build that fails takes nothing away.
        self.assertEqual(self.adhoc(xcodebuild_fails=True).returncode, 1)
        self.assertEqual(self.results(), before)
        done = self.adhoc()
        self.assertEqual(done.returncode, 0, done.stderr)
        self.assertEqual(self.results(), ["own.ipa", "own.txt", "passierschein-2.ipa", "passierschein-2.xcarchive"])
        self.assertIn("removed", done.stdout)
        self.assertIn("passierschein-1.ipa", done.stdout)

    def test_an_unsigned_build_keeps_the_ipa(self):
        self.assertEqual(self.adhoc().returncode, 0)
        self.assertEqual(self.adhoc("unsigned").returncode, 0)
        self.commit()
        self.assertEqual(self.adhoc("unsigned").returncode, 0)
        self.assertEqual(self.results(), ["passierschein-1.ipa", "passierschein-1.xcarchive", "passierschein-2-unsigned.xcarchive"])

    def test_an_error_of_xcodebuild(self):
        done = self.adhoc(xcodebuild_fails=True)
        self.assertEqual(done.returncode, 1)
        self.assertIn("an invented error", done.stderr)
        self.assertIn("build/adhoc/archive.log", done.stderr)

    def test_open_changes_are_named(self):
        (self.app / "new.txt").write_text("new")
        self.assertIn("uncommitted changes", self.adhoc("unsigned").stderr)


class Repository(Case):
    """repo-check.sh: no value of the account in the repository."""

    def check(self):
        """Runs repo-check.sh."""
        return self.run_script("bash", "device-app/scripts/repo-check.sh")

    def test_clean(self):
        done = self.check()
        self.assertEqual(done.returncode, 0, done.stdout + done.stderr)
        (self.app / "Config/Local.xcconfig").unlink()
        self.assertEqual(self.check().returncode, 0)

    def test_values_in_the_project(self):
        project = self.app / "DeviceApp.xcodeproj/project.pbxproj"
        good = project.read_text()
        (self.app / "Config/Local.xcconfig").unlink()
        for line in (
            "DEVELOPMENT_TEAM = ZZZZZ99999;", 'DEVELOPMENT_TEAM = "ZZZZZ99999";', '"DEVELOPMENT_TEAM[sdk=iphoneos*]" = ZZZZZ99999;', "DevelopmentTeam = ZZZZZ99999;",
            "PRODUCT_BUNDLE_IDENTIFIER = invalid.example.other;", 'A38_BUNDLE_ID = "invalid.example.other";',
            'PROVISIONING_PROFILE_SPECIFIER = "Another";', 'PROVISIONING_PROFILE = "0000";',
        ):
            with self.subTest(line):
                project.write_text(good.replace("SDKROOT = iphoneos;", f"SDKROOT = iphoneos; {line}", 1))
                done = self.check()
                self.assertEqual(done.returncode, 1, done.stdout)
                self.assertNotIn("ZZZZZ99999", done.stdout + done.stderr)

    def test_own_values_in_a_file_of_the_app(self):
        for value in (TEAM, BUNDLE):
            for name in ("device-app/note.md", "docs/how-to/42-geraete-app-x.md"):
                with self.subTest(value + name):
                    file = self.root / name
                    file.parent.mkdir(parents=True, exist_ok=True)
                    file.write_text(f"text {value} text")
                    self.git("add", name)
                    done = self.check()
                    self.assertEqual(done.returncode, 1)
                    self.assertIn(name, done.stderr)
                    self.assertNotIn(value, done.stdout + done.stderr)
                    self.git("rm", "-qf", name)

    def test_the_team_of_the_app_on_the_mac_is_public(self):
        (self.root / "release.md").write_text(TEAM)
        self.git("add", "release.md")
        self.assertEqual(self.check().returncode, 0)

    def test_own_value_in_an_earlier_commit(self):
        self.git("update-ref", "refs/remotes/origin/develop", "HEAD")
        file = self.app / "note.md"
        file.write_text(TEAM)
        self.commit()
        file.unlink()
        self.commit()
        done = self.check()
        self.assertEqual(done.returncode, 1)
        self.assertNotIn(TEAM, done.stdout + done.stderr)

    def test_files_of_the_account(self):
        for name in ("Config/Local.xcconfig", "a.mobileprovision", "a.ipa", "a.p12"):
            with self.subTest(name):
                (self.app / name).write_text("x")
                self.git("add", "-f", f"device-app/{name}")
                self.assertEqual(self.check().returncode, 1)
                self.git("rm", "-q", "-f", "--cached", f"device-app/{name}")


if __name__ == "__main__":
    unittest.main()
