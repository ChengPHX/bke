package cluster

import (
	"fmt"
	"testing"
)

func TestCluster(t *testing.T) {
	op := Options{
		File: "/tmp/bkecluster.yaml",
	}
	err := op.ClusterPre()
	if err != nil {
		t.Error(err)
	}
	op.Cluster()
}

func TestNewBKEClusterFromFile(t *testing.T) {
	b1, err := NewBKEClusterFromFile("/tmp/bkecluster.yaml")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(b1.Name)
}
