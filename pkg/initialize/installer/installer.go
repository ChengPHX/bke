/*
 * Copyright (c) 2024 Huawei Technologies Co., Ltd.
 * openFuyao is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain a copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 */

// Package installer 实现installer-service和installer-website两个pod的安装
package installer

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/client-go/kubernetes"

	"gopkg.openfuyao.cn/bkeadm/pkg/executor/k8s"
	"gopkg.openfuyao.cn/bkeadm/pkg/global"
	"gopkg.openfuyao.cn/bkeadm/utils"
	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

var (
	//go:embed installer-namespace.yaml
	installerNamespace []byte
	//go:embed installer-service-sa.yaml
	installerServiceSa []byte
	//go:embed installer-service-service.yaml
	installerServiceService []byte
	//go:embed installer-service-deployment.yaml
	installerServiceDeployment []byte
	//go:embed installer-website-service.yaml
	installerWebsiteService []byte
	//go:embed installer-website-deployment.yaml
	installerWebsiteDeployment []byte
)

// DeployInstallerNamespace 部署命名空间
func DeployInstallerNamespace() error {
	var err error

	installerNamespaceFile := fmt.Sprintf("%s/tmpl/installer-namespace.yaml", global.Workspace)
	err = os.WriteFile(installerNamespaceFile, installerNamespace, utils.DefaultFilePermission)
	if err != nil {
		return err
	}

	time.Sleep(1 * time.Second)

	log.BKEFormat(log.INFO, "Install Installer Namespace...")
	err = global.K8s.InstallYaml(installerNamespaceFile, nil, "")
	if err != nil {
		log.BKEFormat(log.INFO, fmt.Sprintf("Install Installer Namespace Sa error: %v", err))
		return err
	}

	log.BKEFormat(log.INFO, "Install Installer Namespace Success")
	return nil
}

// DeployInstallerService 安装installer-service
func DeployInstallerService(repo, version string) error {
	var err error

	serviceSaFile := fmt.Sprintf("%s/tmpl/installer-service-sa.yaml", global.Workspace)
	serviceServiceFile := fmt.Sprintf("%s/tmpl/installer-service-service.yaml", global.Workspace)
	serviceDeploymentFile := fmt.Sprintf("%s/tmpl/installer-service-deployment.yaml", global.Workspace)

	err = os.WriteFile(serviceSaFile, installerServiceSa, utils.DefaultFilePermission)
	if err != nil {
		return err
	}
	err = os.WriteFile(serviceServiceFile, installerServiceService, utils.DefaultFilePermission)
	if err != nil {
		return err
	}
	err = os.WriteFile(serviceDeploymentFile, installerServiceDeployment, utils.DefaultFilePermission)
	if err != nil {
		return err
	}

	time.Sleep(1 * time.Second)

	log.BKEFormat(log.INFO, "Install Installer Service...")

	err = global.K8s.InstallYaml(serviceSaFile, nil, "")
	if err != nil {
		log.BKEFormat(log.INFO, fmt.Sprintf("Install Installer Service Sa error: %v", err))
		return err
	}

	err = global.K8s.InstallYaml(serviceServiceFile, nil, "")
	if err != nil {
		log.BKEFormat(log.INFO, fmt.Sprintf("Install Installer Service Service error: %v", err))
		return err
	}

	err = global.K8s.InstallYaml(serviceDeploymentFile, map[string]string{"repo": repo, "version": version}, "")
	if err != nil {
		log.BKEFormat(log.INFO, fmt.Sprintf("Install Installer Service Deployment error: %v", err))
		return err
	}

	log.BKEFormat(log.INFO, "Install Installer Service Success")
	return nil
}

// DeployInstallerWebsite 安装installer-website
func DeployInstallerWebsite(repo, version string) error {
	var err error

	websiteServiceFile := fmt.Sprintf("%s/tmpl/installer-website-service.yaml", global.Workspace)
	websiteDeploymentFile := fmt.Sprintf("%s/tmpl/installer-website-deployment.yaml", global.Workspace)

	err = os.WriteFile(websiteServiceFile, installerWebsiteService, utils.DefaultFilePermission)
	if err != nil {
		return err
	}
	err = os.WriteFile(websiteDeploymentFile, installerWebsiteDeployment, utils.DefaultFilePermission)
	if err != nil {
		return err
	}

	time.Sleep(1 * time.Second)

	log.BKEFormat(log.INFO, "Install Installer Website...")

	err = global.K8s.InstallYaml(websiteServiceFile, nil, "")
	if err != nil {
		log.BKEFormat(log.INFO, fmt.Sprintf("Install Installer Website Service error: %v", err))
		return err
	}

	err = global.K8s.InstallYaml(websiteDeploymentFile, map[string]string{"repo": repo, "version": version}, "")
	if err != nil {
		log.BKEFormat(log.INFO, fmt.Sprintf("Install Installer Website Deployment error: %v", err))
		return err
	}

	log.BKEFormat(log.INFO, "Install Installer Website Success")
	return nil
}

// getPods 获取指定命名空间的 Pod 列表
func getPods(client kubernetes.Interface) (*corev1.PodList, error) {
	pods, err := client.CoreV1().Pods("openfuyao-system").List(context.Background(), metav1.ListOptions{})
	if err != nil {
		log.BKEFormat(log.INFO, fmt.Sprintf("Error getting openfuyap-system pods: %v", err))
		return nil, err
	}

	if len(pods.Items) == 0 {
		log.BKEFormat(log.INFO, "No pods found in openfuyap-system namespace")
		return pods, fmt.Errorf("no pods found")
	}

	return pods, nil
}

// logContainerWaitingStatus 记录容器等待状态日志
func logContainerWaitingStatus(pod *corev1.Pod) {
	if len(pod.Status.ContainerStatuses) == 0 {
		return
	}

	lastContainer := pod.Status.ContainerStatuses[len(pod.Status.ContainerStatuses)-1]
	if lastContainer.State.Waiting != nil {
		log.BKEFormat(log.WARN, fmt.Sprintf("Container %s status: %s",
			pod.Name, lastContainer.State.Waiting.Reason))
	}
}

// isPodRunning 检查单个 Pod 是否处于 Running 状态
func isPodRunning(pod *corev1.Pod) bool {
	if pod.Status.Phase == corev1.PodRunning {
		return true
	}

	logContainerWaitingStatus(pod)
	return false
}

// checkAllPodsRunning 检查所有 Pod 是否都处于 Running 状态
func checkAllPodsRunning(pods *corev1.PodList) bool {
	for _, pod := range pods.Items {
		if !isPodRunning(&pod) {
			return false
		}
	}
	return true
}

// WaitAllInstallerPodRunning 等待所有pod处于Running状态
func WaitAllInstallerPodRunning() {
	client := global.K8s.GetClient()

	for {
		time.Sleep(time.Duration(rand.IntnRange(utils.DefaultMinCheckSeconds, utils.DefaultMaxCheckSeconds)) * time.Second)
		log.BKEFormat(log.INFO, "Waiting for installer service and website containers to be running...")

		pods, err := getPods(client)
		if err != nil {
			continue
		}

		if checkAllPodsRunning(pods) {
			log.BKEFormat(log.INFO, "All installer service and website containers are running")
			break
		}
	}
}

// DeployInstaller 部署installer相关的service和website服务
func DeployInstaller(repo, version string) error {
	var err error
	if global.K8s == nil {
		global.K8s, err = k8s.NewKubernetesClient("")
		if err != nil {
			return err
		}
	}

	err = DeployInstallerNamespace()
	if err != nil {
		return err
	}

	err = DeployInstallerService(repo, version)
	if err != nil {
		return err
	}

	err = DeployInstallerWebsite(repo, version)
	if err != nil {
		return err
	}

	WaitAllInstallerPodRunning()

	return nil
}
