# Picsum validation record

## Picsum 0.2.2 publication

- Release: [Picsum 0.2.2](https://github.com/dayflower/arprt-renderers/releases/tag/picsum/v0.2.2).
- Immutable multi-platform reference: `ghcr.io/dayflower/arprt-renderer-picsum@sha256:2fed45dad62da82caa58f85c1fe874c1f09b2af0afec653e1e2076ab3265ee1d`.

The [0.2.2 release workflow](https://github.com/dayflower/arprt-renderers/actions/runs/44909447807)
checked the exact published images on native Linux amd64 and arm64 at revision
`0a5274d67687b2b9ea34f2dcbc43bd19034e48ab`. Anonymous tag and digest
pulls passed on both platforms, with matching OCI version, source and revision
labels. The public digest passed the offline container checker after publication
on native Linux amd64. Postpublication native arm64 execution, live Picsum
requests, Kubernetes/PVC integration and physical-display tests were outside
this verification.

## Picsum 0.2.0 publication

The [Picsum 0.2.0 release](https://github.com/dayflower/arprt-renderers/releases/tag/picsum/v0.2.0)
passed native Linux amd64 and arm64 container builds, offline unit tests and CLI
checks under Job restrictions at source revision
`c14896bacee28e645089518bf1d8c0a09f602ab0`. Anonymous public tag/digest pulls and
OCI revision/version labels were verified for both platforms. Published image
config digests match the exact image archives tested on the native runners.
The public amd64 image also passed the offline container checker after publication.

Live Picsum requests, Kubernetes scheduling/PVC collection, physical displays
and postpublication native arm64 execution were outside the verification scope.
