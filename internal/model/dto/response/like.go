package responses

type ToggleLikeResponse struct {
	Liked bool `json:"liked"`
}

type LikeCountResponse struct {
	ArticleID int   `json:"article_id"`
	LikeCount int64 `json:"like_count"`
}

type LikeStatusResponse struct {
	ArticleID int  `json:"article_id"`
	Liked     bool `json:"liked"`
}

type LikeCountItem struct {
	ArticleID int   `json:"article_id"`
	LikeCount int64 `json:"like_count"`
}

type BatchLikeCountResponse struct {
	Items []LikeCountItem `json:"items"`
}

type LikeStatusItem struct {
	ArticleID int  `json:"article_id"`
	Liked     bool `json:"liked"`
}

type BatchLikeStatusResponse struct {
	Items []LikeStatusItem `json:"items"`
}
