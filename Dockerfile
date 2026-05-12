FROM golang:1.22-alpine AS build
WORKDIR /src
ENV GOTOOLCHAIN=auto
# git is not needed: go mod download works purely from go.mod + go.sum
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /mogu_pozvolit ./cmd/app

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=build /mogu_pozvolit .

ENV HTTP_ADDR=:8080
ENV DB_PATH=/data/mogu_pozvolit.db

EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/mogu_pozvolit"]