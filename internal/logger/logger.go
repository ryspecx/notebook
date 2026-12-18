// Package logger 负责构建同时输出到控制台与日志文件的日志器。
package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

// New 创建日志器，日志同时写入标准输出与指定文件。
// 返回的 close 函数用于在程序退出前关闭日志文件。
func New(path string) (*slog.Logger, func() error, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, nil, err
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, nil, err
	}

	handler := slog.NewTextHandler(io.MultiWriter(os.Stdout, file), &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: false,
	})
	return slog.New(handler), file.Close, nil
}
