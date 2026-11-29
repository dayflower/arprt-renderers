import hashlib
import io
import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import prepare_assets


class FontManifestTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.cache = self.root / "cache"
        self.cache.mkdir()
        self.custom = self.root / "custom-fonts"
        self.custom.mkdir()
        self.manifest_path = self.custom / "fonts.json"
        (self.custom / "named-font.otf").write_bytes(b"font")
        (self.custom / "LICENSE").write_bytes(b"license")

    def manifest(self):
        return {
            "version": 1,
            "fonts": {
                slot: {"path": "named-font.otf"} for slot in prepare_assets.FONT_SLOTS
            },
            "licenses": {"Font-OFL.txt": {"path": "LICENSE"}},
        }

    def load_manifest(self, manifest):
        self.manifest_path.write_text(json.dumps(manifest), encoding="utf-8")
        return prepare_assets.load_font_manifest(self.manifest_path, self.cache)

    def test_local_font_can_fill_all_slots(self):
        with patch.object(prepare_assets, "urlopen") as download:
            fonts, licenses = self.load_manifest(self.manifest())
        self.assertEqual(
            fonts, dict.fromkeys(prepare_assets.FONT_SLOTS.values(), b"font")
        )
        self.assertEqual(licenses, {"Font-OFL.txt": b"license"})
        download.assert_not_called()

    def test_remote_source_checks_digest_and_reuses_verified_cache(self):
        manifest = self.manifest()
        url = "https://example.com/font.ttf"
        digest = hashlib.sha256(b"remote font").hexdigest()
        manifest["fonts"]["bold"] = {"url": url, "sha256": digest}
        with patch.object(prepare_assets, "urlopen", return_value=io.BytesIO(b"wrong")):
            with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
                self.load_manifest(manifest)
        self.assertFalse((self.cache / digest).exists())

        with patch.object(
            prepare_assets, "urlopen", return_value=io.BytesIO(b"remote font")
        ) as download:
            fonts, _ = self.load_manifest(manifest)
            self.assertEqual(fonts["Bold.ttf"], b"remote font")
            self.load_manifest(manifest)
            download.assert_called_once_with(url, timeout=60)

    def test_invalid_manifest_does_not_fetch(self):
        manifest = self.manifest()
        invalid = [
            {**manifest, "version": True},
            {**manifest, "fonts": {}},
            {**manifest, "licenses": {}},
            {**manifest, "licenses": {"../LICENSE": {"path": "LICENSE"}}},
            {**manifest, "licenses": {"CLDR-LICENSE": {"path": "LICENSE"}}},
        ]
        invalid.extend(
            {**manifest, "fonts": {**manifest["fonts"], "bold": source}}
            for source in (
                {"path": "/absolute.ttf"},
                {"path": "font.ttf", "url": "https://example.com/font.ttf"},
                {"url": "https://example.com/font.ttf"},
                {"url": "http://example.com/font.ttf", "sha256": "a" * 64},
                {"url": "https://example.com/font.ttf", "sha256": "invalid"},
            )
        )
        with patch.object(prepare_assets, "urlopen") as download:
            for value in invalid:
                with self.subTest(manifest=value), self.assertRaises(ValueError):
                    self.load_manifest(value)
        download.assert_not_called()

    def test_selection_preserves_legacy_and_defaults(self):
        default = self.root / "fonts.default.json"
        (self.root / "default.ttf").write_bytes(b"default font")
        (self.root / "default-license").write_bytes(b"default license")
        default_data = self.manifest()
        default_data["fonts"] = dict.fromkeys(
            prepare_assets.FONT_SLOTS, {"path": "default.ttf"}
        )
        default_data["licenses"] = {"Font-OFL.txt": {"path": "default-license"}}
        default.write_text(json.dumps(default_data), encoding="utf-8")
        (self.custom / "LICENSE").unlink()
        fonts, _ = prepare_assets.prepare_fonts(self.cache, self.custom, default, None)
        self.assertEqual(set(fonts.values()), {b"default font"})

        (self.custom / "LICENSE").write_bytes(b"legacy license")
        with self.assertRaisesRegex(ValueError, "all four slots"):
            prepare_assets.prepare_fonts(self.cache, self.custom, default, None)
        for filename in prepare_assets.FONT_SLOTS.values():
            (self.custom / filename).write_bytes(b"legacy font")
        fonts, licenses = prepare_assets.prepare_fonts(
            self.cache, self.custom, default, None
        )
        self.assertEqual(set(fonts.values()), {b"legacy font"})
        self.assertEqual(licenses, {"Font-LICENSE": b"legacy license"})

        self.manifest_path.write_text(json.dumps(self.manifest()), encoding="utf-8")
        fonts, _ = prepare_assets.prepare_fonts(
            self.cache, self.custom, default, self.manifest_path
        )
        self.assertEqual(set(fonts.values()), {b"font"})
