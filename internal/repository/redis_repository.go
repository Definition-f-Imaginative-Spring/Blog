package repository

import (
	"Blog/pkg/database"
	"context"
	"github.com/redis/go-redis/v9"
	"time"
)

// redisRepository Redis 仓储实现
type redisRepository struct {
	client *redis.Client
}

// NewRedisRepository 创建 Redis 仓储
func NewRedisRepository() RedisRepository {
	return &redisRepository{
		client: database.GetRedis(),
	}
}

// Set 设置缓存
func (r *redisRepository) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

// Get 获取缓存
func (r *redisRepository) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

// Del 删除缓存
func (r *redisRepository) Del(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// RPush 将值插入到列表的右侧（尾部）
func (r *redisRepository) RPush(ctx context.Context, key string, value interface{}) error {
	return r.client.RPush(ctx, key, value).Err()
}

// BRPop 阻塞式地从列表中弹出右侧元素
func (r *redisRepository) BRPop(ctx context.Context, timeout time.Duration, keys ...string) ([]string, error) {
	return r.client.BRPop(ctx, timeout, keys...).Result()
}

// LPush 将值插入到列表的左侧（头部）
func (r *redisRepository) LPush(ctx context.Context, key string, value interface{}) error {
	return r.client.LPush(ctx, key, value).Err()
}

// LPop 从列表左侧弹出一个元素
func (r *redisRepository) LPop(ctx context.Context, key string) (string, error) {
	return r.client.LPop(ctx, key).Result()
}

// SIsMember 判断成员是否在集合中
func (r *redisRepository) SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return r.client.SIsMember(ctx, key, member).Result()
}

// SAdd 向集合添加成员
func (r *redisRepository) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return r.client.SAdd(ctx, key, members...).Err()
}

// SRem 从集合中移除成员
func (r *redisRepository) SRem(ctx context.Context, key string, members ...interface{}) error {
	return r.client.SRem(ctx, key, members...).Err()
}

// SMembers 获取集合中的所有成员
func (r *redisRepository) SMembers(ctx context.Context, key string) ([]string, error) {
	return r.client.SMembers(ctx, key).Result()
}

// HSet 设置哈希字段的值
func (r *redisRepository) HSet(ctx context.Context, key string, values ...interface{}) error {
	return r.client.HSet(ctx, key, values...).Err()
}

// HGet 获取哈希字段的值
func (r *redisRepository) HGet(ctx context.Context, key, field string) (string, error) {
	return r.client.HGet(ctx, key, field).Result()
}

// HMGet 批量获取哈希字段的值
func (r *redisRepository) HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error) {
	return r.client.HMGet(ctx, key, fields...).Result()
}

// HIncrBy 对哈希字段的值进行自增
func (r *redisRepository) HIncrBy(ctx context.Context, key, field string, incr int64) error {
	return r.client.HIncrBy(ctx, key, field, incr).Err()
}

// Keys 获取匹配模式的所有键
func (r *redisRepository) Keys(ctx context.Context, pattern string) ([]string, error) {
	return r.client.Keys(ctx, pattern).Result()
}

// Expire 设置键的过期时间
func (r *redisRepository) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return r.client.Expire(ctx, key, expiration).Err()
}

// Pipeline 返回一个管道
func (r *redisRepository) Pipeline() redis.Pipeliner {
	return r.client.Pipeline()
}
