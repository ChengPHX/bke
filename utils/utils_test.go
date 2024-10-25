package utils

import (
	"fmt"
	"testing"
)

func TestAbsPath(t *testing.T) {
	absPath, err := AbsPath("./")

	if err != nil {
		panic(err)
	}
	if absPath != "d:\\projects\\bke\\bkeadm\\utils" {
		t.Errorf("./ abspath %s", absPath)
	}

}

func TestDirectoryIsEmpty(t *testing.T) {
	flag := DirectoryIsEmpty("/tmp/test")
	fmt.Println(flag)
}

func TestReverseArray(t *testing.T) {
	fmt.Println(ReverseArray([]string{"1", "2", "3", "4"}))
}
