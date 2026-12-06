package logging

import (
	"time"

	gormlogger "gorm.io/gorm/logger"
)

// 日志输出相关
const (
	logDir      = "logs"         // 日志目录
	logFilePath = "logs/app.log" // 生产模式日志文件路径
)

// 日志级别的字符串表示
const (
	DebugLevel = "debug"
	InfoLevel  = "info"
	WarnLevel  = "warn"
	ErrorLevel = "error"
	FatalLevel = "fatal"
	PanicLevel = "panic"
)

// GORM 日志适配器默认配置
const (
	defaultSlowThreshold  = 3 * time.Second // 慢SQL判定阈值
	defaultLogLevel       = gormlogger.Info // 适配器默认日志级别
	defaultIgnoreNotFound = true            // 是否忽略 ErrRecordNotFound
)
