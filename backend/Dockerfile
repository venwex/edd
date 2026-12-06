FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go test ./... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /scamshield .
FROM scratch
COPY --from=build /scamshield /scamshield
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/scamshield"]
