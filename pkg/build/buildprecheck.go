package build

import (
	"fmt"
	reg "gitee.com/openfuyao/bkeadm/pkg/registry"
	"gitee.com/openfuyao/bkeadm/pkg/root"
	"gitee.com/openfuyao/bkeadm/utils/log"
	"github.com/liushuochen/gotable"
	"gopkg.in/yaml.v3"
	"os"
	"strings"
)

type PreCheckOptions struct {
	root.Options
	File      string `json:"file"`
	OnlyImage bool   `json:"onlyImage"`
}

func (bp *PreCheckOptions) PreCheck() {
	cfg := &BuildConfig{}
	yamlFile, err := os.ReadFile(bp.File)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to read the file, %s", err.Error()))
		return
	}
	if err = yaml.Unmarshal(yamlFile, cfg); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to serialize file, %s", err.Error()))
		return
	}
	// 配置检查执行中
	fmt.Println("Checking the configuration...")
	if !bp.OnlyImage {
		err = verifyConfigContent(cfg)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Configuration verification fails %s", err.Error()))
			return
		}
	}

	// table
	table, err := gotable.Create("IMAGE", "TAGS", "ARCHITECTURE", "CREATE_TIME", "SIZE")
	if err != nil {
		fmt.Println("Create table failed: ", err.Error())
		return
	}

	for _, cr := range cfg.Repos {
		// 切分出仓库地址
		repos := strings.Split(cr.SourceRepo, "/")
		prefixImage := ""
		if len(repos) > 1 {
			prefixImage = strings.Join(repos[1:len(repos)], "/")
			if !strings.HasSuffix(prefixImage, "/") {
				prefixImage = prefixImage + "/"
			}
		}
		images := map[string][]string{}
		for _, image := range cr.Images {
			img := prefixImage + image.Name
			for _, tag := range image.Tag {
				if strings.Contains(tag, cut) {
					for _, ar := range cr.Architecture {
						images[img] = append(images[img], strings.ReplaceAll(tag, cut, fmt.Sprintf("-%s-", ar)))
					}
				} else {
					images[img] = append(images[img], tag)
				}
			}
		}
		res, err := reg.ViewRepoImage(repos[0], images)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to check the image %s, %s", cr.SourceRepo, err.Error()))
			return
		}
		for _, v := range res {
			err = table.AddRow(v)
			if err != nil {
				fmt.Println("Add row failed: ", err.Error())
				return
			}
		}
	}
	// 读取文件名称
	fileName := strings.Split(bp.File, "/")
	fileName = strings.Split(fileName[len(fileName)-1], ".")
	name := fileName[0]
	if len(fileName) > 2 {
		name = strings.Join(fileName[0:len(fileName)-1], ".")
	}
	// 以表格形式输出到文本中
	err = os.WriteFile(name+"-config-check.txt", []byte(table.String()), 0644)
	if err != nil {
		fmt.Println("export txt failed: ", err.Error())
		return
	}
	fmt.Println(fmt.Sprintf("Check the configuration is successful, check the file %s", name+"-config-check.txt"))
}
