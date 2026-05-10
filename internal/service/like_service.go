package service

import (
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	"Blog/pkg/logger"
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	articleLikesKeyPrefix = "article:likes:%d"
	articleLikeCountKey   = "article:like:count"
	userLikedKeyPrefix    = "user:liked:%d"
)

type likeService struct {
	likeRepo    repository.LikeRepository
	articleRepo repository.ArticleRepository
	redisRepo   repository.RedisRepository
}

func NewLikeService(
	likeRepo repository.LikeRepository,
	articleRepo repository.ArticleRepository,
	redisRepo repository.RedisRepository,
) LikeService {
	return &likeService{
		likeRepo:    likeRepo,
		articleRepo: articleRepo,
		redisRepo:   redisRepo,
	}
}

func (s *likeService) getArticleLikesKey(articleID int) string {
	return fmt.Sprintf(articleLikesKeyPrefix, articleID)
}

func (s *likeService) getUserLikedKey(userID int) string {
	return fmt.Sprintf(userLikedKeyPrefix, userID)
}

func (s *likeService) ToggleLike(userID, articleID int) (bool, error) {
	if articleID <= 0 || userID <= 0 {
		return false, fmt.Errorf("参数错误")
	}

	article, err := s.articleRepo.FindByID(articleID)
	if err != nil {
		return false, err
	}
	if article == nil {
		return false, fmt.Errorf("文章不存在")
	}

	// 无 Redis 时降级为数据库逻辑
	if s.redisRepo == nil {
		like, err := s.likeRepo.FindByArticleAndUser(articleID, userID)
		if err != nil {
			return false, err
		}
		if like == nil {
			like = &entity.Like{
				ArticleID: articleID,
				UserID:    userID,
				Status:    1,
			}
			if err := s.likeRepo.Create(like); err != nil {
				return false, err
			}
			return true, nil
		}
		like.Status = 1 - like.Status
		if err := s.likeRepo.Update(like); err != nil {
			return false, err
		}
		return like.Status == 1, nil
	}

	ctx := context.Background()
	articleLikesKey := s.getArticleLikesKey(articleID)
	userLikedKey := s.getUserLikedKey(userID)

	isMember, err := s.redisRepo.SIsMember(ctx, articleLikesKey, userID)
	if err != nil {
		logger.Errorf("检查点赞状态失败：article_id=%d, user_id=%d, err=%v", articleID, userID, err)
		return false, err
	}

	if isMember {
		pipe := s.redisRepo.Pipeline()
		pipe.SRem(ctx, articleLikesKey, userID)
		pipe.SRem(ctx, userLikedKey, articleID)
		pipe.HIncrBy(ctx, articleLikeCountKey, strconv.Itoa(articleID), -1)
		_, err = pipe.Exec(ctx)
		if err != nil {
			logger.Errorf("取消点赞失败：article_id=%d, user_id=%d, err=%v", articleID, userID, err)
			return false, err
		}

		go s.syncUnlikeToDB(userID, articleID)

		logger.Infof("取消点赞成功：article_id=%d, user_id=%d", articleID, userID)
		return false, nil
	}

	pipe := s.redisRepo.Pipeline()
	pipe.SAdd(ctx, articleLikesKey, userID)
	pipe.SAdd(ctx, userLikedKey, articleID)
	pipe.HIncrBy(ctx, articleLikeCountKey, strconv.Itoa(articleID), 1)
	pipe.Expire(ctx, articleLikesKey, 7*24*time.Hour)
	pipe.Expire(ctx, userLikedKey, 7*24*time.Hour)
	_, err = pipe.Exec(ctx)
	if err != nil {
		logger.Errorf("点赞失败：article_id=%d, user_id=%d, err=%v", articleID, userID, err)
		return false, err
	}

	go s.syncLikeToDB(userID, articleID)

	logger.Infof("点赞成功：article_id=%d, user_id=%d", articleID, userID)
	return true, nil
}

func (s *likeService) GetLikeCount(articleID int) (int64, error) {
	if articleID <= 0 {
		return 0, fmt.Errorf("参数错误")
	}

	if s.redisRepo == nil {
		return s.likeRepo.CountByArticleID(articleID)
	}

	ctx := context.Background()
	count, err := s.redisRepo.HGet(ctx, articleLikeCountKey, strconv.Itoa(articleID))
	if errors.Is(err, redis.Nil) {
		dbCount, err := s.likeRepo.CountByArticleID(articleID)
		if err != nil {
			return 0, err
		}
		err = s.redisRepo.HSet(ctx, articleLikeCountKey, strconv.Itoa(articleID), dbCount)
		if err != nil {
			logger.Errorf("更新值失败")
			return dbCount, err
		}
		return dbCount, nil
	}
	if err != nil {
		logger.Errorf("获取点赞数失败：article_id=%d, err=%v", articleID, err)
		return 0, err
	}
	return strconv.ParseInt(count, 10, 64)
}

func (s *likeService) IsLiked(userID, articleID int) (bool, error) {
	if articleID <= 0 || userID <= 0 {
		return false, fmt.Errorf("参数错误")
	}

	if s.redisRepo == nil {
		like, err := s.likeRepo.FindByArticleAndUser(articleID, userID)
		if err != nil {
			return false, err
		}
		return like != nil && like.Status == 1, nil
	}

	ctx := context.Background()
	articleLikesKey := s.getArticleLikesKey(articleID)
	return s.redisRepo.SIsMember(ctx, articleLikesKey, userID)
}

func (s *likeService) BatchGetLikeCounts(articleIDs []int) (map[int]int64, error) {
	result := make(map[int]int64)
	if len(articleIDs) == 0 {
		return result, nil
	}

	if s.redisRepo == nil {
		counts, err := s.likeRepo.CountByArticleIDs(articleIDs)
		if err != nil {
			return nil, err
		}
		for _, id := range articleIDs {
			result[id] = counts[id]
		}
		return result, nil
	}

	ctx := context.Background()
	keys := make([]string, len(articleIDs))
	for i, id := range articleIDs {
		keys[i] = strconv.Itoa(id)
	}

	values, err := s.redisRepo.HMGet(ctx, articleLikeCountKey, keys...)
	if err != nil {
		logger.Errorf("批量获取点赞数失败：err=%v", err)
		return nil, err
	}

	for i, v := range values {
		if v != nil {
			if count, ok := v.(int64); ok {
				result[articleIDs[i]] = count
			} else if s, ok := v.(string); ok {
				if c, err := strconv.ParseInt(s, 10, 64); err == nil {
					result[articleIDs[i]] = c
				}
			}
		} else {
			count, err := s.likeRepo.CountByArticleID(articleIDs[i])
			if err == nil {
				result[articleIDs[i]] = count
				_ = s.redisRepo.HSet(ctx, articleLikeCountKey, strconv.Itoa(articleIDs[i]), count)
			}
		}
	}

	return result, nil
}

func (s *likeService) BatchCheckLiked(userID int, articleIDs []int) (map[int]bool, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("参数错误")
	}

	result := make(map[int]bool)
	if len(articleIDs) == 0 {
		return result, nil
	}

	if s.redisRepo == nil {
		return s.likeRepo.FindUserLikedArticleIDs(userID, articleIDs)
	}

	ctx := context.Background()
	userLikedKey := s.getUserLikedKey(userID)

	for _, articleID := range articleIDs {
		isMember, err := s.redisRepo.SIsMember(ctx, userLikedKey, articleID)
		if err != nil {
			logger.Errorf("检查点赞状态失败：user_id=%d, article_id=%d, err=%v", userID, articleID, err)
			continue
		}
		result[articleID] = isMember
	}

	return result, nil
}

func (s *likeService) SyncLikesToDB() error {
	if s.redisRepo == nil {
		return nil
	}

	ctx := context.Background()

	keys, err := s.redisRepo.Keys(ctx, "article:likes:*")
	if err != nil {
		logger.Errorf("获取点赞 keys 失败：err=%v", err)
		return err
	}

	for _, key := range keys {
		var articleID int
		if _, err := fmt.Sscanf(key, articleLikesKeyPrefix, &articleID); err != nil {
			continue
		}

		userIDs, err := s.redisRepo.SMembers(ctx, key)
		if err != nil {
			logger.Errorf("获取文章点赞用户失败：article_id=%d, err=%v", articleID, err)
			continue
		}

		for _, userIDStr := range userIDs {
			userID, _ := strconv.Atoi(userIDStr)
			if userID > 0 {
				s.syncLikeToDB(userID, articleID)
			}
		}
	}

	logger.Info("点赞数据同步完成")
	return nil
}

// 点赞取消点赞
func (s *likeService) syncLikeToDB(userID, articleID int) {
	like, err := s.likeRepo.FindByArticleAndUser(articleID, userID)
	if err != nil {
		logger.Errorf("查询点赞记录失败：article_id=%d, user_id=%d, err=%v", articleID, userID, err)
		return
	}

	if like == nil {
		like = &entity.Like{
			ArticleID: articleID,
			UserID:    userID,
			Status:    1,
		}
		if err := s.likeRepo.Create(like); err != nil {
			logger.Errorf("创建点赞记录失败：article_id=%d, user_id=%d, err=%v", articleID, userID, err)
		}
	} else if like.Status == 0 {
		like.Status = 1
		if err := s.likeRepo.Update(like); err != nil {
			logger.Errorf("更新点赞记录失败：article_id=%d, user_id=%d, err=%v", articleID, userID, err)
		}
	}
}

func (s *likeService) syncUnlikeToDB(userID, articleID int) {
	like, err := s.likeRepo.FindByArticleAndUser(articleID, userID)
	if err != nil {
		logger.Errorf("查询点赞记录失败：article_id=%d, user_id=%d, err=%v", articleID, userID, err)
		return
	}

	if like != nil && like.Status == 1 {
		like.Status = 0
		if err := s.likeRepo.Update(like); err != nil {
			logger.Errorf("更新点赞记录失败：article_id=%d, user_id=%d, err=%v", articleID, userID, err)
		}
	}
}

func (s *likeService) InitLikeCacheFromDB() error {
	if s.redisRepo == nil {
		return nil
	}

	ctx := context.Background()

	likes, err := s.likeRepo.FindAllActiveLikes()
	if err != nil {
		return err
	}

	articleIDs := make(map[int]struct{})
	for _, like := range likes {
		articleIDs[like.ArticleID] = struct{}{}
		articleLikesKey := s.getArticleLikesKey(like.ArticleID)
		userLikedKey := s.getUserLikedKey(like.UserID)

		pipe := s.redisRepo.Pipeline()
		pipe.SAdd(ctx, articleLikesKey, like.UserID)
		pipe.SAdd(ctx, userLikedKey, like.ArticleID)
		pipe.Expire(ctx, articleLikesKey, 7*24*time.Hour)
		pipe.Expire(ctx, userLikedKey, 7*24*time.Hour)
		if _, execErr := pipe.Exec(ctx); execErr != nil {
			logger.Errorf("初始化点赞缓存失败：article_id=%d, user_id=%d, err=%v", like.ArticleID, like.UserID, execErr)
		}
	}

	if len(articleIDs) > 0 {
		ids := make([]int, 0, len(articleIDs))
		for id := range articleIDs {
			ids = append(ids, id)
		}
		counts, err := s.likeRepo.CountByArticleIDs(ids)
		if err != nil {
			return err
		}
		for articleID, count := range counts {
			_ = s.redisRepo.HSet(ctx, articleLikeCountKey, strconv.Itoa(articleID), count)
		}
	}

	logger.Info("点赞缓存初始化完成")
	return nil
}
