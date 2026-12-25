# Stage 1: Build web static assets
FROM --platform=$BUILDPLATFORM node:22-alpine AS web-builder

WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run lint && npm run typecheck && npm run build

# Stage 2: Build binary (dùng native host platform để cross-compile, không bị chậm do giả lập QEMU)
FROM --platform=$BUILDPLATFORM golang:alpine AS builder

ARG TARGETOS=linux
ARG TARGETARCH
ARG VERSION=
ARG COMMIT=
ARG BUILD_DATE=

WORKDIR /src
RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=web-builder /web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath \
    -ldflags="-s -w -X github.com/kansoft-cloud/aenode/internal/version.Version=${VERSION} -X github.com/kansoft-cloud/aenode/internal/version.Commit=${COMMIT} -X github.com/kansoft-cloud/aenode/internal/version.BuildDate=${BUILD_DATE}" \
    -o /bin/aenode ./cmd/server

# Stage 3: Minimal runtime image (không chứa source code)
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /bin/aenode /app/aenode
RUN mkdir -p /app/data

ENV DATA_DIR=/app/data
ENV PORT=8080

EXPOSE 8080 1883 8883 41235/udp
VOLUME ["/app/data"]

ENTRYPOINT ["/app/aenode"]
