#!/bin/bash

set -o errexit
set -o nounset
set -o pipefail

DOCKER_OPTS=${DOCKER_OPTS:-}
BKE_ROOT=$(cd $(dirname "${BASH_SOURCE}")/.. && pwd -P)
FLAGS=$@
IMAGE=registry.cn-hangzhou.aliyuncs.com/bocloud/golang:1.19.8-buster
PKG=bke/bkeadm
ARCH=${ARCH:-}
if [[ -z "$ARCH" ]]; then
  ARCH=$(go env GOARCH)
fi

# create output directory as current user to avoid problem with docker.
mkdir -p "${BKE_ROOT}/bin"

docker run                                            \
  --platform ${ARCH}                                  \
  --tty                                               \
  --rm                                                \
  ${DOCKER_OPTS}                                      \
  -e GOFLAGS="-buildvcs=false"                        \
  -e GOMODCACHE=/go/src/${PKG}/vendor                 \
  -e GOPROXY="https://goproxy.cn,direct"              \
  -v "${BKE_ROOT}:/go/src/${PKG}"                     \
  -w "/go/src/${PKG}"                                 \
  ${IMAGE} /bin/bash -c "${FLAGS}"