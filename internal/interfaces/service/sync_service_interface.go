package service

import "context"

type SyncService interface {
	// 预处理批量数据，生成将要同步的数据，并且存储到数据库中
	PreBatchData(ctx context.Context, networkID int64) error
	// 同步区块数据，根据batch_sync_status表中的数据，同步区块数据
	Sync(ctx context.Context, networkID int64) error
}
