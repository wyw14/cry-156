FROM golang:1.26.2-bookworm
ENV GOPROXY=off GOSUMDB=off CGO_ENABLED=1
WORKDIR /app
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
COPY config ./config
COPY web ./web
RUN go build -mod=vendor -o /usr/local/bin/aerodeice ./cmd/aerodeice
EXPOSE 8080
CMD ["aerodeice", "-addr", ":8080", "-web", "/app/web", "-data", "/data", "-fluid-table", "/app/config/fluid-compatibility.json"]
