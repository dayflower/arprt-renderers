# Optional build-time fonts

To replace the bundled Barlow Condensed set, place all four static font files
here as `Regular.ttf`, `Italic.ttf`, `Bold.ttf` and `BoldItalic.ttf`. Supply
their redistribution notices as one or more files beginning with `LICENSE`.
Static OpenType fonts with CFF outlines can also use these slot filenames.
Run `make setup` before building the local binary, or run `make image` to
generate the assets inside Docker. To restore the defaults, remove the slot
and license files and regenerate the assets.
