package request

type ToggleLikeRequest struct {
	ArticleID int `json:"article_id" binding:"required,min=1"`
}

type BatchLikeCountRequest struct {
	ArticleIDs []int `json:"article_ids" binding:"required,min=1,dive,min=1"`
}

type BatchCheckLikedRequest struct {
	ArticleIDs []int `json:"article_ids" binding:"required,min=1,dive,min=1"`
}
