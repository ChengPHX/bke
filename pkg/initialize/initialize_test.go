package initialize

import (
	"testing"

	configinit "gitee.com/openfuyao/bkecommon/cluster/initialize"

	"gitee.com/openfuyao/bkeadm/pkg/root"
	"gitee.com/openfuyao/bkeadm/utils"
)

func TestInitialize(t *testing.T) {
	op := Options{
		Options: root.Options{
			KubeConfig: "/root/.kube/config",
		},

		Domain:        configinit.DefaultImageRepo,
		ImageRepoPort: configinit.DefaultImageRepoPort,
		ChartRepoPort: utils.DefaultChartRegistryPort,
		YumRepoPort:   configinit.DefaultYumRepoPort,
		HostIP:        "192.168.239.128",
	}
	op.Initialize()
}

func TestInitializeRepository(t *testing.T) {
	op := Options{
		Options: root.Options{
			KubeConfig: "/root/.kube/config",
		},

		Domain:        configinit.DefaultImageRepo,
		ImageRepoPort: configinit.DefaultImageRepoPort,
		ChartRepoPort: utils.DefaultChartRegistryPort,
		YumRepoPort:   configinit.DefaultYumRepoPort,
		NtpServer:     configinit.DefaultNTPServer,
		HostIP:        "192.168.239.128",
		OtherRepo:     "registry.cn-hangzhou.aliyuncs.com/bocloud",
		OtherSource:   "http://10.20.9.64:40080",
	}
	op.Initialize()
}

func TestInitializePublicRepository(t *testing.T) {
	op := Options{
		Options: root.Options{
			KubeConfig: "/root/.kube/config",
		},
		Domain:        configinit.DefaultImageRepo,
		ImageRepoPort: configinit.DefaultImageRepoPort,
		ChartRepoPort: utils.DefaultChartRegistryPort,
		YumRepoPort:   configinit.DefaultYumRepoPort,
		NtpServer:     configinit.DefaultNTPServer,
		HostIP:        "192.168.239.128",
		OtherRepo:     "registry.cn-hangzhou.aliyuncs.com/bocloud/demo:v0.2",
	}
	op.Initialize()
}

func TestInitializePrivatelyRepository(t *testing.T) {
	op := Options{
		Options: root.Options{
			KubeConfig: "/root/.kube/config",
		},

		Domain:        configinit.DefaultImageRepo,
		ImageRepoPort: configinit.DefaultImageRepoPort,
		ChartRepoPort: utils.DefaultChartRegistryPort,
		YumRepoPort:   configinit.DefaultYumRepoPort,
		NtpServer:     configinit.DefaultNTPServer,
		HostIP:        "192.168.239.128",
		OtherRepo:     "10.20.9.64:40443/kubernetes/demo:v0.2",
	}
	op.Initialize()
}

func TestGenerateClusterConfig(t *testing.T) {
	op := Options{}
	op.generateClusterConfig()
}
