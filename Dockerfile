FROM golang:1.26.4-trixie AS download
WORKDIR /app
COPY ./go.mod ./go.sum ./
RUN ["go", "mod", "download"]

FROM download AS build
COPY ./ ./
ENV CGO_ENABLED=0
RUN ["go", "build", "-o", "promeo", "."]

FROM alpine:3.24.1
RUN apk update && apk add --no-cache prometheus supervisor
COPY ./defaults/prometheus.yml /etc/prometheus/prometheus.yml
COPY --from=build --chmod=+x /app/promeo /app/promeo
COPY ./defaults/supervisord.conf /etc/supervisor/conf.d/supervisord.conf

RUN adduser -D -u 1000 promeo && \
    mkdir -p /prometheus /promeo && \
    chown -R promeo:promeo /prometheus /promeo
USER promeo

VOLUME /prometheus
VOLUME /promeo
EXPOSE 9090 9009

ENTRYPOINT ["/usr/bin/supervisord", "-n", "-c", "/etc/supervisor/conf.d/supervisord.conf"]
