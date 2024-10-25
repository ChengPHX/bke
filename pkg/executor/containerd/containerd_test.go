package containerd

import (
	"github.com/opencontainers/runtime-spec/specs-go"
	"testing"
)

func TestPull(t *testing.T) {

	c, err := NewContainedClient()
	if err != nil {
		t.Fatal("Failed to create the Containerd link", err)
	}

	ref := ImageRef{
		Image:    "registry.cn-hangzhou.aliyuncs.com/antmoveh/busybox:1.32",
		Username: "",
		Password: "",
	}

	if err = c.Pull(ref); err != nil {
		t.Error("Failed to pull the mirror. Procedure", err)
	}

	//ref = ImageRef{
	//	Image:    "",
	//	Username: "",
	//	Password: "",
	//}
	//if err = c.Pull(ref); err != nil {
	//	t.Error("Failed to pull the mirror. Procedure", err)
	//}
}

//func TestPush(t *testing.T) {
//	c, err := NewContainedClient()
//	if err != nil {
//		t.Fatal("Failed to create the Containerd link", err)
//	}
//	ref := ImageRef{
//		Image:    "registry.cn-hangzhou.aliyuncs.com/bocloud/manifests:latest",
//		Username: "",
//		Password: "",
//	}
//
//	if _, err = c.Push(ref); err != nil {
//		t.Error("Image push failure", err)
//	}
//}

func TestRun(t *testing.T) {
	c, err := NewContainedClient()
	if err != nil {
		t.Fatal("Failed to create the Containerd link", err)
	}
	cs := ContainerSpec{
		Image: "registry.cn-hangzhou.aliyuncs.com/antmoveh/busybox:1.32",
		Args:  []string{"sleep", "1000"},
		Env:   []string{"a=b", "c=d"},
		// "type=foo,source=/path,destination=/target,options=rbind:rw"
		Mount: []specs.Mount{
			{
				Destination: "/data/work",
				Source:      "/tmp/work",
				Type:        "bind",
				Options:     []string{"bind", "rw"},
			},
		},
		Privileged:  true,
		HostNetwork: true,
		Annotation: map[string]string{
			"m": "ma",
		},
	}

	if err = c.Run(cs); err != nil {
		t.Error("Failed to start container", err)
	}
}
