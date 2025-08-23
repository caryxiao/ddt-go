package cmd

import (
	"context"
	"os"

	"github.com/caryxiao/ddt-go/internal/wire"
	"github.com/spf13/cobra"
)

// migrateCmd represents the migrate command
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "数据库迁移工具",
	Long:  `管理数据库迁移，支持向上迁移、回滚和查看状态等操作。`,
}

// migrateUpCmd represents the migrate up command
var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "执行数据库迁移",
	Long:  `执行数据库向上迁移，应用所有待执行的迁移文件。`,
	RunE: func(cmd *cobra.Command, args []string) error {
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

		container.Logger.Infof("=== 开始数据库迁移 ===")
		container.Logger.Infof("配置文件: %s", configPath)

		ctx := context.Background()

		// 执行golang-migrate迁移
		if err := container.Migrator.RunMigrations(ctx); err != nil {
			container.Logger.Errorf("迁移失败: %v", err)
			return err
		}

		container.Logger.Infof("=== 数据库迁移完成 ===")
		return nil
	},
}

// migrateDownCmd represents the migrate down command
var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "回滚数据库迁移",
	Long:  `回滚指定数量的数据库迁移。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, _ := cmd.Flags().GetString("config")
		steps, _ := cmd.Flags().GetInt("steps")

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

		container.Logger.Infof("=== 开始回滚数据库迁移 ===")
		container.Logger.Infof("配置文件: %s", configPath)
		container.Logger.Infof("回滚步数: %d", steps)

		ctx := context.Background()
		if err := container.Migrator.Rollback(ctx, steps); err != nil {
			container.Logger.Errorf("回滚失败: %v", err)
			return err
		}

		container.Logger.Infof("=== 数据库迁移回滚完成 ===")
		return nil
	},
}

// migrateStatusCmd represents the migrate status command
var migrateStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "查看迁移状态",
	Long:  `查看当前数据库迁移状态，显示已执行和待执行的迁移。`,
	RunE: func(cmd *cobra.Command, args []string) error {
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

		container.Logger.Infof("=== 数据库迁移状态 ===")
		container.Logger.Infof("配置文件: %s", configPath)

		// 获取当前版本信息
		version, dirty, err := container.Migrator.GetCurrentVersion()
		if err != nil {
			container.Logger.Errorf("获取迁移状态失败: %v", err)
			return err
		}

		if version == 0 {
			container.Logger.Infof("当前没有迁移历史")
		} else {
			status := "clean"
			if dirty {
				status = "dirty (需要修复)"
			}
			container.Logger.Infof("当前迁移版本: %d (%s)", version, status)
		}

		return nil
	},
}

// migrateVersionCmd 显示当前迁移版本
var migrateVersionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示当前迁移版本",
	Long:  `显示当前数据库迁移版本信息。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, _ := cmd.Flags().GetString("config")

		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			cmd.PrintErrf("配置文件不存在: %s\n", configPath)
			return err
		}

		container, cleanup, err := wire.BuildApplicationContainer(configPath)
		if err != nil {
			cmd.PrintErrf("初始化应用容器失败: %v\n", err)
			return err
		}
		defer cleanup()

		version, dirty, err := container.Migrator.GetCurrentVersion()
		if err != nil {
			container.Logger.Errorf("获取版本失败: %v", err)
			return err
		}

		if version == 0 {
			container.Logger.Infof("当前没有迁移历史")
		} else {
			status := "clean"
			if dirty {
				status = "dirty"
			}
			container.Logger.Infof("当前迁移版本: %d (%s)", version, status)
		}

		return nil
	},
}

// migrateForceCmd 强制设置迁移版本
var migrateForceCmd = &cobra.Command{
	Use:   "force",
	Short: "强制设置迁移版本",
	Long:  `强制设置迁移版本，用于修复脏状态。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, _ := cmd.Flags().GetString("config")
		version, _ := cmd.Flags().GetInt("version")

		if version == 0 {
			cmd.PrintErrf("请指定版本号: --version <number>\n")
			return cmd.Usage()
		}

		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			cmd.PrintErrf("配置文件不存在: %s\n", configPath)
			return err
		}

		container, cleanup, err := wire.BuildApplicationContainer(configPath)
		if err != nil {
			cmd.PrintErrf("初始化应用容器失败: %v\n", err)
			return err
		}
		defer cleanup()

		container.Logger.Infof("=== 强制设置迁移版本 ===")
		container.Logger.Infof("目标版本: %d", version)

		if err := container.Migrator.Force(version); err != nil {
			container.Logger.Errorf("强制设置版本失败: %v", err)
			return err
		}

		container.Logger.Infof("=== 版本设置完成 ===")
		return nil
	},
}

// migrateDropCmd 删除所有表
var migrateDropCmd = &cobra.Command{
	Use:   "drop",
	Short: "删除所有表和迁移历史",
	Long:  `删除所有表和迁移历史记录。危险操作！`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, _ := cmd.Flags().GetString("config")

		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			cmd.PrintErrf("配置文件不存在: %s\n", configPath)
			return err
		}

		container, cleanup, err := wire.BuildApplicationContainer(configPath)
		if err != nil {
			cmd.PrintErrf("初始化应用容器失败: %v\n", err)
			return err
		}
		defer cleanup()

		container.Logger.Infof("=== 开始删除所有表和迁移历史 ===")
		container.Logger.Infof("警告：这将删除所有数据！")

		if err := container.Migrator.Drop(); err != nil {
			container.Logger.Errorf("删除失败: %v", err)
			return err
		}

		container.Logger.Infof("=== 删除完成 ===")
		return nil
	},
}

// migrateGotoCmd 迁移到指定版本
var migrateGotoCmd = &cobra.Command{
	Use:   "goto",
	Short: "迁移到指定版本",
	Long:  `迁移到指定版本（可能是向上或向下迁移）。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, _ := cmd.Flags().GetString("config")
		version, _ := cmd.Flags().GetUint("version")

		if version == 0 {
			cmd.PrintErrf("请指定版本号: --version <number>\n")
			return cmd.Usage()
		}

		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			cmd.PrintErrf("配置文件不存在: %s\n", configPath)
			return err
		}

		container, cleanup, err := wire.BuildApplicationContainer(configPath)
		if err != nil {
			cmd.PrintErrf("初始化应用容器失败: %v\n", err)
			return err
		}
		defer cleanup()

		container.Logger.Infof("=== 开始迁移到版本 %d ===", version)

		ctx := context.Background()
		if err := container.Migrator.RollbackToVersion(ctx, version); err != nil {
			container.Logger.Errorf("迁移失败: %v", err)
			return err
		}

		container.Logger.Infof("=== 迁移完成 ===")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)

	// 添加子命令
	migrateCmd.AddCommand(migrateUpCmd)
	migrateCmd.AddCommand(migrateDownCmd)
	migrateCmd.AddCommand(migrateStatusCmd)
	migrateCmd.AddCommand(migrateVersionCmd)
	migrateCmd.AddCommand(migrateForceCmd)
	migrateCmd.AddCommand(migrateDropCmd)
	migrateCmd.AddCommand(migrateGotoCmd)

	// 添加通用标志
	migrateCmd.PersistentFlags().StringP("config", "c", "configs/config.development.toml", "配置文件路径")

	// 各命令特有标志
	migrateDownCmd.Flags().IntP("steps", "s", 1, "回滚步数")
	migrateForceCmd.Flags().IntP("version", "v", 0, "强制设置的版本号")
	migrateGotoCmd.Flags().UintP("version", "v", 0, "目标版本号")
}
