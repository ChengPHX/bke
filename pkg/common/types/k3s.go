package types

// K3sRestartConfig 包含重启 K3s 所需的所有配置参数
type K3sRestartConfig struct {
	OtherRepo      string
	OtherRepoIp    string
	HostIP         string
	ImageRepo      string
	ImageRepoPort  string
	KubernetesPort string
}
