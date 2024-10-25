#!/bin/bash

if [ -n "$DEBUG" ]; then
	set -x
fi

set -o errexit
set -o nounset
set -o pipefail

declare -a mandatory
mandatory=(
  ARCH
  COMMIT_ID
  VERSION
  TIMESTAMP
)

missing=false
for var in "${mandatory[@]}"; do
  if [[ -z "${!var:-}" ]]; then
    echo "Environment variable $var must be set"
    missing=true
  fi
done

if [ "$missing" = true ]; then
  exit 1
fi

export CGO_ENABLED=0
export GOARCH=${ARCH}

go build -tags "remote exclude_graphdriver_btrfs btrfs_noversion exclude_graphdriver_devicemapper containers_image_openpgp" \
-ldflags="-s -w -X main.gitCommitId=${COMMIT_ID} -X main.architecture=`go env GOHOSTOS`/`go env GOHOSTARCH` \
-X main.timestamp=${TIMESTAMP} -X main.ver=${VERSION}" -o bin/bke_${ARCH} .
