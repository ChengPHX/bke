package reset

import (
	"gitee.com/openfuyao/bkeadm/pkg/root"
	"testing"
)

func TestReset(t *testing.T) {

	op := Options{
		Options: root.Options{
			KubeConfig: "/root/.kube/config",
		},
	}
	op.Reset()
}
