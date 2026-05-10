# Сборка бинарника (веб-интерфейс вшит через go:embed).
FROM golang:alpine AS build
WORKDIR /src
ENV GOTOOLCHAIN=auto
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /mogu_pozvolit ./cmd/app

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /mogu_pozvolit .
ENV HTTP_ADDR=:8080
ENV DB_PATH=/data/mogu_pozvolit.db
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/app/mogu_pozvolit"]
