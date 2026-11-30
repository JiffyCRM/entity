FROM golang:1.26.11-alpine AS build

ARG VERSION=dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN mkdir -p /out \
    && CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w -X github.com/JiffyCRM/entity/internal/version.Version=${VERSION}" \
    -o /out/entity ./cmd/server \
    && CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/entity-migrate ./cmd/migrate

FROM alpine:3.22

RUN addgroup -S entity \
    && adduser -S -G entity entity

WORKDIR /app

COPY --from=build /out/entity /usr/local/bin/entity
COPY --from=build /out/entity-migrate /usr/local/bin/entity-migrate
COPY --from=build /src/migrations ./migrations

USER entity
EXPOSE 50054
ENTRYPOINT ["/usr/local/bin/entity"]
