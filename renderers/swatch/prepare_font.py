#!/usr/bin/env python3
"""Prepare the pinned font used by source builds and the container build."""

import hashlib
import tempfile
import urllib.request
from pathlib import Path

FONT = Path(__file__).resolve().parent / "assets" / "NotoSansCJKjp-Bold.otf"
URL = (
    "https://raw.githubusercontent.com/notofonts/noto-cjk/"
    "523d033d6cb47f4a80c58a35753646f5c3608a78/Sans/OTF/Japanese/" + FONT.name
)
SHA256 = "e53dcb0dcb2922e45d01aae1ebd2f382bb81d4229b18b6b883bd170678af1f76"
MAX_BYTES = 20 * 1024 * 1024


def prepare():
    if FONT.is_file() and hashlib.sha256(FONT.read_bytes()).hexdigest() == SHA256:
        return
    with urllib.request.urlopen(URL, timeout=30) as response:
        data = response.read(MAX_BYTES + 1)
    if len(data) > MAX_BYTES or hashlib.sha256(data).hexdigest() != SHA256:
        raise ValueError("embedded font did not match its pinned checksum")
    FONT.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=FONT.parent) as directory:
        path = Path(directory) / FONT.name
        path.write_bytes(data)
        path.replace(FONT)


if __name__ == "__main__":
    prepare()
