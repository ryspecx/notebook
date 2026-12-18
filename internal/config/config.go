// Package config 负责加载应用运行配置。
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	// DefaultPort 服务默认起始端口，被占用时自动递增。
	DefaultPort = 8080
	// DefaultDataDir 数据文件默认存放目录。
	DefaultDataDir = "./data"
	// DefaultLogFile 默认日志文件路径。
	DefaultLogFile = "./notebook.log"
)

// Config 应用运行配置。
type Config struct {
	// Port 起始监听端口。
	Port int
	// DataDir 数据目录，存放 SQLite 数据库文件。
	DataDir string
	// LogFile 日志文件路径。
	LogFile string
	// SessionTTL 登录会话有效期。
	SessionTTL time.Duration
}

// Load 从环境变量加载配置，未设置时使用默认值。
func Load() (Config, error) {
	cfg := Config{
		Port:       DefaultPort,
		DataDir:    DefaultDataDir,
		LogFile:    DefaultLogFile,
		SessionTTL: 7 * 24 * time.Hour,
	}

	if v := os.Getenv("NOTEBOOK_PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("环境变量 NOTEBOOK_PORT 无效: %q", v)
		}
		cfg.Port = port
	}
	if v := os.Getenv("NOTEBOOK_DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv("NOTEBOOK_LOG_FILE"); v != "" {
		cfg.LogFile = v
	}
	return cfg, nil
}
