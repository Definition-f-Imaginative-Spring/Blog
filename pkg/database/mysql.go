package database

import (
	"Blog/pkg/config"
	"database/sql"
	"fmt"
	"time"

	"github.com/bytedance/gopkg/util/logger"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var mysqlDB *gorm.DB

// InitMySQL 初始化 MySQL 连接
func InitMySQL(cfg *config.MySQLConfig) (*gorm.DB, error) {

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)

	gormConfig := &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		SkipDefaultTransaction:                   true,
	}

	if config.Get().App.Mode == "debug" {
		gormConfig.Logger = gormlogger.Default.LogMode(gormlogger.Info)
	} else {
		gormConfig.Logger = gormlogger.Default.LogMode(gormlogger.Silent)
	}

	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		logger.Error("MySQL 连接失败", zap.Error(err))
		return nil, fmt.Errorf("MySQL 连接失败: %w", err)
	}

	// 获取底层 sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		logger.Error("获取 SQL DB 失败", zap.Error(err))
		return nil, fmt.Errorf("获取 SQL DB 失败: %w", err)
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 测试连接
	if err := pingMySQL(sqlDB); err != nil {
		return nil, err
	}

	mysqlDB = db
	logger.Info("MySQL 连接成功",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("database", cfg.Database),
	)

	return db, nil
}

func pingMySQL(sqlDB *sql.DB) error {
	if err := sqlDB.Ping(); err != nil {
		logger.Error("MySQL Ping 失败", zap.Error(err))
		return fmt.Errorf("MySQL Ping 失败: %w", err)
	}
	return nil
}

// GetMySQL 获取全局 MySQL 实例
func GetMySQL() *gorm.DB {
	if mysqlDB == nil {
		logger.Info("MySQL 未初始化")
	}
	return mysqlDB
}

// CloseMySQL 关闭 MySQL 连接
func CloseMySQL() error {
	if mysqlDB != nil {
		sqlDB, err := mysqlDB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
