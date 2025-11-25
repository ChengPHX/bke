package config

import (
	"testing"

	"gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
)

func TestCluster(t *testing.T) {
	testOp := Options{Directory: "/tmp/"}
	testOp.Config(map[string]string{}, v1beta1.Repo{}, v1beta1.Repo{}, "")
}
