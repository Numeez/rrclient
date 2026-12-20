# ---------- stage 1: build ----------
FROM golang:1.22 AS builder
WORKDIR /app

COPY go.mod .

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /rrbench ./cmd/rrbench

# ---------- stage 1: run ----------

FROM gcr.io/distroless/static
COPY --from=builder /rrbench /usr/local/bin/rrbench
ENTRYPOINT ["/usr/local/bin/rrbench"]
