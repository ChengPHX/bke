package repository

import (
	"testing"
)

func TestPrepareRepositoryDependOn(t *testing.T) {
	err := PrepareRepositoryDependOn()
	if err != nil {
		t.Error(err)
	}
}

func TestDownloadRuntime(t *testing.T) {
	err := sourceRuntime("http://10.20.9.64:40080")
	if err != nil {
		t.Error(err)
	}
}
