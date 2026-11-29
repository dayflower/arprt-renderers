FROM golang:1.27.3-alpine@sha256:d200d2dd76b03a99b52651fd1325aff7dcd35422c35c01bac56571b0507f3deb AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
RUN apk add --no-cache python3
COPY renderers/today/go.mod renderers/today/go.sum ./
RUN go mod download && go mod verify
COPY renderers/today/prepare_assets.py renderers/today/fonts.default.json ./
COPY renderers/today/custom-fonts/ ./custom-fonts/
ARG FONT_MANIFEST
RUN python3 prepare_assets.py --font-manifest "$FONT_MANIFEST"
COPY renderers/today/*.go ./
RUN go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/renderer . && \
    mkdir -p /out/licenses && \
    cp -r assets/licenses /out/licenses/assets && \
    cp /usr/local/go/LICENSE /out/licenses/Go-LICENSE && \
    for module in github.com/lestrrat-go/strftime golang.org/x/image golang.org/x/text golang.org/x/sys; do \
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
LABEL org.opencontainers.image.title="ARPRT Today renderer" \
      org.opencontainers.image.description="Today Job renderer maintained by the independent, unofficial ARPRT project; not affiliated with or endorsed by TRMNL." \
      org.opencontainers.image.source="https://github.com/dayflower/arprt-renderers" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}" \
      org.opencontainers.image.licenses="MIT"
WORKDIR /app
COPY --from=build /out/renderer /app/renderer
COPY --from=build /out/licenses /usr/share/licenses/arprt-renderer-today
COPY LICENSE /usr/share/licenses/arprt-renderer-today/LICENSE
COPY renderers/today/THIRD_PARTY_NOTICES.md /usr/share/licenses/arprt-renderer-today/THIRD_PARTY_NOTICES.md
USER 1000:1000
ENTRYPOINT ["/app/renderer"]
