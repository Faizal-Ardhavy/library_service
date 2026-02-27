# Build stage
FROM golang:1.24-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/ordent ./main


FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -s /sbin/nologin appuser

WORKDIR /app
COPY --from=build /out/ordent /app/ordent

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/ordent"]
