# App image only. Postgres is a separate container.
# Runtime is scratch: one static binary + UI files + CA certs.

FROM node:22-alpine AS ui
WORKDIR /ui
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.25-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /bugdocket ./cmd/server

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /bugdocket /bugdocket
COPY --from=ui /ui/dist /ui
ENV LISTEN=0.0.0.0:8080 \
    UI_DIR=/ui
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/bugdocket"]
