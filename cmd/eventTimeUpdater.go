package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/caryxiao/ddt-go/internal/wire"
	"github.com/spf13/cobra"
)

// eventTimeUpdaterCmd represents the eventTimeUpdater command
var eventTimeUpdaterCmd = &cobra.Command{
	Use:   "event-time-updater",
	Short: "批量更新token_balance_ledger表的event_time字段",
	Long: `event-time-updater - Token Balance Ledger Event Time 批量更新工具

这是一个企业级的批量更新工具，用于高效地为token_balance_ledger表中的记录
批量查询并更新event_time字段。该工具采用以下优化策略：

🚀 性能优化:
  • 批量查询区块时间戳，减少RPC调用
  • 智能缓存机制，避免重复查询相同区块
  • 可配置的批处理大小和缓存大小
  • 异步处理，不阻塞主业务流程

💡 企业级特性:
  • 错误重试机制和容错处理
  • 详细的进度日志和统计信息
  • 可配置的超时时间
  • 内存使用优化和缓存清理`,
	RunE: runEventTimeUpdater,
}

var (
	networkID int64
	batchSize int
	maxCache  int
	timeout   time.Duration
)

func init() {
	rootCmd.AddCommand(eventTimeUpdaterCmd)

	// 添加命令行参数
	eventTimeUpdaterCmd.Flags().Int64VarP(&networkID, "network", "n", 1, "网络ID (必需)")
	eventTimeUpdaterCmd.Flags().IntVarP(&batchSize, "batch-size", "b", 1000, "批处理大小")
	eventTimeUpdaterCmd.Flags().IntVarP(&maxCache, "max-cache", "m", 10000, "最大缓存大小")
	eventTimeUpdaterCmd.Flags().DurationVarP(&timeout, "timeout", "t", 10*time.Minute, "超时时间")

	// 标记必需参数
	eventTimeUpdaterCmd.MarkFlagRequired("network")
}

func runEventTimeUpdater(cmd *cobra.Command, args []string) error {
	configPath, _ := cmd.Flags().GetString("config")

	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		cmd.PrintErrf("配置文件不存在: %s\n", configPath)
		return err
	}

	// 验证网络ID
	if networkID <= 0 {
		cmd.PrintErrf("无效的网络ID: %d\n", networkID)
		return errors.New("无效的网络ID")
	}

	// 构建应用容器
	container, cleanup, err := wire.BuildApplicationContainer(configPath)
	if err != nil {
		cmd.PrintErrf("初始化应用容器失败: %v\n", err)
		return err
	}
	defer cleanup()

	// 打印启动信息
	container.Logger.Infof("=== DDT-GO Event Time 批量更新 ===")
	container.Logger.Infof("配置文件: %s", configPath)
	container.Logger.Infof("数据库连接: 已建立")
	container.Logger.Infof("网络ID: %d", networkID)
	container.Logger.Infof("批处理大小: %d", batchSize)
	container.Logger.Infof("最大缓存大小: %d", maxCache)
	container.Logger.Infof("超时时间: %v", timeout)

	// 创建上下文
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 执行批量更新
	container.Logger.Infof("开始为网络 %d 执行event_time批量更新...", networkID)
	start := time.Now()

	err = container.EventTimeBatchService.ProcessEventTimeUpdates(ctx, networkID)
	if err != nil {
		container.Logger.Errorf("批量更新失败: %v", err)
		return err
	}

	duration := time.Since(start)
	container.Logger.Infof("批量更新完成，耗时: %v", duration)

	fmt.Println("\n✅ event_time批量更新成功完成!")
	fmt.Printf("⏱️  总耗时: %v\n", duration)
	fmt.Printf("🌐 网络ID: %d\n", networkID)
	fmt.Printf("📦 批处理大小: %d\n", batchSize)
	fmt.Printf("💾 最大缓存: %d\n", maxCache)

	return nil
}