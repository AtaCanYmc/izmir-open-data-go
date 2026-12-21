FROM golang:1.25.1-alpine AS builder
WORKDIR /src
COPY go.mod izmir.go doc.go ./
COPY client/ ./client/
COPY core/ ./core/
COPY endpoints/ ./endpoints/
COPY cmd/ ./cmd/
RUN cd cmd && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/izmir ./izmir \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/izmir-mcp ./izmir-mcp

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/izmir /usr/local/bin/izmir
COPY --from=builder /out/izmir-mcp /usr/local/bin/izmir-mcp
ENTRYPOINT ["/usr/local/bin/izmir-mcp"]
