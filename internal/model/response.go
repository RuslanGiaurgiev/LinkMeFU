package model

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type FeedResponse struct {
	Posts []*Post `json:"posts"`
	Total int     `json:"total"`
}
