FROM node:26-alpine AS web

WORKDIR /build/web

# Cache packages
COPY web/package*.json ./
RUN npm ci

COPY web/ ./

# Build web to /build/internal/webui/dist
RUN npm run build


FROM golang:1.27-alpine AS builder

WORKDIR /build

# Cache modules
COPY go.* .
RUN go mod download

COPY . .
COPY --from=web /build/internal/webui/dist ./internal/webui/dist

ARG VERSION=dev

# Build a static binary with stripped paths and debug
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-w -s -X main.version=${VERSION}" \
    -o /app/amnova \
    ./cmd/amnova

RUN mkdir -p /app/data

FROM gcr.io/distroless/static-debian13:nonroot

WORKDIR /app

ENV AMNOVA_DATA_DIR=/app/data

EXPOSE 8080

COPY --from=builder --chown=nonroot:nonroot /app/data /app/data
COPY --from=builder /app/amnova /app/amnova

USER nonroot:nonroot

ENTRYPOINT ["/app/amnova"]
