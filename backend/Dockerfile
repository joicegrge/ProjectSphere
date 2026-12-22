FROM golang:1.27-alpine AS build
WORKDIR /src
# Dependencies first: Docker reuses this step until go.mod changes.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/api ./cmd/migrate ./cmd/seed

FROM alpine:3
RUN adduser -D -u 10001 app && mkdir -p /data/uploads && chown -R app /data
COPY --from=build /out/ /usr/local/bin/
USER app
EXPOSE 8080
CMD ["api"]