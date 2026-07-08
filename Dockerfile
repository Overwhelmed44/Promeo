FROM golang:1.26.4-trixie AS download
WORKDIR /app
COPY ./go.mod ./go.sum ./
RUN ["go", "mod", "download"]

FROM download AS build
COPY ./ ./
ENV CGO_ENABLED=0
RUN ["go", "build", "-o", "promeo", "."]

FROM alpine:3.24.1
WORKDIR /app
COPY --from=build --chmod=+x /app/promeo ./promeo
RUN adduser -D -u 1000 promeo && \
    mkdir /promeo && \
    chown -R promeo:promeo /promeo
USER promeo
VOLUME /promeo
EXPOSE 9009

ENTRYPOINT ["/app/promeo"]
