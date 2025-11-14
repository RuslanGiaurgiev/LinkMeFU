package repository

import "linkmefu/internal/model"

type UserRepository interface {
	CreateUser(user *model.User) error
	GetUserByID(id int) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
	GetUserByUsername(username string) (*model.User, error)
	UpdateUser(user *model.User) error
	CreateMagicLink(link *model.MagicLink) error
	GetMagicLink(token string) (*model.MagicLink, error)
	MarkMagicLinkUsed(token string) error
}

type PostRepository interface {
	CreatePost(post *model.Post) error
	GetPostByID(id int) (*model.Post, error)
	GetFeed(offset, limit int, teacherOnly bool) ([]*model.Post, int, error)
	GetPostsByUser(userID int) ([]*model.Post, error)
	GetReplies(postID int) ([]*model.Post, error)
	DeletePost(id int) error
}

type ReactionRepository interface {
	CreateReaction(reaction *model.Reaction) error
	DeleteReaction(postID, userID int) error
	GetReaction(postID, userID int) (*model.Reaction, error)
	GetLikesCount(postID int) (int, error)
}

type ReportRepository interface {
	CreateReport(report *model.Report) error
	GetPendingReports() ([]*model.Report, error)
	UpdateReportStatus(id int, status string) error
}
