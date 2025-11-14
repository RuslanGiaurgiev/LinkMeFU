package postgres

import (
	"database/sql"
	"linkmefu/internal/model"
)

type reactionRepository struct {
	db *sql.DB
}

func NewReactionRepository(db *sql.DB) *reactionRepository {
	return &reactionRepository{db: db}
}

func (r *reactionRepository) CreateReaction(reaction *model.Reaction) error {
	query := `INSERT INTO reactions (post_id, user_id, type) VALUES ($1, $2, $3) RETURNING id, created_at`
	return r.db.QueryRow(query, reaction.PostID, reaction.UserID, reaction.Type).Scan(&reaction.ID, &reaction.CreatedAt)
}

func (r *reactionRepository) DeleteReaction(postID, userID int) error {
	query := `DELETE FROM reactions WHERE post_id = $1 AND user_id = $2`
	_, err := r.db.Exec(query, postID, userID)
	return err
}

func (r *reactionRepository) GetReaction(postID, userID int) (*model.Reaction, error) {
	reaction := &model.Reaction{}
	query := `SELECT id, post_id, user_id, type, created_at FROM reactions WHERE post_id = $1 AND user_id = $2`

	err := r.db.QueryRow(query, postID, userID).Scan(
		&reaction.ID, &reaction.PostID, &reaction.UserID, &reaction.Type, &reaction.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return reaction, err
}

func (r *reactionRepository) GetLikesCount(postID int) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM reactions WHERE post_id = $1 AND type = 'like'`
	err := r.db.QueryRow(query, postID).Scan(&count)
	return count, err
}

func (r *reactionRepository) GetUserReaction(postID, userID int) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM reactions WHERE post_id = $1 AND user_id = $2 AND type = 'like')`
	err := r.db.QueryRow(query, postID, userID).Scan(&exists)
	return exists, err
}
