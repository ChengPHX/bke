package reset

import (
	"testing"

	"gopkg.openfuyao.cn/bkeadm/pkg/root"
)

func TestReset(t *testing.T) {

	op := Options{
		Options: root.Options{
			KubeConfig: "/root/.kube/config",
		},
	}
	op.Reset()
}
