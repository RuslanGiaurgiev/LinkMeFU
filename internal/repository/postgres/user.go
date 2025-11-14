package postgres

import (
	"database/sql"
	"linkmefu/internal/model"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *userRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(user *model.User) error {
	query := `
		INSERT INTO users (username, email, avatar_url, bio, github_username, is_teacher)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`

	return r.db.QueryRow(
		query,
		user.Username,
		user.Email,
		user.AvatarURL,
		user.Bio,
		user.GitHubUsername,
		user.IsTeacher,
	).Scan(&user.ID, &user.CreatedAt)
}

func (r *userRepository) GetUserByID(id int) (*model.User, error) {
	user := &model.User{}
	query := `SELECT id, username, email, avatar_url, bio, github_username, is_teacher, is_banned, created_at 
	          FROM users WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.AvatarURL,
		&user.Bio, &user.GitHubUsername, &user.IsTeacher, &user.IsBanned, &user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return user, err
}

func (r *userRepository) GetUserByEmail(email string) (*model.User, error) {
	user := &model.User{}
	query := `SELECT id, username, email, avatar_url, bio, github_username, is_teacher, is_banned, created_at 
	          FROM users WHERE email = $1`

	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.AvatarURL,
		&user.Bio, &user.GitHubUsername, &user.IsTeacher, &user.IsBanned, &user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return user, err
}

func (r *userRepository) GetUserByUsername(username string) (*model.User, error) {
	user := &model.User{}
	query := `SELECT id, username, email, avatar_url, bio, github_username, is_teacher, is_banned, created_at 
	          FROM users WHERE username = $1`

	err := r.db.QueryRow(query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.AvatarURL,
		&user.Bio, &user.GitHubUsername, &user.IsTeacher, &user.IsBanned, &user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return user, err
}

func (r *userRepository) UpdateUser(user *model.User) error {
	query := `
		UPDATE users 
		SET username = $1, avatar_url = $2, bio = $3, github_username = $4, is_teacher = $5
		WHERE id = $6`

	_, err := r.db.Exec(query, user.Username, user.AvatarURL, user.Bio, user.GitHubUsername, user.IsTeacher, user.ID)
	return err
}

func (r *userRepository) CreateMagicLink(link *model.MagicLink) error {
	query := `INSERT INTO magic_links (email, token, expires_at) VALUES ($1, $2, $3)`
	_, err := r.db.Exec(query, link.Email, link.Token, link.ExpiresAt)
	return err
}

func (r *userRepository) GetMagicLink(token string) (*model.MagicLink, error) {
	link := &model.MagicLink{}
	query := `SELECT id, email, token, expires_at, used, created_at FROM magic_links WHERE token = $1`

	err := r.db.QueryRow(query, token).Scan(
		&link.ID, &link.Email, &link.Token, &link.ExpiresAt, &link.Used, &link.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return link, err
}

func (r *userRepository) MarkMagicLinkUsed(token string) error {
	query := `UPDATE magic_links SET used = true WHERE token = $1`
	_, err := r.db.Exec(query, token)
	return err
}
