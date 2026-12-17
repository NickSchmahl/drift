# syntax=docker/dockerfile:1
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/world-api ./cmd/world-api && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/world-api /world-api
# Das Volume übernimmt Besitzer und Rechte dieses Verzeichnisses.
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV DRIFT_ADDR=:8080 DRIFT_DB=/data/drift.db
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/world-api"]
