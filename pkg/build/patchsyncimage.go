package build

import (
	"fmt"
	econd "gitee.com/openfuyao/bkeadm/pkg/executor/containerd"
	"gitee.com/openfuyao/bkeadm/pkg/global"
	"gitee.com/openfuyao/bkeadm/pkg/infrastructure"
	reg "gitee.com/openfuyao/bkeadm/pkg/registry"
	"gitee.com/openfuyao/bkeadm/pkg/server"
	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/log"
	"gopkg.in/yaml.v3"
	"os"
	"path"
	"runtime"
	"strings"
)

func SpecificSync(source, target string) {
	newTarget := target
	if !strings.HasSuffix(target, "/") {
		newTarget = target + "/"
	}
	if !utils.IsDir(source) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not a directory. ", source))
		return
	}
	manifests := path.Join(source, "manifests.yaml")
	if !utils.IsFile(manifests) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not a file. ", manifests))
		return
	}
	imageDataFile := path.Join(source, utils.ImageDataFile)
	if !utils.IsFile(imageDataFile) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not a file. ", imageDataFile))
		return
	}
	imageFile := path.Join(source, utils.ImageFile+"-"+runtime.GOARCH)
	if !utils.IsFile(imageFile) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not a file. ", imageFile))
		return
	}
	// Serialized profile
	cfg := &BuildConfig{}
	yamlFile, err := os.ReadFile(manifests)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to read the file, %s", err.Error()))
		return
	}
	if err = yaml.Unmarshal(yamlFile, cfg); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to serialize file, %s", err.Error()))
		return
	}
	mount := path.Join(source, "mount")
	if !utils.Exists(mount) {
		_ = os.MkdirAll(mount, 0644)
	}
	// Prepare the image warehouse data file
	imageDataDirectory := path.Join(source, utils.ImageDataDirectory)
	if !utils.Exists(imageDataDirectory) || utils.DirectoryIsEmpty(imageDataDirectory) {
		_ = os.Remove(imageDataDirectory)
		log.BKEFormat(log.INFO, "Decompressing the image package...")
		err := utils.UnTar(imageDataFile, imageDataDirectory)
		if err != nil {
			return
		}
		if !utils.Exists(imageDataDirectory) {
			log.BKEFormat(log.ERROR, fmt.Sprintf("%s, not found", imageDataDirectory))
			return
		}
	} else {
		log.BKEFormat(log.WARN, "If the image file already exists, skip decompressing the volumes/image.tar.gz file. ")
	}
	// import image warehouse
	err = loadLocalRepository(imageFile)
	if err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		return
	}

	name := "bke-patch-image-registry"
	_ = server.RemoveImageRegistry(name)
	err = server.StartImageRegistry(name, utils.DefaultLocalImageRegistry, "40448", imageDataDirectory)
	if err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		return
	}
	// Performing mirror synchronization
	for _, repos := range cfg.Repos {
		o := reg.Options{
			Source:        "",
			Target:        "",
			MultiArch:     false,
			SrcTLSVerify:  true,
			DestTLSVerify: true,
			Arch:          "",
		}
		if len(repos.Architecture) > 1 {
			o.MultiArch = true
		} else {
			o.Arch = repos.Architecture[0]
		}
		sourcePrefix := "0.0.0.0:40448/" + repos.TargetRepo
		if !strings.HasSuffix(sourcePrefix, "/") {
			sourcePrefix = sourcePrefix + "/"
		}
		sourcePrefix = strings.ReplaceAll(sourcePrefix, "//", "/")
		targetPrefix := newTarget + repos.TargetRepo
		if !strings.HasSuffix(targetPrefix, "/") {
			targetPrefix = targetPrefix + "/"
		}
		targetPrefix = strings.ReplaceAll(targetPrefix, "//", "/")
		for _, image := range repos.Images {
			for _, tag := range image.Tag {
				tagName := tag
				if strings.Contains(tagName, cut) {
					tagName = strings.Split(tagName, cut)[0]
				}
				o.Source = sourcePrefix + image.Name + ":" + tagName
				o.Target = targetPrefix + image.Name + ":" + tagName
				err = reg.CopyRegistry(o)
				if err != nil {
					log.BKEFormat(log.ERROR, err.Error())
					return
				}
			}
		}
	}
	_ = server.RemoveImageRegistry(name)
}
func loadLocalRepository(imageFile string) (err error) {
	if utils.Exists(imageFile) {
		if infrastructure.IsDocker() {
			_, err = global.Docker.Load(imageFile)
			if err != nil {
				return err
			}
		}
		if infrastructure.IsContainerd() {
			err = econd.Load(imageFile)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
