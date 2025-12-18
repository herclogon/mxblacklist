# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /src
COPY go.mod ./
COPY . .

ENV CGO_ENABLED=0 GOOS=linux GOTOOLCHAIN=go1.24.4
RUN go build -o server ./main.go

# Runtime stage
FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=builder /src/server /server

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]
