// Package main 是 Notebook 笔记应用的服务入口。
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ryspecx/notebook/internal/config"
	"github.com/ryspecx/notebook/internal/httpapi"
	"github.com/ryspecx/notebook/internal/logger"
	"github.com/ryspecx/notebook/internal/service"
	"github.com/ryspecx/notebook/internal/store/sqlite"
	"github.com/ryspecx/notebook/internal/version"
	"github.com/ryspecx/notebook/internal/web"
)

// maxPortAttempts 端口被占用时最多尝试的递进次数。
const maxPortAttempts = 50

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "启动失败: %v\n", err)
		os.Exit(1)
	}
}

// run 完成依赖初始化、服务启动与优雅退出。
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log, closeLog, err := logger.New(cfg.LogFile)
	if err != nil {
		return fmt.Errorf("初始化日志失败: %w", err)
	}
	defer func() { _ = closeLog() }()
	slog.SetDefault(log)

	st, err := sqlite.Open(cfg.DataFile)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	authService := service.NewAuthService(st, cfg.SessionTTL, log)
	noteService := service.NewNoteService(st)
	libraryService := service.NewLibraryService(st)

	if err := authService.EnsureUser(context.Background(),
		config.InitAdminUsername, config.InitAdminPassword, config.InitAdminDisplayName); err != nil {
		return fmt.Errorf("初始化默认用户失败: %w", err)
	}

	server := httpapi.NewServer(authService, noteService, libraryService, log, web.Dist(),
		cfg.ExportDir, cfg.ImportDir)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go cleanupSessions(ctx, authService, log)

	listener, port, err := listen(cfg.Port)
	if err != nil {
		return fmt.Errorf("无法找到可用端口: %w", err)
	}

	httpServer := &http.Server{
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if serveErr := httpServer.Serve(listener); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
	}()

	printBanner(port, cfg.DataFile, cfg.LogFile)

	select {
	case <-ctx.Done():
		log.Info("收到退出信号，正在关闭服务")
	case serveErr := <-errCh:
		return fmt.Errorf("HTTP 服务异常退出: %w", serveErr)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("关闭 HTTP 服务失败: %w", err)
	}
	log.Info("服务已停止")
	return nil
}

// listen 从起始端口开始依次尝试，返回可用监听器与实际端口。
func listen(startPort int) (net.Listener, int, error) {
	var lastErr error
	for offset := 0; offset < maxPortAttempts; offset++ {
		port := startPort + offset
		listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err == nil {
			return listener, port, nil
		}
		if !errors.Is(err, syscall.EADDRINUSE) {
			return nil, 0, err
		}
		lastErr = err
	}
	return nil, 0, lastErr
}

// cleanupSessions 定时清理过期会话。
func cleanupSessions(ctx context.Context, authService *service.AuthService, log *slog.Logger) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := authService.CleanupExpiredSessions(ctx); err != nil {
				log.Warn("清理过期会话失败", "error", err)
			}
		}
	}
}

// printBanner 在控制台展示服务启动信息。
func printBanner(port int, dbFile, logFile string) {
	address := fmt.Sprintf("http://localhost:%d", port)
	fmt.Println()
	fmt.Println("============================================================")
	fmt.Printf("  %s %s\n", version.Name, version.Version)
	fmt.Printf("  作者: %s\n", version.Author)
	fmt.Printf("  仓库: %s\n", version.Repository)
	fmt.Println("------------------------------------------------------------")
	fmt.Printf("  服务地址: %s\n", address)
	fmt.Printf("  数据文件: %s\n", dbFile)
	fmt.Printf("  日志文件: %s\n", logFile)
	fmt.Println("  按 Ctrl+C 停止服务")
	fmt.Println("============================================================")
	fmt.Println()
}
