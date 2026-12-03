# Optional build-time font

Swatch uses Go Bold by default. To embed another static TrueType or OpenType
font in a local binary, pass its path to the build from the Swatch directory.

```sh
make build FONT_FILE=/absolute/path/to/Custom.otf
```

For a container image, put the font and its redistribution notice directly in
this directory. The Docker build includes `*.ttf`, `*.otf` and `LICENSE*`
files from this directory. Use matching options to check the resulting image.

```sh
make image FONT_FILE=custom-fonts/Custom.otf \
  FONT_LICENSE=custom-fonts/LICENSE-Custom IMAGE=arprt-renderer-swatch:custom
make container-check FONT_FILE=custom-fonts/Custom.otf \
  FONT_LICENSE=custom-fonts/LICENSE-Custom IMAGE=arprt-renderer-swatch:custom
```

Use `FONT_LICENSE` to include the font's redistribution notice in the image at
`/usr/share/licenses/arprt-renderer-swatch/Custom-Font-LICENSE`. Ensure that the
font's license permits your intended distribution.

Use a font that renders the required Swatch headings, digits, and color codes
legibly at 12–20 px. Swatch uses `?` for unavailable caption glyphs. Compare
dithering modes with the same font and build.
