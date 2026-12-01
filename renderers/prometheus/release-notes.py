#!/usr/bin/env python3
"""Write release notes and a Screen using the index actually published to GHCR."""

import argparse
import json
import os
import re
from pathlib import Path

SCREEN_TEMPLATE = Path(__file__).with_name("screen.yaml")
SCREEN_IMAGE = "__PROMETHEUS_RELEASE_IMAGE__"


def read_screen_template():
    template = SCREEN_TEMPLATE.read_text()
    image_field = f"\n      renderer:\n        image: {SCREEN_IMAGE}\n"
    if template.count(SCREEN_IMAGE) != 1 or image_field not in template:
        raise ValueError(
            "expected exactly one image placeholder in the Screen renderer"
        )
    return template


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-template", action="store_true")
    args = parser.parse_args()
    template = read_screen_template()
    if args.check_template:
        return

    index = json.loads(Path("dist/prometheus-index.json").read_text())
    digest = index["digest"]
    if not re.fullmatch(r"sha256:[0-9a-f]{64}", digest):
        raise ValueError("expected a SHA-256 image index digest")
    platforms = [
        item["platform"]["os"] + "/" + item["platform"]["architecture"]
        for item in index["manifests"]
    ]
    if sorted(platforms) != ["linux/amd64", "linux/arm64"]:
        raise ValueError("expected exactly one native image for each release platform")
    image = os.environ["IMAGE"]
    version = os.environ["RELEASE_VERSION"]
    revision = os.environ["SOURCE_REVISION"]
    immutable_reference = f"{image}@{digest}"
    screen = template.replace(SCREEN_IMAGE, immutable_reference)
    Path("dist/screen.yaml").write_text(screen)
    Path("dist/prometheus-release.md").write_text(
        f"Prometheus {version} is maintained by the independent, unofficial ARPRT project.\n"
        "ARPRT is not affiliated with or endorsed by TRMNL.\n\n"
        f"- Image: `{image}:{version}`\n"
        f"- Immutable reference: `{immutable_reference}`\n"
        f"- Source revision: `{revision}`\n"
        "- Screen example: download `screen.yaml` from this release and replace the "
        "synthetic hosts and credentials before applying it.\n"
        "- Render Context: v1; imported from ARPRT v0.2.2.\n"
        "- Native linux/amd64 and linux/arm64: container build, offline unit tests "
        "and CLI checks under Job security restrictions passed before publication.\n"
        "- No live Prometheus requests, webcappi browser, Kubernetes cluster or physical display acceptance is "
        "performed by this release workflow.\n\n"
        "For the first publication, set the GHCR package visibility to public and "
        "verify anonymous pulls on both platforms before advertising public availability.\n"
    )


if __name__ == "__main__":
    main()
