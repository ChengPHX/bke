package syscompat

import "testing"

func TestCompat(t *testing.T) {
	if err := Compat(); err != nil {
		t.Error(err)
	}
}
