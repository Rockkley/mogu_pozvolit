FROM node:22-alpine AS frontend
WORKDIR /src
COPY web/package*.json ./
RUN if [ -f package-lock.json ]; then npm ci --no-audit --no-fund; else npm install --no-audit --no-fund; fi
COPY web ./
RUN npm run build


FROM golang:1.26-alpine AS build
WORKDIR /src
ENV GOTOOLCHAIN=auto
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /internal/transport/static ./internal/transport/static
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /mogu_pozvolit ./cmd/app

FROM alpine:3.21
RUN apk add --no-cache \
    ca-certificates \
    chromium \
    harfbuzz \
    nss \
    sqlite \
    ttf-freefont \
    wget

WORKDIR /app
COPY --from=build /mogu_pozvolit .

ENV HTTP_ADDR=:8080
ENV DB_PATH=/data/mogu_pozvolit.db

EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/mogu_pozvolit"]