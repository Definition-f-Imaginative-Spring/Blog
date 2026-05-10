package app

import (
	"Blog/internal/api"
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	"Blog/internal/service"
	"Blog/internal/service/cleanup"
	"Blog/pkg/config"
	"Blog/pkg/database"
	"Blog/pkg/logger"
	"context"
	"errors"
	"fmt"

	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type App struct {
	cfg     *config.Config
	mysqlDB *gorm.DB
	redis   *redis.Client
	router  *api.Router
	server  *http.Server

	commentWorkerCancel context.CancelFunc
	commentWorkerDone   <-chan struct{}
	messageWorkerCancel context.CancelFunc
	messageWorkerDone   <-chan struct{}
	imageCleanup        *cleanup.ImageCleanup
}

func NewApp() *App {
	return &App{}
}

// Initialize 初始化应用
func (a *App) Initialize() error {
	// 1. 加载配置
	if err := a.initConfig(); err != nil {
		return err
	}

	// 2. 初始化日志
	if err := a.initLogger(); err != nil {
		return err
	}

	// 3. 初始化数据库
	if err := a.initDatabase(); err != nil {
		return err
	}

	// 4. 初始化依赖
	a.initDependencies()

	// 5. 初始化路由
	a.initRouter()

	// 7. 初始化服务器
	a.initServer()

	return nil
}

// initConfig 加载配置
func (a *App) initConfig() error {
	cfg, err := config.Load("")
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}
	a.cfg = cfg
	return nil
}

// initLogger 初始化日志
func (a *App) initLogger() error {
	if err := logger.Init(&a.cfg.Log); err != nil {
		return fmt.Errorf("日志初始化失败: %w", err)
	}

	// 打印启动横幅
	logger.Info("=========================================")
	logger.Info(fmt.Sprintf("欢迎使用 %s", a.cfg.App.Name))
	logger.Info(fmt.Sprintf("版本: %s", a.cfg.App.Version))
	logger.Info(fmt.Sprintf("模式: %s", a.cfg.App.Mode))
	logger.Info("配置加载成功")
	logger.Info("=========================================")

	// Debug config
	logger.Info("Debug DB Config",
		zap.String("host", a.cfg.Database.MySQL.Host),
		zap.Int("port", a.cfg.Database.MySQL.Port),
		zap.String("user", a.cfg.Database.MySQL.Username),
	)

	return nil
}

// initDatabase 初始化数据库
func (a *App) initDatabase() error {
	// 初始化 MySQL
	mysqlDB, err := database.InitMySQL(&a.cfg.Database.MySQL)
	if err != nil {
		return fmt.Errorf("MySQL 初始化失败: %w", err)
	}
	a.mysqlDB = mysqlDB

	// 自动迁移数据库表
	logger.Info("开始数据库迁移...")
	if err := a.mysqlDB.AutoMigrate(
		&entity.BaseEntity{},
		&entity.User{},
		&entity.Role{},
		&entity.Permission{},
		&entity.Menu{},
		&entity.Category{},
		&entity.Tag{},
		&entity.Article{},
		&entity.ArticleTag{},
		&entity.Comment{},
		&entity.Like{},
		&entity.Message{},
	); err != nil {
		logger.Warn("数据库迁移警告", zap.Error(err))
	} else {
		logger.Info("数据库迁移完成")
	}

	// 初始化 Redis
	rs, err := database.InitRedis(&a.cfg.Database.Redis)
	if err != nil {
		logger.Info("初始化redis失败")
	}
	a.redis = rs

	return nil
}

func (a *App) initDependencies() {

	userRepo := repository.NewUserRepository(a.mysqlDB)
	roleRepo := repository.NewRoleRepository(a.mysqlDB)
	redisRepo := repository.NewRedisRepository()
	menuRepo := repository.NewMenuRepository(a.mysqlDB)
	permissionRepo := repository.NewPermissionRepository(a.mysqlDB)
	articleRepo := repository.NewArticleRepository(a.mysqlDB)
	categoryRepo := repository.NewCategoryRepository(a.mysqlDB)
	tagRepo := repository.NewTagRepository(a.mysqlDB)
	commentRepo := repository.NewCommentRepository(a.mysqlDB)
	likeRepo := repository.NewLikeRepository(a.mysqlDB)
	messageRepo := repository.NewMessageRepository(a.mysqlDB)

	userSvc := service.NewUserService(userRepo, redisRepo, roleRepo)
	authSvc := service.NewAuthService(userRepo, roleRepo, redisRepo, menuRepo)
	menuSvc := service.NewMenuService(menuRepo)
	permissionSvc := service.NewPermissionService(permissionRepo, roleRepo)
	roleSvc := service.NewRoleService(roleRepo)
	articleSvc := service.NewArticleService(articleRepo, categoryRepo, tagRepo)
	commentSvc := service.NewCommentService(commentRepo, articleRepo, redisRepo)
	likeSvc := service.NewLikeService(likeRepo, articleRepo, redisRepo)
	tagSvc := service.NewTagService(tagRepo)
	categorySvc := service.NewCategoryService(categoryRepo)
	messageSvc := service.NewMessageService(messageRepo, userRepo, redisRepo)

	// 创建 Router
	a.router = api.NewRouter(
		userSvc,
		authSvc,
		menuSvc,
		roleSvc,
		permissionSvc,
		articleSvc,
		commentSvc,
		likeSvc,
		tagSvc,
		categorySvc,
		messageSvc,
		roleRepo,
		articleRepo,
		commentRepo,
	)

	commentCtx, commentCancel := context.WithCancel(context.Background())
	a.commentWorkerCancel = commentCancel
	a.commentWorkerDone = service.StartCommentWorker(commentCtx, a.mysqlDB, redisRepo)

	messageCtx, messageCancel := context.WithCancel(context.Background())
	a.messageWorkerCancel = messageCancel
	a.messageWorkerDone = service.StartMessageWorker(messageCtx, a.mysqlDB, redisRepo)

	if err := likeSvc.InitLikeCacheFromDB(); err != nil {
		logger.Warn("初始化点赞缓存失败", zap.Error(err))
	}

	// 初始化图片清理服务
	a.imageCleanup = cleanup.NewImageCleanup(articleRepo)

}

// initRouter 初始化路由
func (a *App) initRouter() {
	// 设置 Gin 模式
	gin.SetMode(a.cfg.App.Mode)
}

// initServer 初始化 HTTPS 服务器
func (a *App) initServer() {
	engine := gin.New()

	// 注册路由
	a.router.Setup(engine)

	// 创建 HTTP 服务器
	a.server = &http.Server{
		Addr:              fmt.Sprintf(":%d", a.cfg.App.Port),
		Handler:           engine,
		ReadHeaderTimeout: 60 * time.Second,  // 增加读取头超时，防范慢连接攻击
		IdleTimeout:       120 * time.Second, // 增加空闲连接超时，释放资源
		MaxHeaderBytes:    1 << 20,           // 1 MB
	}
}

// Run 运行应用
func (a *App) Run() {
	// 启动定时清理任务
	if a.imageCleanup != nil {
		a.imageCleanup.Start()
		logger.Info("图片定时清理服务已启动")
		// 立即执行一次清理
		go a.imageCleanup.CleanNow()
	}

	// 启动 HTTPS 服务器
	go func() {
		logger.Info("HTTPS 服务器启动",
			zap.String("addr", a.server.Addr),
			zap.String("mode", a.cfg.App.Mode),
		)
		if err := a.server.ListenAndServeTLS(a.cfg.App.CertFile, a.cfg.App.KeyFile); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("HTTPS 服务器启动失败", zap.Error(err))
		}
	}()

	// 优雅关闭
	a.gracefulShutdown()
}

// gracefulShutdown 优雅关闭
func (a *App) gracefulShutdown() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 关闭 HTTP 服务器
	if err := a.server.Shutdown(ctx); err != nil {
		logger.Error("服务器关闭失败", zap.Error(err))
	}

	if a.commentWorkerCancel != nil {
		a.commentWorkerCancel()
	}
	select {
	case <-a.commentWorkerDone:
	case <-ctx.Done():
	}

	if a.messageWorkerCancel != nil {
		a.messageWorkerCancel()
	}
	select {
	case <-a.messageWorkerDone:
	case <-ctx.Done():
	}

	// 关闭数据库连接
	_ = database.CloseMySQL()
	_ = database.CloseRedis()

	// 关闭路由连接
	if a.router != nil {
		if err := a.router.Close(); err != nil {
			logger.Error("关闭路由连接失败", zap.Error(err))
		}
	}

	// 同步日志
	_ = logger.Sync()

	logger.Info("服务器已关闭")
	logger.Info("=========================================")
}
