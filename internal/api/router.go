package api

import (
	"Blog/internal/api/v1/article"
	"Blog/internal/api/v1/auth"
	"Blog/internal/api/v1/category"
	"Blog/internal/api/v1/comment"
	"Blog/internal/api/v1/like"
	"Blog/internal/api/v1/menu"
	"Blog/internal/api/v1/message"
	"Blog/internal/api/v1/permission"
	"Blog/internal/api/v1/role"
	"Blog/internal/api/v1/tag"
	"Blog/internal/api/v1/user"
	"Blog/internal/middleware"
	"Blog/internal/repository"
	"Blog/internal/service"

	"github.com/gin-gonic/gin"
)

type Router struct {
	userCtrl       *user.Controller
	authCtrl       *auth.Controller
	menuCtrl       *menu.Controller
	roleCtrl       *role.Controller
	permissionCtrl *permission.Controller
	articleCtrl    *article.Controller
	commentCtrl    *comment.Controller
	likeCtrl       *like.Controller
	tagCtrl        *tag.Controller
	categoryCtrl   *category.Controller
	messageCtrl    *message.Controller
}

// NewRouter 创建路由
func NewRouter(
	userService service.UserService,
	authService service.AuthService,
	menuService service.MenuService,
	roleService service.RoleService,
	permissionService service.PermissionService,
	articleService service.ArticleService,
	commentService service.CommentService,
	likeService service.LikeService,
	tagService service.TagService,
	categoryService service.CategoryService,
	messageService service.MessageService,
	roleRepo repository.RoleRepository,
	articleRepo repository.ArticleRepository,
	commentRepo repository.CommentRepository,
) *Router {
	return &Router{
		userCtrl:       user.NewController(userService, authService, roleRepo),
		authCtrl:       auth.NewController(authService),
		menuCtrl:       menu.NewController(menuService, roleRepo),
		roleCtrl:       role.NewController(roleService, roleRepo),
		permissionCtrl: permission.NewController(permissionService, roleRepo),
		articleCtrl:    article.NewController(articleService, roleRepo, articleRepo),
		commentCtrl:    comment.NewController(commentService, roleRepo, commentRepo),
		likeCtrl:       like.NewController(likeService),
		tagCtrl:        tag.NewController(tagService),
		categoryCtrl:   category.NewController(categoryService),
		messageCtrl:    message.NewController(messageService, roleRepo),
	}
}

// Setup 设置路由
func (r *Router) Setup(engine *gin.Engine) {
	// 全局中间件
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())

	engine.Static("/uploads", "./uploads")

	// 健康检查
	engine.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Blog API is running",
		})
	})

	// API v1 路由组
	v1 := engine.Group("/api/v1")
	{
		r.authCtrl.RegisterRoutes(v1)
		r.userCtrl.RegisterRoutes(v1)
		r.menuCtrl.RegisterRoutes(v1)
		r.roleCtrl.RegisterRoutes(v1)
		r.permissionCtrl.RegisterRoutes(v1)
		r.articleCtrl.RegisterRoutes(v1)
		r.commentCtrl.RegisterRoutes(v1)
		r.likeCtrl.RegisterRoutes(v1)
		r.tagCtrl.RegisterRoutes(v1)
		r.categoryCtrl.RegisterRoutes(v1)
		r.messageCtrl.RegisterRoutes(v1)
	}

}

// Close 关闭所有路由连接
func (r *Router) Close() error {
	return nil
}
