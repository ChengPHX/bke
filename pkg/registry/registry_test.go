package registry

import (
	"fmt"
	"testing"

	"gopkg.openfuyao.cn/bkeadm/pkg/root"
)

func TestOptions_Sync(t *testing.T) {
	op := Options{}
	op.Source = "registry.cn-hangzhou.aliyuncs.com/bocloud/gpu-init:v1.2.0"
	op.Target = "0.0.0.0:40443/bocloud/gpu-init:v1.2.0"
	op.MultiArch = true
	op.SrcTLSVerify = false
	op.DestTLSVerify = false
	op.Sync()
}

func TestOptions_Sync2(t *testing.T) {
	op := Options{}
	op.Source = "registry.bocloud.com/kubernetes"
	op.Target = "127.0.0.1:40443/kubernetes"
	/*
		pause:3.6-amd64
		pause:3.8-arm64
		coredns:1.8.6
	*/
	op.File = "/tmp/image-list.txt"
	op.MultiArch = true
	op.SrcTLSVerify = false
	op.DestTLSVerify = true
	op.Sync()
}

func TestOptions_ListTags(t *testing.T) {
	op := Options{}
	op.Image = "registry.bocloud.com/kubernetes/pause"
	op.ListTags()
	op.Image = "127.0.0.1:40443/kubernetes/pause"
	op.DestTLSVerify = true
	op.ListTags()
}

func TestManifestsArch(t *testing.T) {
	imageName := "docker://127.0.0.1:40443/kubernetes/coredns:v1.10.1"
	manifests := `
	{
	  "schemaVersion": 2,
	  "mediaType": "application/vnd.docker.distribution.manifest.list.v2+json",
	  "manifests": [
	     {
	        "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
	        "size": 1040,
	        "digest": "sha256:be7652ce0b43b1339f3d14d9b14af9f588578011092c1f7893bd55432d83a378",
	        "platform": {
	           "architecture": "amd64",
	           "os": "linux"
	        }
	     },
	     {
	        "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
	        "size": 1040,
	        "digest": "sha256:74130b944396a0b0ca9af923ee6e03b08a35d98fc1bbaef4e35cf9acc5599105",
	        "platform": {
	           "architecture": "arm64",
	           "os": "linux"
	        }
	     }
	  ]
	}
	`
	err := putManifests(manifests, imageName)
	if err != nil {
		t.Fatal(err.Error())
	}
}

func TestOptions_Inspect(t *testing.T) {
	op := Options{}
	op.Image = "registry.bocloud.com/kubernetes/coredns:v1.10.1-arm64"
	op.Inspect()
}

func TestGetImageSha(t *testing.T) {
	v1, v2, err := getImageSha("127.0.0.1:40443/kubernetes/coredns:v1.10.1-arm64")
	if err != nil {
		t.Fatal(err.Error())
	}
	fmt.Print(v1)
	fmt.Println(v2)
}

func TestCreateMultiArchImage(t *testing.T) {
	op := Options{}
	op.Source = "registry.bocloud.com/kubernetes/livenessprobe:v2.7.0-amd64"
	op.Target = "127.0.0.1:40443/kubernetes/livenessprobe:v2.7.0-amd64"
	op.MultiArch = false
	op.SrcTLSVerify = true
	op.DestTLSVerify = true
	img1 := ImageArch{
		Name:         op.Target,
		OS:           "linux",
		Architecture: "amd64",
	}
	op.Sync()
	op.Source = "registry.bocloud.com/kubernetes/livenessprobe:v2.7.0-arm64"
	op.Target = "127.0.0.1:40443/kubernetes/livenessprobe:v2.7.0-arm64"
	op.Sync()
	img2 := ImageArch{
		Name:         op.Target,
		OS:           "linux",
		Architecture: "arm64",
	}
	dest := "127.0.0.1:40443/kubernetes/livenessprobe:v2.7.0"
	err := CreateMultiArchImage([]ImageArch{img1, img2}, dest)
	if err != nil {
		t.Fatal(err.Error())
	}
}

func TestOptions_Manifests(t *testing.T) {
	op := Options{
		Image: "registry.cn-hangzhou.aliyuncs.com/bocloud/csi-node-driver-registrar:v2.5.1",
	}
	op.Args = []string{
		"registry.cn-hangzhou.aliyuncs.com/bocloud/csi-node-driver-registrar:v2.5.1-amd64",
		"registry.cn-hangzhou.aliyuncs.com/bocloud/csi-node-driver-registrar:v2.5.1-arm64",
	}
	op.Manifests()
}

func TestOptions_Delete(t *testing.T) {
	op := Options{
		Args: []string{
			//"registry.bocloud.com/abcsys/beyondlet:0.3.14",
			//"0.0.0.0:40443/kubernetes/registry:2.8.1",
			//"0.0.0.0:40443/kubernetes/k3s:v1.25.7-k3s1",
			"192.168.2.140:5001/boc3.1/kubectl:v3.1",
		},
		DestTLSVerify: true,
	}
	op.Delete()
}

func TestOptions_View(t *testing.T) {
	op := Options{
		Options: root.Options{},
		Args: []string{
			"0.0.0.0:40443",
			"http://192.168.2.191:5000",
		},
		Prefix: "",
		Tags:   3,
		Export: true,
	}
	op.View()
}

func TestOptionsDownload_Download(t *testing.T) {
	op := OptionsDownload{
		Options:             root.Options{},
		SrcTLSVerify:        false,
		Image:               "registry.cn-hangzhou.aliyuncs.com/bocloud/kubectl:v1.23.17.1",
		Username:            "",
		Password:            "",
		CertDir:             "",
		DownloadInImageFile: "/opt/bocloud/bin/kubectl",
		DownloadToDir:       "/tmp/kube",
	}

	err := op.Download()
	if err != nil {
		t.Fatal(err)
	}
}

func TestOptionsDownload_Download2(t *testing.T) {
	op := OptionsDownload{
		Options:             root.Options{},
		SrcTLSVerify:        false,
		Image:               "registry.cn-hangzhou.aliyuncs.com/bocloud/kubectl:v1.23.17.1",
		Username:            "",
		Password:            "",
		CertDir:             "",
		DownloadInImageFile: "/opt/bocloud/bin/kubectl,kubectl-ns,kubectl-now",
		DownloadToDir:       "/tmp/kube",
	}

	err := op.Download()
	if err != nil {
		t.Fatal(err)
	}
}
