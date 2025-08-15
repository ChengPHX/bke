package build

import (
	"fmt"
	"os"
	"path"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"

	econd "gopkg.openfuyao.cn/bkeadm/pkg/executor/containerd"
	"gopkg.openfuyao.cn/bkeadm/pkg/global"
	"gopkg.openfuyao.cn/bkeadm/pkg/infrastructure"
	reg "gopkg.openfuyao.cn/bkeadm/pkg/registry"
	"gopkg.openfuyao.cn/bkeadm/pkg/server"
	"gopkg.openfuyao.cn/bkeadm/utils"
	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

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

func SpecificSync(source, target string) {
	newTarget := normalizeTargetPath(target)
	if !validateSourceFiles(source) {
		return
	}

	cfg, err := loadManifestConfig(source)
	if err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		return
	}

	mountPath := path.Join(source, "mount")
	ensureMountDirectoryExists(mountPath)

	if err = prepareImageData(source); err != nil {
		return
	}

	if err = loadAndStartRegistry(source); err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		if err = server.RemoveImageRegistry(utils.PatchImageRegistryName); err != nil {
			log.BKEFormat(log.ERROR, err.Error())
		}
		return
	}

	if err = syncImages(cfg, newTarget); err != nil {
		log.BKEFormat(log.ERROR, err.Error())
	}

	if err = server.RemoveImageRegistry(utils.PatchImageRegistryName); err != nil {
		log.BKEFormat(log.ERROR, err.Error())
	}
}

func normalizeTargetPath(target string) string {
	if !strings.HasSuffix(target, "/") {
		return target + "/"
	}
	return target
}

func validateSourceFiles(source string) bool {
	requiredFiles := []struct {
		path     string
		isDir    bool
		errorMsg string
	}{
		{source, true, fmt.Sprintf("The %s is not a directory", source)},
		{path.Join(source, "manifests.yaml"), false, fmt.Sprintf("The manifests.yaml is not a file in %s", source)},
		{path.Join(source, utils.ImageDataFile), false, fmt.Sprintf("The %s is not a file", utils.ImageDataFile)},
		{path.Join(source, utils.ImageFile+"-"+runtime.GOARCH), false, fmt.Sprintf("The %s is not a file", utils.ImageFile+"-"+runtime.GOARCH)},
	}

	for _, file := range requiredFiles {
		if file.isDir && !utils.IsDir(file.path) || !file.isDir && !utils.IsFile(file.path) {
			log.BKEFormat(log.ERROR, file.errorMsg)
			return false
		}
	}
	return true
}

func loadManifestConfig(source string) (*BuildConfig, error) {
	manifests := path.Join(source, "manifests.yaml")
	yamlFile, err := os.ReadFile(manifests)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s, %s", manifests, err.Error())
	}

	cfg := &BuildConfig{}
	if err = yaml.Unmarshal(yamlFile, cfg); err != nil {
		return nil, fmt.Errorf("unable to serialize file, %s", err.Error())
	}
	return cfg, nil
}

func ensureMountDirectoryExists(mountPath string) {
	if !utils.Exists(mountPath) {
		if err := os.MkdirAll(mountPath, utils.DefaultFilePermission); err != nil {
			log.BKEFormat(log.ERROR, err.Error())
		}
	}
}

func prepareImageData(source string) error {
	imageDataDirectory := path.Join(source, utils.ImageDataDirectory)
	if !utils.Exists(imageDataDirectory) || utils.DirectoryIsEmpty(imageDataDirectory) {
		log.BKEFormat(log.INFO, "Decompressing the image package...")
		if err := utils.UnTar(path.Join(source, utils.ImageDataFile), imageDataDirectory); err != nil {
			return err
		}
		if !utils.Exists(imageDataDirectory) {
			log.BKEFormat(log.ERROR, fmt.Sprintf("%s, not found", imageDataDirectory))
			return fmt.Errorf("image data directory not found")
		}
	} else {
		log.BKEFormat(log.WARN, "If the image file already exists, skip decompressing the volumes/image.tar.gz file")
	}
	return nil
}

func loadAndStartRegistry(source string) error {
	imageFile := path.Join(source, utils.ImageFile+"-"+runtime.GOARCH)
	if err := loadLocalRepository(imageFile); err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		return err
	}

	return server.StartImageRegistry(
		utils.PatchImageRegistryName,
		utils.DefaultLocalImageRegistry,
		"40448",
		path.Join(source, utils.ImageDataDirectory),
	)
}

func syncImages(cfg *BuildConfig, target string) error {
	for _, repos := range cfg.Repos {
		opts := reg.Options{
			MultiArch:     len(repos.Architecture) > 1,
			Arch:          getArchitecture(repos.Architecture),
			SrcTLSVerify:  true,
			DestTLSVerify: true,
		}

		for _, subImage := range repos.SubImages {
			if err := syncSubImage(subImage, opts, target); err != nil {
				return err
			}
		}
	}
	return nil
}

func syncSubImage(subImage SubImage, opts reg.Options, target string) error {
	sourcePrefix := normalizeRegistryPath("0.0.0.0:40448/" + subImage.TargetRepo)
	targetPrefix := normalizeRegistryPath(target + subImage.TargetRepo)

	for _, image := range subImage.Images {
		if err := syncImageTags(image, sourcePrefix, targetPrefix, opts); err != nil {
			return err
		}
	}
	return nil
}

func syncImageTags(image Image, sourcePrefix, targetPrefix string, opts reg.Options) error {
	for _, tag := range image.Tag {
		tagName := strings.Split(tag, cut)[0]
		opts.Source = sourcePrefix + image.Name + ":" + tagName
		opts.Target = targetPrefix + image.Name + ":" + tagName

		if err := reg.CopyRegistry(opts); err != nil {
			log.BKEFormat(log.ERROR, err.Error())
			return err
		}
	}
	return nil
}

func getArchitecture(archs []string) string {
	if len(archs) == 1 {
		return archs[0]
	}
	return ""
}

func normalizeRegistryPath(path string) string {
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return strings.ReplaceAll(path, "//", "/")
}
