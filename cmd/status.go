package cmd

import (
	econd "bocloud.com/bke/bkeadm/pkg/executor/containerd"
	"bocloud.com/bke/bkeadm/pkg/global"
	"bocloud.com/bke/bkeadm/pkg/infrastructure"
	"bocloud.com/bke/bkeadm/utils"
	configinit "gitee.com/openfuyao/bkecommon/cluster/initialize"
	"gitee.com/openfuyao/bkecommon/ntp/sntp"
	"fmt"
	"github.com/liushuochen/gotable"
	"github.com/spf13/cobra"
)

/*
Copyright © 2022 NAME HERE <EMAIL ADDRESS>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// statusCmd Displays the status of the local service started by bke.
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Displays the status of the local service started by bke.",
	Long:  `Displays the status of the local service started by bke.`,
	Example: `
# Displays the status of the local service started by bke.
bke status
`,
	Run: func(cmd *cobra.Command, args []string) {
		display()
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func display() {
	table, err := gotable.Create("server", "name", "default", "status", "mount")
	if err != nil {
		fmt.Println("Create table failed: ", err.Error())
		return
	}

	containerServers := [][]string{
		{"container", utils.LocalKubernetesName, fmt.Sprintf("tcp://0.0.0.0:%s", utils.DefaultKubernetesPort), "notCreated", ""},
		{"container", utils.LocalImageRegistryName, fmt.Sprintf("tcp://0.0.0.0:%s", configinit.DefaultImageRepoPort), "notCreated", fmt.Sprintf("%s/%s", global.Workspace, utils.ImageDataDirectory)},
		{"container", utils.LocalYumRegistryName, fmt.Sprintf("tcp://0.0.0.0:%s", configinit.DefaultYumRepoPort), "notCreated", fmt.Sprintf("%s/%s", global.Workspace, utils.SourceDataDirectory)},
		{"container", utils.LocalChartRegistryName, fmt.Sprintf("tcp://0.0.0.0:%s", utils.DefaultChartRegistryPort), "notCreated", fmt.Sprintf("%s/%s", global.Workspace, utils.ChartDataDirectory)},
		{"container", utils.LocalNFSRegistryName, fmt.Sprintf("tcp://0.0.0.0:2049"), "notCreated", fmt.Sprintf("%s/%s", global.Workspace, utils.NFSDataDirectory)},
	}
	procServers := [][]string{
		{"proc", "ntpserver", fmt.Sprintf("udp://0.0.0.0:%d", utils.DefaultNTPServerPort), "notCreated", ""},
	}

	if infrastructure.IsDocker() {
		for _, server := range containerServers {
			newServer := server
			if info, ok := global.Docker.ContainerExists(server[1]); ok {
				newServer[0] = "docker"
				newServer[3] = info.State.Status
			}
			err = table.AddRow(newServer)
			if err != nil {
				fmt.Println(fmt.Sprintf("table add row failed %s", err.Error()))
				return
			}
		}
	}

	if infrastructure.IsContainerd() {
		for _, server := range containerServers {
			newServer := server
			newServer[0] = "containerd"
			newServer[3] = "notCreated"
			if info, err := econd.ContainerInspect(server[1]); err == nil && len(info.Id) > 0 {
				newServer[3] = info.State.Status
			}
			err = table.AddRow(newServer)
			if err != nil {
				fmt.Println(fmt.Sprintf("table add row failed %s", err.Error()))
				return
			}
		}
	}

	for _, server := range procServers {
		newServer := server
		if server[1] == "ntpserver" {
			_, err = sntp.Client(fmt.Sprintf("127.0.0.1:%d", utils.DefaultNTPServerPort))
			if err == nil {
				newServer[3] = "running"
			}
			if utils.Exists("/etc/systemd/system/ntpserver.service") {
				newServer[0] = "systemd"
			}
			err = table.AddRow(newServer)
			if err != nil {
				fmt.Println(fmt.Sprintf("table add row failed %s", err.Error()))
				return
			}
		}
	}
	fmt.Println(table)
}
