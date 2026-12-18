FROM golang:1.27.4-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/reports ./cmd/reports
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /reports ./cmd/reports
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /reports /reports
COPY docs/reports.html docs/reports.js docs/billing.js docs/style.css docs/reports.css docs/logo.svg docs/dm.woff2 docs/mono.woff2 docs/display.woff2 /dist/
USER 65532:65532
EXPOSE 8443
ENTRYPOINT ["/reports"]
