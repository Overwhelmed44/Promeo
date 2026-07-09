ARG PROMEO_TAG=latest

FROM ghcr.io/overwhelmed44/promeo:${PROMEO_TAG}-standalone
USER root
WORKDIR /
RUN apk update && apk add --no-cache prometheus supervisor
COPY ./prometheus.yml /etc/prometheus/prometheus.yml
COPY ./supervisord.conf /etc/supervisor/conf.d/supervisord.conf
RUN mkdir -p /prometheus && \
    chown -R promeo:promeo /prometheus
USER promeo
ENV RETENTION_SIZE=0 RETENTION_TIME=15d
VOLUME /prometheus
EXPOSE 9090
ENTRYPOINT ["/usr/bin/supervisord", "-n", "-c", "/etc/supervisor/conf.d/supervisord.conf"]
