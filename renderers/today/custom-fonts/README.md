# Optional build-time fonts

Create a JSON manifest such as `custom-fonts/fonts.json` relative to the Today
renderer directory. Assign a static TrueType or OpenType font to each of the
four slots and list the corresponding redistribution notices. Multiple slots
may refer to the same file.

```json
{
  "version": 1,
  "fonts": {
    "regular": {"path": "NotoSansCJKjp-Bold.otf"},
    "italic": {"path": "NotoSansCJKjp-Bold.otf"},
    "bold": {"path": "NotoSansCJKjp-Bold.otf"},
    "boldItalic": {"path": "NotoSansCJKjp-Bold.otf"}
  },
  "licenses": {
    "Noto-OFL.txt": {"path": "LICENSE-Noto"}
  }
}
```

For local sources, paths are relative to the manifest. For a Docker build,
place the manifest and its local sources directly in `custom-fonts/`. The
build context includes `.json`, `.ttf`, `.otf` and `LICENSE*` files in that
directory. Keys in `licenses` become filenames under
`/usr/share/licenses/arprt-renderer-today/assets/` in the image.

A source can instead specify an HTTPS `url` and the file's `sha256`. The
[default manifest](../fonts.default.json) shows this form. Downloads happen
during setup or the image build. The generated font slots are embedded in the
Go binary.

Run the following commands from the Today renderer directory. Use the same
value for the image and its container check.

```sh
make setup FONT_MANIFEST=custom-fonts/fonts.json
make build
make image FONT_MANIFEST=custom-fonts/fonts.json IMAGE=arprt-renderer-today:custom
make container-check FONT_MANIFEST=custom-fonts/fonts.json IMAGE=arprt-renderer-today:custom
```

When `FONT_MANIFEST` is omitted, the original four-file setup is also supported.
Place `Regular.ttf`, `Italic.ttf`, `Bold.ttf`, `BoldItalic.ttf` and one or more
`LICENSE*` files in this directory. If none are present, Today uses the bundled
Barlow Condensed manifest. To select the bundled manifest explicitly, set
`FONT_MANIFEST=fonts.default.json`.
