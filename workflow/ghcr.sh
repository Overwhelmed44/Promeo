#!/bin/bash
source .env

echo "$PAT" | docker login ghcr.io -u overwhelmed44 --password-stdin
echo "Tag:"
read TAG
IMAGE="ghcr.io/overwhelmed44/promeo"

docker build -t "$IMAGE:$TAG-standalone" -t "$IMAGE:latest-standalone" --no-cache https://github.com/overwhelmed44/promeo.git
docker push "$IMAGE:$TAG-standalone"
docker push "$IMAGE:latest-standalone"

docker build -t "$IMAGE:$TAG" -t "$IMAGE:latest" --no-cache https://github.com/overwhelmed44/promeo.git#main:presets/prometheus
docker push "$IMAGE:$TAG"
docker push "$IMAGE:latest"
