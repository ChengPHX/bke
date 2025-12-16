/******************************************************************
 * Copyright (c) 2025 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 ******************************************************************/

package build

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/strslice"

	"gopkg.openfuyao.cn/bkeadm/pkg/executor/docker"
	"gopkg.openfuyao.cn/bkeadm/pkg/global"
	"gopkg.openfuyao.cn/bkeadm/pkg/infrastructure"
	"gopkg.openfuyao.cn/bkeadm/pkg/root"
	"gopkg.openfuyao.cn/bkeadm/utils"
	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

type RpmOptions struct {
	root.Options
	Source   string `json:"source"`
	Add      string `json:"add"`
	Registry string `json:"registry"`
	Package  string `json:"package"`
}

var adds = map[string]string{
	"centos/7/amd64":  "CentOS/7/amd64",
	"centos/7/arm64":  "CentOS/7/arm64",
	"centos/8/amd64":  "CentOS/8/amd64",
	"centos/8/arm64":  "CentOS/8/arm64",
	"ubuntu/22/amd64": "Ubuntu/22/amd64",
	"ubuntu/22/arm64": "Ubuntu/22/arm64",
	"kylin/v10/arm64": "Kylin/V10/arm64",
	"kylin/v10/amd64": "Kylin/V10/amd64",
}

func (ro *RpmOptions) Build() {
	// 用来输出目录结构
	if len(ro.Source) == 0 && len(ro.Add) == 0 && len(ro.Package) == 0 {
		consoleOutputStruct()
		return
	}

	if len(ro.Add) != 0 {
		ro.Add = strings.ToLower(ro.Add)
		if _, ok := adds[ro.Add]; !ok {
			log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not a valid add. ", ro.Add))
			log.BKEFormat(log.INFO, "Valid add: centos/7/amd64, centos/7/arm64, centos/8/amd64, centos/8/arm64, ubuntu/22/amd64, ubuntu/22/arm64, kylin/v10/arm64, kylin/v10/amd64")
			return
		}
	}

	if len(ro.Package) != 0 {
		if !utils.IsDir(ro.Package) {
			log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not a directory. ", ro.Package))
			return
		}
		// 获取pack绝对路径
		absPath, err := filepath.Abs(ro.Package)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to get the absolute path, %s", err.Error()))
			return
		}
		ro.Package = absPath

		// 遍历目录
		entries, err := os.ReadDir(ro.Package)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to read the directory, %s", err.Error()))
			return
		}

		for _, entry := range entries {
			if strings.HasPrefix(ro.Add, "centos") && entry.Name() == "modules.yaml" {
				continue
			}
			if strings.HasPrefix(ro.Add, "ubuntu") && entry.Name() == "Packages.gz" {
				continue
			}
			if !entry.IsDir() {
				log.BKEFormat(log.ERROR, fmt.Sprintf("The %s/%s is not a directory. ", ro.Package, entry.Name()))
				return
			}
		}
	}

	if len(ro.Source) != 0 {
		// 获取pack绝对路径
		absPath, err := filepath.Abs(ro.Source)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to get the absolute path, %s", err.Error()))
			return
		}
		ro.Source = absPath
	}

	if !infrastructure.IsDocker() {
		log.BKEFormat(log.ERROR, "This build instruction only supports running in docker environment.")
		return
	}

	// 为指定包构建rpm
	if len(ro.Source) == 0 {
		err := rmpBuild(ro.Registry, ro.Add, ro.Package)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm, %s", err.Error()))
		}
		return
	}

	// 整个包裹构建rpm包
	if len(ro.Source) != 0 && len(ro.Add) == 0 && len(ro.Package) == 0 {
		rpmBuildPackage(ro.Source, ro.Registry)
		return
	}

	// 为压缩包添加指定rpm包
	if len(ro.Source) != 0 && len(ro.Add) != 0 && len(ro.Package) != 0 {
		rpmPackageAddOne(ro.Source, ro.Registry, ro.Add, ro.Package)
		return
	}
}

func prepareWorkspace() error {
	pathLevel := []string{
		packages,
		path.Join(packages, "files"),
		path.Join(packages, "CentOS", "7", "amd64"),
		path.Join(packages, "CentOS", "7", "arm64"),
		path.Join(packages, "CentOS", "8", "amd64"),
		path.Join(packages, "CentOS", "8", "arm64"),
		path.Join(packages, "Ubuntu", "22", "amd64"),
		path.Join(packages, "Ubuntu", "22", "arm64"),
		path.Join(packages, "Kylin", "V10", "amd64"),
		path.Join(packages, "Kylin", "V10", "arm64"),
	}
	if err := os.RemoveAll(packages); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to remove file %s %s", packages, err.Error()))
		return err
	}
	for _, pl := range pathLevel {
		if err := os.MkdirAll(pl, 0644); err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to create file %s %s", pl, err.Error()))
			return err
		}
	}
	return nil
}

func consoleOutputStruct() {
	content := `rpm
├── CentOS
│   ├── 7
│   │   ├── amd64
│   │   └── arm64
│   └── 8
│       ├── amd64
│       └── arm64
├── files
├── Kylin
│   └── V10
│       ├── amd64
│       └── arm64
└── Ubuntu
    └── 22
        ├── amd64
        └── arm64
`
	fmt.Print(content)
}

// rpmBuild
// 为当前目录制作rpm源文件
func rmpBuild(registry string, add string, absPath string) error {
	switch add {
	case "centos/7/amd64", "centos/7/arm64":
		err := rpmCentos7Build(registry, absPath)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
			return err
		}
	case "centos/8/amd64", "centos/8/arm64":
		err := rpmCentos8Build(registry, absPath)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
			return err
		}
	case "ubuntu/22/amd64", "ubuntu/22/arm64":
		err := rpmUbuntu22Build(registry, absPath)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
			return err
		}
	case "kylin/v10/amd64", "kylin/v10/arm64":
		err := rpmKylinV10Build(registry, absPath)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
			return err
		}
	default:
		log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not supported", add))
		return errors.New("not supported")
	}
	log.BKEFormat(log.INFO, fmt.Sprintf("Successfully build rpm %s", add))
	return nil
}

// rpmBuildPackage build all package of rpm
// 为整个目录构建一个完整的rpm.tar.gz
func rpmBuildPackage(source string, registry string) {
	if !utils.IsDir(source) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not a directory. ", source))
		return
	}
	err := prepareWorkspace()
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to prepare workspace %s", err.Error()))
		return
	}
	err = utils.CopyDir(source, packages)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to copy file %s %s", source, err.Error()))
		return
	}
	err = rpmCentos7Build(registry, path.Join(packages, "Centos", "7", "amd64"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	err = rpmCentos7Build(registry, path.Join(packages, "Centos", "7", "arm64"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	err = rpmCentos8Build(registry, path.Join(packages, "Centos", "8", "amd64"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	err = rpmCentos8Build(registry, path.Join(packages, "Centos", "8", "arm64"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	err = rpmUbuntu22Build(registry, path.Join(packages, "Ubuntu", "22", "amd64"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	err = rpmUbuntu22Build(registry, path.Join(packages, "Ubuntu", "22", "arm64"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	err = rpmKylinV10Build(registry, path.Join(packages, "Kylin", "V10", "amd64"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	err = rpmKylinV10Build(registry, path.Join(packages, "Kylin", "V10", "arm64"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}

	// 打包
	err = os.RemoveAll(path.Join(pwd, "rpm.tar.gz.1"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to remove file %s %s", path.Join(pwd, "rpm.tar.gz.1"), err.Error()))
		return
	}
	if err = global.TarGZ(packages, path.Join(pwd, "rpm.tar.gz.1")); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	_ = os.Chmod(path.Join(pwd, "rpm.tar.gz.1"), 0755)
	if err = os.RemoveAll(packages); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to remove file %s %s", packages, err.Error()))
		return
	}
	log.BKEFormat(log.INFO, fmt.Sprintf("Build rpm success. %s", path.Join(pwd, "rpm.tar.gz.1")))
}

// rpmPackageAddOne 添加一个rpm包
// 为已经打包号的rpm.tar.gz，增加一个包
func rpmPackageAddOne(source string, registry string, add string, pack string) {
	if !utils.IsFile(source) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("The %s is not a file. ", source))
		return
	}
	err := os.RemoveAll(packages)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to remove file %s %s", packages, err.Error()))
		return
	}
	err = os.MkdirAll(packages, 0755)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to create file %s %s", packages, err.Error()))
		return
	}

	err = utils.UnTar(source, packages)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to unTar %s %s", source, err.Error()))
		return
	}
	addList := strings.Split(adds[add], "/")
	err = utils.CopyDir(pack, path.Join(packages, addList[0], addList[1], addList[2]))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to copy file %s %s", pack, err.Error()))
		return
	}

	err = rmpBuild(registry, add, path.Join(packages, addList[0], addList[1], addList[2]))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}

	// 打包
	err = os.RemoveAll(path.Join(pwd, "rpm.tar.gz.1"))
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to remove file %s %s", path.Join(pwd, "rpm.tar.gz.1"), err.Error()))
		return
	}
	if err = global.TarGZ(packages, path.Join(pwd, "rpm.tar.gz.1")); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return
	}
	_ = os.Chmod(path.Join(pwd, "rpm.tar.gz.1"), 0755)
	if err = os.RemoveAll(packages); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to remove file %s %s", packages, err.Error()))
		return
	}
	log.BKEFormat(log.INFO, fmt.Sprintf("The rpm package has been successfully built %s", path.Join(pwd, "rpm.tar.gz.1")))
}

func rpmCentos8Build(registry string, mnt string) error {
	if utils.DirectoryIsEmpty(mnt) {
		return nil
	}
	image := registry + "/centos:8-amd64-build"
	err := global.Docker.EnsureImageExists(docker.ImageRef{
		Image: image,
	}, utils.RetryOptions{MaxRetry: 3, Delay: 1})
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to pull the mirror %s", err.Error()))
		return err
	}

	entries, err := os.ReadDir(mnt)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to read the directory, %s", err.Error()))
		return err
	}

	_ = os.RemoveAll(path.Join(mnt, "modules.yaml"))
	_ = os.RemoveAll(path.Join(mnt, "repodata"))
	_ = os.RemoveAll(path.Join(mnt, ".repodata"))

	for _, entry := range entries {
		_ = os.RemoveAll(path.Join(mnt, entry.Name(), "modules.yaml"))
		_ = os.RemoveAll(path.Join(mnt, entry.Name(), "repodata"))
		_ = os.RemoveAll(path.Join(mnt, ".repodata"))
	}

	name := "build-centos8-rpm"
	_ = global.Docker.ContainerRemove(name)
	// Starting the image repository
	err = global.Docker.Run(
		&container.Config{
			Image:      image,
			WorkingDir: "/opt/mnt",
			Cmd: strslice.StrSlice{
				"sh",
				"-c",
				"createrepo ./ && repo2module -s stable . modules.yaml && modifyrepo_c --mdtype=modules modules.yaml repodata/",
			},
		},
		&container.HostConfig{
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeBind,
					Source: mnt,
					Target: "/opt/mnt",
				},
			},
			RestartPolicy: container.RestartPolicy{
				Name:              "no",
				MaximumRetryCount: 0,
			},
		}, nil, nil, name)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return err
	}
	defer func() {
		_ = global.Docker.ContainerRemove(name)
	}()
	for {
		time.Sleep(2 * time.Second)
		containerInfo, _ := global.Docker.GetClient().ContainerInspect(context.TODO(), name)
		if containerInfo.ContainerJSONBase != nil {
			if !containerInfo.State.Running {
				break
			}
		} else {
			break
		}
	}

	if !utils.Exists(path.Join(mnt, "modules.yaml")) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build the centos/8/amd64 %s rpm package", mnt))
		return errors.New("modules.yaml not found")
	}
	if !utils.Exists(path.Join(mnt, "repodata")) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build the centos/8/amd64 %s rpm package", mnt))
		return errors.New("repodata not found")
	}
	return nil
}

func rpmCentos7Build(registry string, mnt string) error {
	if utils.DirectoryIsEmpty(mnt) {
		return nil
	}
	image := registry + "/centos:7-amd64-build"
	err := global.Docker.EnsureImageExists(docker.ImageRef{
		Image: image,
	}, utils.RetryOptions{MaxRetry: 3, Delay: 1})
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to pull the mirror %s", err.Error()))
		return err
	}

	entries, err := os.ReadDir(mnt)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to read the directory, %s", err.Error()))
		return err
	}

	_ = os.RemoveAll(path.Join(mnt, "repodata"))
	_ = os.RemoveAll(path.Join(mnt, ".repodata"))

	for _, entry := range entries {
		_ = os.RemoveAll(path.Join(mnt, entry.Name(), "repodata"))
		_ = os.RemoveAll(path.Join(mnt, ".repodata"))
	}

	name := "build-centos7-rpm"
	_ = global.Docker.ContainerRemove(name)
	// Starting the image repository
	err = global.Docker.Run(
		&container.Config{
			Image:      image,
			WorkingDir: "/opt/mnt",
			Cmd: strslice.StrSlice{
				"sh",
				"-c",
				"createrepo ./",
			},
		},
		&container.HostConfig{
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeBind,
					Source: mnt,
					Target: "/opt/mnt",
				},
			},
			RestartPolicy: container.RestartPolicy{
				Name:              "no",
				MaximumRetryCount: 0,
			},
		}, nil, nil, name)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return err
	}
	defer func() {
		_ = global.Docker.ContainerRemove(name)
	}()
	for {
		time.Sleep(2 * time.Second)
		containerInfo, _ := global.Docker.GetClient().ContainerInspect(context.TODO(), name)
		if containerInfo.ContainerJSONBase != nil {
			if !containerInfo.State.Running {
				break
			}
		} else {
			break
		}
	}

	if !utils.Exists(path.Join(mnt, "repodata")) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build the centos/7/amd64 %s rpm package", mnt))
		return errors.New("repodata not found")
	}
	return nil
}

func rpmUbuntu22Build(registry string, mnt string) error {
	if utils.DirectoryIsEmpty(mnt) {
		return nil
	}
	image := registry + "/ubuntu:22-amd64-build"
	err := global.Docker.EnsureImageExists(docker.ImageRef{
		Image: image,
	}, utils.RetryOptions{MaxRetry: 3, Delay: 1})
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to pull the mirror %s", err.Error()))
		return err
	}
	_ = os.RemoveAll(path.Join(mnt, "Packages.gz"))
	_ = os.RemoveAll(path.Join(mnt, "archives", "Packages.gz"))

	name := "build-ubuntu22-rpm"
	_ = global.Docker.ContainerRemove(name)
	// Starting the image repository
	err = global.Docker.Run(
		&container.Config{
			Image:      image,
			WorkingDir: "/opt/mnt",
			Cmd: strslice.StrSlice{
				"sh",
				"-c",
				"dpkg-scanpackages -m . /dev/null | gzip -9c > Packages.gz && cp Packages.gz ./archives",
			},
		},
		&container.HostConfig{
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeBind,
					Source: mnt,
					Target: "/opt/mnt",
				},
			},
			RestartPolicy: container.RestartPolicy{
				Name:              "no",
				MaximumRetryCount: 0,
			},
		}, nil, nil, name)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return err
	}
	defer func() {
		_ = global.Docker.ContainerRemove(name)
	}()
	for {
		time.Sleep(2 * time.Second)
		containerInfo, _ := global.Docker.GetClient().ContainerInspect(context.TODO(), name)
		if containerInfo.ContainerJSONBase != nil {
			if !containerInfo.State.Running {
				break
			}
		} else {
			break
		}
	}

	if !utils.Exists(path.Join(mnt, "Packages.gz")) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build the ubuntu/22/amd64 %s rpm package", mnt))
		return errors.New("packages.gz not found")
	}
	return nil
}

func rpmKylinV10Build(registry string, mnt string) error {
	if utils.DirectoryIsEmpty(mnt) {
		return nil
	}
	image := registry + "/centos:7-amd64-build"
	err := global.Docker.EnsureImageExists(docker.ImageRef{
		Image: image,
	}, utils.RetryOptions{MaxRetry: 3, Delay: 1})
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to pull the mirror %s", err.Error()))
		return err
	}

	entries, err := os.ReadDir(mnt)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to read the directory, %s", err.Error()))
		return err
	}

	_ = os.RemoveAll(path.Join(mnt, "repodata"))
	_ = os.RemoveAll(path.Join(mnt, ".repodata"))

	for _, entry := range entries {
		_ = os.RemoveAll(path.Join(mnt, entry.Name(), "repodata"))
		_ = os.RemoveAll(path.Join(mnt, ".repodata"))
	}

	name := "build-kylin10-rpm"
	_ = global.Docker.ContainerRemove(name)
	// Starting the image repository
	err = global.Docker.Run(
		&container.Config{
			Image:      image,
			WorkingDir: "/opt/mnt",
			Cmd: strslice.StrSlice{
				"sh",
				"-c",
				"createrepo ./",
			},
		},
		&container.HostConfig{
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeBind,
					Source: mnt,
					Target: "/opt/mnt",
				},
			},
			RestartPolicy: container.RestartPolicy{
				Name:              "no",
				MaximumRetryCount: 0,
			},
		}, nil, nil, name)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build rpm %s", err.Error()))
		return err
	}
	defer func() {
		_ = global.Docker.ContainerRemove(name)
	}()
	for {
		time.Sleep(2 * time.Second)
		containerInfo, _ := global.Docker.GetClient().ContainerInspect(context.TODO(), name)
		if containerInfo.ContainerJSONBase != nil {
			if !containerInfo.State.Running {
				break
			}
		} else {
			break
		}
	}

	if !utils.Exists(path.Join(mnt, "repodata")) {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build the kylin/v10/amd64 %s rpm package", mnt))
		return errors.New("repodata not found")
	}
	return nil
}
