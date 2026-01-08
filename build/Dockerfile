## Builder binary for Prod
FROM golang:1.25-alpine AS builder
WORKDIR /api

RUN apk add --no-cache git make

ARG GITHUB_TOKEN
ENV CGO_ENABLED=0 GO111MODULE=on GOOS=linux TOKEN=$GITHUB_TOKEN

RUN go env -w GOPRIVATE=github.com/tupi-fintech/*
RUN git config --global url."https://${TOKEN}:x-oauth-basic@github.com/".insteadOf "https://github.com/"

COPY go.mod go.sum /
RUN go mod download

COPY . .
RUN make build

## Runner image for prod
FROM golang:1.25-alpine as runner
WORKDIR /app

# COPY run.sh .
COPY --from=builder /api/bin/api .
# RUN chmod +x /app/run.sh

EXPOSE 8080

# ENTRYPOINT /app/run.sh /app/api
ENTRYPOINT /app/api