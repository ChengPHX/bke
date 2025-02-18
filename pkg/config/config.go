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

	"gitee.com/openfuyao/bkeadm/pkg/root"
	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/log"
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
			},
		},
	}
	// boc custom configuration
	cfg.Cluster.KubernetesVersion = "v1.28.8"
	cfg.Cluster.ContainerRuntime = confv1beta1.ContainerRuntime{
		CRI:     "containerd",
		Runtime: "runc",
		Param: map[string]string{
			"data-root": "/var/lib/containerd",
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
			Name:    "kubeproxy",
			Version: "v1.28.8",
			Param: map[string]string{
				"clusterNetworkMode": "calico",
			},
		},
		{
			Name:    "calico",
			Version: "v3.27.3",
			Param: map[string]string{
				"calicoMode":            "vxlan",
				"ipAutoDetectionMethod": "skip-interface=nerdctl*",
			},
		},
		{
			Name:    "coredns",
			Version: "v1.10.1",
		},
	}

	switch op.Product {
	case "fuyao-portal":
		cfg.Cluster.KubernetesVersion = "v1.28.8"
		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "openfuyao-system-controller",
				Version: "latest",
				Param: map[string]string{
					"helmRepo": "https://harbor.openfuyao.com/chartrepo/openfuyao",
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
	case "fuyao-business":
		cfg.Cluster.KubernetesVersion = "v1.28.8"
	case "fuyao-allinone":
		cfg.Cluster.KubernetesVersion = "v1.28.8"

		cfg.Addons = append(cfg.Addons,
			confv1beta1.Product{
				Name:    "openfuyao-system-controller",
				Version: "latest",
				Param: map[string]string{
					"helmRepo": "https://harbor.openfuyao.com/chartrepo/openfuyao",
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
