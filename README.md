# bkeadm

#### 该项目的在线文档
[bkeadm 项目在线文档](http://10.20.9.64:8080/)

#### 项目简介

bkeadm 是一款基于 Kubernetes 的容器编排工具，旨在为用户提供便捷、高效的容器编排和应用部署能力。

#### 初始化引导节点

- 该功能将拉起一些需要的镜像仓库、chart仓库、NFS服务端、HTTP服务
- 一个轻量级的kubernetes，安装了cluster-api，用以部署管理/业务集群

```shell
bke init -h
```

- 在线部署

```shell
bke init --otherRepo xx
```

#### 构建部署包

- 收集镜像、rpm包等，构建一个部署包
- 将该部署包放置到现场解压后，实现离线部署

```shell
bke build -h
```

#### 其他指令

- 操作镜像仓库的指令，镜像同步、制作多架构镜像等

```shell
bke registry -h
```