package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/sirupsen/logrus"
)

// DB 包装数据库连接并提供操作方法
type DB struct {
	conn *sql.DB
	log  *logrus.Logger
}

// Config 保存数据库连接配置
type Config struct {
	Host              string
	Port              int
	Database          string
	Username          string
	Password          string
	TLSEnabled        bool
	ConnectionPoolSize int
}

// New 创建一个新的数据库连接
func New(cfg Config, logger *logrus.Logger) (*DB, error) {
	dsn := buildDSN(cfg)
	
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// 设置连接池参数
	conn.SetMaxOpenConns(cfg.ConnectionPoolSize)
	conn.SetMaxIdleConns(cfg.ConnectionPoolSize / 2)
	conn.SetConnMaxLifetime(time.Hour)
	conn.SetConnMaxIdleTime(10 * time.Minute)

	// 测试连接
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("Database connection established successfully")

	return &DB{
		conn: conn,
		log:  logger,
	}, nil
}

// buildDSN 构建 MySQL DSN 字符串
func buildDSN(cfg Config) string {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)

	if cfg.TLSEnabled {
		dsn += "&tls=true"
	} else {
		dsn += "&tls=false"
	}

	return dsn
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	if db.conn != nil {
		return db.conn.Close()
	}
	return nil
}

// GetConnection returns the underlying sql.DB connection
func (db *DB) GetConnection() *sql.DB {
	return db.conn
}

// Ping tests the database connection
func (db *DB) Ping() error {
	return db.conn.Ping()
}

