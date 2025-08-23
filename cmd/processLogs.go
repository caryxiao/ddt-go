package cmd

import (
	"context"
	"fmt"

	"github.com/caryxiao/ddt-go/internal/wire"
	"github.com/spf13/cobra"
)

// processLogsCmd 日志处理命令
var processLogsCmd = &cobra.Command{
	Use:   "processLogs",
	Short: "处理网络的日志解析",
	Long:  `根据批处理数据和log_parsing_config配置，处理区块链日志并解析事件`,
	RunE:  runProcessLogs,
}

var (
	processLogsNetworkID  int64
	processLogsMaxBatches int
)

func init() {
	rootCmd.AddCommand(processLogsCmd)
	processLogsCmd.Flags().Int64Var(&processLogsNetworkID, "networkID", 0, "网络ID")
	processLogsCmd.Flags().IntVar(&processLogsMaxBatches, "maxBatches", 10, "最大处理批次数量")
	processLogsCmd.MarkFlagRequired("networkID")
}

func runProcessLogs(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	configPath, _ := cmd.Flags().GetString("config")

	// 初始化应用容器
	container, cleanup, err := wire.BuildApplicationContainer(configPath)
	if err != nil {
		cmd.PrintErrf("初始化应用失败: %v\n", err)
		return err
	}
	defer cleanup()

	// 设置日志级别
	container.Logger.Infof("=== DDT-GO 日志处理 ===")
	container.Logger.Infof("配置文件: %s", configPath)
	container.Logger.Infof("数据库连接: 已建立")
	container.Logger.Infof("网络ID: %d", processLogsNetworkID)
	container.Logger.Infof("最大批次数量: %d", processLogsMaxBatches)

	// 检查网络是否存在
	network, err := container.NetworkRepository.GetByID(uint(processLogsNetworkID))
	if err != nil {
		container.Logger.Errorf("获取网络 %d 失败: %v", processLogsNetworkID, err)
		return err
	}

	container.Logger.Infof("网络信息: %s (链ID: %s)", network.Name, network.NativeChainID)

	// 检查是否有待处理的批次
	progress, err := container.BlockChainSyncService.GetSyncProgress(ctx, processLogsNetworkID)
	if err != nil {
		container.Logger.Errorf("获取同步进度失败: %v", err)
		return err
	}

	container.Logger.Infof("同步进度: 总计 %d 批次, 待处理 %d 批次, 已完成 %d 批次, 进度 %.2f%%",
		progress.TotalBatches, progress.PendingBatches, progress.CompletedBatches, progress.ProgressPercent)

	if progress.PendingBatches == 0 {
		container.Logger.Infof("没有待处理的批次")
		return nil
	}

	// 处理日志
	container.Logger.Infof("开始处理日志...")

	err = container.BlockChainSyncService.ProcessLogs(ctx, processLogsNetworkID, processLogsMaxBatches)
	if err != nil {
		container.Logger.Errorf("处理日志失败: %v", err)
		return err
	}

	// 获取更新后的进度
	newProgress, err := container.BlockChainSyncService.GetSyncProgress(ctx, processLogsNetworkID)
	if err != nil {
		container.Logger.Warnf("获取更新后的同步进度失败: %v", err)
	} else {
		container.Logger.Infof("处理完成后进度: 总计 %d 批次, 待处理 %d 批次, 已完成 %d 批次, 进度 %.2f%%",
			newProgress.TotalBatches, newProgress.PendingBatches, newProgress.CompletedBatches, newProgress.ProgressPercent)
	}

	container.Logger.Infof("日志处理完成")
	fmt.Printf("DDT-GO used config file: %s\n", configPath)
	return nil
}
