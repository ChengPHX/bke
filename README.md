# 介绍

bkeadm是一款基于Kubernetes的容器编排工具，旨在为用户提供便捷、高效的容器编排和应用部署能力。

## 安装集群

### 在线安装

1. 下载并自动安装bkeadm

    ```shell
    curl -sfL https://openfuyao.obs.cn-north-4.myhuaweicloud.com/openFuyao/bkeadm/releases/download/latest/download.sh | bash
    ```

2. 初始化引导节点

    - 该功能将拉起镜像仓库、chart仓库、NFS服务端、HTTP服务、repo仓库，并安装k3s集群，在k3s集群内部署cluster-api与cluster-api-provider-bke

    ```shell
    bke init --otherRepo harbor.openfuyao.com/openfuyao/bke-online-installed:v0.0.4
    ```

3. 在线部署

    - 修改集群配置文件

    ```shell
    vi /bke/cluster/1master.yaml
    ```

    - 修改项如下：

    ```yaml
    nodes:
    - hostname: master-1  # 修改项
      ip: 89.0.142.86     # 修改项
      password: "123456"  # 修改项
      port: "22"          # 修改项
      role:
      - master/node
      - etcd
      username: root
    ```

    - 安装集群

    ```shell
    bke cluster create -f 1mater.yaml
    ```

### 离线安装

1. 构建离线安装部署包，参考构建部署包

2. 将部署包复制到离线环境引导节点

3. 解压部署包到根目录

    ```shell
    rm -rf /bke && tar zxvf <部署包名字 eg: bke.tar.gz> -C /
    ```

    > 要求解压后根目录存储空间大于29GB，否则不能初始化成功

4. 关闭引导节点防火墙

    ```shell
    systemctl stop firewalld && systemctl disable firewalld
    ```

5. 修改bke安装工具名字并初始化引导节点

    - 要求引导节点干净，未提前安装docker、containerd等组件

    ```shell
    # 修改安装工具名字
    ARCH=$(uname -m)
    case $ARCH in
    x86_64) ARCH="amd64";;
    aarch64) ARCH="arm64";;
    esac
    mv /usr/bin/bkeadm_linux_$ARCH /usr/bin/bke
   
    # 初始化引导节点
    bke init 
    ```

6. 修改修改集群配置文件

    ```shell
    vi /bke/cluster/1master.yaml
    ```

    - 修改项如下：

    ```yaml
   ...
    addons:
    - name: kubeproxy
      param:
        clusterNetworkMode: calico
      version: v1.28.8
    - name: calico
      param:
        calicoMode: vxlan
        ipAutoDetectionMethod: skip-interface=nerdctl*
      version: v3.25.0
    - name: coredns
      version: v1.10.1
    - name: openfuyao-system-controller
      param:
        helmRepo: https://harbor.openfuyao.com/chartrepo/openfuyao  # 修改项，修改为 http://init节点ip:38080
      version: latest
   ...
    nodes:
    - hostname: master-1  # 修改项
      ip: 89.0.142.86     # 修改项
      password: "123456"  # 修改项
      port: "22"          # 修改项
      role:
      - master/node
      - etcd
      username: root
   ...
    ```

7. 离线安装集群

    ```shell
    bke cluster create -f 1mater.yaml
    ```

## 构建部署包

- 要求构建机器已安装tar、pigz工具与bkeadm   
- 要求构建在线部署依赖环境提前安装好docker与buildx，可参考[docker官方文档](https://docs.docker.com/engine/install/)安装  
- 要求构建离线部署制品环境提前安装好docker  
- 完成docker安装后需要在docker配置文件中增加如下配置：
    - 编辑`/etc/docker/daemon.json`

    ```shell
    "insecure-registries": [
    "deploy.bocloud.k8s:40443",
    "0.0.0.0/0"
    ],
    ```

    - 修改后配置文件示例如下：

    ```shell
    {
    "insecure-registries": [
      "deploy.bocloud.k8s:40443",
      "0.0.0.0/0"
    ],
    "registry-mirrors": ["https://dockerhub.icu"]
    }
    ```

    - 修改后重启docker

    ```shell
    systemctl restart docker
    ```

### 构建在线部署依赖

- 收集二进制文件、rpm包、chart包等最后生成一个镜像

   ```shell
   rm -rf /bke && bke build online-image -f online-artifacts.yaml --arch amd64,arm64 -t harbor.openfuyao.com/openfuyao/bke-online-installed:latest
   ```

### 构建离线部署制品

- 收集二进制文件、rpm包、chart包等最后生成一个压缩包，offline-artifacts.yaml请使用[assets文件夹下offline-artifacts.yaml文件](./assets/offline-artifacts.yaml)

    ```shell
    rm -rf /bke && bke build -f offline-artifacts.yaml -t bke.tar.gz
    ```

## 其他指令

- 镜像同步命令参考如下：

    ```shell
    bke registry sync --dest-tls-verify --src-tls-verify  --multi-arch --source  deploy.bocloud.k8s:40443/openfuyao/cluster-api-provider-bke:latest    --target deploy.bocloud.k8s:40443/kubernetes/cluster-api-provider-bke:latest
    ```

## 许可证

- 本项目基于木兰宽松许可证（MulanPSL2），详见 [LICENSE](LICENSE)。
- 本项目部分代码基于 Apache License 2.0 许可，具体包括以下文件/模块：
  - `utils\tar.go` 代码基于 Apache License 2.0 授权。
  - `pkg\registry\download.go` 代码基于 Apache License 2.0 授权。

  上述文件遵循 [Apache License 2.0](http://www.apache.org/licenses/LICENSE-2.0) 许可协议。相关版权和许可声明已保留在对应文件头部。
- 本项目部分代码基于 MIT 许可，具体包括以下文件/模块：
  - `utils\xdaemon\xdaemon.go` 代码基于 MIT 授权。

  上述文件遵循 MIT 许可协议。相关版权和许可声明已保留在对应文件头部。
