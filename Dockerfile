# App image only. Postgres is a separate container.
# Runtime is scratch: one static binary + UI files + CA certs.
# Node and the Go compiler stay on BUILDPLATFORM; TARGETARCH
# cross-compiles the binary so a release can publish amd64 and arm64.

FROM --platform=$BUILDPLATFORM node:26-alpine AS ui
WORKDIR /ui
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
ARG VERSION=dev
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
ENV CGO_ENABLED=0
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X bugdocket/internal/version.Version=${VERSION}" -o /bugdocket ./cmd/server

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /bugdocket /bugdocket
COPY --from=ui /ui/dist /ui
ENV LISTEN=0.0.0.0:8080 \
    UI_DIR=/ui
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/bugdocket"]
