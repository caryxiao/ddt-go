/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"errors"
	"os"

	"github.com/caryxiao/ddt-go/internal/wire"
	"github.com/spf13/cobra"
)

// preBatchTaskCmd represents the preBatchTask command
var preBatchTaskCmd = &cobra.Command{
	Use:   "preBatchTask",
	Short: "预处理生成批量任务",
	Long: `预处理生成批量任务命令用于为指定网络预处理批量数据并生成同步任务。

该命令会执行以下操作：
1. 预处理批量数据到最新状态
2. 执行区块链数据同步

使用示例：
  ddt-go preBatchTask --networkID=1`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, _ := cmd.Flags().GetString("config")

		// 检查配置文件是否存在
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			cmd.PrintErrf("配置文件不存在: %s\n", configPath)
			return err
		}

		networkID, _ := cmd.Flags().GetInt64("networkID")
		if networkID == 0 {
			cmd.PrintErrf("networkID 不能为0\n")
			return errors.New("networkID 不能为0")
		}

		// 构建应用容器
		container, cleanup, err := wire.BuildApplicationContainer(configPath)
		if err != nil {
			cmd.PrintErrf("初始化应用容器失败: %v\n", err)
			return err
		}
		defer cleanup()

		// 打印启动信息
		container.Logger.Infof("=== DDT-GO 应用启动 ===")
		container.Logger.Infof("配置文件: %s", configPath)
		container.Logger.Infof("数据库连接: 已建立")

		ctx := context.Background()

		err = container.BlockChainSyncService.PreBatchDataToLatest(ctx, networkID)
		if err != nil {
			cmd.PrintErrf("预处理批量数据失败: %v\n", err)
			return err
		}

		err = container.BlockChainSyncService.Sync(ctx, networkID)
		if err != nil {
			cmd.PrintErrf("同步日志失败: %v\n", err)
			return err
		}
		container.Logger.Infof("同步日志完成")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(preBatchTaskCmd)
	flags := preBatchTaskCmd.Flags()
	flags.Int64("networkID", 0, "network id")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// syncLogCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// syncLogCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
