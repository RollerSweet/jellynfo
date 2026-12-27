# 1. The website, built once for every kind of processor
FROM --platform=$BUILDPLATFORM node:26.15.1-alpine AS web
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund --ignore-scripts
COPY web/ ./
RUN npm run build

# 2. One program with the website inside
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS app
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
COPY --from=web /src/dist web/dist
ARG TARGETOS TARGETARCH VERSION=1.0.1 UPDATE_REPO=
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X jellynfo/internal/config.Version=$VERSION -X jellynfo/internal/core.UpdateRepo=$UPDATE_REPO" -o /out/jellynfo ./cmd/jellynfo \
 && mkdir -p /out/data

# 3. Nothing else: no shell, no package manager, no system files
FROM scratch
COPY --from=app /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=app --chown=65532:65532 --chmod=700 /out/data /data
COPY --from=app /out/jellynfo /jellynfo
EXPOSE 5359
ENTRYPOINT ["/jellynfo"]
CMD ["serve"]
