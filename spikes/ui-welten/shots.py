"""Take the screenshots of the spike with the task pr:screenshot:tui.

Usage (from the root of the repository)::

    python3 spikes/ui-welten/shots.py BINARY OUTDIR [SCREEN...]

BINARY is the built spike (go build in spikes/ui-welten). The script makes
each screen in dark and light at 120x36 and the screens in SMALL at 80x24.
"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

#: The screens of the variants.
SCREENS = ["1a", "1b", "1b-detail", "1c", "2a", "2a-confirm", "2b", "2c",
           "3a", "3a-remove", "3b", "3b-remove", "4a", "4b"]

#: The screens of the recommended variants, also at 80x24.
SMALL = ["1a", "2b", "3b", "3b-remove", "4a"]


def shot(binary: str, out: Path, screen: str, theme: str, size: str) -> None:
    """Take one screenshot.

    :param binary: path of the spike binary.
    :param out: the PNG file.
    :param screen: the screen of the spike.
    :param theme: dark or light.
    :param size: COLSxROWS.
    """
    title = "a38 doctor" if screen.startswith("4") else "a38 tui"
    subprocess.run(["mise", "run", "pr:screenshot:tui", "--", str(out), "--size", size,
                    "--theme", theme, "--truecolor", "--title", title, "--",
                    binary, "--screen", screen], check=True)


def main(argv: list[str]) -> int:
    """Take the screenshots.

    :param argv: BINARY OUTDIR [SCREEN...].
    :returns: 0.
    """
    binary, outdir = argv[0], Path(argv[1])
    only = argv[2:]
    outdir.mkdir(parents=True, exist_ok=True)
    for screen in SCREENS:
        if only and screen not in only:
            continue
        for theme in ("dark", "light"):
            shot(binary, outdir / f"71-{screen}-{theme}.png", screen, theme, "120x36")
        if screen in SMALL:
            shot(binary, outdir / f"71-{screen}-80x24.png", screen, "dark", "80x24")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
