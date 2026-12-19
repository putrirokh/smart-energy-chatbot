# Build stage: compile a static binary with the Go toolchain
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/smartenergy ./cmd/smartenergy

# Run stage: only the tiny static binary on a minimal base
FROM alpine:3.20
WORKDIR /app
COPY --from=build /bin/smartenergy /app/smartenergy
COPY data-series.csv /app/data-series.csv
EXPOSE 8080
ENTRYPOINT ["/app/smartenergy", "-web"]
