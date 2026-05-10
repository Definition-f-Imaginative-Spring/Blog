package middleware

import (
	"Blog/internal/repository"
	"Blog/pkg/response"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// checkRolePermission 检查角色是否有指定权限
func checkRolePermission(roleRepo repository.RoleRepository, roles []string, method, path string) bool {
	if len(roles) == 0 {
		return false
	}

	seen := make(map[int]struct{})
	for _, slug := range roles {
		role, err := roleRepo.FindBySlug(slug)
		if err != nil || role == nil || role.Status != 1 {
			continue
		}
		for _, p := range role.Permissions {
			if p.Status != 1 {
				continue
			}
			// 如果权限已存在，则跳过（因为多个角色间权限可能重合）
			if _, ok := seen[p.ID]; ok {
				continue
			}
			seen[p.ID] = struct{}{}
			if strings.EqualFold(p.HttpMethod, method) && p.HttpPath == path {
				return true
			}
		}
	}
	return false
}

func Permission(roleRepo repository.RoleRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		path := c.FullPath()
		roles := GetRoles(c)

		if checkRolePermission(roleRepo, roles, method, path) {
			c.Next()
			return
		}

		response.Forbidden(c, "无权限访问该资源")
		c.Abort()
	}
}

// ArticlePermission 文章权限中间件
func ArticlePermission(roleRepo repository.RoleRepository, articleRepo repository.ArticleRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		path := c.FullPath()
		userID := GetUserID(c)
		roles := GetRoles(c)

		// 1. 首先检查角色权限
		if checkRolePermission(roleRepo, roles, method, path) {
			c.Next()
			return
		}

		// 2. 无角色权限，检查是否为文章作者
		idStr := c.Param("id")
		if idStr == "" {
			response.Forbidden(c, "文章id为空")
			c.Abort()
			return
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			response.Forbidden(c, "id转int失败")
			c.Abort()
			return
		}

		article, err := articleRepo.FindByID(id)
		if err != nil || article == nil {
			response.Forbidden(c, "无权限访问该资源")
			c.Abort()
			return
		}
		// 是当前用户发布的文章，允许操作
		if article.UserID == userID {
			c.Next()
			return
		}
		response.Forbidden(c, "无权限访问该资源")
		c.Abort()
	}
}

// CommentPermission 评论权限中间件
func CommentPermission(roleRepo repository.RoleRepository, commentRepo repository.CommentRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		path := c.FullPath()
		userID := GetUserID(c)
		roles := GetRoles(c)

		// 1. 首先检查角色权限
		if checkRolePermission(roleRepo, roles, method, path) {
			c.Next()
			return
		}

		// 2. 无角色权限，检查是否为文章作者
		idStr := c.Param("id")
		if idStr == "" {
			response.Forbidden(c, "无权限访问该资源")
			c.Abort()
			return
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			response.Forbidden(c, "无权限访问该资源")
			c.Abort()
			return
		}

		comment, err := commentRepo.FindByID(id)
		if err != nil || comment == nil {
			response.Forbidden(c, "无权限访问该资源")
			c.Abort()
			return
		}
		// 是当前用户发布的文章，允许操作
		if comment.UserID == userID {
			c.Next()
			return
		}
		response.Forbidden(c, "无权限访问该资源")
		c.Abort()
	}
}
