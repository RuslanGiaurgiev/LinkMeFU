package service

import (
	"linkmefu/internal/model"
	"linkmefu/internal/repository"
)

type FeedService struct {
	postRepo repository.PostRepository
}

func NewFeedService(postRepo repository.PostRepository) *FeedService {
	return &FeedService{
		postRepo: postRepo,
	}
}

func (s *FeedService) GetGlobalFeed(offset, limit int) (*model.FeedResponse, error) {
	return s.getFeed(offset, limit, false)
}

func (s *FeedService) GetTeachersFeed(offset, limit int) (*model.FeedResponse, error) {
	return s.getFeed(offset, limit, true)
}

func (s *FeedService) getFeed(offset, limit int, teacherOnly bool) (*model.FeedResponse, error) {
	posts, total, err := s.postRepo.GetFeed(offset, limit, teacherOnly)
	if err != nil {
		return nil, err
	}

	return &model.FeedResponse{
		Posts: posts,
		Total: total,
	}, nil
}
