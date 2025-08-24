package blockchain

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/pkg/logger"
)

type CalculationPointsServiceDeps struct {
	PointsLedgerRepository       repositories.PointsLedgerRepository
	TokenBalanceLedgerRepository repositories.TokenBalanceLedgerRepository
	Logger                       logger.Logger
}

type CalculationPointsService struct {
	PointsLedgerRepository       repositories.PointsLedgerRepository
	TokenBalanceLedgerRepository repositories.TokenBalanceLedgerRepository
	Logger                       logger.Logger
}

func NewCalculationPointsService(deps *CalculationPointsServiceDeps) *CalculationPointsService {
	return &CalculationPointsService{
		PointsLedgerRepository:       deps.PointsLedgerRepository,
		TokenBalanceLedgerRepository: deps.TokenBalanceLedgerRepository,
		Logger:                       deps.Logger,
	}
}

func (s *CalculationPointsService) Start() error {
	s.Logger.Infof("开始积分计算服务")

	// 获取所有按网络ID和账户地址分组的余额记录
	allAccountGroups, err := s.TokenBalanceLedgerRepository.FindGroupedByNetworkAndAccount()
	if err != nil {
		return fmt.Errorf("查询分组余额记录失败: %w", err)
	}

	// step 1: 检测符合条件的token_balance_ledger，排除event_time为空的账户组合
	validAccountGroups, err := s.filterValidAccountGroups(allAccountGroups)
	if err != nil {
		return fmt.Errorf("过滤有效账户组合失败: %w", err)
	}

	if len(validAccountGroups) == 0 {
		s.Logger.Infof("没有找到符合条件的账户组合，跳过本轮计算")
		return nil
	}

	s.Logger.Infof("找到 %d 个有效的账户组合", len(validAccountGroups))

	// step 2: 为符合条件的账户计算积分
	err = s.calculatePointsForAccounts(validAccountGroups)
	if err != nil {
		return fmt.Errorf("计算积分失败: %w", err)
	}

	s.Logger.Infof("积分计算服务完成")
	return nil
}

// filterValidAccountGroups 过滤出有效的账户组合（没有空event_time的记录）
func (s *CalculationPointsService) filterValidAccountGroups(accountGroups map[string][]*domain.TokenBalanceLedger) (map[string][]*domain.TokenBalanceLedger, error) {
	// 获取所有账户的空event_time状态
	nullEventTimeMap, err := s.TokenBalanceLedgerRepository.CheckAccountsWithNullEventTime()
	if err != nil {
		return nil, fmt.Errorf("检查账户空event_time记录失败: %w", err)
	}

	s.Logger.Infof("总共获取到 %d 个账户组，开始过滤有效账户组", len(accountGroups))
	s.Logger.Infof("nullEventTimeMap内容: %+v", nullEventTimeMap)
	validGroups := make(map[string][]*domain.TokenBalanceLedger)

	for groupKey, balanceRecords := range accountGroups {
		// 检查该账户组合是否有event_time为空的记录
		hasNullEventTime, exists := nullEventTimeMap[groupKey]
		if !exists {
			// 如果不存在于map中，说明该组合没有任何记录，跳过
			s.Logger.Infof("账户组 %s 不存在于nullEventTimeMap中，跳过", groupKey)
			continue
		}

		// 如果没有空的event_time记录，则该组合有效
		if !hasNullEventTime {
			s.Logger.Infof("账户组 %s 有效，包含 %d 条余额记录", groupKey, len(balanceRecords))
			validGroups[groupKey] = balanceRecords
		} else {
			s.Logger.Infof("账户组 %s 包含空event_time记录，被过滤", groupKey)
		}
	}

	return validGroups, nil
}

// calculatePointsForAccounts 为有效账户组合计算积分
func (s *CalculationPointsService) calculatePointsForAccounts(accountGroups map[string][]*domain.TokenBalanceLedger) error {
	totalProcessedAccounts := 0

	for groupKey, balanceRecords := range accountGroups {
		// 解析groupKey获取networkID和accountAddress
		parts := strings.Split(groupKey, "_")
		if len(parts) != 2 {
			s.Logger.Warnf("无效的分组键格式: %s", groupKey)
			continue
		}

		networkID, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			s.Logger.Warnf("解析网络ID失败: %s", parts[0])
			continue
		}
		accountAddress := parts[1]
		s.Logger.Infof("开始处理账户组: %s (网络%d, 账户%s), 余额记录数: %d", groupKey, networkID, accountAddress, len(balanceRecords))

		// 检查是否已经计算过积分
		existingPoints, err := s.PointsLedgerRepository.FindLatestByNetworkAndAccount(networkID, accountAddress)
		if err != nil {
			s.Logger.Errorf("查询现有积分记录失败: %v", err)
			continue
		}

		// 计算新的积分记录（内部已完成批量创建）
		_, err = s.calculatePointsForAccount(networkID, accountAddress, balanceRecords, existingPoints)
		if err != nil {
			s.Logger.Errorf("计算账户 %s 积分失败: %v", accountAddress, err)
			continue
		}

		totalProcessedAccounts++
	}

	s.Logger.Infof("积分计算完成，处理了 %d 个账户", totalProcessedAccounts)
	return nil
}

// calculatePointsForAccount 为单个账户计算积分
func (s *CalculationPointsService) calculatePointsForAccount(
	networkID int64,
	accountAddress string,
	balanceRecords []*domain.TokenBalanceLedger,
	existingPoints *domain.PointsLedger,
) (*domain.PointsLedger, error) {
	if len(balanceRecords) == 0 {
		return nil, nil
	}

	// 获取已计算过的积分记录ID集合
	existingPointsRecords, err := s.PointsLedgerRepository.FindByNetworkAndAccount(networkID, accountAddress)
	if err != nil {
		return nil, fmt.Errorf("查询已有积分记录失败: %w", err)
	}

	// 创建已计算记录ID的映射
	calculatedRecordIDs := make(map[int64]bool)
	for _, pointsRecord := range existingPointsRecords {
		calculatedRecordIDs[pointsRecord.RelatedBalanceLedgerID] = true
	}

	// 按时间排序余额记录
	// 注意：这里假设balanceRecords已经按时间排序

	// 为每个余额变动期间计算积分
	var allNewPoints []*domain.PointsLedger
	var totalAccumulatedPoints int64

	// 如果有现有积分，获取最新的总积分
	if existingPoints != nil {
		totalAccumulatedPoints = existingPoints.TotalPointAfter
	}

	for i := 0; i < len(balanceRecords); i++ {
		currentRecord := balanceRecords[i]

		// 跳过已经计算过的记录
		if calculatedRecordIDs[int64(currentRecord.ID)] {
			continue
		}

		// 计算这个余额变动期间的积分
		newPoints, err := s.calculatePointsForPeriod(networkID, accountAddress, currentRecord, balanceRecords, i)
		if err != nil {
			s.Logger.Errorf("计算期间积分失败: %v", err)
			continue
		}

		if newPoints != nil {
			totalAccumulatedPoints += newPoints.ChangePoint
			newPoints.TotalPointAfter = totalAccumulatedPoints
			allNewPoints = append(allNewPoints, newPoints)
		}
	}

	// 如果有新的积分记录，批量创建
	if len(allNewPoints) > 0 {
		err := s.PointsLedgerRepository.CreateBatch(allNewPoints)
		if err != nil {
			return nil, fmt.Errorf("批量创建积分记录失败: %w", err)
		}
		s.Logger.Infof("为账户 %s 创建了 %d 条积分记录", accountAddress, len(allNewPoints))
		// 返回最后一条记录作为代表
		return allNewPoints[len(allNewPoints)-1], nil
	}

	// 如果没有新的余额记录需要处理，检查是否需要基于最后一个积分记录计算持续持有的积分
	if existingPoints != nil {
		s.Logger.Infof("账户 %s (网络%d) 没有新的余额记录需要处理，检查持续持有积分", accountAddress, networkID)
		// 重新获取最新的积分记录，确保使用最新的total_points_after
		latestPoints, err := s.PointsLedgerRepository.FindLatestByNetworkAndAccount(networkID, accountAddress)
		if err != nil {
			s.Logger.Errorf("重新获取最新积分记录失败: %v", err)
			return existingPoints, nil
		}
		if latestPoints != nil {
			continuousPoints, err := s.calculateContinuousHoldingPoints(networkID, accountAddress, latestPoints)
			if err != nil {
				s.Logger.Errorf("计算持续持有积分失败: %v", err)
				return latestPoints, nil
			}
			if continuousPoints != nil {
				return continuousPoints, nil
			}
			return latestPoints, nil
		}
	} else {
		s.Logger.Infof("账户 %s (网络%d) 没有现有积分记录", accountAddress, networkID)
	}

	return existingPoints, nil
}

// calculatePointsForPeriod 计算单个余额变动期间的积分
func (s *CalculationPointsService) calculatePointsForPeriod(
	networkID int64,
	accountAddress string,
	currentRecord *domain.TokenBalanceLedger,
	balanceRecords []*domain.TokenBalanceLedger,
	currentIndex int,
) (*domain.PointsLedger, error) {
	if currentRecord.EventTime == nil {
		return nil, fmt.Errorf("当前记录的event_time为空")
	}

	// 确定持仓期间的结束时间
	var periodEnd time.Time
	if currentIndex < len(balanceRecords)-1 {
		// 如果不是最后一条记录，使用下一条记录的时间作为结束时间
		nextRecord := balanceRecords[currentIndex+1]
		if nextRecord.EventTime != nil {
			periodEnd = *nextRecord.EventTime
		} else {
			periodEnd = time.Now()
		}
	} else {
		// 如果是最后一条记录，使用当前时间作为结束时间
		periodEnd = time.Now()
	}

	// 计算持仓时间（小时）
	periodStart := *currentRecord.EventTime
	holdingDuration := periodEnd.Sub(periodStart)
	holdingHours := holdingDuration.Hours()

	// 解析余额
	balance, ok := new(big.Int).SetString(currentRecord.BalanceAfter, 10)
	if !ok {
		return nil, fmt.Errorf("解析余额失败: %s", currentRecord.BalanceAfter)
	}

	// 计算积分：余额 * 持仓时间 * 费率(0.05)
	rate := 0.05
	var pointsInt int64 = 0

	// 如果持仓时间太短（小于1分钟），积分为0但仍需记录
	if holdingHours < 0.0167 { // 1分钟 = 1/60小时
		s.Logger.Debugf("账户 %s 记录 %d 持仓时间太短，积分为0: %.4f小时", accountAddress, currentRecord.ID, holdingHours)
		pointsInt = 0
	} else {
		// 正常计算积分
		balanceFloat := new(big.Float).SetInt(balance)
		pointsFloat := new(big.Float).Mul(balanceFloat, big.NewFloat(holdingHours*rate))
		pointsInt, _ = pointsFloat.Int64()

		// 如果计算结果为0或负数，设为0
		if pointsInt <= 0 {
			pointsInt = 0
			s.Logger.Debugf("账户 %s 记录 %d 计算积分为0或负数: %d", accountAddress, currentRecord.ID, pointsInt)
		}
	}

	// 创建积分记录
	newPoints := &domain.PointsLedger{
		NetworkID:              networkID,
		AccountAddress:         accountAddress,
		ChangeType:             string(domain.ChangeTypeAdd),
		ChangePoint:            pointsInt,
		TotalPointAfter:        0, // 这个值会在上层函数中设置
		RelatedBalanceLedgerID: int64(currentRecord.ID),
		CalculationPeriodStart: periodStart,
		CalculationPeriodEnd:   periodEnd,
		BaseBalance:            balance.Int64(),
		HoldingHours:           fmt.Sprintf("%.4f", holdingHours),
		Rate:                   fmt.Sprintf("%.2f", rate),
	}

	s.Logger.Debugf("为账户 %s 记录 %d 计算积分: 余额=%s, 持仓时间=%.4f小时, 积分=%d",
		accountAddress, currentRecord.ID, currentRecord.BalanceAfter, holdingHours, pointsInt)

	return newPoints, nil
}

// calculateHoldingHours 计算持仓时间（小时）
func (s *CalculationPointsService) calculateHoldingHours(record *domain.TokenBalanceLedger) (float64, error) {
	if record.EventTime == nil {
		return 0, fmt.Errorf("event_time 为空")
	}

	// 计算从event_time到现在的持仓时间
	now := time.Now()
	s.Logger.Debugf("计算持仓时间，当前时间: %s, 记录时间: %s", now, record.EventTime)
	duration := now.Sub(*record.EventTime)
	hours := duration.Hours()

	return hours, nil
}

// calculateContinuousHoldingPoints 基于最后一个积分记录计算持续持有的积分
func (s *CalculationPointsService) calculateContinuousHoldingPoints(
	networkID int64,
	accountAddress string,
	lastPointsRecord *domain.PointsLedger,
) (*domain.PointsLedger, error) {
	s.Logger.Infof("开始计算账户 %s (网络%d) 的持续持有积分", accountAddress, networkID)
	
	// 获取该账户在该网络的所有余额记录，然后取最后一个
	balanceRecords, err := s.TokenBalanceLedgerRepository.FindByNetworkAndAccountWithEventTime(networkID, accountAddress)
	if err != nil {
		return nil, fmt.Errorf("查询余额记录失败: %w", err)
	}
	if len(balanceRecords) == 0 {
		s.Logger.Infof("账户 %s 没有余额记录，跳过持续持有积分计算", accountAddress)
		return nil, nil // 没有余额记录，无法计算
	}
	// 取最后一个余额记录（按时间排序的最后一个）
	lastBalanceRecord := balanceRecords[len(balanceRecords)-1]
	s.Logger.Infof("账户 %s 最新余额记录ID: %d, 余额: %s", accountAddress, lastBalanceRecord.ID, lastBalanceRecord.BalanceAfter)

	// 检查最后一个积分记录的创建时间
	// 数据库存储的是UTC时间，所以需要使用UTC时间进行比较
	now := time.Now().UTC()
	s.Logger.Infof("当前UTC时间: %s, 上次积分记录创建时间: %s", now.Format("2006-01-02 15:04:05"), lastPointsRecord.CreatedAt.Format("2006-01-02 15:04:05"))
	timeSinceLastCalculation := now.Sub(*lastPointsRecord.CreatedAt)
	s.Logger.Infof("账户 %s 距离上次计算时间: %.2f小时", accountAddress, timeSinceLastCalculation.Hours())

	// 如果距离上次计算时间太短（小于1小时），不需要更新
	if timeSinceLastCalculation.Hours() < 1.0 {
		s.Logger.Infof("账户 %s 距离上次计算时间不足1小时，跳过持续持有积分计算", accountAddress)
		return nil, nil
	}

	// 解析最后的余额
	balance, ok := new(big.Int).SetString(lastBalanceRecord.BalanceAfter, 10)
	if !ok {
		return nil, fmt.Errorf("解析余额失败: %s", lastBalanceRecord.BalanceAfter)
	}

	// 如果余额为0，不需要计算积分
	if balance.Cmp(big.NewInt(0)) == 0 {
		return nil, nil
	}

	// 计算新增的持续持有时间（小时）- 只计算从上次计算结束到现在的时间段
	newHoldingHours := timeSinceLastCalculation.Hours()

	// 计算新增积分：余额 * 新增持仓时间 * 费率(0.05)
	rate := 0.05
	balanceFloat := new(big.Float).SetInt(balance)
	pointsFloat := new(big.Float).Mul(balanceFloat, big.NewFloat(newHoldingHours*rate))
	pointsInt, _ := pointsFloat.Int64()

	// 如果积分为0或负数，不创建记录
	if pointsInt <= 0 {
		return nil, nil
	}

	// 计算实际的计算结束时间（基于持有时间）
	calculationEndTime := lastPointsRecord.CalculationPeriodEnd.Add(time.Duration(newHoldingHours * float64(time.Hour)))

	// 创建新的积分记录
	newPoints := &domain.PointsLedger{
		NetworkID:              networkID,
		AccountAddress:         accountAddress,
		ChangeType:             string(domain.ChangeTypeAdd),
		ChangePoint:            pointsInt,
		TotalPointAfter:        lastPointsRecord.TotalPointAfter + pointsInt,
		RelatedBalanceLedgerID: lastPointsRecord.RelatedBalanceLedgerID, // 关联到最后一个余额记录
		CalculationPeriodStart: lastPointsRecord.CalculationPeriodEnd,   // 从上次计算结束时间开始
		CalculationPeriodEnd:   calculationEndTime,                     // 基于实际持有时间计算结束时间
		BaseBalance:            balance.Int64(),
		HoldingHours:           fmt.Sprintf("%.4f", newHoldingHours),
		Rate:                   fmt.Sprintf("%.2f", rate),
	}

	// 保存新的积分记录
	err = s.PointsLedgerRepository.Create(newPoints)
	if err != nil {
		return nil, fmt.Errorf("创建持续持有积分记录失败: %w", err)
	}

	s.Logger.Infof("为账户 %s 创建持续持有积分记录: 持有时间=%.4f小时, 积分=%d",
		accountAddress, newHoldingHours, pointsInt)

	return newPoints, nil
}
