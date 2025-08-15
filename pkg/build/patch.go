package build

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"gopkg.openfuyao.cn/bkeadm/pkg/global"
	"gopkg.openfuyao.cn/bkeadm/pkg/infrastructure"
	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

func (o *Options) Patch() {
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
	if len(cfg.Registry.ImageAddress) == 0 || len(cfg.Registry.Architecture) == 0 {
		log.BKEFormat(log.ERROR, "The parameters registry.imageAddress and registry.architecture are required. ")
		return
	}

	log.BKEFormat("step.2", "Creates a workspace in the current directory")
	if err = prepare(); err != nil {
		return
	}
	_ = os.RemoveAll(path.Join(packages, "usr"))

	stopChan := make(chan struct{})
	defer closeChanStruct(stopChan)
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		log.BKEFormat("step.3", "Collect host dependency packages and package files")
		err = buildFiles(cfg.Files, tmpPackagesFiles, stopChan)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build package %s", err.Error()))
			errNumber++
			closeChanStruct(stopChan)
			return
		}
		err = transferFile()
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to transfer file %s", err.Error()))
			errNumber++
			closeChanStruct(stopChan)
			return
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		log.BKEFormat("step.4", "Collect the required image files")
		if err = buildRegistry(cfg.Registry.ImageAddress, cfg.Registry.Architecture); err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Build failures %s", err.Error()))
			errNumber++
			closeChanStruct(stopChan)
			return
		}
		log.BKEFormat("step.5", "Collect images from the source repository to the target repository")
		if o.Strategy == "docker" {
			if err = buildRepo(cfg, stopChan); err != nil {
				log.BKEFormat(log.ERROR, fmt.Sprintf("Build failures %s", err.Error()))
				errNumber++
				closeChanStruct(stopChan)
				return
			}
		}
		if o.Strategy == "registry" {
			if err = syncRepo(cfg, stopChan); err != nil {
				log.BKEFormat(log.ERROR, fmt.Sprintf("Build failures %s", err.Error()))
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
	if o.Strategy == "docker" {
		// cleanLocalImage
		go func() {
			cleanBuildImage()
		}()
	}
	log.BKEFormat("step.6", "Build the bke package, please wait for the larger package...")
	fileInfo, err := os.Stat(o.File)
	if err != nil {
		log.BKEFormat(log.ERROR, err.Error())
	}
	fileName := strings.TrimSuffix(fileInfo.Name(), ".yaml")
	if len(o.Target) == 0 {
		o.Target = fmt.Sprintf("bke-patch-%s-%s-%s.tar.gz", fileName,
			strings.Join(cfg.Registry.Architecture, "-"), time.Now().Format("20060102150405"))
	}
	if err = compressedPatch(cfg, o.Target); err != nil {
		return
	}
	log.BKEFormat("step.7", fmt.Sprintf("Packaging complete %s", o.Target))
}

// transferFile 将A目录下文件转移到B目录下
func transferFile() error {
	// 获取目录下文件列表
	entries, err := os.ReadDir(tmpPackagesFiles)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if err = os.Rename(path.Join(tmpPackagesFiles, entry.Name()), path.Join(bkeVolumes, entry.Name())); err != nil {
			return err
		}
	}
	_ = os.RemoveAll(tmpPackages)
	return nil
}

func compressedPatch(cfg *BuildConfig, target string) error {
	b, err := yaml.Marshal(cfg)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Description Failed to parse the configuration file %v", err))
		return err
	}

	bkePatch := strings.TrimSuffix(target, ".tar.gz")
	err = os.Rename(bke, path.Join(packages, bkePatch))
	if err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		return err
	}

	err = os.WriteFile(path.Join(packages, bkePatch, "manifests.yaml"), b, 0644)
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
	if err = os.RemoveAll(packages); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to remove the package %s", packages))
		return err
	}
	return nil
}
