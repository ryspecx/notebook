package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/ryspecx/notebook/internal/model"
	"github.com/ryspecx/notebook/internal/store"
)

// usernamePattern 用户名规则：3-32 位字母、数字或下划线。
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)

// AuthService 负责注册、登录、登出与会话校验。
type AuthService struct {
	store  store.Store
	ttl    time.Duration
	logger *slog.Logger
}

// NewAuthService 创建认证服务。
func NewAuthService(st store.Store, ttl time.Duration, logger *slog.Logger) *AuthService {
	return &AuthService{store: st, ttl: ttl, logger: logger}
}

// SessionTTL 返回会话有效期。
func (s *AuthService) SessionTTL() time.Duration {
	return s.ttl
}

// Register 注册新用户，成功后直接创建登录会话并返回会话令牌。
func (s *AuthService) Register(ctx context.Context, username, password, displayName string) (model.User, string, error) {
	username = strings.TrimSpace(username)
	displayName = strings.TrimSpace(displayName)

	if !usernamePattern.MatchString(username) {
		return model.User{}, "", invalid("用户名需为 3-32 位字母、数字或下划线")
	}
	if len(password) < 6 || len(password) > 64 {
		return model.User{}, "", invalid("密码长度需为 6-64 位")
	}
	if displayName == "" {
		displayName = username
	}
	if utf8.RuneCountInString(displayName) > 32 {
		return model.User{}, "", invalid("昵称长度不能超过 32 个字符")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, "", fmt.Errorf("生成密码哈希失败: %w", err)
	}

	user, err := s.store.CreateUser(ctx, username, displayName, string(hash))
	if errors.Is(err, store.ErrConflict) {
		return model.User{}, "", invalid("该用户名已被注册")
	}
	if err != nil {
		return model.User{}, "", err
	}

	token, err := s.newSession(ctx, user.ID)
	if err != nil {
		return model.User{}, "", err
	}
	s.logger.Info("用户注册成功", "userId", user.ID, "username", user.Username)
	return user, token, nil
}

// EnsureUser 确保指定用户存在，不存在时按给定密码创建，用于初始化默认账号。
func (s *AuthService) EnsureUser(ctx context.Context, username, password, displayName string) error {
	if _, err := s.store.GetUserByUsername(ctx, username); err == nil {
		return nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("生成密码哈希失败: %w", err)
	}
	user, err := s.store.CreateUser(ctx, username, displayName, string(hash))
	if errors.Is(err, store.ErrConflict) {
		return nil
	}
	if err != nil {
		return err
	}
	s.logger.Info("已初始化默认用户", "userId", user.ID, "username", user.Username, "displayName", user.DisplayName)
	return nil
}

// ListUsers 返回全部用户，供登录页快捷选择账号。
func (s *AuthService) ListUsers(ctx context.Context) ([]model.User, error) {
	return s.store.ListUsers(ctx)
}

// Login 校验用户名密码并创建登录会话。
func (s *AuthService) Login(ctx context.Context, username, password string) (model.User, string, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return model.User{}, "", invalid("请输入用户名和密码")
	}

	record, err := s.store.GetUserByUsername(ctx, username)
	if errors.Is(err, store.ErrNotFound) {
		return model.User{}, "", ErrUnauthorized
	}
	if err != nil {
		return model.User{}, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(record.PasswordHash), []byte(password)) != nil {
		return model.User{}, "", ErrUnauthorized
	}

	token, err := s.newSession(ctx, record.ID)
	if err != nil {
		return model.User{}, "", err
	}
	return record.User, token, nil
}

// Logout 注销会话，令牌不存在时视为成功。
func (s *AuthService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.store.DeleteSession(ctx, token)
}

// UserByToken 校验会话令牌并返回对应用户。
func (s *AuthService) UserByToken(ctx context.Context, token string) (model.User, error) {
	if token == "" {
		return model.User{}, ErrUnauthorized
	}
	session, err := s.store.GetSession(ctx, token)
	if errors.Is(err, store.ErrNotFound) {
		return model.User{}, ErrUnauthorized
	}
	if err != nil {
		return model.User{}, err
	}
	if time.Now().After(session.ExpiresAt) {
		_ = s.store.DeleteSession(ctx, token)
		return model.User{}, ErrUnauthorized
	}
	user, err := s.store.GetUserByID(ctx, session.UserID)
	if errors.Is(err, store.ErrNotFound) {
		return model.User{}, ErrUnauthorized
	}
	return user, err
}

// CleanupExpiredSessions 清理过期会话，由后台定时任务调用。
func (s *AuthService) CleanupExpiredSessions(ctx context.Context) error {
	return s.store.DeleteExpiredSessions(ctx, time.Now())
}

// newSession 生成随机令牌并持久化会话。
func (s *AuthService) newSession(ctx context.Context, userID int64) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("生成会话令牌失败: %w", err)
	}
	token := hex.EncodeToString(raw)

	session := model.Session{
		Token:     token,
		UserID:    userID,
		ExpiresAt: time.Now().Add(s.ttl),
	}
	if err := s.store.CreateSession(ctx, session); err != nil {
		return "", err
	}
	return token, nil
}
