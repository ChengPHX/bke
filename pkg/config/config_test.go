package config

import (
	"bocloud.com/bke/bkecommon/cluster/api/v1beta1"
	"testing"
)

func TestCluster(t *testing.T) {
	testOp := Options{Directory: "/tmp/"}
	testOp.Config(map[string]string{}, v1beta1.Repo{}, v1beta1.Repo{}, "")
}
