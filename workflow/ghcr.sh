#!/bin/bash
source .env

echo "$PAT" | docker login ghcr.io -u overwhelmed44 --password-stdin
LAST_COMMIT=$(git rev-parse --short HEAD)
IMAGE="ghcr.io/overwhelmed44/promeo:$LAST_COMMIT"
docker build -t "$IMAGE-standalone" --no-cache https://github.com/overwhelmed44/promeo.git
docker push "$IMAGE-standalone"
docker build -t "$IMAGE" --no-cache https://github.com/overwhelmed44/promeo.git#main:presets/prometheus
docker push "$IMAGE"
