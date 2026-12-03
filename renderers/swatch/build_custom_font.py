#!/usr/bin/env python3
"""Build Swatch with a local font without changing the checkout's embedded assets."""

import json
import subprocess
import sys
import tempfile
from pathlib import Path


def build(go, font_path):
    font = Path(font_path).resolve(strict=True)
    if not font.is_file():
        raise ValueError("FONT_FILE must point to a static TTF or OTF file")
    with tempfile.TemporaryDirectory(prefix="swatch-font-") as directory:
        overlay = Path(directory) / "overlay.json"
        source = Path("dist/custom-font").absolute()
        overlay.write_text(
            json.dumps({"Replace": {str(source): str(font)}}), encoding="utf-8"
        )
        flags = ["-mod=readonly", "-tags=swatch_custom_font", "-overlay", str(overlay)]
        subprocess.run(
            [go, "test", *flags, "-run", "^TestEmbeddedFont$", "."], check=True
        )
        subprocess.run(
            [
                go,
                "build",
                *flags,
                "-trimpath",
                "-ldflags=-s -w",
                "-o",
                "dist/renderer",
                ".",
            ],
            check=True,
        )


if __name__ == "__main__":
    build(*sys.argv[1:])
