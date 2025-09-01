package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"gbin/config"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// InitDatabase 初始化数据库连接
func InitDatabase() error {
	dbConfig := config.GetDatabaseConfig()

	var err error
	DB, err = sql.Open("mysql", dbConfig.GetDSN())
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}

	// 设置连接池参数
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(25)
	DB.SetConnMaxLifetime(5 * time.Minute)

	// 测试连接
	if err := DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %v", err)
	}

	log.Println("Database connected successfully")
	return nil
}

// CloseDatabase 关闭数据库连接
func CloseDatabase() {
	if DB != nil {
		DB.Close()
		log.Println("Database connection closed")
	}
}

// GetDB 获取数据库连接实例
func GetDB() *sql.DB {
	return DB
}
