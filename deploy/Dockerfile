FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY migrations migrations
RUN CGO_ENABLED=0 go build -mod=readonly -o /diaurio ./cmd/diaurio

FROM alpine:3.22
COPY --from=build /diaurio /usr/local/bin/diaurio
RUN mkdir /fotos && chown 65532:65532 /fotos && chmod 700 /fotos
USER 65532:65532
ENTRYPOINT ["diaurio"]
