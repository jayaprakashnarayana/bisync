package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "bisync",
	Short: "BI-Sync: Agentic Cloud Migration & Optical Transfer Framework",
	Long: `BI-Sync is an enterprise zero-touch cloud migration tool. 
It autonomously interrogates on-prem environments, synthesizes Terraform, 
and executes Terabit-speed data transfers via DWDM Optical Hub bypasses and Swarm networking.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to BI-Sync.")
		fmt.Println("Use 'bisync discover' to scan your on-premise infrastructure.")
		fmt.Println("Use 'bisync migrate' to initiate Terraform generation and optical data transfer.")
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
