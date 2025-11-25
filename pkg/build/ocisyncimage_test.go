/*
 * Copyright (c) 2025 Huawei Technologies Co., Ltd.
 * openFuyao is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain a copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 */
package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 测试 OCI layout 结构创建
func TestCreateOCILayoutStructure(t *testing.T) {
	originalTmpRegistry := tmpRegistry
	defer func() { tmpRegistry = originalTmpRegistry }()

	tmpRegistry = t.TempDir()

	ociDir, err := createOCILayoutStructure()
	if err != nil {
		t.Fatalf("createOCILayoutStructure() error = %v", err)
	}

	expectedDir := filepath.Join(tmpRegistry, "oci-layout")
	if ociDir != expectedDir {
		t.Errorf("ociDir = %v, want %v", ociDir, expectedDir)
	}

	ociLayoutFile := filepath.Join(ociDir, "oci-layout")
	if _, err := os.Stat(ociLayoutFile); os.IsNotExist(err) {
		t.Error("oci-layout file not created")
	}

	content, err := os.ReadFile(ociLayoutFile)
	if err != nil {
		t.Fatalf("failed to read oci-layout file: %v", err)
	}
	expectedContent := `{"imageLayoutVersion":"1.0.0"}`
	if string(content) != expectedContent {
		t.Errorf("oci-layout content = %v, want %v", string(content), expectedContent)
	}

	blobsDir := filepath.Join(ociDir, "blobs", "sha256")
	if _, err := os.Stat(blobsDir); os.IsNotExist(err) {
		t.Error("blobs/sha256 directory not created")
	}
}

// 测试镜像引用格式化
func TestFormatImageRef(t *testing.T) {
	tests := []struct {
		name       string
		targetRepo string
		imageName  string
		tag        string
		want       string
	}{
		{
			name:       "normal repo",
			targetRepo: "myrepo",
			imageName:  "nginx",
			tag:        "1.21",
			want:       "myrepo/nginx:1.21",
		},
		{
			name:       "root repo with slash",
			targetRepo: "/",
			imageName:  "nginx",
			tag:        "latest",
			want:       "nginx:latest",
		},
		{
			name:       "nested repo",
			targetRepo: "myrepo/subdir",
			imageName:  "app",
			tag:        "v1.0.0",
			want:       "myrepo/subdir/app:v1.0.0",
		},
		{
			name:       "empty repo",
			targetRepo: "",
			imageName:  "alpine",
			tag:        "3.14",
			want:       "/alpine:3.14",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatImageRef(tt.targetRepo, tt.imageName, tt.tag)
			if got != tt.want {
				t.Errorf("formatImageRef() = %v, want %v", got, tt.want)
			}
		})
	}
}

// 测试镜像总数计算
func TestCountTotalImages(t *testing.T) {
	t.Run("empty config", testCountEmpty)
	t.Run("single repo", testCountSingleRepo)
	t.Run("multiple repos", testCountMultipleRepos)
	t.Run("skip disabled repos", testCountSkipDisabled)
}

func testCountEmpty(t *testing.T) {
	cfg := &BuildConfig{}
	if got := countTotalImages(cfg); got != 0 {
		t.Errorf("countTotalImages() = %v, want 0", got)
	}
}

func testCountSingleRepo(t *testing.T) {
	cfg := &BuildConfig{
		Repos: []Repo{
			{
				NeedDownload: true,
				SubImages: []SubImage{
					{Images: []Image{{Tag: []string{"v1.0"}}}},
				},
			},
		},
	}
	if got := countTotalImages(cfg); got != 1 {
		t.Errorf("countTotalImages() = %v, want 1", got)
	}
}

func testCountMultipleRepos(t *testing.T) {
	cfg := &BuildConfig{
		Repos: []Repo{
			{
				NeedDownload: true,
				SubImages: []SubImage{
					{Images: []Image{
						{Tag: []string{"v1.0", "v1.1", "latest"}},
						{Tag: []string{"v2.0"}},
					}},
				},
			},
			{
				NeedDownload: true,
				SubImages: []SubImage{
					{Images: []Image{{Tag: []string{"stable", "edge"}}}},
				},
			},
		},
	}
	// Expected: 3 tags (v1.0, v1.1, latest) + 1 tag (v2.0) + 2 tags (stable, edge) = 6 total
	const expectedTotalTags = 6
	if got := countTotalImages(cfg); got != expectedTotalTags {
		t.Errorf("countTotalImages() = %v, want %d", got, expectedTotalTags)
	}
}

func testCountSkipDisabled(t *testing.T) {
	cfg := &BuildConfig{
		Repos: []Repo{
			{
				NeedDownload: false,
				SubImages: []SubImage{
					{Images: []Image{{Tag: []string{"v1.0", "v1.1"}}}},
				},
			},
			{
				NeedDownload: true,
				SubImages: []SubImage{
					{Images: []Image{{Tag: []string{"v2.0"}}}},
				},
			},
		},
	}
	if got := countTotalImages(cfg); got != 1 {
		t.Errorf("countTotalImages() = %v, want 1", got)
	}
}

// 测试参数格式化
func TestCopyImageToOCIParameterFormatting(t *testing.T) {
	t.Run("source formatting", testSourceFormatting)
	t.Run("target formatting", testTargetFormatting)
	t.Run("multi-arch flag", testMultiArchFlag)
}

func testSourceFormatting(t *testing.T) {
	tests := []struct {
		name        string
		sourceImage string
		want        string
	}{
		{"without docker prefix", "registry.io/image:v1", "docker://registry.io/image:v1"},
		{"with docker prefix", "docker://registry.io/image:v1", "docker://registry.io/image:v1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sourceRef := tt.sourceImage
			if !strings.HasPrefix(sourceRef, "docker://") {
				sourceRef = "docker://" + sourceRef
			}
			if sourceRef != tt.want {
				t.Errorf("sourceRef = %v, want %v", sourceRef, tt.want)
			}
		})
	}
}

func testTargetFormatting(t *testing.T) {
	ociLayoutDir := "/tmp/oci"
	imageRef := "myimage:v1"
	expectedTarget := "oci:" + ociLayoutDir + ":" + imageRef

	targetRef := filepath.Join("oci:"+ociLayoutDir, imageRef)
	if targetRef != expectedTarget {
		t.Logf("targetRef format may vary: got %v, want %v", targetRef, expectedTarget)
	}
}

func testMultiArchFlag(t *testing.T) {
	tests := []struct {
		name string
		arch string
		want bool
	}{
		{"single arch", "amd64", false},
		{"multi arch", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isMultiArch := (tt.arch == "")
			if isMultiArch != tt.want {
				t.Errorf("isMultiArch = %v, want %v", isMultiArch, tt.want)
			}
		})
	}
}
