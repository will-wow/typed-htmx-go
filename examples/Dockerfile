# syntax=docker/dockerfile:1
# Build from the repo root: docker build -f examples/Dockerfile .
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder
WORKDIR /src

ENV GOWORK=off

COPY go.mod go.sum ./
COPY examples/go.mod examples/go.sum ./examples/
RUN cd examples && go mod download

COPY htmx ./htmx
COPY examples ./examples

ARG TARGETOS TARGETARCH
RUN cd examples && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM scratch
COPY --from=builder /server /server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/server"]
