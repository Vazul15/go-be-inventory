ARG GO_VERSION=1.27.2

ARG GO_BUILDER=docker.io/library/golang:${GO_VERSION}-alpine
FROM ${GO_BUILDER} AS builder

WORKDIR /src

COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build -tags timetzdata -trimpath -ldflags="-s -w" -o /out/inventory ./cmd

FROM scratch

WORKDIR /app
COPY --from=builder /out/inventory /app/inventory
COPY --from=builder /src/internal/connector/db/migrations /app/internal/connector/db/migrations

EXPOSE 8090
USER 65532:65532
ENTRYPOINT ["/app/inventory"]