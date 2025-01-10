# 介绍

bkeadm是一款基于Kubernetes的容器编排工具，旨在为用户提供便捷、高效的容器编排和应用部署能力。

## 安装集群

1. 下载并自动安装bkeadm

    ```shell
    curl -sfL https://openfuyao.obs.cn-north-4.myhuaweicloud.com/openFuyao/bkeadm/releases/download/latest/download.sh | bash
    ```

2. 初始化引导节点

    - 该功能将拉起镜像仓库、chart仓库、NFS服务端、HTTP服务、repo仓库，并安装k3s集群，在k3s集群内部署cluster-api与cluster-api-provider-bke

    ```shell
    bke init --otherRepo harbor.openfuyao.com/openfuyao/bke-init-artifacts:v0.0.1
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
      username: root      # 修改项
    ```

    - 安装集群

    ```shell
    bke cluster create -f 1mater.yaml
    ```

## 构建部署包

- 收集镜像、rpm包等，构建一个部署包
- 将该部署包放置到现场解压后，实现离线部署，命令参考如下：

    ```shell
    bke build -h
    ```

## 其他指令

- 操作镜像仓库的指令，镜像同步、制作多架构镜像等，命令参考如下：

    ```shell
    bke registry -h
    ```
