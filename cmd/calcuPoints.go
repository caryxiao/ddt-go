/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"os"

	"github.com/caryxiao/ddt-go/internal/wire"
	"github.com/spf13/cobra"
)

// calcuPointsCmd represents the calcuPoints command
var calcuPointsCmd = &cobra.Command{
	Use:   "calcuPoints",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: runCalcuPoints,
}

func init() {
	rootCmd.AddCommand(calcuPointsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// calcuPointsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// calcuPointsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func runCalcuPoints(cmd *cobra.Command, args []string) error {
	configPath, _ := cmd.Flags().GetString("config")
	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		cmd.PrintErrf("配置文件不存在: %s\n", configPath)
		return err
	}

	// 构建应用容器
	container, cleanup, err := wire.BuildApplicationContainer(configPath)
	if err != nil {
		cmd.PrintErrf("初始化应用容器失败: %v\n", err)
		return err
	}
	defer cleanup()

	// 从容器中获取服务
	calculationPointsService := container.CalculationPointsService
	if calculationPointsService == nil {
		cmd.PrintErrf("获取计算积分服务失败\n")
		return errors.New("获取计算积分服务失败")
	}

	// 调用服务开始计算积分
	err = calculationPointsService.Start()
	if err != nil {
		cmd.PrintErrf("计算积分失败: %v\n", err)
		return err
	}

	// 打印结果
	cmd.Printf("积分计算完成\n")

	return nil
}
