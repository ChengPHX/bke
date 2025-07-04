package registry

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"gopkg.openfuyao.cn/bkeadm/utils"
	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

func (op *Options) View() {
	httpClient := &http.Client{}
	args1 := op.Args[0]
	if !strings.HasPrefix(args1, "http") {
		args1 = "https://" + args1
		httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}
	url := fmt.Sprintf("%s/v2/_catalog?n=10000", args1)

	resp, err := httpClient.Get(url)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	var repos repo
	err = json.Unmarshal(body, &repos)
	if err != nil {
		fmt.Println(err.Error())
		fmt.Println("view failed: ", string(body))
		return
	}
	if repos.Repositories == nil || len(repos.Repositories) == 0 {
		fmt.Println("no repositories found")
		return
	}

	// table
	headers := []string{"IMAGE", "TAGS", "ARCHITECTURE", "CREATE TIME", "SIZE"}
	var rows [][]string
	// export file
	exportList := map[string]string{}

	// loop repos.Repositories
	for _, img := range repos.Repositories {
		if len(op.Prefix) > 0 && !strings.HasPrefix(img, op.Prefix) {
			continue
		}
		tagsURL := fmt.Sprintf("%s/v2/%s/tags/list", args1, img)
		resp, err = httpClient.Get(tagsURL)
		if err != nil {
			log.Warnf("%s get tags failed %s", img, err.Error())
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Warnf("%s get tags failed %s", img, err.Error())
			continue
		}
		var tags tagResponse
		err = json.Unmarshal(body, &tags)
		if err != nil {
			log.Warnf("%s unmarshal tags failed %s", img, err.Error())
			continue
		}
		_ = resp.Body.Close()

		count := 0
		for _, tag := range utils.ReverseArray(tags.Tags) {
			if count > op.Tags {
				break
			}
			count += 1
			arch := ""
			createTime := ""
			size := 0

			// 是否为多架构镜像
			manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", args1, img, tag)
			req, err := http.NewRequest("GET", manifestURL, nil)
			if err != nil {
				log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
				continue
			}
			req.Header.Set("Accept", DockerV2ListMediaType)
			resp, err = httpClient.Do(req)
			if err != nil {
				log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
				continue
			}

			body, err = io.ReadAll(resp.Body)
			if err != nil {
				log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
				continue
			}
			var manifest DockerV2List
			err = json.Unmarshal(body, &manifest)
			if err != nil {
				log.Warnf("%s:%s unmarshal arch failed %s", img, tag, err.Error())
				continue
			}
			_ = resp.Body.Close()

			if len(manifest.Manifests) == 0 {
				// 探查 v1 manifest
				req.Header.Set("Accept", DockerV1ListMediaType)
				resp, err = httpClient.Do(req)
				if err != nil {
					log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
					continue
				}

				body, err = io.ReadAll(resp.Body)
				if err != nil {
					log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
					continue
				}
				err = json.Unmarshal(body, &manifest)
				if err != nil {
					log.Warnf("%s:%s unmarshal arch failed %s", img, tag, err.Error())
					continue
				}
				_ = resp.Body.Close()
			}

			// 单架构这个循环是不执行的,arch=""
			for _, m := range manifest.Manifests {
				if m.Platform.Architecture == "" || m.Platform.Architecture == "unknown" {
					continue
				}
				arch += m.Platform.Architecture + ","
			}
			// 获取镜像每一层的信息
			req.Header.Set("Accept", DockerV2Schema2MediaType)
			resp, err = httpClient.Do(req)
			if err != nil {
				log.Warnf("%s:%s get image layers %s", img, tag, err.Error())
				continue
			}
			body, err = io.ReadAll(resp.Body)
			if err != nil {
				log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
				continue
			}
			var mest DockerV2Schema
			err = json.Unmarshal(body, &mest)
			if err != nil {
				log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
				continue
			}
			_ = resp.Body.Close()

			if len(mest.Layers) == 0 {
				t := tag
				if len(manifest.Manifests) > 0 {
					t = manifest.Manifests[0].Digest
				}
				manifestURL2 := fmt.Sprintf("%s/v2/%s/manifests/%s", args1, img, t)
				req2, err := http.NewRequest("GET", manifestURL2, nil)
				if err != nil {
					log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
					continue
				}
				// 探查 v1 manifest
				req2.Header.Set("Accept", DockerV1Schema2MediaType)
				resp, err = httpClient.Do(req2)
				if err != nil {
					log.Warnf("%s:%s get image layers %s", img, tag, err.Error())
					continue
				}
				body, err = io.ReadAll(resp.Body)
				if err != nil {
					log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
					continue
				}
				err = json.Unmarshal(body, &mest)
				if err != nil {
					log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
					continue
				}
				_ = resp.Body.Close()
			}
			if len(mest.Layers) == 0 {
				log.Warnf("%s:%s  image layers is nil", img, tag)
				continue
			}
			// 获取镜像每一层的大小
			for _, m := range mest.Layers {
				size += m.Size
			}
			if len(arch) > 0 {
				size = size * 2
			}

			// 获取创建时间
			configDigest := mest.Config.Digest
			configBlobURL := fmt.Sprintf("%s/v2/%s/blobs/%s", args1, img, configDigest)
			req, err = http.NewRequest("GET", configBlobURL, nil)
			if err != nil {
				log.Warnf("%s:%s get create time failed %s", img, tag, err.Error())
				continue
			}
			req.Header.Set("Accept", DockerV2Schema2MediaType)
			resp, err = httpClient.Do(req)
			if err != nil {
				log.Warnf("%s:%s get create time failed %s", img, tag, err.Error())
				continue
			}
			body, err = io.ReadAll(resp.Body)
			if err != nil {
				log.Warnf("%s:%s get create time failed %s", img, tag, err.Error())
				continue
			}
			var blob blobResponse
			err = json.Unmarshal(body, &blob)
			if err != nil {
				log.Warnf("%s:%s get create time failed %s", img, tag, err.Error())
				continue
			}
			t, _ := time.Parse(time.RFC3339Nano, blob.Created)
			createTime = t.Add(8 * time.Hour).Format("2006-01-02 15:04:05")
			if len(arch) == 0 {
				arch = blob.Architecture
			}

			// 最终添加到 rows
			row := []string{img, tag, strings.TrimRight(arch, ","), createTime, fmt.Sprintf("%dM", size/1024/1024)}
			rows = append(rows, row)

			key := strings.ReplaceAll(strings.TrimRight(arch, ","), ",", "-") + "_image-list.txt"
			exportList[key] += img + ":" + tag + "\n"
		}
	}
	if op.Export {
		for k, v := range exportList {
			err = os.WriteFile(k, []byte(v), 0644)
			if err != nil {
				fmt.Println(err.Error())
				return
			}
		}
		fmt.Println("export success")
	} else {
		const tabPadding = 2 // 列之间的最小空格数，用于tabwriter对齐
		// 使用tabwriter输出表格
		w := tabwriter.NewWriter(os.Stdout, 0, 0, tabPadding, ' ', 0)
		fmt.Fprintln(w, strings.Join(headers, "\t"))
		for _, row := range rows {
			fmt.Fprintln(w, strings.Join(row, "\t"))
		}
		err = w.Flush()
		if err != nil {
			fmt.Println("flush tablewriter failed:", err.Error())
		}
	}
}

type repo struct {
	Repositories []string `json:"repositories"`
}

type tagResponse struct {
	Tags []string `json:"tags"`
}

type blobResponse struct {
	Created      string `json:"created"`
	Architecture string `json:"architecture"`
}

func ViewRepoImage(address string, images map[string][]string) (map[string][]string, error) {
	log.Debugf("Current request repository : %s", address)
	result := map[string][]string{}
	// 从images初始化result
	for k, v := range images {
		for _, v1 := range v {
			result[k+":"+v1] = []string{address + "/" + k, v1, "unknown", "unknown", "unknown"}
		}
	}
	httpClient := &http.Client{}
	httpPrefix := "https://" + address
	url := fmt.Sprintf("%s/v2/_catalog?n=1", httpPrefix)
	resp, err := httpClient.Get(url)
	if err != nil {
		log.Debugf("Switch request address : %s", err.Error())
		httpPrefix = "http://" + address
		url = fmt.Sprintf("%s/v2/_catalog?n=1", httpPrefix)
		httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		resp, err = httpClient.Get(url)
		if err != nil {
			log.Warnf("view failed: %s", err.Error())
			return nil, err
		}
	}
	defer resp.Body.Close()

	// loop repos.Repositories
	for img, tgs := range images {
		for _, tag := range tgs {
			arch := ""
			createTime := ""
			size := 0
			// 是否为多架构镜像
			manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", httpPrefix, img, tag)
			req, err := http.NewRequest("GET", manifestURL, nil)
			if err != nil {
				log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
				continue
			}
			req.Header.Set("Accept", DockerV2ListMediaType)
			resp, err = httpClient.Do(req)
			if err != nil {
				log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
				continue
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
				continue
			}
			var manifest DockerV2List
			err = json.Unmarshal(body, &manifest)
			if err != nil {
				log.Warnf("%s:%s unmarshal arch failed %s", img, tag, err.Error())
				continue
			}
			_ = resp.Body.Close()

			if len(manifest.Manifests) == 0 {
				// 探查 v1 manifest
				req.Header.Set("Accept", DockerV1ListMediaType)
				resp, err = httpClient.Do(req)
				if err != nil {
					log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
					continue
				}

				body, err = io.ReadAll(resp.Body)
				if err != nil {
					log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
					continue
				}
				err = json.Unmarshal(body, &manifest)
				if err != nil {
					log.Warnf("%s:%s unmarshal arch failed %s", img, tag, err.Error())
					continue
				}
				_ = resp.Body.Close()
			}

			// 单架构这个循环是不执行的,arch=""
			for _, m := range manifest.Manifests {
				if m.Platform.Architecture == "" || m.Platform.Architecture == "unknown" {
					continue
				}
				arch += m.Platform.Architecture + ","
			}
			// 获取镜像每一层的信息
			req.Header.Set("Accept", DockerV2Schema2MediaType)
			resp, err = httpClient.Do(req)
			if err != nil {
				log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
				continue
			}
			body, err = io.ReadAll(resp.Body)
			if err != nil {
				log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
				continue
			}
			var mest DockerV2Schema
			err = json.Unmarshal(body, &mest)
			if err != nil {
				log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
				continue
			}
			_ = resp.Body.Close()

			if len(mest.Layers) == 0 {
				t := tag
				if len(manifest.Manifests) > 0 {
					t = manifest.Manifests[0].Digest
				}
				manifestURL2 := fmt.Sprintf("%s/v2/%s/manifests/%s", httpPrefix, img, t)
				req2, err := http.NewRequest("GET", manifestURL2, nil)
				if err != nil {
					log.Warnf("%s:%s get arch failed %s", img, tag, err.Error())
					continue
				}
				// 探查 v1 manifest
				req2.Header.Set("Accept", DockerV1Schema2MediaType)
				resp, err = httpClient.Do(req2)
				if err != nil {
					log.Warnf("%s:%s get image layers %s", img, tag, err.Error())
					continue
				}
				body, err = io.ReadAll(resp.Body)
				if err != nil {
					log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
					continue
				}
				err = json.Unmarshal(body, &mest)
				if err != nil {
					log.Warnf("%s:%s get image layers failed %s", img, tag, err.Error())
					continue
				}
				_ = resp.Body.Close()
			}

			if len(mest.Layers) == 0 {
				continue
			}
			// 获取镜像每一层的大小
			for _, m := range mest.Layers {
				size += m.Size
			}
			if len(arch) > 0 {
				size = size * 2
			}
			// 获取创建时间
			configDigest := mest.Config.Digest
			configBlobURL := fmt.Sprintf("%s/v2/%s/blobs/%s", httpPrefix, img, configDigest)
			req, err = http.NewRequest("GET", configBlobURL, nil)
			if err != nil {
				log.Warnf("%s:%s get create time failed %s", img, tag, err.Error())
				continue
			}
			req.Header.Set("Accept", DockerV2Schema2MediaType)
			resp, err = httpClient.Do(req)
			if err != nil {
				log.Warnf("%s:%s get create time failed %s", img, tag, err.Error())
				continue
			}
			body, err = io.ReadAll(resp.Body)
			if err != nil {
				log.Warnf("%s:%s get create time failed %s", img, tag, err.Error())
				continue
			}
			var blob blobResponse
			err = json.Unmarshal(body, &blob)
			if err != nil {
				log.Warnf("%s:%s get create time failed %s", img, tag, err.Error())
				continue
			}
			t, _ := time.Parse(time.RFC3339Nano, blob.Created)
			createTime = t.Add(8 * time.Hour).Format("2006-01-02 15:04:05")
			if len(arch) == 0 {
				arch = blob.Architecture
			}
			result[img+":"+tag] = []string{address + "/" + img, tag, strings.TrimRight(arch, ","), createTime, fmt.Sprintf("%dM", size/1024/1024)}
		}
	}
	return result, nil
}
