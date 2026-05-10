package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisRepository Redis 仓储接口
type RedisRepository interface {
	// Set 设置缓存
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	// Get 获取缓存
	Get(ctx context.Context, key string) (string, error)
	// Del 删除缓存
	Del(ctx context.Context, key string) error

	// RPush 将值插入到列表的右侧（尾部）
	RPush(ctx context.Context, key string, value interface{}) error
	// BRPop 阻塞式地从列表中弹出右侧元素
	BRPop(ctx context.Context, timeout time.Duration, keys ...string) ([]string, error)
	// LPush 将值插入到列表的左侧（头部）
	LPush(ctx context.Context, key string, value interface{}) error
	// LPop 从列表左侧弹出一个元素
	LPop(ctx context.Context, key string) (string, error)

	// SIsMember 判断成员是否在集合中
	SIsMember(ctx context.Context, key string, member interface{}) (bool, error)
	// SAdd 向集合添加成员
	SAdd(ctx context.Context, key string, members ...interface{}) error
	// SRem 从集合中移除成员
	SRem(ctx context.Context, key string, members ...interface{}) error
	// SMembers 获取集合中的所有成员
	SMembers(ctx context.Context, key string) ([]string, error)

	// HSet 设置哈希字段的值
	HSet(ctx context.Context, key string, values ...interface{}) error
	// HGet 获取哈希字段的值
	HGet(ctx context.Context, key, field string) (string, error)
	// HMGet 批量获取哈希字段的值
	HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error)
	// HIncrBy 对哈希字段的值进行自增
	HIncrBy(ctx context.Context, key, field string, incr int64) error

	// Keys 获取匹配模式的所有键
	Keys(ctx context.Context, pattern string) ([]string, error)
	// Expire 设置键的过期时间
	Expire(ctx context.Context, key string, expiration time.Duration) error

	// Pipeline 返回一个管道
	Pipeline() redis.Pipeliner
}
