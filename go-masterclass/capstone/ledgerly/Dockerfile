FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
WORKDIR /app
COPY --from=build /out/api /api
COPY --from=build /out/worker /worker
USER nonroot:nonroot

FROM runtime AS api
HEALTHCHECK --interval=5s --timeout=3s --start-period=10s --retries=12 CMD ["/api", "-check-ready"]
ENTRYPOINT ["/api"]

FROM runtime AS worker
ENTRYPOINT ["/worker"]
