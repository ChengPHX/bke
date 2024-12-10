package config

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"

	configv1beta1 "gitee.com/openfuyao/bkecommon/cluster/api/v1beta1"
	confv1beta1 "gitee.com/openfuyao/bkecommon/cluster/api/v1beta1"
	configinit "gitee.com/openfuyao/bkecommon/cluster/initialize"
	"gitee.com/openfuyao/bkecommon/security"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	yaml2 "sigs.k8s.io/yaml"

	"bocloud.com/bke/bkeadm/pkg/root"
	"bocloud.com/bke/bkeadm/utils"
	"bocloud.com/bke/bkeadm/utils/log"
)

type Options struct {
	root.Options
	Directory string   `json:"directory"`
	File      string   `json:"file"`
	Args      []string `json:"args"`
	Product   string   `json:"product"`
}

// Config example bke config -d /bke/cluster
func (op *Options) Config(customExtra map[string]string, imageRepo, yumRepo confv1beta1.Repo, ntpServer string) {
	if !utils.Exists(op.Directory) {
		err := os.MkdirAll(op.Directory, 0644)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Unable to create directory %v", err))
			return
		}
	}

	bkeCluster := configv1beta1.BKECluster{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "bke.bocloud.com/v1beta1",
			Kind:       "BKECluster",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "bke-cluster",
			Namespace: "bke-cluster",
		},
		Spec: configv1beta1.BKEClusterSpec{
			Pause:         false,
			DryRun:        false,
			Reset:         false,
			ClusterConfig: nil,
		}}

	if op.Product == "aios2.1-portal" {
		bkeCluster.Name = "aios-portal-cluster"
		bkeCluster.Namespace = "aios-portal-cluster"
	}
	if op.Product == "aios2.1-business" {
		bkeCluster.Name = "bcc-cluster"
		bkeCluster.Namespace = "bcc-cluster"
	}

	cfg, _ := configinit.ConvertBkEConfig(configinit.GetDefaultBKEConfig())

	if len(customExtra) > 0 {
		cfg.CustomExtra = customExtra
	}
	if len(imageRepo.Domain) > 0 {
		cfg.Cluster.ImageRepo = imageRepo
	}
	if len(yumRepo.Domain) > 0 {
		cfg.Cluster.HTTPRepo = yumRepo
	}
	if len(ntpServer) > 0 {
		cfg.Cluster.NTPServer = ntpServer
	}
	// kube client optimize
	cfg.Cluster.APIServer = &confv1beta1.APIServer{
		ControlPlaneComponent: confv1beta1.ControlPlaneComponent{
			ExtraArgs: map[string]string{
				"max-mutating-requests-inflight": "3000",
				"max-requests-inflight":          "1000",
				"watch-cache-sizes":              "node#1000,pod#5000",
			},
		},
	}
	cfg.Cluster.ControllerManager = &confv1beta1.ControlPlaneComponent{
		ExtraArgs: map[string]string{
			"kube-api-qps":   "1000",
			"kube-api-burst": "1000",
		},
	}
	cfg.Cluster.Scheduler = &confv1beta1.ControlPlaneComponent{
		ExtraArgs: map[string]string{
			"kube-api-qps": "1000",
		},
	}
	cfg.Cluster.Kubelet = &confv1beta1.Kubelet{
		ControlPlaneComponent: confv1beta1.ControlPlaneComponent{
			ExtraArgs: map[string]string{
				"kube-api-qps":   "1000",
				"kube-api-burst": "2000",
			},
			ExtraVolumes: []confv1beta1.HostPathMount{
				{
					Name:     "kubelet-root-dir",
					HostPath: "/var/lib/kubelet",
				},
				{
					Name:      "mysql-operator",
					HostPath:  "/opt/bocloud/mysql-operator",
					MountPath: "/opt/bocloud/mysql-operator",
				},
				{
					Name:      "mysql-cluster",
					HostPath:  "/opt/bocloud/mysql-cluster",
					MountPath: "/opt/bocloud/mysql-cluster",
				},
			},
		},
	}
	// boc custom configuration
	cfg.Cluster.KubernetesVersion = "v1.23.17"
	cfg.Cluster.ContainerRuntime = confv1beta1.ContainerRuntime{
		CRI:     "docker",
		Runtime: "runc",
		Param: map[string]string{
			"data-root": "/var/lib/docker",
		},
	}

	cfg = op.product(cfg, yumRepo)

	master1(op.Directory, bkeCluster, cfg)
	master1node1(op.Directory, bkeCluster, cfg)
	master3(op.Directory, bkeCluster, cfg)

	log.BKEFormat(log.INFO, fmt.Sprintf("Generate the bkecluster configuration file directory %s", op.Directory))
}

func (op *Options) product(cfg *confv1beta1.BKEConfig, yumRepo confv1beta1.Repo) *configv1beta1.BKEConfig {
	cfg.Addons = []confv1beta1.Product{
		{
			Name:    "fabric",
			Version: "2.7.4",
			Block:   false,
			Param: map[string]string{
				"fabricMode":  "overlay",
				"cidrBlock":   "10.250.0.0/16",
				"tunnelType":  "vxlan",
				"excludeIps":  "",
				"subCIDRMask": "24",
				"gateway":     "10.250.0.1",
			},
		},
		{
			Name:    "coredns",
			Version: "v1.10.1",
			Block:   true,
		},
		{
			Name:    "nfs-csi",
			Version: "v4.1.0",
			Param: map[string]string{
				"nfsServer": yumRepo.Ip,
				"replicas":  "1",
			},
		},
		{
			Name:    "prometheus",
			Version: "v2.32.1",
			Block:   false,
			Param: map[string]string{
				"replicas": "1",
			},
		},
	}

	switch op.Product {
	case "boc4.0-portal":
		cfg.Cluster.Kubelet.ControlPlaneComponent.ExtraArgs["cpu-manager-policy"] = "static"
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "etcdbackup",
				Version: "3.4.3",
				Param: map[string]string{
					"backupDir": "/data/etcd_backup",
				},
			},
			confv1beta1.Product{
				Name:    "cluster-api",
				Version: "v1.4.3",
				Block:   false,
				Param: map[string]string{
					"manage": "true",
				},
			},
			confv1beta1.Product{
				Name:    "bocoperator",
				Version: "latest",
				Block:   true,
				Param: map[string]string{
					"bocVersion": "v4.0",
					"isLocalDB":  "true",
					"dbHost":     "mysql",
					"dbPort":     "3306",
					"dbUser":     "root",
					"dbPassword": "123$abc",
					"isDaMeng":   "false",
					"nfsServer":  yumRepo.Ip,
				},
			},
		)
	case "boc4.0-business":
		cfg.Cluster.Kubelet.ControlPlaneComponent.ExtraArgs["cpu-manager-policy"] = "static"
	case "aios2.1-portal":
		cfg.Cluster.KubernetesVersion = "v1.29.1"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "redis",
				Version: "6.2.12",
				Block:   false,
			},
			confv1beta1.Product{
				Name:    "bocoperator",
				Version: "latest",
				Block:   true,
				Param: map[string]string{
					"bocVersion": "v3.7",
					"product":    "aios",
					"isLocalDB":  "true",
					"dbHost":     yumRepo.Ip,
					"dbPort":     "3306",
					"dbUser":     "root",
					"dbPassword": "123$abc",
					"isDaMeng":   "false",
					"nfsServer":  yumRepo.Ip,
				},
			},
			confv1beta1.Product{
				Name:    "cluster-api",
				Version: "v1.4.3",
				Block:   true,
				Param: map[string]string{
					"manage": "true",
				},
			},
		)
	case "aios2.1-business":
		cfg.Cluster.KubernetesVersion = "v1.29.1"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "kube-gpu",
				Version: "1.0.0",
			},
			confv1beta1.Product{
				Name:    "beyondELB",
				Version: "v2.1.5",
				Block:   false,
				Param: map[string]string{
					"lbNodes": "ip例10.10.20.20",
					"lbVIP":   "",
				},
			},
			confv1beta1.Product{
				Name:    "cert-manager",
				Version: "v1.11.0",
				Block:   true,
			},
			confv1beta1.Product{
				Name:    "kserve",
				Version: "v0.11.2",
			},
			confv1beta1.Product{
				Name:    "priorityclass",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "label-studio-depends",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "cube-studio-depends",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "minio",
				Version: "2023-04-20",
			},
			confv1beta1.Product{
				Name:    "postgres",
				Version: "16",
			},
			confv1beta1.Product{
				Name:    "mysql",
				Version: "katib-8.0.29",
			},
			confv1beta1.Product{
				Name:    "katib",
				Version: "v0.15.0",
			},
			confv1beta1.Product{
				Name:    "argo-workflow",
				Version: "v3.4.3",
			},
			confv1beta1.Product{
				Name:    "volcano",
				Version: "release-1.7-bcc",
				Block:   false,
			},
		)
	case "aios2.1-all":
		cfg.Cluster.KubernetesVersion = "v1.29.1"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "redis",
				Version: "6.2.12",
				Block:   false,
			},
			confv1beta1.Product{
				Name:    "kube-gpu",
				Version: "1.0.0",
			},
			confv1beta1.Product{
				Name:    "beyondELB",
				Version: "v2.1.5",
				Block:   false,
				Param: map[string]string{
					"lbNodes": "ip例10.10.20.20",
					"lbVIP":   "",
				},
			},
			confv1beta1.Product{
				Name:    "cert-manager",
				Version: "v1.11.0",
				Block:   true,
			},
			confv1beta1.Product{
				Name:    "kserve",
				Version: "v0.11.2",
			},
			confv1beta1.Product{
				Name:    "priorityclass",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "label-studio-depends",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "cube-studio-depends",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "minio",
				Version: "2023-04-20",
			},
			confv1beta1.Product{
				Name:    "postgres",
				Version: "16",
			},
			confv1beta1.Product{
				Name:    "mysql",
				Version: "katib-8.0.29",
			},
			confv1beta1.Product{
				Name:    "katib",
				Version: "v0.15.0",
			},
			confv1beta1.Product{
				Name:    "argo-workflow",
				Version: "v3.4.3",
			},
			confv1beta1.Product{
				Name:    "volcano",
				Version: "release-1.7-bcc",
				Block:   false,
			},
			confv1beta1.Product{
				Name:    "bocoperator",
				Version: "latest",
				Block:   true,
				Param: map[string]string{
					"bocVersion": "v3.7",
					"product":    "aios",
					"isLocalDB":  "true",
					"dbHost":     yumRepo.Ip,
					"dbPort":     "3306",
					"dbUser":     "root",
					"dbPassword": "123$abc",
					"isDaMeng":   "false",
					"nfsServer":  yumRepo.Ip,
				},
			},
			confv1beta1.Product{
				Name:    "cluster-api",
				Version: "v1.4.3",
				Block:   true,
				Param: map[string]string{
					"manage": "true",
				},
			},
		)
	case "bmp2.2-portal":
		cfg.Cluster.KubernetesVersion = "v1.23.17"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh,kernel.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "redis",
				Version: "6.2.12",
				Block:   false,
			},
			confv1beta1.Product{
				Name:    "bocoperator",
				Version: "v1.0.0",
				Block:   true,
				Param: map[string]string{
					"bocVersion":     "v3.7",
					"product":        "aios",
					"isLocalDB":      "true",
					"dbHost":         yumRepo.Ip,
					"dbPort":         "3306",
					"dbUser":         "root",
					"dbPassword":     "123$abc",
					"isDaMeng":       "false",
					"nfsServer":      yumRepo.Ip,
					"productVersion": "v2.2",
					"replicas":       "1",
				},
			},
			confv1beta1.Product{
				Name:    "cluster-api",
				Version: "v1.4.3",
				Block:   true,
				Param: map[string]string{
					"manage": "true",
				},
			},
		)
	case "bmp2.2-business":
		cfg.Cluster.KubernetesVersion = "v1.23.17"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh,kernel.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "kube-gpu",
				Version: "1.1.0",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "kubewebshell",
				Version: "0.1.8",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "beyondELB",
				Version: "v2.1.5",
				Block:   false,
				Param: map[string]string{
					"lbNodes": "ip例10.10.20.20",
					"lbVIP":   "",
				},
			},
			confv1beta1.Product{
				Name:    "cert-manager",
				Version: "v1.11.0",
				Block:   true,
			},
			confv1beta1.Product{
				Name:    "kserve",
				Version: "v0.11.2",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "priorityclass",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "label-studio-depends",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "cube-studio-depends",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "minio",
				Version: "2023-04-20",
			},
			confv1beta1.Product{
				Name:    "postgres",
				Version: "16",
			},
			confv1beta1.Product{
				Name:    "mysql",
				Version: "katib-8.0.29",
			},
			confv1beta1.Product{
				Name:    "katib",
				Version: "v0.15.0",
			},
			confv1beta1.Product{
				Name:    "argo-workflow",
				Version: "v3.4.3",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "volcano",
				Version: "release-1.7-bcc",
				Block:   false,
				Param: map[string]string{
					"replicas": "1",
				},
			},
		)
	case "bmp2.2-allinone":
		cfg.Cluster.KubernetesVersion = "v1.23.17"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh,kernel.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "redis",
				Version: "6.2.12",
				Block:   false,
			},
			confv1beta1.Product{
				Name:    "kube-gpu",
				Version: "1.1.0",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "kubewebshell",
				Version: "0.1.8",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "beyondELB",
				Version: "v2.1.5",
				Block:   false,
				Param: map[string]string{
					"lbNodes": "ip例10.10.20.20",
					"lbVIP":   "",
				},
			},
			confv1beta1.Product{
				Name:    "cert-manager",
				Version: "v1.11.0",
				Block:   true,
			},
			confv1beta1.Product{
				Name:    "kserve",
				Version: "v0.11.2",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "priorityclass",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "label-studio-depends",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "cube-studio-depends",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "minio",
				Version: "2023-04-20",
			},
			confv1beta1.Product{
				Name:    "postgres",
				Version: "16",
			},
			confv1beta1.Product{
				Name:    "mysql",
				Version: "katib-8.0.29",
			},
			confv1beta1.Product{
				Name:    "katib",
				Version: "v0.15.0",
			},
			confv1beta1.Product{
				Name:    "argo-workflow",
				Version: "v3.4.3",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "volcano",
				Version: "release-1.7-bcc",
				Block:   false,
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "bocoperator",
				Version: "v1.0.0",
				Block:   true,
				Param: map[string]string{
					"bocVersion":     "v3.7",
					"product":        "aios",
					"isLocalDB":      "true",
					"dbHost":         yumRepo.Ip,
					"dbPort":         "3306",
					"dbUser":         "root",
					"dbPassword":     "123$abc",
					"isDaMeng":       "false",
					"nfsServer":      yumRepo.Ip,
					"productVersion": "v2.2",
					"replicas":       "1",
				},
			},
			confv1beta1.Product{
				Name:    "cluster-api",
				Version: "v1.4.3",
				Block:   true,
				Param: map[string]string{
					"manage": "true",
				},
			},
		)
	case "ace2.2-portal":
		cfg.Cluster.KubernetesVersion = "v1.23.17"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh,kernel.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "kubewebshell",
				Version: "0.1.8",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "kubectl",
				Version: "v1.25",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "bocoperator",
				Version: "v1.0.0",
				Block:   true,
				Param: map[string]string{
					"bocVersion":     "v3.7",
					"product":        "aios",
					"isLocalDB":      "true",
					"dbHost":         yumRepo.Ip,
					"dbPort":         "3306",
					"dbUser":         "root",
					"dbPassword":     "123$abc",
					"isDaMeng":       "false",
					"nfsServer":      yumRepo.Ip,
					"productVersion": "ace-v2.2",
					"replicas":       "1",
				},
			},
			confv1beta1.Product{
				Name:    "cluster-api",
				Version: "v1.4.3",
				Block:   true,
				Param: map[string]string{
					"manage": "true",
				},
			},
		)
	case "ace2.2-business":
		cfg.Cluster.KubernetesVersion = "v1.23.17"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh,kernel.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "kube-gpu",
				Version: "1.2.0",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "kubewebshell",
				Version: "0.1.8",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "kubectl",
				Version: "v1.25",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "beyondELB",
				Version: "v2.1.5",
				Block:   false,
				Param: map[string]string{
					"lbNodes": "ip例10.10.20.20",
					"lbVIP":   "",
				},
			},
			confv1beta1.Product{
				Name:    "cert-manager",
				Version: "v1.11.0",
				Block:   true,
			},
			confv1beta1.Product{
				Name:    "volcano",
				Version: "release-1.7-bcc",
				Block:   false,
				Param: map[string]string{
					"replicas": "1",
				},
			},
		)
	case "ace2.2-allinone":
		cfg.Cluster.KubernetesVersion = "v1.23.17"
		cfg.CustomExtra["envExtraExecScripts"] = "update-runc.sh,nfs-mount.sh,kernel.sh"
		cfg.Cluster.Kubelet.ExtraVolumes = append(cfg.Cluster.Kubelet.ExtraVolumes, confv1beta1.HostPathMount{
			Name:      "bcc-storage2",
			HostPath:  "/opt/bcc/storage2",
			MountPath: "/opt/bcc/storage2",
		},
		)
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "kube-gpu",
				Version: "1.2.0",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "kubewebshell",
				Version: "0.1.8",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "kubectl",
				Version: "v1.25",
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "beyondELB",
				Version: "v2.1.5",
				Block:   false,
				Param: map[string]string{
					"lbNodes": "ip例10.10.20.20",
					"lbVIP":   "",
				},
			},
			confv1beta1.Product{
				Name:    "cert-manager",
				Version: "v1.11.0",
				Block:   true,
			},
			confv1beta1.Product{
				Name:    "priorityclass",
				Version: "latest",
			},
			confv1beta1.Product{
				Name:    "volcano",
				Version: "release-1.7-bcc",
				Block:   false,
				Param: map[string]string{
					"replicas": "1",
				},
			},
			confv1beta1.Product{
				Name:    "bocoperator",
				Version: "v1.0.0",
				Block:   true,
				Param: map[string]string{
					"bocVersion":     "v3.7",
					"product":        "aios",
					"isLocalDB":      "true",
					"dbHost":         yumRepo.Ip,
					"dbPort":         "3306",
					"dbUser":         "root",
					"dbPassword":     "123$abc",
					"isDaMeng":       "false",
					"nfsServer":      yumRepo.Ip,
					"productVersion": "ace-v2.2",
					"replicas":       "1",
				},
			},
			confv1beta1.Product{
				Name:    "cluster-api",
				Version: "v1.4.3",
				Block:   true,
				Param: map[string]string{
					"manage": "true",
				},
			},
		)
	default:
		log.BKEFormat(log.WARN, fmt.Sprintf("The product %s is not supported", op.Product))
	}
	return cfg
}

func (op *Options) EncryptFile() error {
	conf := &configv1beta1.BKECluster{}
	yamlFile, err := os.ReadFile(op.File)
	if err != nil {
		return err
	}
	err = yaml2.Unmarshal(yamlFile, conf)
	if err != nil {
		return err
	}
	if conf.Spec.ClusterConfig == nil {
		return errors.New("The cluster configuration is empty. ")
	}

	newNodes := []confv1beta1.Node{}
	for _, node := range conf.Spec.ClusterConfig.Nodes {
		tmpNode := node
		_, err = security.AesDecrypt(node.Password)
		if err == nil {
			newNodes = append(newNodes, tmpNode)
			continue
		}
		p, err := security.AesEncrypt(node.Password)
		if err != nil {
			return err
		}
		tmpNode.Password = p
		newNodes = append(newNodes, tmpNode)
	}

	conf.Spec.ClusterConfig.Nodes = newNodes

	by, err := yaml2.Marshal(conf)
	if err != nil {
		return err
	}
	pwd, _ := os.Getwd()
	bkefile := filepath.Join(pwd, conf.Name+"-encrypt.yaml")
	err = os.WriteFile(bkefile, by, 0644)
	if err != nil {
		return err
	}
	log.BKEFormat(log.INFO, fmt.Sprintf("Encryption is complete, %s file in the current directory", conf.Name+"-encrypt.yaml"))
	return nil
}

func (op *Options) DecryptFile() error {
	conf := &configv1beta1.BKECluster{}
	yamlFile, err := os.ReadFile(op.File)
	if err != nil {
		return err
	}
	err = yaml2.Unmarshal(yamlFile, conf)
	if err != nil {
		return err
	}
	if conf.Spec.ClusterConfig == nil {
		return errors.New("The cluster configuration is empty. ")
	}

	newNodes := []confv1beta1.Node{}
	for _, node := range conf.Spec.ClusterConfig.Nodes {
		tmpNode := node
		p, err := security.AesDecrypt(node.Password)
		if err != nil {
			newNodes = append(newNodes, tmpNode)
			continue
		}
		tmpNode.Password = p
		newNodes = append(newNodes, tmpNode)
	}

	conf.Spec.ClusterConfig.Nodes = newNodes

	by, err := yaml2.Marshal(conf)
	if err != nil {
		return err
	}
	pwd, _ := os.Getwd()
	bkefile := filepath.Join(pwd, conf.Name+"-decrypt.yaml")
	err = os.WriteFile(bkefile, by, 0644)
	if err != nil {
		return err
	}
	log.BKEFormat(log.INFO, fmt.Sprintf("Decryption is complete, %s file in the current directory", conf.Name+"-decrypt.yaml"))
	return nil
}

func (op *Options) EncryptString() error {
	for _, arg := range op.Args {
		p, err := security.AesEncrypt(arg)
		if err != nil {
			return err
		}
		fmt.Println(p)
	}
	return nil
}

func (op *Options) DecryptString() error {
	for _, arg := range op.Args {
		p, err := security.AesDecrypt(arg)
		if err != nil {
			return err
		}
		fmt.Println(p)
	}
	return nil
}

func master1(directory string, cluster configv1beta1.BKECluster, cfg *confv1beta1.BKEConfig) {
	cfg1 := cfg.DeepCopy()
	cfg1.Nodes = []confv1beta1.Node{
		{
			Hostname: "master-1",
			IP:       "89.0.142.86",
			Username: "root",
			Password: "123456",
			Port:     "22",
			Role: []string{
				"master/node",
				"etcd",
			},
		},
	}

	cluster.Spec.ClusterConfig = cfg1
	b, err := yaml2.Marshal(cluster)
	if err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		return
	}

	err = os.WriteFile(path.Join(directory, "1master.yaml"), b, 0644)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to write the configuration file. Procedure %v", err))
		return
	}
}

func master1node1(directory string, cluster configv1beta1.BKECluster, cfg *confv1beta1.BKEConfig) {
	cfg1 := cfg.DeepCopy()
	cfg1.Nodes = []confv1beta1.Node{
		{
			Hostname: "master-1",
			IP:       "89.0.142.86",
			Username: "root",
			Password: "123456",
			Port:     "22",
			Role: []string{
				"master/node",
				"etcd",
			},
		},
		{
			Hostname: "node-1",
			IP:       "89.0.142.88",
			Username: "root",
			Password: "123456",
			Port:     "22",
			Role: []string{
				"node",
			},
		},
	}

	cluster.Spec.ClusterConfig = cfg1
	b, err := yaml2.Marshal(cluster)
	if err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		return
	}

	err = os.WriteFile(path.Join(directory, "1master1node.yaml"), b, 0644)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to write the configuration file. Procedure %v", err))
		return
	}
}

func master3(directory string, cluster configv1beta1.BKECluster, cfg *confv1beta1.BKEConfig) {
	cfg1 := cfg.DeepCopy()
	cfg1.Nodes = []confv1beta1.Node{
		{
			Hostname: "master-1",
			IP:       "89.0.142.86",
			Username: "root",
			Password: "123456",
			Port:     "22",
			Role: []string{
				"master/node",
				"etcd",
			},
		},
		{
			Hostname: "master-2",
			IP:       "89.0.142.88",
			Username: "root",
			Password: "123456",
			Port:     "22",
			Role: []string{
				"master/node",
				"etcd",
			},
		},
		{
			Hostname: "master-3",
			IP:       "89.0.142.89",
			Username: "root",
			Password: "123456",
			Port:     "22",
			Role: []string{
				"master/node",
				"etcd",
			},
		},
	}

	cluster.Spec.ControlPlaneEndpoint = confv1beta1.APIEndpoint{
		Host: "0.0.0.0(vip)",
		Port: 36443,
	}

	cluster.Spec.ClusterConfig = cfg1
	b, err := yaml2.Marshal(cluster)
	if err != nil {
		log.BKEFormat(log.ERROR, err.Error())
		return
	}

	err = os.WriteFile(path.Join(directory, "3master.yaml"), b, 0644)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to write the configuration file. Procedure %v", err))
		return
	}
}
