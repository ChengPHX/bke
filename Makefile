
#
GOLANG=1.19.x
ARCH ?= linux/amd64,linux/arm64
timestamp = `date "+%Y-%m-%d"`
version = "v1.0.0"

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif

all: build
	@ echo "bin/bke"

test:
	go test .

# Build binary
.PHONY: build
build:
	@echo LatestCommit: `git log --pretty='%s%b%B' -n 1`
	@go build -ldflags="-s -w -X main.gitCommitId=`git rev-parse HEAD` -X main.architecture=`go env GOHOSTOS`/`go env GOHOSTARCH` \
	-X main.timestamp=$(timestamp) -X main.ver=$(version)" -o bin/bke .

PLATFORMS ?= amd64 arm64
.PHONY: release # Build a multi-arch binary
release:
	@echo "Building binaries...."
	@go mod vendor
	@$(foreach PLATFORM,$(PLATFORMS), echo -n "$(PLATFORM)..."; ARCH=$(PLATFORM) make docker-build;)
	@ rm -rf vendor

# Make sure Docker supports multi-schema image compilation
docker-build:
	@build/run-in-docker.sh ARCH=$(ARCH) COMMIT_ID=`git rev-parse HEAD` VERSION=$(version) TIMESTAMP=$(timestamp) build/build.sh

buildx:
	@docker run --privileged --rm tonistiigi/binfmt --uninstall qemu-* && \
	docker run --privileged --rm tonistiigi/binfmt --install all && \
	docker buildx rm mybuilder || true && \
	docker buildx create --use --name mybuilder && \
	docker buildx inspect mybuilder --bootstrap && \
	docker buildx ls

docker:
	@docker build -t registry.cn-hangzhou.aliyuncs.com/bocloud/bkeadm:latest .
	@docker push registry.cn-hangzhou.aliyuncs.com/bocloud/bkeadm:latest

clean:
	@rm -rf bin/bke*