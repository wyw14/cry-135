FROM golang:1.26.2
ENV GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=0
WORKDIR /workspace
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN go build -mod=vendor -o /usr/local/bin/shieldbore ./cmd/shieldbore
CMD ["/usr/local/bin/shieldbore", "-address", "0.0.0.0:21235", "-data", "/data", "-web", "/workspace/web"]
