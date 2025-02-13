package build

import (
	"fmt"
	"gitee.com/openfuyao/bkeadm/pkg/global"
	"gitee.com/openfuyao/bkeadm/pkg/infrastructure"
	"gitee.com/openfuyao/bkeadm/pkg/root"
	"gitee.com/openfuyao/bkeadm/utils/log"
	"gopkg.in/yaml.v3"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Options struct {
	root.Options
	File     string `json:"file"`
	Target   string `json:"target"`
	Strategy string `json:"strategy"`
	Arch     string `json:"Arch"`
}

// Build builds the bke package according to the configuration file.
func (o *Options) Build() {
	var err error
	var errNumber uint64

	if !infrastructure.IsDocker() {
		log.BKEFormat(log.ERROR, "This build instruction only supports running in docker environment.")
		return
	}
	log.BKEFormat("step.1", "Configuration file check")
	cfg := &BuildConfig{}
	yamlFile, err := os.ReadFile(o.File)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to read the file, %s", err.Error()))
		return
	}
	if err = yaml.Unmarshal(yamlFile, cfg); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to serialize file, %s", err.Error()))
		return
	}
	err = verifyConfigContent(cfg)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Configuration verification fails %s", err.Error()))
		return
	}

	log.BKEFormat("step.2", "Creates a workspace in the current directory")
	if err = prepare(); err != nil {
		return
	}

	var version string
	stopChan := make(chan struct{})
	defer closeChanStruct(stopChan)
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		log.BKEFormat("step.3", "Collect host dependency packages and package files")
		if err = buildRpms(cfg, stopChan); err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Build failures %s when collecting host dependency packages "+
				"and package files", err.Error()))
			errNumber++
			closeChanStruct(stopChan)
			return
		}
		log.BKEFormat("step.4", "Collect the bke binary file")
		if version, err = buildBkeBinary(); err != nil || len(version) == 0 {
			log.BKEFormat(log.ERROR, "Collect the bke binary file failed, get bke version number failed")
			if err != nil {
				log.BKEFormat(log.ERROR, err.Error())
			}
			errNumber++
			closeChanStruct(stopChan)
			return
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		log.BKEFormat("step.5", "Collect the required image files")
		if err = buildRegistry(cfg.Registry.ImageAddress, cfg.Registry.Architecture); err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Build failures %s when collecting image files", err.Error()))
			errNumber++
			closeChanStruct(stopChan)
			return
		}
		log.BKEFormat("step.6", "Collect images from the source repository to the target repository")
		if o.Strategy == "docker" {
			if err = buildRepo(cfg, stopChan); err != nil {
				log.BKEFormat(log.ERROR, fmt.Sprintf("Build failures %s when collecting images from the "+
					"source repository to the target repository by docker", err.Error()))
				errNumber++
				closeChanStruct(stopChan)
				return
			}
		}
		if o.Strategy == "registry" {
			if err = syncRepo(cfg, stopChan); err != nil {
				log.BKEFormat(log.ERROR, fmt.Sprintf("Build failures %s when collecting images from the "+
					"source repository to the target repository by registry", err.Error()))
				errNumber++
				closeChanStruct(stopChan)
				return
			}
		}
	}()
	wg.Wait()
	if errNumber > 0 {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Build failures %d", errNumber))
		return
	}
	if len(version) == 0 {
		log.BKEFormat(log.ERROR, "Failed to get bke version number, please check")
		return
	}
	if o.Strategy == "docker" {
		// cleanLocalImage
		go func() {
			cleanBuildImage()
		}()
	}
	log.BKEFormat("step.7", "Build the bke package, please wait for the larger package...")
	if len(o.Target) == 0 {
		fileInfo, err := os.Stat(o.File)
		if err != nil {
			log.BKEFormat(log.ERROR, err.Error())
		}
		o.Target = path.Join(pwd, fmt.Sprintf("bke-%s-%s-%s-%s.tar.gz", version,
			strings.TrimSuffix(fileInfo.Name(), ".yaml"),
			strings.Join(cfg.Registry.Architecture, "-"), time.Now().Format("20060102150405")))
	}
	if err = compressedPackage(cfg, o.Target); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to compress the package error is%s", err.Error()))
		return
	}
	log.BKEFormat("step.8", fmt.Sprintf("Packaging complete %s", o.Target))
}

func compressedPackage(cfg *BuildConfig, target string) error {
	var err error
	b, err := yaml.Marshal(cfg)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Description Failed to parse the configuration file %v", err))
		return err
	}
	err = os.WriteFile(path.Join(bke, "manifests.yaml"), b, 0644)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to write the configuration file. Procedure %v", err))
		return err
	}
	if err = os.RemoveAll(tmp); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to delete temporary file %s", err.Error()))
		return err
	}
	if !strings.Contains(target, "/") {
		target = filepath.Join(pwd, target)
	}
	if err = global.TaeGZWithoutChangeFile(packages, target); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to compress the package to %s", target))
		return err
	}
	return nil
}
