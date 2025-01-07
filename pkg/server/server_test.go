package server

import (
	"gitee.com/openfuyao/bkeadm/utils/xdaemon"
	"os"
	"os/exec"
	"testing"
)

func TestStartImageRegistry(t *testing.T) {
	err := StartImageRegistry("test", "registry.cn-hangzhou.aliyuncs.com/bocloud/registry:2.8.1",
		"5000", "/tmp/image")
	if err != nil {
		t.Fatal(err)
	}
}

func TestRemoveImageRegistry(t *testing.T) {
	err := RemoveImageRegistry("test")
	if err != nil {
		t.Fatal(err)
	}
}

func TestSystemdDaemonNTPServer(t *testing.T) {
	env := os.Environ()
	env = append(env, "bke="+"/usr/bin/bke")
	cmd := &exec.Cmd{
		Path:        "/usr/local/bin/bke",
		Args:        []string{"/usr/local/bin/bke", "start", "ntpserver", "--systemd"},
		Env:         env,
		SysProcAttr: xdaemon.NewSysProcAttr(),
	}
	err := cmd.Start()
	if err != nil {
		t.Fatal(err)
	}
}

func TestRemoveNTPServer(t *testing.T) {
	err := RemoveNTPServer()
	if err != nil {
		t.Fatal(err)
	}
}
