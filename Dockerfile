FROM node:22-alpine AS frontend
WORKDIR /frontend
COPY web/frontend/package.json web/frontend/package-lock.json ./
RUN npm ci
COPY web/frontend/ ./
RUN npm run build

FROM golang:1.26.4-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /gosling ./cmd/main.go

FROM alpine:3.23

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /gosling /app/gosling
COPY --from=frontend /frontend/dist /app/web/frontend/dist

COPY configs/ /app/configs/

RUN adduser -D -g '' appuser && mkdir /app/data && chown appuser:appuser /app/data
ENV HOST=0.0.0.0 PORT=8080 GIN_MODE=release GOSLING_DATA_DIR=/app/data
USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/gosling"]
