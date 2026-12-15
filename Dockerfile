FROM golang:1.27.2-bookworm AS base
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/

FROM base AS tests
CMD ["sh", "-ec", "mkdir -p /coverage && go test -v -race -coverprofile=/coverage/coverage.out ./... && go tool cover -func=/coverage/coverage.out && go tool cover -html=/coverage/coverage.out -o /coverage/coverage.html"]

FROM base AS build
RUN CGO_ENABLED=0 go build -trimpath -o /out/quotes ./cmd/server

FROM scratch AS production
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/quotes /quotes
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/quotes"]
