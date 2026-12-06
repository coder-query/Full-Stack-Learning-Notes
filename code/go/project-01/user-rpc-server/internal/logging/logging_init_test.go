package logging

import (
	"testing"
)

// 验证 zap 初始化及各级别输出是否正常
func TestLoggingInit(t *testing.T) {
	// 开发模式：控制台彩色输出
	Init(true)
	defer Sync()

	Debug("这是 debug 日志")
	Info("服务启动成功")
	Infof("用户 %s 登录成功, uid=%d", "Query", 1)
	Warn("慢 SQL 警告")
	Error("数据库连接失败", "host", "127.0.0.1")

	// 结构化字段写法：便于日志采集系统解析
	L().Infow("用户注册",
		"username", "query",
		"email", "query@example.com",
	)
}
