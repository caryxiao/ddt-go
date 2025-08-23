/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/caryxiao/ddt-go/internal/config"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "DDT-GO",
	Short: "DDT-GO is a tool for managing DDT-GO",
	Long:  `DDT-GO is a tool for managing DDT-GO`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}

	fmt.Println("DDT-GO used config file: ", config.CfgFile)

}

func init() {
	// 获取环境变量
	env := os.Getenv("DDT_ENV")
	if env == "" {
		env = "development"
	}

	// 如果配置文件为空，则使用默认配置文件
	if config.CfgFile == "" {
		config.CfgFile = fmt.Sprintf("./configs/config.%s.toml", env)
	}

	if _, err := os.Stat(config.CfgFile); os.IsNotExist(err) {
		fmt.Printf("config file %s not found\n", config.CfgFile)
		os.Exit(1)
	}

	flags := rootCmd.PersistentFlags()
	flags.StringVarP(&config.CfgFile, "config", "c", config.CfgFile, "config file (default is $HOME/.ddt-go.yaml)")

}
