FROM golang:1.25-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /sanctuary ./cmd/sanctuary

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /sanctuary /usr/local/bin/sanctuary
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/sanctuary"]
CMD ["-addr", "0.0.0.0:8080", "-data", "/data"]
