package build

import (
	"testing"
)

func TestConfig(t *testing.T) {
	o := Options{}
	o.Config()
}

func TestBuild(t *testing.T) {
	o := Options{
		File:   "build.yaml",
		Target: "",
	}
	o.Build()
}

func TestRpmCentos7_Build(t *testing.T) {
	o := RpmOptions{
		Source:   "",
		Add:      "centos/7/amd64",
		Package:  "/tmp/m22/CentOS/7/amd64",
		Registry: "registry.cn-hangzhou.aliyuncs.com/bocloud",
	}
	o.Build()
}

func TestRpmCentos8_Build(t *testing.T) {
	o := RpmOptions{
		Source:   "",
		Add:      "centos/8/amd64",
		Package:  "/tmp/m22/CentOS/8/amd64",
		Registry: "registry.cn-hangzhou.aliyuncs.com/bocloud",
	}
	o.Build()
}

func TestRpmUbuntu22_Build(t *testing.T) {
	o := RpmOptions{
		Source:   "",
		Add:      "ubuntu/22/amd64",
		Package:  "/tmp/m22/Ubuntu/22/amd64",
		Registry: "registry.cn-hangzhou.aliyuncs.com/bocloud",
	}
	o.Build()
}

func TestRpmKylin10_Build(t *testing.T) {
	o := RpmOptions{
		Source:   "",
		Add:      "kylin/v10/arm64",
		Package:  "/tmp/m22/Kylin/V10/arm64",
		Registry: "registry.cn-hangzhou.aliyuncs.com/bocloud",
	}
	o.Build()
}

func TestRpmPackage_Build(t *testing.T) {
	o := RpmOptions{
		Source:   "/tmp/m22",
		Add:      "",
		Package:  "",
		Registry: "registry.cn-hangzhou.aliyuncs.com/bocloud",
	}
	o.Build()
}

func TestRpmAdd_Build(t *testing.T) {
	o := RpmOptions{
		Source:   "/tmp/rpm.tar.gz.1",
		Add:      "centos/8/amd64",
		Package:  "/tmp/docker22",
		Registry: "registry.cn-hangzhou.aliyuncs.com/bocloud",
	}
	o.Build()
}

func TestPreCheckOptions_PreCheck(t *testing.T) {
	o := PreCheckOptions{
		File:      "/tmp/boc4.0.yaml",
		OnlyImage: false,
	}
	o.PreCheck()
}
