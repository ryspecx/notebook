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
	// DefaultDataFile 数据文件默认路径。
	DefaultDataFile = "./notebook.db"
	// DefaultLogFile 默认日志文件路径。
	DefaultLogFile = "./notebook.log"
	// DefaultExportDir 默认笔记导出目录。
	DefaultExportDir = "./export"
	// DefaultImportDir 默认笔记导入目录。
	DefaultImportDir = "./import"
)

// 初始化管理员账号，服务启动时若不存在则自动创建。
const (
	InitAdminUsername    = "admin"
	InitAdminPassword    = "admin123"
	InitAdminDisplayName = "Robin"
)

// Config 应用运行配置。
type Config struct {
	// Port 起始监听端口。
	Port int
	// DataFile 数据文件路径。
	DataFile string
	// LogFile 日志文件路径。
	LogFile string
	// ExportDir 笔记导出目录。
	ExportDir string
	// ImportDir 笔记导入目录。
	ImportDir string
	// SessionTTL 登录会话有效期。
	SessionTTL time.Duration
}

// Load 从环境变量加载配置，未设置时使用默认值。
func Load() (Config, error) {
	cfg := Config{
		Port:       DefaultPort,
		DataFile:   DefaultDataFile,
		LogFile:    DefaultLogFile,
		ExportDir:  DefaultExportDir,
		ImportDir:  DefaultImportDir,
		SessionTTL: 7 * 24 * time.Hour,
	}

	if v := os.Getenv("NOTEBOOK_PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("环境变量 NOTEBOOK_PORT 无效: %q", v)
		}
		cfg.Port = port
	}
	if v := os.Getenv("NOTEBOOK_DATA_FILE"); v != "" {
		cfg.DataFile = v
	}
	if v := os.Getenv("NOTEBOOK_LOG_FILE"); v != "" {
		cfg.LogFile = v
	}
	return cfg, nil
}
