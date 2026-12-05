FROM golang:1.24-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH:-amd64} go build -trimpath -ldflags="-s -w" -o /out/yriser ./cmd/yriser

FROM debian:bookworm-slim

RUN useradd --uid 10001 --create-home --shell /usr/sbin/nologin yriser
WORKDIR /home/yriser
COPY --from=build --chown=yriser:yriser /out/yriser /usr/local/bin/yriser
COPY --chown=yriser:yriser config.yaml /home/yriser/config.yaml
COPY --chown=yriser:yriser file/logo.txt /home/yriser/file/logo.txt

USER yriser
ENTRYPOINT ["/usr/local/bin/yriser"]