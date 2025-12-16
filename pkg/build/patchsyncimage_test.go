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
	"testing"

	"gopkg.in/yaml.v3"

	"gopkg.openfuyao.cn/bkeadm/utils"
)

// 测试目标路径标准化
func TestNormalizeTargetPath(t *testing.T) {
	tests := []struct {
		target   string
		expected string
	}{
		{"registry.example.com", "registry.example.com/"},
		{"registry.example.com/", "registry.example.com/"},
		{"localhost:5000", "localhost:5000/"},
		{"", "/"},
	}

	for _, tt := range tests {
		if got := normalizeTargetPath(tt.target); got != tt.expected {
			t.Errorf("normalizeTargetPath(%q) = %q, want %q", tt.target, got, tt.expected)
		}
	}
}

// 测试配置文件加载
func TestLoadManifestConfig(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("valid", func(t *testing.T) {
		dir := filepath.Join(tmpDir, "valid")
		if err := os.MkdirAll(dir, utils.DefaultDirPermission); err != nil {
			t.Fatalf("failed to create directory: %v", err)
		}
		content := `registry:
  imageAddress: registry.example.com/registry:2.8.1
  architecture:
    - amd64
`
		if err := os.WriteFile(
			filepath.Join(dir, "manifests.yaml"), []byte(content), utils.DefaultFilePermission); err != nil {
			t.Fatalf("failed to write file: %v", err)
		}

		cfg, err := loadManifestConfig(dir)
		if err != nil {
			t.Fatalf("loadManifestConfig() error = %v", err)
		}
		if cfg.Registry.ImageAddress != "registry.example.com/registry:2.8.1" {
			t.Error("config not loaded correctly")
		}
	})

	t.Run("invalid yaml", func(t *testing.T) {
		dir := filepath.Join(tmpDir, "invalid")
		if err := os.MkdirAll(dir, utils.DefaultDirPermission); err != nil {
			t.Fatalf("failed to create directory: %v", err)
		}
		if err := os.WriteFile(
			filepath.Join(dir, "manifests.yaml"), []byte("invalid: ["), utils.DefaultFilePermission); err != nil {
			t.Fatalf("failed to write file: %v", err)
		}

		if _, err := loadManifestConfig(dir); err == nil {
			t.Error("should return error for invalid YAML")
		}
	})
}

// 测试 BuildConfig YAML 序列化
func TestBuildConfigYAML(t *testing.T) {
	yamlContent := `registry:
  imageAddress: registry.example.com/registry:2.8.1
  architecture:
    - amd64
`
	var cfg BuildConfig
	if err := yaml.Unmarshal([]byte(yamlContent), &cfg); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if cfg.Registry.ImageAddress != "registry.example.com/registry:2.8.1" {
		t.Error("YAML unmarshal failed")
	}
}

// 测试挂载目录创建
func TestEnsureMountDirectoryExists(t *testing.T) {
	tmpDir := t.TempDir()
	mountPath := filepath.Join(tmpDir, "mount")

	ensureMountDirectoryExists(mountPath)

	if _, err := os.Stat(mountPath); os.IsNotExist(err) {
		t.Error("mount directory should be created")
	}

	ensureMountDirectoryExists(mountPath)
}

// 综合测试源文件验证
func TestValidateSourceFilesComprehensive(t *testing.T) {
	t.Run("valid oci format", testValidOCIFormat)
	t.Run("valid registry format", testValidRegistryFormat)
	t.Run("missing manifest", testMissingManifest)
	t.Run("not a directory", testNotADirectory)
}

func testValidOCIFormat(t *testing.T) {
	tmpDir := t.TempDir()
	dir := filepath.Join(tmpDir, "valid-oci")
	if err := os.MkdirAll(dir, utils.DefaultDirPermission); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, "manifests.yaml"), []byte("test: value"), utils.DefaultFilePermission); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "volumes", "oci-layout"), utils.DefaultDirPermission); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}

	if !validateSourceFiles(dir) {
		t.Error("valid OCI format should return true")
	}
}

func testValidRegistryFormat(t *testing.T) {
	tmpDir := t.TempDir()
	dir := filepath.Join(tmpDir, "valid-registry")
	if err := os.MkdirAll(dir, utils.DefaultDirPermission); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, "manifests.yaml"), []byte("test: value"), utils.DefaultFilePermission); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "volumes"), utils.DefaultDirPermission); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, "volumes/image.tar.gz"), []byte("fake"), utils.DefaultFilePermission); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	if !validateSourceFiles(dir) {
		t.Error("valid registry format should return true")
	}
}

func testMissingManifest(t *testing.T) {
	tmpDir := t.TempDir()
	dir := filepath.Join(tmpDir, "no-manifest")
	if err := os.MkdirAll(dir, utils.DefaultDirPermission); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "volumes", "oci-layout"), utils.DefaultDirPermission); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}

	if validateSourceFiles(dir) {
		t.Error("missing manifests.yaml should return false")
	}
}

func testNotADirectory(t *testing.T) {
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "not-a-dir")
	if err := os.WriteFile(file, []byte("test"), utils.DefaultFilePermission); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	if validateSourceFiles(file) {
		t.Error("file path should return false")
	}
}

// 测试架构获取逻辑
func TestGetArchitecture(t *testing.T) {
	tests := []struct {
		name  string
		archs []string
		want  string
	}{
		{
			name:  "single architecture",
			archs: []string{"amd64"},
			want:  "amd64",
		},
		{
			name:  "multiple architectures",
			archs: []string{"amd64", "arm64"},
			want:  "",
		},
		{
			name:  "empty architectures",
			archs: []string{},
			want:  "",
		},
		{
			name:  "three architectures",
			archs: []string{"amd64", "arm64", "ppc64le"},
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getArchitecture(tt.archs)
			if got != tt.want {
				t.Errorf("getArchitecture() = %v, want %v", got, tt.want)
			}
		})
	}
}

// 测试 Registry 路径标准化
func TestNormalizeRegistryPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "path without trailing slash",
			path: "registry.example.com/repo",
			want: "registry.example.com/repo/",
		},
		{
			name: "path with trailing slash",
			path: "registry.example.com/repo/",
			want: "registry.example.com/repo/",
		},
		{
			name: "path with double slashes",
			path: "registry.example.com//repo",
			want: "registry.example.com/repo/",
		},
		{
			name: "path with multiple double slashes",
			path: "registry.example.com//repo//subdir",
			want: "registry.example.com/repo/subdir/",
		},
		{
			name: "empty path",
			path: "",
			want: "/",
		},
		{
			name: "root path",
			path: "/",
			want: "/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeRegistryPath(tt.path)
			if got != tt.want {
				t.Errorf("normalizeRegistryPath() = %v, want %v", got, tt.want)
			}
		})
	}
}
