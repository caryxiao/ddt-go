package timeutil

import (
	"time"
)

// 企业级时间处理工具包
// 遵循业内最佳实践：统一使用 UTC 时间，展示时转换为用户时区

var (
	// UTC 时区
	UTC = time.UTC
	// 常用时区
	CST = time.FixedZone("CST", 8*3600) // UTC+8 中国标准时间
)

// NowUTC 获取当前 UTC 时间
// 统一使用这个函数获取当前时间，确保全局一致性
func NowUTC() time.Time {
	return time.Now().UTC()
}

// ToUTC 将任意时区的时间转换为 UTC
func ToUTC(t time.Time) time.Time {
	return t.UTC()
}

// FromUTC 将 UTC 时间转换为指定时区
func FromUTC(utcTime time.Time, loc *time.Location) time.Time {
	return utcTime.In(loc)
}

// ToCST 将 UTC 时间转换为中国标准时间 (UTC+8)
func ToCST(utcTime time.Time) time.Time {
	return utcTime.In(CST)
}

// FormatUTC 格式化 UTC 时间为字符串
func FormatUTC(t time.Time, layout string) string {
	return t.UTC().Format(layout)
}

// FormatCST 格式化为中国标准时间字符串
func FormatCST(utcTime time.Time, layout string) string {
	return utcTime.In(CST).Format(layout)
}

// ParseUTC 解析 UTC 时间字符串
func ParseUTC(layout, value string) (time.Time, error) {
	t, err := time.Parse(layout, value)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

// StartOfDay 获取指定时间的当天开始时间 (UTC)
func StartOfDay(t time.Time) time.Time {
	year, month, day := t.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, UTC)
}

// EndOfDay 获取指定时间的当天结束时间 (UTC)
func EndOfDay(t time.Time) time.Time {
	year, month, day := t.UTC().Date()
	return time.Date(year, month, day, 23, 59, 59, 999999999, UTC)
}

// TimeRange 时间范围结构体
type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// NewTimeRange 创建时间范围（UTC）
func NewTimeRange(start, end time.Time) TimeRange {
	return TimeRange{
		Start: start.UTC(),
		End:   end.UTC(),
	}
}

// Contains 检查时间是否在范围内
func (tr TimeRange) Contains(t time.Time) bool {
	utc := t.UTC()
	return !utc.Before(tr.Start) && !utc.After(tr.End)
}

// Duration 获取时间范围的持续时间
func (tr TimeRange) Duration() time.Duration {
	return tr.End.Sub(tr.Start)
}

// 常用时间格式常量
const (
	// 标准时间格式
	RFC3339     = time.RFC3339     // "2006-01-02T15:04:05Z07:00"
	RFC3339Nano = time.RFC3339Nano // "2006-01-02T15:04:05.999999999Z07:00"

	// 数据库时间格式
	DBDateTime = "2006-01-02 15:04:05" // MySQL DATETIME 格式
	DBDate     = "2006-01-02"          // 日期格式
	DBTime     = "15:04:05"            // 时间格式

	// 显示格式
	DisplayDateTime = "2006-01-02 15:04:05" // 显示用日期时间
	DisplayDate     = "2006-01-02"          // 显示用日期
	DisplayTime     = "15:04:05"            // 显示用时间

	// 中文格式
	ChineseDateTime = "2006年01月02日 15:04:05"
	ChineseDate     = "2006年01月02日"
)
