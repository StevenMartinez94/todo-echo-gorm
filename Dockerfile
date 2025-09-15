# ---- build stage ----
FROM golang:1.24 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /server ./cmd/server

# ---- run stage ----
FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /server /app/server
# copy optional .env in case you want to bake defaults at build time (not recommended for secrets)
# COPY .env ./.env

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/server"]
