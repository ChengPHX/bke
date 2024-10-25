From busybox:1.31

RUN mkdir /tmp/bke
ADD bin/bke_amd64 /tmp/bke
ADD bin/bke_arm64 /tmp/bke