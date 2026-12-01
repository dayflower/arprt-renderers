# Picsum configuration

See the [README](README.md) for release assets and installation.

## Safe area

Picsum deliberately ignores `renderTarget.safeAreaInsets` introduced by
[ARPRT v0.8.0](https://github.com/dayflower/arprt/blob/v0.8.0/notes/PROTOCOL.md#safe-area).
Photographs continue to fill the full logical canvas using the existing centered
crop, then rotate into the full 800 × 480 output. This avoids adding borders to
photographic backgrounds. Controller overlays still follow the Device safe area.

## Compatibility and limits

The protocol baseline is **Render Context v1 from ARPRT v0.2.2**, commit
[`d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87`](https://github.com/dayflower/arprt/tree/d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87).
The imported renderer and synthetic fixtures are verified by standalone software
tests. Integration with a running ARPRT v0.2.2 controller, live photo downloads,
and physical displays has not been revalidated for this migration. No other
controller version is claimed as tested. See the upstream
[Context specification](https://github.com/dayflower/arprt/blob/d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87/notes/PROTOCOL.md#render-context-v1)
and [PNG contract](https://github.com/dayflower/arprt/blob/d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87/notes/PROTOCOL.md#png-contract);
this repository does not duplicate the protocol specification.

Only **physical 800 × 480** output is supported. Content rotates clockwise by
0/90/180/270 degrees; omitted rotation means 0. At 90/270 the logical canvas is
480 × 800 before rotation into an 800 × 480 PNG. Unknown Context fields are
ignored. Other display dimensions and `gray16` targets are unsupported.

| CLI `--palette` | Context target palette | Renderer output | Intended use |
| --- | --- | --- | --- |
| `gray4` (default) | `gray4` | 2-bit grayscale, four shades, < 90,000 bytes | OG photographs |
| `bw` | `gray4` | 2-bit grayscale, black/white samples only, < 90,000 bytes | OG monochrome photographs |
| `rgb` | `gray4` or `spectra6` | Opaque 8-bit RGB PNG | Controller-owned conversion, including E1002 Spectra 6 |

Gray modes preserve autocontrast and Floyd-Steinberg dithering, retry with direct
undithered quantization if the encoded PNG is at least 90,000 bytes, and fail if
it still cannot fit. `bw` does not guarantee a partial physical display refresh.
RGB preserves colors and delegates final palette conversion, dithering, overlays
and device output budget enforcement to ARPRT. Its source PNG may exceed the
device budget. `rgb` is a CLI choice, not a Device palette. Configure
`spec.imageProcessing.dithering` on the Screen for controller normalization;
compatible gray4 output retains its own dithering. See upstream
[display overrides](https://github.com/dayflower/arprt/blob/d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87/notes/OPERATIONS.md#display-overrides)
for firmware requiring `spec.display.pngByteLimit: 90000`.

Picsum 0.2.0 replaces Python/Pillow with a pure Go implementation using
Lanczos resizing, centered cropping and JPEG EXIF orientation. It preserves the
output contract, not pixel-for-pixel or compressed-byte equality with Pillow:
resampling, quantization and PNG compression can produce different results.
See the [changelog](CHANGELOG.md) for the release changes.

Downloads are bounded to 8,000,000 bytes, use a 20-second timeout and at most
three attempts on I/O errors. Requests contain only dimensions and a random
cache-busting value, never device data. When Picsum supplies a photo ID, logs
include `https://picsum.photos/id/<id>/<width>/<height>` (480/800 at 90/270).
Local input and responses with no ID log no photo URL.

## Kubernetes configuration

Allow DNS and outbound HTTPS to `picsum.photos` and its redirect CDN
`fastly.picsum.photos`, plus image-pull access from cluster nodes to your registry.
No runtime dependency downloads are needed. A Job failure follows the controller's
compatible-prior-output fallback behavior; it does not publish a partial file.

Use the namespace containing your paired Device and Screen; names here are
synthetic. Both Screens refresh every 10 minutes and enable controller overlays
with rotating corners. Device polling and content rotation are configured on the
Device separately. Adjust overlay margins for your enclosure. Do not apply both
Screens as an automatic choice of device capabilities.

If overriding the Job's
`contextPath` or `imagePath`, also pass the matching CLI `--context`/`--output`:
the controller does not rewrite CLI arguments. Choose a dedicated output parent
because its mount hides files baked into the image at that path.
