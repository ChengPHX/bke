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

// SetClientCertificate write client certificate
func SetClientCertificate(port string) error {
	clientCrt := fmt.Sprintf("/etc/docker/certs.d/deploy.bocloud.k8s:%s", port)
	if !fileExists(clientCrt) {
		err := os.MkdirAll(clientCrt, utils.DefaultDirPermission)
		if err != nil {
			return err
		}
	}
	if !fileExists(clientCrt + "/ca.crt") {
		f, err := os.OpenFile(clientCrt+"/ca.crt", os.O_WRONLY|os.O_CREATE, utils.DefaultFilePermission)
		if err != nil {
			return err
		}
		_, err = f.WriteString(k8sCrt)
		if err != nil {
			return err
		}
		err = f.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func SetClientLocalCertificate(port string) error {
	clientCrt := fmt.Sprintf("/etc/docker/certs.d/0.0.0.0:%s", port)
	if !fileExists(clientCrt) {
		err := os.MkdirAll(clientCrt, utils.DefaultDirPermission)
		if err != nil {
			return err
		}
	}
	if !fileExists(clientCrt + "/ca.crt") {
		f, err := os.OpenFile(clientCrt+"/ca.crt", os.O_WRONLY|os.O_CREATE, utils.DefaultFilePermission)
		if err != nil {
			return err
		}
		_, err = f.WriteString(k8sCrt)
		if err != nil {
			return err
		}
		err = f.Close()
		if err != nil {
			return err
		}
	}
	return nil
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
		f, err := os.OpenFile(crt, os.O_WRONLY|os.O_CREATE, utils.DefaultFilePermission)
		if err != nil {
			return err
		}
		_, err = f.WriteString(k8sCrt)
		if err != nil {
			return err
		}
		err = f.Close()
		if err != nil {
			return err
		}
	}
	key := path.Join(certPath, serverKeyFile)
	if !fileExists(key) {
		f, err := os.OpenFile(key, os.O_WRONLY|os.O_CREATE, utils.DefaultFilePermission)
		if err != nil {
			return err
		}
		_, err = f.WriteString(k8sKey)
		if err != nil {
			return err
		}
		err = f.Close()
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
		f, err := os.OpenFile(conf, os.O_WRONLY|os.O_CREATE, utils.DefaultFilePermission)
		if err != nil {
			return err
		}
		_, err = f.WriteString(configYml)
		if err != nil {
			return err
		}
		err = f.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
