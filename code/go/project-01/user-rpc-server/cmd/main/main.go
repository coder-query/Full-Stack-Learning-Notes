package main

import (
	"project-01/user-rpc-server/internal/db"
	"project-01/user-rpc-server/internal/domain/user"
	"project-01/user-rpc-server/internal/logging"
)

func main() {
	// 初始化zap日志（开发模式：控制台彩色输出）
	logging.Init(true)
	defer logging.Sync()

	logging.Info("程序启动，开始初始化数据库连接")

	// 初始化db连接
	mysqlConnection := db.GetMysqlConnection()
	logging.Info("数据库连接成功，开始自动创建表结构")

	// 自动根据传入的数据模型进行创建sql表
	err := mysqlConnection.AutoMigrate(&user.User{})
	if err != nil {
		logging.Errorf("表结构迁移失败: %v", err)
		return
	}
	logging.Info("表结构迁移完成")
}
