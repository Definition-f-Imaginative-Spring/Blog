package service

// LikeService 点赞服务接口
type LikeService interface {
	// ToggleLike 切换点赞状态（点赞/取消点赞）
	ToggleLike(userID, articleID int) (bool, error)
	// GetLikeCount 获取文章点赞数
	GetLikeCount(articleID int) (int64, error)
	// IsLiked 检查用户是否点赞了文章
	IsLiked(userID, articleID int) (bool, error)
	// BatchGetLikeCounts 批量获取文章点赞数
	BatchGetLikeCounts(articleIDs []int) (map[int]int64, error)
	// BatchCheckLiked 批量检查用户是否点赞了文章
	BatchCheckLiked(userID int, articleIDs []int) (map[int]bool, error)
	// SyncLikesToDB 将 Redis 中的点赞数据同步到数据库
	SyncLikesToDB() error
	// InitLikeCacheFromDB 从数据库初始化点赞缓存
	InitLikeCacheFromDB() error
}
