package responses

type ArticleStatsResponse struct {
	ArticleCount      int `json:"article_count"`
	CommentCount      int `json:"comment_count"`
	ReceivedLikeCount int `json:"received_like_count"`
}
