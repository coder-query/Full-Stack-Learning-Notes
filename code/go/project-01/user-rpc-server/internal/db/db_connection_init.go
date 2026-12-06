package db

import (
	"fmt"

	"project-01/user-rpc-server/internal/logging"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// 这里初始化数据库的连接
func GetMysqlConnection() *gorm.DB {

	// gorm 日志桥接到 zap，实现统一日志出口
	// 需先调用 logging.Init() 完成全局日志器初始化
	newLogger := logging.NewGormLogger()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 使用单数表名，如果设置false，则默认表名会是`users`，如果设置true，则表名会是`user`
		},
		// gorm 日志的配置
		Logger: newLogger,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}
	return db
}
