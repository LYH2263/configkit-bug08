FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /configkitd ./cmd/configkitd

FROM gcr.io/distroless/static-debian12
COPY --from=build /configkitd /configkitd
EXPOSE 8235
ENTRYPOINT ["/configkitd"]
