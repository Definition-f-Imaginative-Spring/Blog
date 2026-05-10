package responses

type FilePathResponse struct {
	Path string `json:"path"`
}

type AsyncTaskResponse struct {
	Queued bool   `json:"queued"`
	MsgID  string `json:"msg_id"`
}

type UnreadCountResponse struct {
	UnreadCount int64 `json:"unread_count"`
}
