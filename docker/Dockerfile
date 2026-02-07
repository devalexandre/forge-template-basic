# Stage 1: Build Tailwind CSS
FROM node:20-alpine AS tailwind
WORKDIR /build
COPY web/static/css/input.css web/static/css/input.css
COPY web/templates/ web/templates/
COPY web/tailwind.config.js web/tailwind.config.js
RUN npx tailwindcss --config web/tailwind.config.js -i web/static/css/input.css -o web/static/css/output.css --minify

# Stage 2: Build Go binary
FROM golang:1.24-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=tailwind /build/web/static/css/output.css web/static/css/output.css
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app ./cmd/server

# Stage 3: Minimal runtime
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app /app/server
COPY --from=builder /build/web/templates /app/web/templates
COPY --from=builder /build/web/static /app/web/static
COPY --from=builder /build/migrations /app/migrations
EXPOSE 8080
CMD ["/app/server"]
