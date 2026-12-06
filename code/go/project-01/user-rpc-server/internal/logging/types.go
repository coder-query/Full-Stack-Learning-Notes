package logging

import (
	"time"

	"go.uber.org/zap"
	gormlogger "gorm.io/gorm/logger"
)

// 编译期断言：确保 GormLogger 实现了 GORM 的日志接口，接口变更会在编译期暴露
var _ gormlogger.Interface = (*GormLogger)(nil)

// GormLogger 把 GORM 的日志桥接到 zap，实现全项目统一日志出口。
// 级别映射：SQL 执行错误 -> zap Error；慢 SQL -> zap Warn；普通 SQL -> zap Info
type GormLogger struct {
	ZapLogger                 *zap.Logger
	LogLevel                  gormlogger.LogLevel
	SlowThreshold             time.Duration // 超过该阈值视为慢 SQL
	IgnoreRecordNotFoundError bool          // 忽略 gorm.ErrRecordNotFound（查无记录不算错误）
}

// NewGormLogger 创建 GORM 日志适配器：默认用全局 zap 日志器，关闭 caller（SQL 日志全部来自 gorm 内部，无定位意义）
func NewGormLogger() *GormLogger {
	return &GormLogger{
		ZapLogger:                 L().Desugar().WithOptions(zap.WithCaller(false)),
		LogLevel:                  defaultLogLevel,
		SlowThreshold:             defaultSlowThreshold,
		IgnoreRecordNotFoundError: defaultIgnoreNotFound,
	}
}
