package containerd

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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

func getPlatform() string {
	switch runtime.GOARCH {
	case "amd64":
		return "linux/amd64"
	case "arm64":
		return "linux/arm64"
	case "arm":
		return "linux/arm/v7"
	default:
		return "linux/amd64"
	}
}

func executeTemplateWithFile(tplContent, tplName string, data interface{}, file *os.File) error {
	// 解析模板
	tmpl, err := template.New(tplName).Parse(tplContent)
	if err != nil {
		return fmt.Errorf("parse template %s failed: %w", tplName, err)
	}

	// 执行模板
	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("execute template %s failed: %w", tplName, err)
	}

	return nil
}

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
	runtimeParam["platform"] = getPlatform()
	log.BKEFormat(log.INFO, fmt.Sprintf("containerd sandbox image: %s", runtimeParam["sandbox"]))

	// Render configuration file
	if err = writeConfigToDisk(runtimeParam); err != nil {
		return err
	}
	// 新增：创建 hosts.toml 配置
	if err = createHostsTOML(runtimeParam); err != nil {
		log.BKEFormat(log.WARN, fmt.Sprintf("Failed to create hosts.toml: %v", err))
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

func createOfflineSpecialHostsTOML(certsDir string) error {
	offlineRegistry := "0.0.0.0:40443"
	registryDir := filepath.Join(certsDir, offlineRegistry)
	hostsTOMLPath := filepath.Join(registryDir, "hosts.toml")

	if err := os.MkdirAll(registryDir, utils.DefaultDirPermission); err != nil {
		return fmt.Errorf("create %s dir failed: %v", offlineRegistry, err)
	}

	hostsContent := `server = "https://0.0.0.0:40443"
[host."https://deploy.bocloud.k8s:40443"]
  capabilities = ["pull", "resolve", "push"]
  skip_verify = true
`

	f, err := os.OpenFile(hostsTOMLPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, utils.DefaultFilePermission)
	if err != nil {
		return fmt.Errorf("create %s hosts.toml failed: %v", offlineRegistry, err)
	}

	if _, err = f.WriteString(hostsContent); err != nil {
		err2 := f.Close()
		return fmt.Errorf("render %s hosts.toml failed: %w and %w", offlineRegistry, err2, err)
	}

	err = f.Close()
	if err != nil {
		return fmt.Errorf("close %s hosts.toml failed: %v", offlineRegistry, err)
	}

	log.BKEFormat(log.INFO, fmt.Sprintf("Created offline special hosts.toml: %s", hostsTOMLPath))
	return nil
}

func createHostsTOML(runtimeParam map[string]string) error {
	repo := runtimeParam["repo"]
	offline := runtimeParam["offline"]
	certsDir := "/etc/containerd/certs.d"
	registries := []string{repo}

	if offline == "true" {
		publicRegistries := []string{
			"docker.io", "registry.k8s.io", "k8s.gcr.io", "ghcr.io", "quay.io", "gcr.io", "harbor.openfuyao.com",
		}
		registries = append(registries, publicRegistries...)
		log.BKEFormat(log.INFO, "Offline mode: configuring public registry redirects")
		if err := createOfflineSpecialHostsTOML(certsDir); err != nil {
			return fmt.Errorf("offline special registry config failed: %v", err)
		}
	}

	for _, registry := range registries {
		registryDir := filepath.Join(certsDir, registry)
		if err := os.MkdirAll(registryDir, utils.DefaultDirPermission); err != nil {
			return fmt.Errorf("create %s dir failed: %v", registry, err)
		}
		data := struct {
			Repo     string
			Registry string
			Offline  string
		}{Repo: repo, Registry: registry, Offline: offline}
		hostsTpl := `server = "https://{{.Registry}}"
[host."https://{{.Repo}}"]
  capabilities = ["pull", "resolve", "push"]
  skip_verify = true
`
		hostsPath := filepath.Join(registryDir, "hosts.toml")
		f, err := os.OpenFile(hostsPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, utils.DefaultFilePermission)
		if err != nil {
			return fmt.Errorf("create %s hosts.toml failed: %v", registry, err)
		}
		if err := executeTemplateWithFile(hostsTpl, "baseHosts", data, f); err != nil {
			if closeErr := f.Close(); closeErr != nil {
				return fmt.Errorf("render %s hosts.toml failed: %w and %w", registry, err, closeErr)
			}
			return fmt.Errorf("process template for %s failed: %w", registry, err)
		}
		if err = f.Close(); err != nil {
			return fmt.Errorf("close %s hosts.toml failed: %v", registry, err)
		}
	}
	if offline == "true" {
		log.BKEFormat(log.INFO, fmt.Sprintf("Offline mode configured: public traffic redirects to %s", repo))
	}
	return nil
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
