package containerd

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"strings"
	"text/template"
	"time"

	"github.com/pkg/errors"
	"gopkg.openfuyao.cn/bkecommon"
	configinit "gopkg.openfuyao.cn/bkecommon/cluster/initialize"
	"k8s.io/apimachinery/pkg/util/wait"

	econd "gopkg.openfuyao.cn/bkeadm/pkg/executor/containerd"
	"gopkg.openfuyao.cn/bkeadm/pkg/global"
	"gopkg.openfuyao.cn/bkeadm/utils"
	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

var (
	//go:embed config.toml
	configToml              string
	defaultRuntime          = "runc"
	defaultInstallDirectory = "/"
	cniDirectory            = "/opt/cni/bin"
)

func Install(domain, runtimeStorage, containerdFile string) error {

	err := utils.UnTar(containerdFile, defaultInstallDirectory)
	if err != nil {
		return err
	}
	runtimeParam := map[string]string{
		"runtime": defaultRuntime,
		"sandbox": fmt.Sprintf("%s/%s/%s:%s", domain, bkecommon.ImageRegistryKubernetes,
			configinit.DefaultPauseImageName, configinit.DefaultPauseImageTag),
		"repo":     domain,
		"dataRoot": runtimeStorage,
		"offline":  "false",
	}
	// Set the sandbox image, background is online install
	if global.CustomExtra["otherRepo"] != "" && !strings.Contains(global.CustomExtra["otherRepo"], domain) {
		repoPrefixList := strings.Split(global.CustomExtra["otherRepo"], "/")
		repoPrefix := strings.Join(repoPrefixList[:len(repoPrefixList)-1], "/")
		runtimeParam["sandbox"] = fmt.Sprintf("%s/%s/%s:%s", repoPrefix, bkecommon.ImageRegistryKubernetes,
			configinit.DefaultPauseImageName, configinit.DefaultPauseImageTag)
	}
	if global.CustomExtra["otherRepo"] == "" {
		runtimeParam["offline"] = "true"
	}
	log.BKEFormat(log.INFO, fmt.Sprintf("containerd sandbox image: %s", runtimeParam["sandbox"]))

	// Render configuration file
	if err = writeConfigToDisk(runtimeParam); err != nil {
		return err
	}
	// enable and start containerd
	err = global.Command.ExecuteCommand("systemctl", "enable", "containerd")
	if err != nil {
		return err
	}

	// Start the containerd
	err = global.Command.ExecuteCommand("systemctl", "start", "containerd")
	if err != nil {
		return err
	}
	log.BKEFormat(log.INFO, "wait for containerd to start")
	if err = waitContainerdReady(); err != nil {
		return err
	}
	return nil
}

func waitContainerdReady() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	err := wait.PollImmediateUntil(5*time.Second, func() (bool, error) {
		log.BKEFormat(log.INFO, "Waiting for containerd to be ready")
		_, err := econd.NewContainedClient()
		if err == nil {
			return true, nil
		}
		log.BKEFormat(log.WARN, fmt.Sprintf("containerd is not available: %v", err))
		return false, nil
	}, ctx.Done())
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to wait containerd available: %v", err))
		return errors.Wrapf(err, "failed to wait containerd available")
	}
	return nil
}

func writeConfigToDisk(runtimeParam map[string]string) error {
	// Render configuration file
	f, err := os.OpenFile(fmt.Sprintf("%s%s", defaultInstallDirectory, "etc/containerd/config.toml"), os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	tpl, err := template.New("config.toml").Parse(configToml)
	return tpl.Execute(f, runtimeParam)
}

func CniPluginInstall(cniPluginFile string) error {
	bridge := fmt.Sprintf("%s/bridge", cniDirectory)
	if utils.Exists(bridge) {
		return nil
	}

	_ = os.MkdirAll(cniDirectory, 0644)
	err := utils.UnTar(cniPluginFile, cniDirectory)
	if err != nil {
		return err
	}
	return nil
}
