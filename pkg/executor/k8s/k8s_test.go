package k8s

import (
	"testing"
)

func TestWatch(t *testing.T) {
	client, err := NewKubernetesClient("")
	if err != nil {
		panic(err)
	}
	client.WatchEventByAnnotation("bke-cluster")
}

func TestInstallYaml(t *testing.T) {

	client, err := NewKubernetesClient("")
	if err != nil {
		panic(err)
	}
	cmdName := "/tmp/202302231604.yaml"
	err = client.InstallYaml(cmdName, map[string]string{}, "")
	if err != nil {
		t.Fatal(err.Error())
	}
}
