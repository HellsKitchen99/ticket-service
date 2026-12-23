FROM golang:1.26 AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/ticket-service ./cmd/app

FROM scratch
COPY --from=builder /out/ticket-service /ticket-service
USER 65532:65532
EXPOSE 5050
ENTRYPOINT ["/ticket-service"]