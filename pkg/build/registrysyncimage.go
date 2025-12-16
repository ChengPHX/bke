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
	"fmt"
	"strings"

	"gopkg.openfuyao.cn/bkeadm/pkg/global"
	reg "gopkg.openfuyao.cn/bkeadm/pkg/registry"
	"gopkg.openfuyao.cn/bkeadm/pkg/server"
	"gopkg.openfuyao.cn/bkeadm/utils"
	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

func syncRepo(cfg *BuildConfig, stopChan chan struct{}) error {
	var err error
	_ = server.RemoveImageRegistry(utils.LocalImageRegistryName)
	if err = server.StartImageRegistry(utils.LocalImageRegistryName, cfg.Registry.ImageAddress, "5000", tmpRegistry); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("The mirror warehouse fails to be started, %s", err.Error()))
		return err
	}

	for _, cr := range cfg.Repos {
		if !cr.NeedDownload {
			continue
		}
		for _, subImage := range cr.SubImages {
			for _, image := range subImage.Images {
				select {
				case <-stopChan:
					log.BKEFormat(log.ERROR, "sync repo be externally terminated. ")
					return nil
				default:
				}
				for _, tag := range image.Tag {
					source, err := imageTrack(subImage.SourceRepo, subImage.ImageTrack, image.Name, tag, cr.Architecture)
					if err != nil {
						return err
					}
					targetTag := tag
					if strings.Contains(tag, cut) {
						targetTag = strings.Split(tag, cut)[0]
					}
					target := fmt.Sprintf("127.0.0.1:5000/%s/%s:%s", subImage.TargetRepo, image.Name, targetTag)
					if subImage.TargetRepo == "/" {
						target = strings.ReplaceAll(target, "///", "/")
					} else {
						target = strings.ReplaceAll(target, "//", "/")
					}
					err = syncRepoImage(source, target, cr.Architecture, true)
					if err != nil {
						return err
					}
				}
			}
		}
	}
	log.BKEFormat(log.INFO, "The system starts to pack the image file.")
	if err = global.TarGZ(tmpRegistry, fmt.Sprintf("%s/%s", bke, utils.ImageDataFile)); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("tar %s error %s",
			fmt.Sprintf("%s/%s", bke, utils.ImageDataFile), err.Error()))
		return err
	}
	_ = server.RemoveImageRegistry(utils.LocalImageRegistryName)
	return nil
}

// syncRepoImage Synchronize an image between mirror repositories
// image collection of multiple architectures is supported in the following scenarios
// 1. The image itself is multi-architecture
// 2. The image is of a single architecture, and the suffix contains the -ARCH architecture
/*
multi-architecture image alpine:3.15
or
alpine:3.15-amd64
alpine:3.15-arm64
alpine:3.15-*-202112111112
*/
func syncRepoImage(source, target string, arch []string, srcTLSVerify bool) error {
	imageAddress := source
	targetAddress := target
	if len(arch) == 1 {
		if strings.Contains(imageAddress, cut) {
			imageAddress = strings.ReplaceAll(imageAddress, cut, fmt.Sprintf("-%s-", arch[0]))
		}
		op := reg.Options{
			MultiArch:     false,
			SrcTLSVerify:  srcTLSVerify,
			DestTLSVerify: true,
		}
		op.Arch = arch[0]
		op.Source = imageAddress
		op.Target = targetAddress

		log.BKEFormat(log.INFO, fmt.Sprintf("Sync image %s to %s", imageAddress, targetAddress))
		if err := reg.CopyRegistry(op); err != nil {
			log.BKEFormat(log.WARN, fmt.Sprintf("Sync image %s to %s error %s", imageAddress, targetAddress, err.Error()))
			if strings.Contains(imageAddress, fmt.Sprintf("-%s-", arch[0])) {
				return err
			}
			imageAddress = imageAddress + "-" + arch[0]
			log.BKEFormat(log.INFO, fmt.Sprintf("Sync image %s to %s", imageAddress, targetAddress))
			op.Source = imageAddress
			if err = reg.CopyRegistry(op); err != nil {
				log.BKEFormat(log.WARN, fmt.Sprintf("Sync image %s to %s error %s", imageAddress, targetAddress, err.Error()))
				return err
			}
		}
		return nil
	}

	op := reg.Options{
		MultiArch:     true,
		SrcTLSVerify:  srcTLSVerify,
		DestTLSVerify: true,
	}
	op.Source = imageAddress
	op.Target = targetAddress
	if !strings.Contains(op.Source, cut) && reg.IsMultiArchManifests(op.SrcTLSVerify, op.Source) {
		err := reg.CopyRegistry(op)
		if err == nil {
			return nil
		}
		log.BKEFormat(log.WARN, fmt.Sprintf("Sync image %s to %s error %s", imageAddress, targetAddress, err.Error()))
	}

	img := []reg.ImageArch{}
	op.MultiArch = false
	for _, ar := range arch {
		op.Arch = ar
		op.Target = targetAddress + "-" + ar
		if strings.Contains(imageAddress, cut) {
			op.Source = strings.ReplaceAll(imageAddress, cut, fmt.Sprintf("-%s-", ar))
		} else {
			op.Source = imageAddress + "-" + ar
		}
		log.Debugf(op.Source + "-->" + op.Target)
		if err := reg.CopyRegistry(op); err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Sync image %s to %s error %s", imageAddress, targetAddress, err.Error()))
			return err
		}
		img = append(img, reg.ImageArch{
			Name:         op.Target,
			OS:           "linux",
			Architecture: ar,
		})
	}
	if err := reg.CreateMultiArchImage(img, target); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("The creation of multiple schema images manifests fails %s %s", target, err.Error()))
		return err
	}
	return nil
}
