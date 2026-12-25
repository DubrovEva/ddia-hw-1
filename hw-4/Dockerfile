FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod .
COPY cmd cmd
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

FROM apache/hadoop:3.4.2

COPY --from=build /out/ /usr/local/bin/
