FROM golang:1.27.3-alpine@sha256:d200d2dd76b03a99b52651fd1325aff7dcd35422c35c01bac56571b0507f3deb AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY renderers/swatch/go.mod renderers/swatch/go.sum ./
RUN go mod download && go mod verify
COPY renderers/swatch/*.go ./
COPY renderers/swatch/custom-fonts/ ./custom-fonts/
ARG FONT_FILE
ARG FONT_LICENSE
RUN if [ -n "$FONT_FILE" ]; then \
        case "$FONT_FILE" in custom-fonts/*.ttf|custom-fonts/*.otf) ;; *) exit 1 ;; esac && \
        mkdir -p dist && cp "$FONT_FILE" dist/custom-font && \
        go env -w GOFLAGS=-tags=swatch_custom_font && \
        go test -mod=readonly -run '^TestEmbeddedFont$' .; \
    fi
RUN go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/renderer . && \
    mkdir -p /out/licenses && \
    cp /usr/local/go/LICENSE /out/licenses/Go-LICENSE && \
    if [ -z "$FONT_FILE" ]; then \
        cp "$(go list -m -f '{{.Dir}}' golang.org/x/image)/font/gofont/ttfs/README" /out/licenses/Go-Fonts-LICENSE; \
    elif [ -n "$FONT_LICENSE" ]; then \
        case "$FONT_LICENSE" in custom-fonts/LICENSE*) ;; *) exit 1 ;; esac && \
        cp "$FONT_LICENSE" /out/licenses/Custom-Font-LICENSE; \
    fi && \
    for module in golang.org/x/image golang.org/x/text golang.org/x/sys; do \
        source="$(go list -m -f '{{.Dir}}' "$module")"; name="${module##*/}"; \
        cp "$source/LICENSE" "/out/licenses/$name-LICENSE" || exit 1; \
        if [ -f "$source/PATENTS" ]; then cp "$source/PATENTS" "/out/licenses/$name-PATENTS" || exit 1; fi; \
    done

FROM build AS tests
RUN go test -mod=readonly -trimpath -c -o /out/renderer.test .

FROM scratch AS test-export
COPY --from=tests /out/renderer.test /renderer.test

FROM scratch AS runtime
ARG VERSION=dev
ARG REVISION=unknown
LABEL org.opencontainers.image.title="ARPRT Swatch renderer" \
      org.opencontainers.image.description="Swatch Job renderer maintained by the independent, unofficial ARPRT project; not affiliated with or endorsed by TRMNL." \
      org.opencontainers.image.source="https://github.com/dayflower/arprt-renderers" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}" \
      org.opencontainers.image.licenses="MIT"
WORKDIR /app
COPY --from=build /out/renderer /app/renderer
COPY --from=build /out/licenses /usr/share/licenses/arprt-renderer-swatch
COPY LICENSE /usr/share/licenses/arprt-renderer-swatch/LICENSE
COPY renderers/swatch/THIRD_PARTY_NOTICES.md /usr/share/licenses/arprt-renderer-swatch/THIRD_PARTY_NOTICES.md
USER 1000:1000
ENTRYPOINT ["/app/renderer"]
