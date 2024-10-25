package utils

import "testing"

func TestTar(t *testing.T) {

	src := "/data/workspace/gotest"
	dst := "/tmp/gotest.tar.gz"

	err := Tar(src, dst, false)
	if err != nil {
		t.Error(err)
	}
}
