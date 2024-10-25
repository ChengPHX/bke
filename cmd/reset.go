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

package cmd

import (
	"bocloud.com/bke/bkeadm/pkg/reset"
	"bocloud.com/bke/bkeadm/utils"
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"strings"
)

var resetOption reset.Options

// resetCmd represents the reset command
var resetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Remove the local Kubernetes cluster",
	Long:  `Clean up the boot node service and restore the node to the bare state.`,
	Example: `
# Delete the local kubernetes service
bke reset
# Clear the boot node service and mount directory
bke reset --mount
# Empty the node container and runtime
bke reset --all
# Clear node services and remove decompressed data
bke reset --all --mount
`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if resetOption.All && !confirm {
			con := ""
			fmt.Println("This instruction deletes the contaienr service and the contaienr runtime, " +
				"returning it to an uninitialized state")
			for {
				fmt.Print("Confirm the parameters, press Y to continue N will exit. [Y/N]? ")
				_, _ = fmt.Scan(&con)
				if !utils.ContainsString([]string{"N", "Y"}, strings.ToUpper(con)) {
					continue
				}
				break
			}
			if strings.ToUpper(con) == "N" {
				os.Exit(0)
			}
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		resetOption.Options = options
		resetOption.Args = args
		resetOption.Reset()
	},
}

func init() {
	rootCmd.AddCommand(resetCmd)

	// Here you will define your flags and configuration settings.
	resetCmd.Flags().BoolVar(&resetOption.All, "all", false, "Restore node")
	resetCmd.Flags().BoolVar(&resetOption.Mount, "mount", false, "remove decompress directories and services")
	resetCmd.Flags().BoolVar(&confirm, "confirm", false, "Skip deleting all confirmations")
}
