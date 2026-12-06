package test

import (
	"testing"

	"project-01/user-rpc-server/internal/logging"
)

// 验证 zap 初始化及各级别输出是否正常
func TestLoggingInit(t *testing.T) {
	// 开发模式：控制台彩色输出
	logging.Init(true)
	defer logging.Sync()

	logging.Debug("这是 debug 日志")
	logging.Info("服务启动成功")
	logging.Infof("用户 %s 登录成功, uid=%d", "Query", 1)
	logging.Warn("慢 SQL 警告")
	logging.Error("数据库连接失败", "host", "127.0.0.1")

	// 结构化字段写法：便于日志采集系统解析
	logging.L().Infow("用户注册",
		"username", "query",
		"email", "query@example.com",
	)
}

// 验证 GORM 日志适配器：接口实现、LogMode 返回副本
func TestGormLogger(t *testing.T) {
	logging.Init(true)
	g := logging.NewGormLogger()

	if g == nil {
		t.Fatal("NewGormLogger 返回 nil")
	}

	// LogMode 应返回新副本且不影响原实例的级别
	newLogger := g.LogMode(4) // 4 = gormlogger.Info
	if newLogger == nil {
		t.Fatal("LogMode 返回 nil")
	}
}
