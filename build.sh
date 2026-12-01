#!/usr/bin/env bash
set -e

docker buildx create --name build_cross --driver-opt env.BUILDKIT_STEP_LOG_MAX_SIZE=10000000 --driver-opt env.BUILDKIT_STEP_LOG_MAX_SPEED=10000000 || true
docker buildx use build_cross

docker buildx build \
  --platform linux/amd64,linux/arm64/v8,linux/arm/v7,linux/ppc64le,linux/s390x \
  -t spurin/cpu-load-server:1.0 \
  -t spurin/cpu-load-server:latest \
  . \
  --push
