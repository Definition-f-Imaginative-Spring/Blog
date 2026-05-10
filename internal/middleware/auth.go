package middleware

import (
	"Blog/internal/repository"
	"Blog/pkg/jwt"
	"Blog/pkg/response"
	"context"
	"fmt"
	"strconv"
	"strings"

	"errors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	// ContextUserID 用户 ID 上下文键
	ContextUserID = "user_id"
	// ContextUsername 用户名 上下文键
	ContextUsername = "username"
	// ContextRoles 角色 上下文键
	ContextRoles = "roles"
)

// Auth JWT 认证中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		var token string

		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				token = parts[1]
			} else if len(parts) == 1 {
				token = authHeader
			}
		}
		if token == "" {
			response.Unauthorized(c, "请提供认证令牌")
			c.Abort()
			return
		}

		// 解析 Token
		claims, err := jwt.ParseToken(token)
		if err != nil {
			response.Unauthorized(c, err.Error())
			c.Abort()
			return
		}

		repo := repository.NewRedisRepository()
		ctx := context.Background()
		key := fmt.Sprintf("logout_at:%d", claims.UserID)
		val, err := repo.Get(ctx, key)
		if err == nil {
			logoutAt, parseErr := strconv.ParseInt(val, 10, 64)
			if parseErr != nil || (claims.IssuedAt != nil && logoutAt >= claims.IssuedAt.Unix()) {
				response.Unauthorized(c, "登录状态已失效，请重新登录")
				c.Abort()
				return
			}
		} else if !errors.Is(err, redis.Nil) {
			response.Unauthorized(c, "认证服务异常")
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set(ContextUserID, claims.GetUserID())
		c.Set(ContextUsername, claims.GetUsername())
		c.Set(ContextRoles, claims.GetRoles())
		c.Next()
	}
}

// GetUserID 从上下文获取用户 ID
func GetUserID(c *gin.Context) int {
	if userID, exists := c.Get(ContextUserID); exists {
		return userID.(int)
	}
	return 0
}

// GetUsername 从上下文获取用户名
func GetUsername(c *gin.Context) string {
	if username, exists := c.Get(ContextUsername); exists {
		return username.(string)
	}
	return ""
}

// GetRoles 从上下文获取用户角色列表
func GetRoles(c *gin.Context) []string {
	if roles, exists := c.Get(ContextRoles); exists {
		if rs, ok := roles.([]string); ok {
			return rs
		}
	}
	return nil
}
