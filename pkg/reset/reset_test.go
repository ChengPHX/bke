package reset

import (
	"bocloud.com/bke/bkeadm/pkg/root"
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
