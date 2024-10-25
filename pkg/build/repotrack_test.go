package build

import (
	"fmt"
	"testing"
)

func TestHarborTags(t *testing.T) {
	url := "https://admin:Harbor12345@10.20.9.64"
	imageName := "k3s"
	ml, err := harborTags(url, "kubernetes", imageName)
	if err != nil {
		t.Fatal(err)
	}

	for _, m := range ml {
		for _, t1 := range m.Tag {
			fmt.Println(m.Name + ":" + t1)
		}
	}
}

func TestDockerTags(t *testing.T) {
	ml, err := dockerHubTags("centos")
	if err != nil {
		t.Fatal(err)
	}

	for _, m := range ml {
		for _, t1 := range m.Tag {
			fmt.Println(m.Name + ":" + t1)
		}
	}
}

func TestRegistryTags(t *testing.T) {
	url := "http://10.20.9.64:40443"
	imageName := "k3s"
	ml, err := registryTags(url, "kubernetes", imageName)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ml {
		for _, t1 := range m.Tag {
			fmt.Println(m.Name + ":" + t1)
		}
	}
}

func TestNexusTag(t *testing.T) {
	url := ""
	imageName := ""
	ml, err := nexusTags(url, imageName)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ml {
		for _, t1 := range m.Tag {
			fmt.Println(m.Name + ":" + t1)
		}
	}
}

func TestFindLatestTag(t *testing.T) {

	its := []*imageInfo{
		{
			Tag:          []string{"v1.2"},
			Architecture: []string{},
		},
		{
			Tag:          []string{"v1.2-20190303142523"},
			Architecture: []string{},
		},
		{
			Tag:          []string{"v1.2-20210303142523"},
			Architecture: []string{"arm64", "amd64"},
		},
		{
			Tag:          []string{"v1.2-arm64-20210303142523"},
			Architecture: []string{"arm64"},
		},
		{
			Tag:          []string{"v1.2-amd64-20210303142523"},
			Architecture: []string{"amd64"},
		},
		{
			Tag:          []string{"v1.3-amd64-20210303142523"},
			Architecture: []string{"amd64"},
		},
		{
			Tag:          []string{"v1.2-20200303142523"},
			Architecture: []string{"amd64"},
		},
		{
			Tag:          []string{"v1.3-amd64-20210303142523"},
			Architecture: []string{"amd64"},
		},
	}

	s, err := findLatestTag(its, "v1.2", []string{"amd64"})
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(s)

	s2, err := findLatestTag(its, "v1.2", []string{"amd64", "arm64"})
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(s2)
}

func TestImageTrack(t *testing.T) {

	s, err := imageTrack("192.168.2.191:5000/boc3.7", "registry@http://192.168.2.191:5000/boc3.7", "boc", "v3.7", []string{"amd64", "arm64"})
	if err != nil {
		t.Fatal(err.Error())
	}
	fmt.Println(s)
}
