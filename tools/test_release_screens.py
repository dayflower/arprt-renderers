"""Check release Screen assets with synthetic index metadata."""

import tempfile
import unittest
from pathlib import Path

from release_screens import IMAGE_PLACEHOLDER, read_templates, write_screens

RENDERERS = Path(__file__).resolve().parents[1] / "renderers"
IMAGE = "ghcr.io/example/arprt-renderer"
DIGEST = "sha256:" + "a" * 64


class ReleaseScreenTests(unittest.TestCase):
    def test_all_renderers_pin_all_templates_and_preserve_settings(self):
        for makefile in sorted(RENDERERS.glob("*/Makefile")):
            with (
                self.subTest(renderer=makefile.parent.name),
                tempfile.TemporaryDirectory() as tmp,
            ):
                templates = read_templates(makefile.parent)
                output = Path(tmp) / "screens"
                write_screens(templates, IMAGE, {"digest": DIGEST}, output)
                self.assertEqual(
                    set(templates), {path.name for path in output.iterdir()}
                )
                for name, template in templates.items():
                    screen = (output / name).read_text()
                    reference = f"{IMAGE}@{DIGEST}"
                    self.assertIn(f"        image: {reference}\n", screen)
                    self.assertNotIn(IMAGE_PLACEHOLDER, screen)
                    self.assertEqual(
                        screen.replace(reference, IMAGE_PLACEHOLDER), template
                    )

    def test_missing_duplicate_and_misplaced_placeholders_fail(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            screen = directory / "screen.yaml"
            template = (RENDERERS / "prometheus" / screen.name).read_text()
            with self.assertRaises(FileNotFoundError):
                read_templates(directory)
            for invalid in (
                template.replace(IMAGE_PLACEHOLDER, "example:dev"),
                template + f"# {IMAGE_PLACEHOLDER}\n",
                template.replace(
                    f"        image: {IMAGE_PLACEHOLDER}",
                    f"        other: {IMAGE_PLACEHOLDER}",
                ),
            ):
                with self.subTest(template=invalid):
                    screen.write_text(invalid)
                    with self.assertRaisesRegex(
                        ValueError, "exactly one Screen renderer image placeholder"
                    ):
                        read_templates(directory)

    def test_bad_digest_produces_no_assets(self):
        templates = read_templates(RENDERERS / "prometheus")
        with tempfile.TemporaryDirectory() as tmp:
            output = Path(tmp) / "screens"
            with self.assertRaisesRegex(ValueError, "SHA-256 image index digest"):
                write_screens(templates, IMAGE, {"digest": "invalid"}, output)
            self.assertFalse(output.exists())
