package dockerd

import (
	"fmt"
	"os"
	"testing"

	configinit "gitee.com/openfuyao/bkecommon/cluster/initialize"

	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/log"
)

func TestInstallDocker(t *testing.T) {
	err := EnsureDockerServer("domain.test.com", fmt.Sprintf("%s:%s", configinit.DefaultImageRepo, configinit.DefaultImageRepoPort), "/data/docker")
	if err != nil {
		t.Error(err)
	}
}

func TestSetDaemonConfig(t *testing.T) {
	flag, err := initDockerConfig("registry.bocloud.com:40443", "/data/docker")
	fmt.Println(flag)
	if err != nil {
		t.Error(err)
	}
}

func TestWriteDockerConfig(t *testing.T) {
	if !utils.Exists("/etc/systemd/system/docker.service.d/docker.conf") {
		if !utils.Exists("/etc/systemd/system/docker.service.d") {
			err := os.MkdirAll("/etc/systemd/system/docker.service.d", 0644)
			if err != nil {
				log.BKEFormat(log.ERROR, err.Error())
				return
			}
		}
		err := os.WriteFile("/etc/systemd/system/docker.service.d/docker.conf", []byte(OverrideDockerConfig), 0644)
		if err != nil {
			log.BKEFormat(log.ERROR, err.Error())
			return
		}
	}
}

func TestEnsureRuncVersion(t *testing.T) {
	ensureRuncVersion()
}
