package postgres

import (
	"database/sql"
	"encoding/json"
	"linkmefu/internal/model"
	"log"
)

type postRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *postRepository {
	return &postRepository{db: db}
}

func (r *postRepository) CreatePost(post *model.Post) error {
	log.Printf("🎯 REPOSITORY: Creating post - Content: '%s', AuthorID: %d, Anonymous: %t",
		post.Content, post.AuthorID, post.IsAnonymous)

	// ПРОСТОЙ запрос без link и link_preview
	query := `
        INSERT INTO posts (content, is_anonymous, author_id)
        VALUES ($1, $2, $3)
        RETURNING id, created_at, updated_at`

	err := r.db.QueryRow(
		query,
		post.Content,
		post.IsAnonymous,
		post.AuthorID,
	).Scan(&post.ID, &post.CreatedAt, &post.UpdatedAt)

	if err != nil {
		log.Printf("❌ REPOSITORY DATABASE ERROR: %v", err)
		log.Printf("❌ Query: %s", query)
		log.Printf("❌ Params: '%s', %t, %d", post.Content, post.IsAnonymous, post.AuthorID)
		return err
	}

	log.Printf("✅ REPOSITORY SUCCESS: Post created with ID: %d", post.ID)
	return nil
}

func (r *postRepository) GetPostByID(id int) (*model.Post, error) {
	post := &model.Post{}
	var linkPreviewJSON []byte
	var parentID sql.NullInt64

	query := `
		SELECT p.id, p.content, p.link, p.link_preview, p.is_anonymous, 
		       p.author_id, p.parent_id, p.created_at, p.updated_at,
		       u.username, u.avatar_url, u.is_teacher
		FROM posts p
		LEFT JOIN users u ON p.author_id = u.id
		WHERE p.id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&post.ID, &post.Content, &post.Link, &linkPreviewJSON, &post.IsAnonymous,
		&post.AuthorID, &parentID, &post.CreatedAt, &post.UpdatedAt,
		&post.Author.Username, &post.Author.AvatarURL, &post.Author.IsTeacher,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if parentID.Valid {
		parentIDInt := int(parentID.Int64)
		post.ParentID = &parentIDInt
	}

	if linkPreviewJSON != nil {
		var linkPreview model.LinkPreview
		if err := json.Unmarshal(linkPreviewJSON, &linkPreview); err == nil {
			post.LinkPreview = &linkPreview
		}
	}

	return post, nil
}

func (r *postRepository) GetFeed(offset, limit int, teacherOnly bool) ([]*model.Post, int, error) {
	var posts []*model.Post
	var total int

	// Получаем общее количество
	countQuery := `SELECT COUNT(*) FROM posts p WHERE p.parent_id IS NULL`
	if teacherOnly {
		countQuery += ` JOIN users u ON p.author_id = u.id AND u.is_teacher = true`
	}
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Получаем посты
	query := `
		SELECT p.id, p.content, p.link, p.link_preview, p.is_anonymous, 
		       p.author_id, p.created_at, p.updated_at,
		       u.username, u.avatar_url, u.is_teacher,
		       (SELECT COUNT(*) FROM reactions r WHERE r.post_id = p.id) as likes_count
		FROM posts p
		LEFT JOIN users u ON p.author_id = u.id
		WHERE p.parent_id IS NULL`

	if teacherOnly {
		query += ` AND u.is_teacher = true`
	}

	query += ` ORDER BY p.created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		post := &model.Post{Author: &model.User{}}
		var linkPreviewJSON []byte

		err := rows.Scan(
			&post.ID, &post.Content, &post.Link, &linkPreviewJSON, &post.IsAnonymous,
			&post.AuthorID, &post.CreatedAt, &post.UpdatedAt,
			&post.Author.Username, &post.Author.AvatarURL, &post.Author.IsTeacher,
			&post.LikesCount,
		)

		if err != nil {
			return nil, 0, err
		}

		if linkPreviewJSON != nil {
			var linkPreview model.LinkPreview
			if err := json.Unmarshal(linkPreviewJSON, &linkPreview); err == nil {
				post.LinkPreview = &linkPreview
			}
		}

		posts = append(posts, post)
	}

	return posts, total, nil
}

func (r *postRepository) GetPostsByUser(userID int) ([]*model.Post, error) {
	var posts []*model.Post

	query := `
		SELECT p.id, p.content, p.link, p.link_preview, p.is_anonymous, 
		       p.author_id, p.created_at, p.updated_at,
		       u.username, u.avatar_url, u.is_teacher,
		       (SELECT COUNT(*) FROM reactions r WHERE r.post_id = p.id) as likes_count
		FROM posts p
		LEFT JOIN users u ON p.author_id = u.id
		WHERE p.author_id = $1 AND p.parent_id IS NULL
		ORDER BY p.created_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		post := &model.Post{Author: &model.User{}}
		var linkPreviewJSON []byte

		err := rows.Scan(
			&post.ID, &post.Content, &post.Link, &linkPreviewJSON, &post.IsAnonymous,
			&post.AuthorID, &post.CreatedAt, &post.UpdatedAt,
			&post.Author.Username, &post.Author.AvatarURL, &post.Author.IsTeacher,
			&post.LikesCount,
		)

		if err != nil {
			return nil, err
		}

		if linkPreviewJSON != nil {
			var linkPreview model.LinkPreview
			if err := json.Unmarshal(linkPreviewJSON, &linkPreview); err == nil {
				post.LinkPreview = &linkPreview
			}
		}

		posts = append(posts, post)
	}

	return posts, nil
}

func (r *postRepository) GetReplies(postID int) ([]*model.Post, error) {
	var replies []*model.Post

	query := `
		SELECT p.id, p.content, p.link, p.link_preview, p.is_anonymous, 
		       p.author_id, p.created_at, p.updated_at,
		       u.username, u.avatar_url, u.is_teacher,
		       (SELECT COUNT(*) FROM reactions r WHERE r.post_id = p.id) as likes_count
		FROM posts p
		LEFT JOIN users u ON p.author_id = u.id
		WHERE p.parent_id = $1
		ORDER BY p.created_at ASC`

	rows, err := r.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		post := &model.Post{Author: &model.User{}}
		var linkPreviewJSON []byte

		err := rows.Scan(
			&post.ID, &post.Content, &post.Link, &linkPreviewJSON, &post.IsAnonymous,
			&post.AuthorID, &post.CreatedAt, &post.UpdatedAt,
			&post.Author.Username, &post.Author.AvatarURL, &post.Author.IsTeacher,
			&post.LikesCount,
		)

		if err != nil {
			return nil, err
		}

		if linkPreviewJSON != nil {
			var linkPreview model.LinkPreview
			if err := json.Unmarshal(linkPreviewJSON, &linkPreview); err == nil {
				post.LinkPreview = &linkPreview
			}
		}

		replies = append(replies, post)
	}

	return replies, nil
}

func (r *postRepository) DeletePost(id int) error {
	query := `DELETE FROM posts WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
