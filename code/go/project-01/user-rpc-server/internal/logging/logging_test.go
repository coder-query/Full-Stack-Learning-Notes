package logging

import (
	"testing"

	gormlogger "gorm.io/gorm/logger"
)

// 验证 zap 初始化及各级别输出是否正常
func TestLoggingInit(t *testing.T) {
	// 开发模式：控制台彩色输出；同包测试可直接调用私有成员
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

// 验证 GORM 日志适配器：构造方法、LogMode 返回副本且不影响原实例级别
func TestGormLogger(t *testing.T) {
	Init(true)
	g := NewGormLogger()

	if g == nil {
		t.Fatal("NewGormLogger 返回 nil")
	}

	// LogMode 应返回新副本，原实例级别保持不变
	origLevel := g.LogLevel
	newLogger := g.LogMode(gormlogger.Warn)
	if newLogger == nil {
		t.Fatal("LogMode 返回 nil")
	}
	if g.LogLevel != origLevel {
		t.Errorf("LogMode 污染了原实例级别: 期望 %v, 实际 %v", origLevel, g.LogLevel)
	}
	// LogMode 返回接口类型，断言回具体类型后检查副本级别
	nested, ok := newLogger.LogMode(gormlogger.Info).(*GormLogger)
	if !ok {
		t.Fatal("LogMode 返回类型不是 *GormLogger")
	}
	if nested.LogLevel != gormlogger.Info {
		t.Error("LogMode 副本级别设置失败")
	}
}
