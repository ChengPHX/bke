package build

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	"gitee.com/openfuyao/bkecommon/cluster/validation"

	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/log"
)

/*
├── bke
│ ├── manifests.yaml
│ └── volumes
│     ├── image.tar.gz
│     ├── registry.image-amd64
│     └── source.tar.gz
└── usr
    └── bin
        └── bke
*/

var (
	pwd, _           = os.Getwd()
	packages         = path.Join(pwd, "packages")
	bke              = path.Join(packages, "bke")
	bkeVolumes       = path.Join(bke, "volumes")
	usrBin           = path.Join(packages, "usr", "bin")
	tmp              = path.Join(packages, "tmp")
	tmpRegistry      = path.Join(tmp, "registry")
	tmpPackages      = path.Join(tmp, "packages")
	tmpPackagesFiles = path.Join(tmpPackages, "files")
	cut              = "-*-"
)

func prepare() error {
	var err error
	pathLevel := []string{
		packages,
		bke,
		bkeVolumes,
		usrBin,
		tmp,
		tmpRegistry,
		tmpPackages,
		tmpPackagesFiles,
	}
	if err = os.RemoveAll(packages); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to remove file %s %s", packages, err.Error()))
		return err
	}
	for _, pl := range pathLevel {
		if err = os.MkdirAll(pl, 0644); err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to create file %s %s", pl, err.Error()))
			return err
		}
	}
	err = os.Chmod(packages, 0555)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Permission change Failed %s 0555 %s", packages, err.Error()))
		return err
	}
	err = os.Chmod(path.Join(packages, "usr"), 0755)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Permission change Failed %s 0755 %s", path.Join(packages, "usr"), err.Error()))
		return err
	}
	err = os.Chmod(usrBin, 0755)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Permission change Failed %s 0755 %s", usrBin, err.Error()))
		return err
	}
	return nil
}

func verifyConfigContent(cfg *BuildConfig) error {
	if len(cfg.Registry.ImageAddress) == 0 || len(cfg.Registry.Architecture) == 0 {
		return errors.New("The parameters registry.imageAddress and registry.architecture are required. ")
	}
	requiredDepend := map[string]bool{
		//"docker-ce":                     false,
		"bke":                           false,
		"charts.tar.gz":                 false,
		"nfsshare.tar.gz":               false,
		"containerd":                    false,
		utils.DefaultLocalYumRegistry:   false,
		utils.DefaultLocalChartRegistry: false,
		utils.DefaultLocalNFSRegistry:   false,
		utils.DefaultLocalK3sRegistry:   false,
		utils.DefaultK3sPause:           false,
		utils.CniPluginPrefix:           false,
	}
	// rpm
	for _, rpm := range cfg.Rpms {
		if len(rpm.Address) == 0 {
			return errors.New("The sourceAddress is required. ")
		}
		if len(rpm.System) == 0 {
			return errors.New("The system is required. ")
		}
		if len(rpm.SystemVersion) == 0 {
			return errors.New("The systemVersion is required. ")
		}
		if len(rpm.SystemArchitecture) == 0 {
			return errors.New("The systemArchitecture is required. ")
		}
		if utils.ContainsString(rpm.Directory, "docker-ce") {
			requiredDepend["docker-ce"] = true
		}
	}
	// files
	containerdList := []string{}
	for _, f := range cfg.Files {
		if len(f.Address) == 0 {
			return errors.New("The address is required. ")
		}
		if utils.ContainsStringPrefix(f.Files, "charts.tar.gz") {
			if requiredDepend["charts.tar.gz"] {
				return errors.New("There can only be one charts package. ")
			}
			requiredDepend["charts.tar.gz"] = true
		}
		if utils.ContainsStringPrefix(f.Files, "nfsshare.tar.gz") {
			if requiredDepend["nfsshare.tar.gz"] {
				return errors.New("There can be only one nfsshare package. ")
			}
			requiredDepend["nfsshare.tar.gz"] = true
		}
		if utils.ContainsStringPrefix(f.Files, "bke") {
			requiredDepend["bke"] = true
		}
		if utils.ContainsStringPrefix(f.Files, utils.CniPluginPrefix) {
			requiredDepend[utils.CniPluginPrefix] = true
		}
		for _, f1 := range f.Files {
			err := validation.ValidateCustomExtra(map[string]string{"containerd": f1})
			if err != nil {
				continue
			}
			containerdList = append(containerdList, f1)
		}
	}
	if len(containerdList) > 0 {
		requiredDepend["containerd"] = true
	}

	// image
	for _, cr := range cfg.Repos {
		if len(cr.Architecture) == 0 {
			return errors.New("The architecture parameters of the mirror are required. ")
		}
		if len(cr.SourceRepo) == 0 {
			return errors.New("The mirror source address is required. ")
		}
		if len(cr.TargetRepo) == 0 {
			return errors.New("The target warehouse address is required. ")
		}
		if strings.Contains(cr.TargetRepo, "//") {
			return errors.New("The target warehouse address is not valid. ")
		}
		for _, image := range cr.Images {
			for _, tag := range image.Tag {
				img := fmt.Sprintf("%s:%s", image.Name, tag)
				if img == utils.DefaultLocalYumRegistry {
					requiredDepend[utils.DefaultLocalYumRegistry] = true
				}
				if img == utils.DefaultLocalChartRegistry {
					requiredDepend[utils.DefaultLocalChartRegistry] = true
				}
				if img == utils.DefaultLocalNFSRegistry {
					requiredDepend[utils.DefaultLocalNFSRegistry] = true
				}
				if img == utils.DefaultLocalK3sRegistry {
					requiredDepend[utils.DefaultLocalK3sRegistry] = true
				}
				if img == utils.DefaultK3sPause {
					requiredDepend[utils.DefaultK3sPause] = true
				}
			}
		}
	}

	for k, v := range requiredDepend {
		if !v {
			return errors.New(fmt.Sprintf("The build lacks required dependencies %s", k))
		}
	}
	return nil
}

// fileVersionAdaptation
// For multiple versions, the following notation is supported
// charts.tar.gz-v4.0 rename charts.tar.gz
// nfsshare.tar.gz-4.0 rename nfsshare.tar.gz
func fileVersionAdaptation() error {
	entries, err := os.ReadDir(tmpPackagesFiles)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "charts.tar.gz") {
			if entry.Name() == "charts.tar.gz" {
				continue
			}
			err = os.Rename(tmpPackagesFiles+"/"+entry.Name(), tmpPackagesFiles+"/charts.tar.gz")
			if err != nil {
				return err
			}
		}
		if strings.HasPrefix(entry.Name(), "nfsshare.tar.gz") {
			if entry.Name() == "nfsshare.tar.gz" {
				continue
			}
			err = os.Rename(tmpPackagesFiles+"/"+entry.Name(), tmpPackagesFiles+"/nfsshare.tar.gz")
			if err != nil {
				return err
			}
		}
		if strings.HasPrefix(entry.Name(), utils.RPMDataFile) {
			if entry.Name() == utils.RPMDataFile {
				continue
			}
			err = os.Rename(tmpPackagesFiles+"/"+entry.Name(), tmpPackagesFiles+"/"+utils.RPMDataFile)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
