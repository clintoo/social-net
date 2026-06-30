package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"fakebook/backend/pkg/db/sqlite"
	"fakebook/backend/pkg/models"

	"github.com/google/uuid"
)

// GetFeed returns posts that the logged-in user has permission to see
func GetFeed(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	sortType := r.URL.Query().Get("sort") // "latest" or "top"

	// Privacy Rules:
	// A user can see a post if:
	// 1. It is public AND not in a group (or in a group they belong to)
	// 2. The viewer is the author
	// 3. The post is "followers" (almost_private) AND the viewer follows the author (accepted status)
	// 4. The post is "private" and the viewer is in the `post_viewers` list
	// 5. If the post belongs to a group, the viewer must be a member or owner of that group
	query := `
		SELECT p.id, p.author_id, p.group_id, p.text, p.image_url, p.privacy, p.created_at,
		       (SELECT COUNT(*) FROM likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       EXISTS(SELECT 1 FROM saves WHERE post_id = p.id AND user_id = ?) AS saved
		FROM posts p
		WHERE 
			-- Author can always see their own posts
			(p.author_id = ?)
			OR
			(
				-- Check group posts constraint first
				(p.group_id IS NULL OR EXISTS(
					SELECT 1 FROM group_members WHERE group_id = p.group_id AND user_id = ? AND status IN ('member', 'owner')
				))
				AND
				(
					-- Post is public
					(p.privacy = 'public')
					OR
					-- Post is followers-only and viewer follows author
					(p.privacy = 'followers' AND EXISTS(
						SELECT 1 FROM followers WHERE follower_id = ? AND following_id = p.author_id AND status = 'accepted'
					))
					OR
					-- Post is private and viewer is in custom viewers list
					(p.privacy = 'private' AND EXISTS(
						SELECT 1 FROM post_viewers WHERE post_id = p.id AND user_id = ?
					))
				)
			)
	`

	if sortType == "top" {
		query += " ORDER BY likes_count DESC, p.created_at DESC"
	} else {
		query += " ORDER BY p.created_at DESC"
	}

	rows, err := sqlite.DB.Query(query, me.ID, me.ID, me.ID, me.ID, me.ID, me.ID)
	if err != nil {
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := []models.Post{}
	for rows.Next() {
		var p models.Post
		var groupID sql.NullString
		var imgURL sql.NullString
		err := rows.Scan(
			&p.ID, &p.AuthorID, &groupID, &p.Text, &imgURL, &p.Privacy, &p.CreatedAt,
			&p.Likes, &p.Comments, &p.Liked, &p.Saved,
		)
		if err == nil {
			if groupID.Valid {
				p.GroupID = groupID.String
			}
			if imgURL.Valid {
				p.Image = imgURL.String
			}
			posts = append(posts, p)
		} else {
			println("Scan error:", err.Error())
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// GetUserPosts returns posts created by a specific user, checking privacy permissions
func GetUserPosts(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	targetUserID := parts[3]

	// Check if target is private and current user does not follow them (and is not themselves)
	if targetUserID != me.ID {
		var isPrivate bool
		err := sqlite.DB.QueryRow("SELECT is_private FROM users WHERE id = ?", targetUserID).Scan(&isPrivate)
		if err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		if isPrivate {
			var isFollowing bool
			_ = sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM followers WHERE follower_id = ? AND following_id = ? AND status = 'accepted')", me.ID, targetUserID).Scan(&isFollowing)
			if !isFollowing {
				// Viewer is not authorized to see posts of this private profile
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode([]models.Post{})
				return
			}
		}
	}

	// Fetch posts of target user that viewer has permission to see
	query := `
		SELECT p.id, p.author_id, p.group_id, p.text, p.image_url, p.privacy, p.created_at,
		       (SELECT COUNT(*) FROM likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       EXISTS(SELECT 1 FROM saves WHERE post_id = p.id AND user_id = ?) AS saved
		FROM posts p
		WHERE p.author_id = ?
		  AND (
		      p.author_id = ?
		      OR p.privacy = 'public'
		      OR (p.privacy = 'followers' AND EXISTS(
		          SELECT 1 FROM followers WHERE follower_id = ? AND following_id = p.author_id AND status = 'accepted'
		      ))
		      OR (p.privacy = 'private' AND EXISTS(
		          SELECT 1 FROM post_viewers WHERE post_id = p.id AND user_id = ?
		      ))
		  )
		ORDER BY p.created_at DESC
	`

	rows, err := sqlite.DB.Query(query, me.ID, me.ID, targetUserID, me.ID, me.ID, me.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := []models.Post{}
	for rows.Next() {
		var p models.Post
		var groupID sql.NullString
		var imgURL sql.NullString
		err := rows.Scan(
			&p.ID, &p.AuthorID, &groupID, &p.Text, &imgURL, &p.Privacy, &p.CreatedAt,
			&p.Likes, &p.Comments, &p.Liked, &p.Saved,
		)
		if err == nil {
			if groupID.Valid {
				p.GroupID = groupID.String
			}
			if imgURL.Valid {
				p.Image = imgURL.String
			}
			posts = append(posts, p)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// GetPost returns a single post by ID
func GetPost(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	postID := parts[3]

	var p models.Post
	var groupID sql.NullString
	var imgURL sql.NullString

	query := `
		SELECT p.id, p.author_id, p.group_id, p.text, p.image_url, p.privacy, p.created_at,
		       (SELECT COUNT(*) FROM likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       EXISTS(SELECT 1 FROM saves WHERE post_id = p.id AND user_id = ?) AS saved
		FROM posts p
		WHERE p.id = ?
	`
	err := sqlite.DB.QueryRow(query, me.ID, me.ID, postID).Scan(
		&p.ID, &p.AuthorID, &groupID, &p.Text, &imgURL, &p.Privacy, &p.CreatedAt,
		&p.Likes, &p.Comments, &p.Liked, &p.Saved,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Post not found", http.StatusNotFound)
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	if groupID.Valid {
		p.GroupID = groupID.String
	}
	if imgURL.Valid {
		p.Image = imgURL.String
	}

	// Verify privacy clearance
	if p.AuthorID != me.ID {
		if p.GroupID != "" {
			var isMember bool
			_ = sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status IN ('member', 'owner'))", p.GroupID, me.ID).Scan(&isMember)
			if !isMember {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		} else if p.Privacy == "followers" {
			var isFollowing bool
			_ = sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM followers WHERE follower_id = ? AND following_id = ? AND status = 'accepted')", me.ID, p.AuthorID).Scan(&isFollowing)
			if !isFollowing {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		} else if p.Privacy == "private" {
			var isAllowed bool
			_ = sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM post_viewers WHERE post_id = ? AND user_id = ?)", p.ID, me.ID).Scan(&isAllowed)
			if !isAllowed {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// CreatePost creates a post
func CreatePost(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Text            string   `json:"text"`
		Image           string   `json:"image"`
		Privacy         string   `json:"privacy"` // "public", "followers", "private"
		GroupID         string   `json:"groupId"`
		AllowedFollowers []string `json:"allowedFollowers"` // List of user IDs for custom private view
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input data", http.StatusBadRequest)
		return
	}

	postID := uuid.New().String()
	var groupIDVal interface{}
	if req.GroupID != "" {
		groupIDVal = req.GroupID
	} else {
		groupIDVal = nil
	}

	privacyVal := "public"
	if req.Privacy == "followers" || req.Privacy == "private" {
		privacyVal = req.Privacy
	}

	_, err := sqlite.DB.Exec(`
		INSERT INTO posts (id, author_id, group_id, text, image_url, privacy)
		VALUES (?, ?, ?, ?, ?, ?)
	`, postID, me.ID, groupIDVal, req.Text, req.Image, privacyVal)
	if err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	// Insert custom viewers if post is private
	if privacyVal == "private" {
		for _, followerID := range req.AllowedFollowers {
			_, _ = sqlite.DB.Exec("INSERT INTO post_viewers (post_id, user_id) VALUES (?, ?)", postID, followerID)
		}
	}

	// Fetch created post
	p := models.Post{
		ID:        postID,
		AuthorID:  me.ID,
		GroupID:   req.GroupID,
		Text:      req.Text,
		Image:     req.Image,
		Privacy:   privacyVal,
		CreatedAt: time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// ToggleLike toggles like status on post
func ToggleLike(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	postID := parts[3]

	var exists bool
	err := sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM likes WHERE post_id = ? AND user_id = ?)", postID, me.ID).Scan(&exists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if exists {
		_, _ = sqlite.DB.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?", postID, me.ID)
	} else {
		likeID := uuid.New().String()
		_, _ = sqlite.DB.Exec("INSERT INTO likes (id, user_id, post_id) VALUES (?, ?, ?)", likeID, me.ID, postID)
	}

	// Return updated post
	GetPost(w, r)
}

// ToggleSave saves/unsaves post
func ToggleSave(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	postID := parts[3]

	var exists bool
	err := sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM saves WHERE post_id = ? AND user_id = ?)", postID, me.ID).Scan(&exists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if exists {
		_, _ = sqlite.DB.Exec("DELETE FROM saves WHERE post_id = ? AND user_id = ?", postID, me.ID)
	} else {
		_, _ = sqlite.DB.Exec("INSERT INTO saves (user_id, post_id) VALUES (?, ?)", me.ID, postID)
	}

	// Return updated post
	GetPost(w, r)
}

// GetComments returns comments for a post
func GetComments(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	postID := parts[3]

	rows, err := sqlite.DB.Query(`
		SELECT id, post_id, author_id, parent_id, text, image_url, created_at,
		       (SELECT COUNT(*) FROM likes WHERE comment_id = comments.id) AS likes_count,
		       (SELECT EXISTS(SELECT 1 FROM likes WHERE comment_id = comments.id AND user_id = ?)) AS liked
		FROM comments
		WHERE post_id = ?
		ORDER BY created_at ASC
	`, me.ID, postID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	comments := []models.Comment{}
	for rows.Next() {
		var c models.Comment
		var parentID sql.NullString
		var imgURL sql.NullString
		err := rows.Scan(&c.ID, &c.PostID, &c.AuthorID, &parentID, &c.Text, &imgURL, &c.CreatedAt, &c.Likes, &c.Liked)
		if err == nil {
			if parentID.Valid {
				c.ParentID = parentID.String
			}
			if imgURL.Valid {
				c.Image = imgURL.String
			}
			comments = append(comments, c)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}

// AddComment adds a comment
func AddComment(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	postID := parts[3]

	var req struct {
		Text     string `json:"text"`
		Image    string `json:"image"`
		ParentID string `json:"parentId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input data", http.StatusBadRequest)
		return
	}

	var parentID sql.NullString
	if req.ParentID != "" {
		parentID.String = req.ParentID
		parentID.Valid = true
	}

	commentID := uuid.New().String()
	_, err := sqlite.DB.Exec(`
		INSERT INTO comments (id, post_id, author_id, parent_id, text, image_url)
		VALUES (?, ?, ?, ?, ?, ?)
	`, commentID, postID, me.ID, parentID, req.Text, req.Image)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	c := models.Comment{
		ID:        commentID,
		PostID:    postID,
		AuthorID:  me.ID,
		ParentID:  req.ParentID,
		Text:      req.Text,
		Image:     req.Image,
		CreatedAt: time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

// GetSavedPosts returns all saved posts of current user
func GetSavedPosts(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	query := `
		SELECT p.id, p.author_id, p.group_id, p.text, p.image_url, p.privacy, p.created_at,
		       (SELECT COUNT(*) FROM likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       1 AS saved
		FROM saves s
		JOIN posts p ON s.post_id = p.id
		WHERE s.user_id = ?
		ORDER BY s.created_at DESC
	`

	rows, err := sqlite.DB.Query(query, me.ID, me.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := []models.Post{}
	for rows.Next() {
		var p models.Post
		var groupID sql.NullString
		var imgURL sql.NullString
		err := rows.Scan(
			&p.ID, &p.AuthorID, &groupID, &p.Text, &imgURL, &p.Privacy, &p.CreatedAt,
			&p.Likes, &p.Comments, &p.Liked, &p.Saved,
		)
		if err == nil {
			if groupID.Valid {
				p.GroupID = groupID.String
			}
			if imgURL.Valid {
				p.Image = imgURL.String
			}
			posts = append(posts, p)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// GetAuthorDetails returns a simple author details structure
func GetAuthorDetails(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	authorID := parts[4]

	var u models.User
	err := sqlite.DB.QueryRow(`
		SELECT id, email, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_private, created_at
		FROM users WHERE id = ?
	`, authorID).Scan(
		&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.DateOfBirth,
		&u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPrivate, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	u.PopulateDerived()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

// ToggleCommentLike toggles like status on a comment
func ToggleCommentLike(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	commentID := parts[3]

	var exists bool
	err := sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM likes WHERE comment_id = ? AND user_id = ?)", commentID, me.ID).Scan(&exists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if exists {
		_, _ = sqlite.DB.Exec("DELETE FROM likes WHERE comment_id = ? AND user_id = ?", commentID, me.ID)
	} else {
		likeID := uuid.New().String()
		_, _ = sqlite.DB.Exec("INSERT INTO likes (id, user_id, comment_id) VALUES (?, ?, ?)", likeID, me.ID, commentID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

// GetGroupPosts returns posts for a specific group
func GetGroupPosts(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	groupID := parts[3] // URL format is /api/groups/{id}/posts

	// Verify group exists and check privacy
	var isPrivate bool
	var creatorID string
	err := sqlite.DB.QueryRow("SELECT is_private, creator_id FROM groups WHERE id = ?", groupID).Scan(&isPrivate, &creatorID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Group not found", http.StatusNotFound)
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	// If private, viewer must be a member or owner
	if isPrivate && creatorID != me.ID {
		var isMember bool
		_ = sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status IN ('member', 'owner'))", groupID, me.ID).Scan(&isMember)
		if !isMember {
			http.Error(w, "Access denied to private group", http.StatusForbidden)
			return
		}
	}

	rows, err := sqlite.DB.Query(`
		SELECT p.id, p.author_id, p.group_id, p.text, p.image_url, p.privacy, p.created_at,
		       (SELECT COUNT(*) FROM likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       EXISTS(SELECT 1 FROM saves WHERE post_id = p.id AND user_id = ?) AS saved
		FROM posts p
		WHERE p.group_id = ?
		ORDER BY p.created_at DESC
	`, me.ID, me.ID, groupID)
	if err != nil {
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := []models.Post{}
	for rows.Next() {
		var p models.Post
		var groupIDVal sql.NullString
		var imgURL sql.NullString
		err := rows.Scan(
			&p.ID, &p.AuthorID, &groupIDVal, &p.Text, &imgURL, &p.Privacy, &p.CreatedAt,
			&p.Likes, &p.Comments, &p.Liked, &p.Saved,
		)
		if err == nil {
			if groupIDVal.Valid {
				p.GroupID = groupIDVal.String
			}
			if imgURL.Valid {
				p.Image = imgURL.String
			}
			posts = append(posts, p)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}
