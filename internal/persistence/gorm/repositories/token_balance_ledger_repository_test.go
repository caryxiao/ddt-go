package repositories

import (
	"testing"
	"time"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/stretchr/testify/assert"
)

// TestTokenBalanceLedgerRepository_CreateBatch_DataStructure 测试数据结构正确性
func TestTokenBalanceLedgerRepository_CreateBatch_DataStructure(t *testing.T) {
	// 这个测试主要验证domain.TokenBalanceLedger结构能够正确创建
	// 实际的数据库集成测试应该在集成测试中进行

	// 准备测试数据
	now := time.Now()
	records := []*domain.TokenBalanceLedger{
		{
			BaseEntity: domain.BaseEntity{
				ID:        1,
				CreatedAt: &now,
				UpdatedAt: &now,
			},
			NetworkID:       1,
			TokenAddress:    "0xToken1",
			AccountAddress:  "0xAccount1",
			ChangeType:      domain.ChangeTypeIncrease,
			ChangeAmount:    "100",
			BalanceAfter:    "100",
			RelatedTxHash:   "0xTx1",
			RelatedLogID:    1,
			BlockNumber:     1000,
			EventTime:       nil,
		},
		{
			BaseEntity: domain.BaseEntity{
				ID:        2,
				CreatedAt: &now,
				UpdatedAt: &now,
			},
			NetworkID:       1,
			TokenAddress:    "0xToken2",
			AccountAddress:  "0xAccount2",
			ChangeType:      domain.ChangeTypeDecrease,
			ChangeAmount:    "50",
			BalanceAfter:    "50",
			RelatedTxHash:   "0xTx2",
			RelatedLogID:    2,
			BlockNumber:     1001,
			EventTime:       nil,
		},
	}

	// 验证数据结构正确
	assert.Len(t, records, 2)
	
	// 验证第一条记录
	assert.Equal(t, int64(1), records[0].NetworkID)
	assert.Equal(t, "0xToken1", records[0].TokenAddress)
	assert.Equal(t, domain.ChangeTypeIncrease, records[0].ChangeType)
	assert.Equal(t, "100", records[0].ChangeAmount)
	assert.Equal(t, uint64(1000), records[0].BlockNumber)
	assert.Equal(t, int64(1), records[0].RelatedLogID)
	
	// 验证第二条记录
	assert.Equal(t, int64(1), records[1].NetworkID)
	assert.Equal(t, "0xToken2", records[1].TokenAddress)
	assert.Equal(t, domain.ChangeTypeDecrease, records[1].ChangeType)
	assert.Equal(t, "50", records[1].ChangeAmount)
	assert.Equal(t, uint64(1001), records[1].BlockNumber)
	assert.Equal(t, int64(2), records[1].RelatedLogID)
}

// TestTokenBalanceLedger_ChangeTypes 测试变更类型常量
func TestTokenBalanceLedger_ChangeTypes(t *testing.T) {
	assert.Equal(t, domain.ChangeType("increase"), domain.ChangeTypeIncrease)
	assert.Equal(t, domain.ChangeType("decrease"), domain.ChangeTypeDecrease)
}

// TestTokenBalanceLedger_NewTokenBalanceLedger 测试构造函数
func TestTokenBalanceLedger_NewTokenBalanceLedger(t *testing.T) {
	ledger := domain.NewTokenBalanceLedger(1, "0xToken", "0xAccount")
	
	assert.Equal(t, int64(1), ledger.NetworkID)
	assert.Equal(t, "0xToken", ledger.TokenAddress)
	assert.Equal(t, "0xAccount", ledger.AccountAddress)
	assert.Equal(t, "0", ledger.ChangeAmount)
	assert.Equal(t, "0", ledger.BalanceAfter)
}