"""Pin a renderer's Screen templates to its published image index."""

import argparse
import json
import os
import re
from pathlib import Path

IMAGE_PLACEHOLDER = "__ARPRT_RENDERER_IMAGE__"
IMAGE_FIELD = f"\n      renderer:\n        image: {IMAGE_PLACEHOLDER}\n"


def read_templates(renderer_dir):
    paths = [renderer_dir / "screen.yaml", *sorted(renderer_dir.glob("screen-*.yaml"))]
    templates = {}
    for path in paths:
        content = path.read_text()
        if content.count(IMAGE_PLACEHOLDER) != 1 or IMAGE_FIELD not in content:
            raise ValueError(
                f"{path}: expected exactly one Screen renderer image placeholder"
            )
        templates[path.name] = content
    return templates


def write_screens(templates, image, index, output_dir):
    digest = index["digest"]
    if not re.fullmatch(r"sha256:[0-9a-f]{64}", digest):
        raise ValueError("expected a SHA-256 image index digest")
    reference = f"{image}@{digest}"
    output_dir.mkdir()
    for name, template in templates.items():
        (output_dir / name).write_text(template.replace(IMAGE_PLACEHOLDER, reference))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("renderer_dir", type=Path)
    parser.add_argument("--check-template", action="store_true")
    args = parser.parse_args()
    templates = read_templates(args.renderer_dir)
    if args.check_template:
        return

    dist = Path("dist")
    index = json.loads((dist / f"{args.renderer_dir.name}-index.json").read_text())
    write_screens(templates, os.environ["IMAGE"], index, dist / "screens")


if __name__ == "__main__":
    main()
