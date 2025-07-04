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

package server

import (
	_ "embed"
	"fmt"
	"os"
	"path"

	"gopkg.openfuyao.cn/bkeadm/utils"
)

var (
	//go:embed config.yml
	configYml string
	//go:embed k8s.crt
	k8sCrt string
	//go:embed k8s.key
	k8sKey string
)

const (
	serverCrtFile = "deploy.bocloud.k8s.crt"
	serverKeyFile = "deploy.bocloud.k8s.key"
)

// fileExists check file exist or not
func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	if err == nil {
		return true
	}
	if os.IsNotExist(err) {
		return false
	}
	return false
}

func writeCommonCert(file, cert string) error {
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE, utils.DefaultFilePermission)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", file, err)
	}

	var writeErr error
	if _, writeErr = f.WriteString(cert); writeErr != nil {
		closeErr := f.Close()
		if closeErr != nil {
			return fmt.Errorf("write file %s: %w (and failed to close: %v)", file, writeErr, closeErr)
		}
		return fmt.Errorf("failed to write to file %s: %w", file, writeErr)
	}

	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to close file %s: %w", file, err)
	}

	return nil
}

func setCommonCert(crt string) error {
	if !fileExists(crt) {
		err := os.MkdirAll(crt, utils.DefaultDirPermission)
		if err != nil {
			return err
		}
	}
	if !fileExists(crt + "/ca.crt") {
		err := writeCommonCert(crt+"/ca.crt", k8sCrt)
		if err != nil {
			return err
		}
	}
	return nil
}

// SetClientCertificate write client certificate
func SetClientCertificate(port string) error {
	clientCrt := fmt.Sprintf("/etc/docker/certs.d/deploy.bocloud.k8s:%s", port)
	return setCommonCert(clientCrt)
}

// SetClientLocalCertificate write client certificate
func SetClientLocalCertificate(port string) error {
	clientCrt := fmt.Sprintf("/etc/docker/certs.d/0.0.0.0:%s", port)
	return setCommonCert(clientCrt)
}

// SetServerCertificate write server certificate
func SetServerCertificate(certPath string) error {
	if len(certPath) == 0 {
		certPath = "/etc/docker/registry"
	}
	if !fileExists(certPath) {
		err := os.MkdirAll(certPath, utils.DefaultDirPermission)
		if err != nil {
			return err
		}
	}
	crt := path.Join(certPath, serverCrtFile)
	if !fileExists(crt) {
		err := writeCommonCert(crt, k8sCrt)
		if err != nil {
			return err
		}
	}
	key := path.Join(certPath, serverKeyFile)
	if !fileExists(key) {
		err := writeCommonCert(key, k8sKey)
		if err != nil {
			return err
		}
	}
	return nil
}

// SetRegistryConfig write registry config
func SetRegistryConfig(certPath string) error {
	if len(certPath) == 0 {
		certPath = "/etc/docker/registry"
	}
	if !fileExists(certPath) {
		err := os.MkdirAll(certPath, utils.DefaultDirPermission)
		if err != nil {
			return err
		}
	}
	conf := path.Join(certPath, "config.yml")
	if !fileExists(conf) {
		err := writeCommonCert(conf, configYml)
		if err != nil {
			return err
		}
	}
	return nil
}
