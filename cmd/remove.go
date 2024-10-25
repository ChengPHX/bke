package cmd

import (
	"bocloud.com/bke/bkeadm/pkg/server"
	"bocloud.com/bke/bkeadm/utils"
	"fmt"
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

// removeCmd Removing a specified Service
var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Removing dependent Services.",
	Long:  `Removing dependent Services.`,
	Example: `
# Removing dependent Services
bke remove chart
`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Run the `bke remove -h` command to view the supported services.")
	},
}

// imageServerRemoveCmd Remove the mirror repository service
var imageServerRemoveCmd = &cobra.Command{
	Use:   "image",
	Short: "Removing the Mirror Repository.",
	Long:  `Removing the Mirror Repository.`,
	Example: `
# Removing the Mirror Repository.
bke remove image
`,
	Run: func(cmd *cobra.Command, args []string) {
		name := utils.LocalImageRegistryName
		if len(args) > 0 {
			name = args[0]
		}
		err := server.RemoveImageRegistry(name)
		if err != nil {
			fmt.Println(err.Error())
		}
	},
}

// yumServerRemoveCmd Remove the yum repository service
var yumServerRemoveCmd = &cobra.Command{
	Use:   "yum",
	Short: "Removing the yum Repository.",
	Long:  `Removing the yum Repository.`,
	Example: `
# Removing the yum Repository.
bke remove yum
`,
	Run: func(cmd *cobra.Command, args []string) {
		name := utils.LocalYumRegistryName
		if len(args) > 0 {
			name = args[0]
		}
		err := server.RemoveYumRegistry(name)
		if err != nil {
			fmt.Println(err.Error())
		}
	},
}

// nfsServerRemoveCmd Remove the NFS warehouse service
var nfsServerRemoveCmd = &cobra.Command{
	Use:   "nfs",
	Short: "Removing the nfs Repository.",
	Long:  `Removing the nfs Repository.`,
	Example: `
# Removing the nfs Repository.
bke remove nfs
`,
	Run: func(cmd *cobra.Command, args []string) {
		name := utils.LocalNFSRegistryName
		if len(args) > 0 {
			name = args[0]
		}
		err := server.RemoveNFSServer(name)
		if err != nil {
			fmt.Println(err.Error())
		}
	},
}

// chartServerRemoveCmd Remove the Chart repository service
var chartServerRemoveCmd = &cobra.Command{
	Use:   "chart",
	Short: "Removing the chart Repository.",
	Long:  `Removing the chart Repository.`,
	Example: `
# Removing the chart Repository.
bke remove chart
`,
	Run: func(cmd *cobra.Command, args []string) {
		name := utils.LocalChartRegistryName
		if len(args) > 0 {
			name = args[0]
		}
		err := server.RemoveChartRegistry(name)
		if err != nil {
			fmt.Println(err.Error())
		}
	},
}

// ntpServerRemoveCmd Remove the NTP service
var ntpServerRemoveCmd = &cobra.Command{
	Use:   "ntpserver",
	Short: "Removing the ntp service.",
	Long:  `Removing the ntp service.`,
	Example: `
# Removing the ntp service.
bke remove ntpserver
`,
	Run: func(cmd *cobra.Command, args []string) {
		err := server.RemoveNTPServer()
		if err != nil {
			fmt.Println(err.Error())
		}
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
	removeCmd.AddCommand(imageServerRemoveCmd)
	removeCmd.AddCommand(yumServerRemoveCmd)
	removeCmd.AddCommand(nfsServerRemoveCmd)
	removeCmd.AddCommand(chartServerRemoveCmd)
	removeCmd.AddCommand(ntpServerRemoveCmd)
}
