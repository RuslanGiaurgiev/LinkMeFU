package model

import "time"

type Post struct {
	ID          int          `json:"id"`
	Content     string       `json:"content"`
	Link        string       `json:"link,omitempty"`
	LinkPreview *LinkPreview `json:"link_preview,omitempty"`
	IsAnonymous bool         `json:"is_anonymous"`
	AuthorID    int          `json:"author_id"`
	Author      *User        `json:"author,omitempty"`
	ParentID    *int         `json:"parent_id,omitempty"`
	Replies     []*Post      `json:"replies,omitempty"`
	LikesCount  int          `json:"likes_count"`
	UserLiked   bool         `json:"user_liked"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type LinkPreview struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
	URL         string `json:"url"`
}

type Reaction struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	UserID    int       `json:"user_id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"` // ДОБАВЬТЕ ЭТУ СТРОКУ
}

type Report struct {
	ID         int       `json:"id"`
	PostID     int       `json:"post_id"`
	ReporterID int       `json:"reporter_id"`
	Reason     string    `json:"reason"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}
