package service

import (
	"errors"
	"linkmefu/internal/model"
	"linkmefu/internal/repository"
	"linkmefu/internal/utils"
	"net/url"
	"strings"
)

type PostService struct {
	postRepo     repository.PostRepository
	reactionRepo repository.ReactionRepository
	userRepo     repository.UserRepository
}

func NewPostService(postRepo repository.PostRepository, reactionRepo repository.ReactionRepository, userRepo repository.UserRepository) *PostService {
	return &PostService{
		postRepo:     postRepo,
		reactionRepo: reactionRepo,
		userRepo:     userRepo,
	}
}

func (s *PostService) CreatePost(post *model.Post) error {
	// Валидация
	if err := s.validatePost(post); err != nil {
		return err
	}

	// Извлекаем ссылку из контента
	if link := extractLinkFromContent(post.Content); link != "" {
		post.Link = link
		// Получаем превью ссылки
		if preview, err := utils.GetLinkPreview(link); err == nil {
			post.LinkPreview = preview
		}
	}

	// Ограничиваем длину контента
	if len(post.Content) > 1000 {
		post.Content = post.Content[:1000]
	}

	return s.postRepo.CreatePost(post)
}

func (s *PostService) GetFeed(offset, limit int, teacherOnly bool) (*model.FeedResponse, error) {
	posts, total, err := s.postRepo.GetFeed(offset, limit, teacherOnly)
	if err != nil {
		return nil, err
	}

	// Загружаем ответы для каждого поста
	for _, post := range posts {
		replies, err := s.postRepo.GetReplies(post.ID)
		if err != nil {
			continue
		}
		post.Replies = replies
	}

	return &model.FeedResponse{
		Posts: posts,
		Total: total,
	}, nil
}

func (s *PostService) GetPostByID(id int) (*model.Post, error) {
	post, err := s.postRepo.GetPostByID(id)
	if err != nil {
		return nil, err
	}

	if post != nil {
		replies, err := s.postRepo.GetReplies(post.ID)
		if err != nil {
			return nil, err
		}
		post.Replies = replies
	}

	return post, nil
}

func (s *PostService) CreateReply(parentID int, reply *model.Post) error {
	// Проверяем существование родительского поста
	parent, err := s.postRepo.GetPostByID(parentID)
	if err != nil {
		return err
	}
	if parent == nil {
		return errors.New("parent post not found")
	}

	reply.ParentID = &parentID
	return s.CreatePost(reply)
}

func (s *PostService) ToggleLike(postID, userID int) error {
	// Проверяем существование поста
	post, err := s.postRepo.GetPostByID(postID)
	if err != nil {
		return err
	}
	if post == nil {
		return errors.New("post not found")
	}

	// Проверяем, не забанен ли пользователь
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return err
	}
	if user.IsBanned {
		return errors.New("user is banned")
	}

	// Проверяем, есть ли уже лайк
	existingReaction, err := s.reactionRepo.GetReaction(postID, userID)
	if err != nil {
		return err
	}

	if existingReaction != nil {
		// Удаляем лайк
		return s.reactionRepo.DeleteReaction(postID, userID)
	} else {
		// Добавляем лайк
		reaction := &model.Reaction{
			PostID: postID,
			UserID: userID,
			Type:   "like",
		}
		return s.reactionRepo.CreateReaction(reaction)
	}
}

func (s *PostService) validatePost(post *model.Post) error {
	if strings.TrimSpace(post.Content) == "" {
		return errors.New("post content cannot be empty")
	}

	if len(post.Content) > 1000 {
		return errors.New("post content too long")
	}

	return nil
}

func extractLinkFromContent(content string) string {
	words := strings.Fields(content)
	for _, word := range words {
		if strings.HasPrefix(word, "http://") || strings.HasPrefix(word, "https://") {
			if u, err := url.Parse(word); err == nil {
				return u.String()
			}
		}
	}
	return ""
}
