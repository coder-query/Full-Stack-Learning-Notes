package logging

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// LogMode 实现 gorm logger.Interface
func (g *GormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	newLogger := *g
	newLogger.LogLevel = level
	return &newLogger
}

// Info GORM 内部信息日志，msg 是 printf 格式串
func (g *GormLogger) Info(ctx context.Context, msg string, data ...any) {
	if g.LogLevel >= gormlogger.Info {
		g.ZapLogger.Sugar().Infof(msg, data...)
	}
}

// Warn GORM 内部警告日志
func (g *GormLogger) Warn(ctx context.Context, msg string, data ...any) {
	if g.LogLevel >= gormlogger.Warn {
		g.ZapLogger.Sugar().Warnf(msg, data...)
	}
}

// Error GORM 内部错误日志
func (g *GormLogger) Error(ctx context.Context, msg string, data ...any) {
	if g.LogLevel >= gormlogger.Error {
		g.ZapLogger.Sugar().Errorf(msg, data...)
	}
}

// Trace GORM 执行每条 SQL 后回调：按错误/慢查询/普通三级分流到 zap 对应级别
func (g *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if g.LogLevel <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	elapsedStr := fmt.Sprintf("%.3fms", float64(elapsed.Nanoseconds())/1e6)

	switch {
	// 1. SQL 执行出错（查无记录且配置忽略时除外）
	case err != nil && g.LogLevel >= gormlogger.Error &&
		(!errors.Is(err, gorm.ErrRecordNotFound) || !g.IgnoreRecordNotFoundError):
		sql, rows := fc()
		g.ZapLogger.Error("SQL执行错误",
			zap.String("elapsed", elapsedStr),
			zap.String("rows", formatRows(rows)),
			zap.String("sql", sql),
			zap.Error(err),
		)
	// 2. 慢 SQL
	case g.SlowThreshold != 0 && elapsed > g.SlowThreshold && g.LogLevel >= gormlogger.Warn:
		sql, rows := fc()
		g.ZapLogger.Warn("慢SQL",
			zap.Duration("threshold", g.SlowThreshold),
			zap.String("elapsed", elapsedStr),
			zap.String("rows", formatRows(rows)),
			zap.String("sql", sql),
		)
	// 3. 普通 SQL
	case g.LogLevel >= gormlogger.Info:
		sql, rows := fc()
		g.ZapLogger.Info("SQL",
			zap.String("elapsed", elapsedStr),
			zap.String("rows", formatRows(rows)),
			zap.String("sql", sql),
		)
	}
}

// formatRows 影响行数格式化，-1 表示未知（GORM 约定）
func formatRows(n int64) string {
	if n == -1 {
		return "-"
	}
	return fmt.Sprintf("%d", n)
}
