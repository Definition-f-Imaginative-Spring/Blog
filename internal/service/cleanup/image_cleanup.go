package cleanup

import (
	"Blog/internal/repository"
	"Blog/pkg/logger"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	articlesImageDir = "uploads/articles"
)

// ImageCleanup 图片清理器
type ImageCleanup struct {
	articleRepo repository.ArticleRepository
}

// NewImageCleanup 创建图片清理器
func NewImageCleanup(articleRepo repository.ArticleRepository) *ImageCleanup {
	return &ImageCleanup{articleRepo: articleRepo}
}

// Start 启动定时清理任务
func (c *ImageCleanup) Start() {
	// 每天凌晨3点执行清理
	go c.scheduleDaily(3, 0, c.cleanupOrphanImages)
}

// CleanNow 立即执行清理
func (c *ImageCleanup) CleanNow() {
	c.cleanupOrphanImages()
}

// scheduleDaily 定时每天执行
func (c *ImageCleanup) scheduleDaily(hour, minute int, job func()) {
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}

		timer := time.NewTimer(next.Sub(now))
		<-timer.C
		job()
	}
}

// cleanupOrphanImages 清理孤儿图片
func (c *ImageCleanup) cleanupOrphanImages() {
	logger.Info("开始清理孤儿图片...")

	// 获取所有文章
	articles, err := c.articleRepo.FindAll()
	if err != nil {
		logger.Errorf("获取文章列表失败: %v", err)
		return
	}

	// 收集所有被引用的图片路径（统一格式：不带前导/，使用/作为分隔符）
	referencedPaths := make(map[string]bool)
	for _, article := range articles {
		// 封面图
		if article.Cover != "" {
			// 统一路径格式
			coverPath := normalizePath(article.Cover)
			referencedPaths[coverPath] = true
			logger.Infof("文章 %d 引用封面: %s", article.ID, coverPath)
		}
		// 内容中的图片
		if article.Content != "" {
			paths := extractImagePaths(article.Content)
			for _, p := range paths {
				normalizedPath := normalizePath(p)
				referencedPaths[normalizedPath] = true
				logger.Infof("文章 %d 引用内容图片: %s", article.ID, normalizedPath)
			}
		}
	}

	logger.Infof("共发现 %d 个被引用的图片", len(referencedPaths))
	// DEBUG: 打印所有被引用的路径，用于排查
	for path := range referencedPaths {
		logger.Infof("引用路径: %s", path)
	}

	// 扫描目录并删除未被引用的文件
	deletedCount := 0
	err = filepath.Walk(articlesImageDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			logger.Warnf("扫描路径错误: %s, err=%v", path, err)
			return nil
		}
		if info.IsDir() {
			return nil
		}

		// 转换为统一格式
		uniformPath := normalizePath(path)

		// 检查是否被引用
		if !referencedPaths[uniformPath] {
			// 直接删除未被引用的文件（不跳过新文件）
			if err := os.Remove(path); err != nil {
				logger.Errorf("删除文件失败: %s, err=%v", path, err)
			} else {
				logger.Infof("删除孤儿图片: %s", path)
				deletedCount++
			}
		} else {
			logger.Infof("保留被引用文件: %s", uniformPath)
		}
		return nil
	})

	if err != nil {
		logger.Errorf("扫描目录失败: %v", err)
	}

	logger.Infof("图片清理完成，保留引用文件，删除 %d 个孤儿文件", deletedCount)
}

// normalizePath 统一路径格式
func normalizePath(path string) string {
	original := path
	// 处理完整 URL，提取路径部分
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		// 找到第三个 / 之后的路径
		idx := strings.Index(path, "://")
		if idx != -1 {
			rest := path[idx+3:]
			// 跳过主机名部分
			slashIdx := strings.Index(rest, "/")
			if slashIdx != -1 {
				path = rest[slashIdx+1:]
			}
		}
	}
	// 去除前导 /
	path = strings.TrimPrefix(path, "/")
	// 转换为正斜杠（统一 Windows 和 Linux 路径分隔符）
	path = strings.ReplaceAll(path, "\\", "/")
	logger.Infof("normalizePath: %s -> %s", original, path)
	return path
}

// extractImagePaths 从 Markdown/HTML 中提取图片路径
func extractImagePaths(content string) []string {
	var paths []string
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		// Markdown 格式: ![alt](path)
		if strings.Contains(line, "![") {
			start := strings.Index(line, "](")
			if start != -1 {
				start += 2
				end := strings.Index(line[start:], ")")
				if end != -1 {
					path := line[start : start+end]
					if strings.Contains(path, articlesImageDir) {
						paths = append(paths, path)
					}
				}
			}
		}
		// HTML 格式: <img src="path">
		if strings.Contains(line, "<img") {
			idx := strings.Index(line, "src=\"")
			if idx != -1 {
				idx += 5
				end := strings.Index(line[idx:], "\"")
				if end != -1 {
					path := line[idx : idx+end]
					if strings.Contains(path, articlesImageDir) {
						paths = append(paths, path)
					}
				}
			}
		}
	}

	return paths
}
