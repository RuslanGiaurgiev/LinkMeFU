package service

import (
	"errors"
	"linkmefu/internal/model"
	"linkmefu/internal/repository"
	"linkmefu/internal/utils"
)

type ProfileService struct {
	userRepo repository.UserRepository
	postRepo repository.PostRepository
}

func NewProfileService(userRepo repository.UserRepository, postRepo repository.PostRepository) *ProfileService {
	return &ProfileService{
		userRepo: userRepo,
		postRepo: postRepo,
	}
}

func (s *ProfileService) GetProfile(userID int) (*model.User, error) {
	return s.userRepo.GetUserByID(userID)
}

func (s *ProfileService) UpdateProfile(userID int, updates *model.User) error {
	// Получаем текущего пользователя
	currentUser, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return err
	}

	// Обновляем только разрешенные поля
	currentUser.Username = updates.Username
	currentUser.Bio = updates.Bio
	currentUser.IsTeacher = updates.IsTeacher

	// Валидация username
	if currentUser.Username == "" {
		return errors.New("username cannot be empty")
	}

	// Проверяем уникальность username
	existingUser, err := s.userRepo.GetUserByUsername(currentUser.Username)
	if err != nil {
		return err
	}
	if existingUser != nil && existingUser.ID != userID {
		return errors.New("username already taken")
	}

	return s.userRepo.UpdateUser(currentUser)
}

func (s *ProfileService) GetUserPosts(userID int) ([]*model.Post, error) {
	return s.postRepo.GetPostsByUser(userID)
}

func (s *ProfileService) SyncWithGitHub(userID int, githubUsername string) error {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return err
	}

	user.GitHubUsername = githubUsername

	// Получаем данные из GitHub
	githubData, err := utils.FetchGitHubProfile(githubUsername)
	if err != nil {
		return err
	}

	// Обновляем данные пользователя
	if githubData.Name != "" && user.Username == generateUsernameFromEmail(user.Email) {
		user.Username = githubData.Name
	}
	if githubData.Bio != "" {
		user.Bio = githubData.Bio
	}
	if githubData.AvatarURL != "" {
		user.AvatarURL = githubData.AvatarURL
	}

	return s.userRepo.UpdateUser(user)
}
