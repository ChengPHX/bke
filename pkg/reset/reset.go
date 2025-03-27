package reset

import (
	"fmt"
	"os"
	"path"

	"gitee.com/openfuyao/bkecommon/source"

	econd "gitee.com/openfuyao/bkeadm/pkg/executor/containerd"
	"gitee.com/openfuyao/bkeadm/pkg/global"
	"gitee.com/openfuyao/bkeadm/pkg/infrastructure"
	"gitee.com/openfuyao/bkeadm/pkg/root"
	"gitee.com/openfuyao/bkeadm/pkg/server"
	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/log"
)

type Options struct {
	root.Options
	Args  []string `json:"args"`
	All   bool     `json:"all"`
	Mount bool     `json:"mount"`
}

func (op *Options) Reset() {
	RemoveLocalKubernetes()
	if op.All {
		RemoveContainerService()
		RemoveNtpService()
		removeAllInOne()
		err := source.ResetSource()
		if err != nil {
			log.BKEFormat(log.WARN, fmt.Sprintf("Reset source error: %s", err.Error()))
		}
	}
	if op.Mount {
		RemoveDataDir()
		if !op.All {
			RemoveContainerService()
			RemoveNtpService()
			err := source.ResetSource()
			if err != nil {
				log.BKEFormat(log.WARN, fmt.Sprintf("Reset source error: %s", err.Error()))
			}
		}
	}
	log.BKEFormat(log.INFO, "BKE reset completed")
}

func RemoveLocalKubernetes() {
	if infrastructure.IsDocker() {
		log.BKEFormat(log.INFO, "Remove local Kubernetes")
		_ = global.Docker.ContainerRemove(utils.LocalKubernetesName)
		_ = os.RemoveAll("/etc/rancher")
		_ = os.RemoveAll("/var/lib/rancher")
		return
	}
	if infrastructure.IsContainerd() {
		log.BKEFormat(log.INFO, "Remove local Kubernetes")
		_ = econd.ContainerRemove(utils.LocalKubernetesName)
		_ = os.RemoveAll("/etc/rancher")
		_ = os.RemoveAll("/var/lib/rancher")
		return
	}
}

func RemoveContainerService() {
	_ = server.RemoveImageRegistry(utils.LocalImageRegistryName)
	_ = server.RemoveChartRegistry(utils.LocalChartRegistryName)
	_ = server.RemoveYumRegistry(utils.LocalYumRegistryName)
	_ = server.RemoveNFSServer(utils.LocalNFSRegistryName)
}

func RemoveNtpService() {
	_ = server.RemoveNTPServer()
}

func RemoveDataDir() {
	err := os.RemoveAll(path.Join(global.Workspace, "mount"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Remove mount dir error: %s", err.Error()))
	}
}

func removeAllInOne() {
	// cleanKubelet()
	cleanKubeletBin()
	cleanKubernetesContainer()
	cleanOtherContainer()
	cleanContainerRuntime()
	cleanNetwork()
	cleanNeedDeleteFile()
}
