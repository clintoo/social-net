package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"social-net/internal/db/sqlite"
	"social-net/internal/middlewares"
	"social-net/internal/response"
)

func GetFeed(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	sortType := r.URL.Query().Get("sort")

	query := `
		SELECT p.id, p.user_id, p.content, p.privacy, p.created_at,
		       u.first_name, u.last_name, u.avatar_path,
		       (SELECT COUNT(*) FROM post_likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM post_likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       EXISTS(SELECT 1 FROM post_saves WHERE post_id = p.id AND user_id = ?) AS saved
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE
			(p.user_id = ?)
			OR
			(p.privacy = 'public')
			OR
			(p.privacy = 'almost_private' AND EXISTS(
				SELECT 1 FROM followers WHERE follower_id = ? AND following_id = p.user_id AND status = 'accepted'
			))
			OR
			(p.privacy = 'private' AND EXISTS(
				SELECT 1 FROM post_allowed_viewers v WHERE v.post_id = p.id AND v.user_id = ?
			))
	`
	if sortType == "top" {
		query += " ORDER BY likes_count DESC, p.created_at DESC"
	} else {
		query += " ORDER BY p.created_at DESC"
	}

	rows, err := sqlite.DB.Query(query, viewerID, viewerID, viewerID, viewerID, viewerID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	posts := scanPosts(rows)
	response.JSON(w, http.StatusOK, posts)
}

func GetUserPosts(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	profileID, err := pathID(r, "users")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	if profileID != viewerID {
		var isPrivate bool
		sqlite.DB.QueryRow("SELECT is_public = 0 FROM users WHERE id = ?", profileID).Scan(&isPrivate)
		if isPrivate {
			var isFollowing int
			sqlite.DB.QueryRow("SELECT 1 FROM followers WHERE follower_id = ? AND following_id = ? AND status = 'accepted'", viewerID, profileID).Scan(&isFollowing)
			if isFollowing == 0 {
				response.JSON(w, http.StatusOK, []map[string]any{})
				return
			}
		}
	}

	rows, err := sqlite.DB.Query(`
		SELECT p.id, p.user_id, p.content, p.privacy, p.created_at,
		       u.first_name, u.last_name, u.avatar_path,
		       (SELECT COUNT(*) FROM post_likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM post_likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       EXISTS(SELECT 1 FROM post_saves WHERE post_id = p.id AND user_id = ?) AS saved
		FROM posts p JOIN users u ON u.id = p.user_id
		WHERE p.user_id = ?
		  AND (
		      p.user_id = ?
		      OR p.privacy = 'public'
		      OR (p.privacy = 'almost_private' AND EXISTS(
		          SELECT 1 FROM followers WHERE follower_id = ? AND following_id = p.user_id AND status = 'accepted'
		      ))
		      OR (p.privacy = 'private' AND EXISTS(
		          SELECT 1 FROM post_allowed_viewers v WHERE v.post_id = p.id AND v.user_id = ?
		      ))
		  )
		ORDER BY p.created_at DESC
	`, viewerID, viewerID, profileID, viewerID, viewerID, viewerID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	response.JSON(w, http.StatusOK, scanPosts(rows))
}

func GetPost(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middlewares.GetUserID(r)
	postID, err := pathID(r, "posts")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT p.id, p.user_id, p.content, p.privacy, p.created_at,
		       u.first_name, u.last_name, u.avatar_path,
		       (SELECT COUNT(*) FROM post_likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM post_likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       EXISTS(SELECT 1 FROM post_saves WHERE post_id = p.id AND user_id = ?) AS saved
		FROM posts p JOIN users u ON u.id = p.user_id WHERE p.id = ?
	`, viewerID, viewerID, postID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	posts := scanPosts(rows)
	if len(posts) == 0 {
		response.Error(w, http.StatusNotFound, "post not found")
		return
	}
	p := posts[0]
	authorID := p["authorId"].(int)
	if authorID != viewerID {
		privacy := p["privacy"].(string)
		if privacy == "almost_private" {
			var isFollowing int
			sqlite.DB.QueryRow("SELECT 1 FROM followers WHERE follower_id = ? AND following_id = ? AND status = 'accepted'", viewerID, authorID).Scan(&isFollowing)
			if isFollowing == 0 {
				response.Error(w, http.StatusForbidden, "cannot view this post")
				return
			}
		} else if privacy == "private" {
			var isAllowed int
			sqlite.DB.QueryRow("SELECT 1 FROM post_allowed_viewers WHERE post_id = ? AND user_id = ?", postID, viewerID).Scan(&isAllowed)
			if isAllowed == 0 {
				response.Error(w, http.StatusForbidden, "cannot view this post")
				return
			}
		}
	}
	response.JSON(w, http.StatusOK, p)
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		createPostMultipart(w, r, userID)
		return
	}

	var req struct {
		Text             string `json:"text"`
		Image            string `json:"image"`
		Privacy          string `json:"privacy"`
		GroupID          *int   `json:"groupId"`
		AllowedFollowers []int  `json:"allowedFollowers"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Text == "" {
		response.Error(w, http.StatusBadRequest, "text is required")
		return
	}
	privacy := req.Privacy
	if privacy != "public" && privacy != "almost_private" && privacy != "private" && privacy != "followers" {
		privacy = "public"
	}
	if privacy == "followers" {
		privacy = "almost_private"
	}

	tx, err := sqlite.DB.Begin()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	var res sql.Result
	if req.GroupID != nil {
		res, err = tx.Exec(`INSERT INTO posts (user_id, content, privacy, group_id) VALUES (?, ?, ?, ?)`, userID, req.Text, privacy, *req.GroupID)
	} else {
		res, err = tx.Exec(`INSERT INTO posts (user_id, content, privacy) VALUES (?, ?, ?)`, userID, req.Text, privacy)
	}
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	postID, _ := res.LastInsertId()

	if req.Image != "" {
		tx.Exec(`INSERT INTO post_images (post_id, file_path, mime_type) VALUES (?, ?, ?)`, postID, req.Image, "image/jpeg")
	}

	if privacy == "private" {
		for _, vid := range req.AllowedFollowers {
			tx.Exec(`INSERT OR IGNORE INTO post_allowed_viewers (post_id, user_id) VALUES (?, ?)`, postID, vid)
		}
	}

	tx.Commit()
	response.JSON(w, http.StatusCreated, map[string]any{"id": postID})
}

func createPostMultipart(w http.ResponseWriter, r *http.Request, userID int) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid form data")
		return
	}

	content := r.FormValue("content")
	privacy := r.FormValue("privacy")
	if content == "" || privacy == "" {
		response.Error(w, http.StatusBadRequest, "content and privacy are required")
		return
	}
	if privacy != "public" && privacy != "almost_private" && privacy != "private" {
		response.Error(w, http.StatusBadRequest, "invalid privacy value")
		return
	}

	tx, err := sqlite.DB.Begin()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	res, err := tx.Exec(`INSERT INTO posts (user_id, content, privacy) VALUES (?, ?, ?)`, userID, content, privacy)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	postID, _ := res.LastInsertId()

	if privacy == "private" {
		for _, idStr := range r.Form["allowed_viewer_ids"] {
			vid, err := parseInt(idStr)
			if err == nil {
				tx.Exec(`INSERT INTO post_allowed_viewers (post_id, user_id) VALUES (?, ?)`, postID, vid)
			}
		}
	}

	if file, header, err := r.FormFile("image"); err == nil {
		defer file.Close()
		path, mime, saveErr := saveImage(file, header, "posts")
		if saveErr != nil {
			tx.Rollback()
			response.Error(w, http.StatusBadRequest, saveErr.Error())
			return
		}
		tx.Exec(`INSERT INTO post_images (post_id, file_path, mime_type) VALUES (?, ?, ?)`, postID, path, mime)
	}

	tx.Commit()
	response.JSON(w, http.StatusCreated, map[string]any{"id": postID, "message": "post created"})
}

func ToggleLike(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	postID, err := pathID(r, "posts")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	var exists int
	sqlite.DB.QueryRow("SELECT 1 FROM post_likes WHERE user_id = ? AND post_id = ?", userID, postID).Scan(&exists)
	if exists == 1 {
		sqlite.DB.Exec("DELETE FROM post_likes WHERE user_id = ? AND post_id = ?", userID, postID)
	} else {
		sqlite.DB.Exec("INSERT INTO post_likes (user_id, post_id) VALUES (?, ?)", userID, postID)
	}

	GetPost(w, r)
}

func ToggleSave(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	postID, err := pathID(r, "posts")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	var exists int
	sqlite.DB.QueryRow("SELECT 1 FROM post_saves WHERE user_id = ? AND post_id = ?", userID, postID).Scan(&exists)
	if exists == 1 {
		sqlite.DB.Exec("DELETE FROM post_saves WHERE user_id = ? AND post_id = ?", userID, postID)
	} else {
		sqlite.DB.Exec("INSERT INTO post_saves (user_id, post_id) VALUES (?, ?)", userID, postID)
	}

	GetPost(w, r)
}

func GetSavedPosts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT p.id, p.user_id, p.content, p.privacy, p.created_at,
		       u.first_name, u.last_name, u.avatar_path,
		       (SELECT COUNT(*) FROM post_likes WHERE post_id = p.id) AS likes_count,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments_count,
		       EXISTS(SELECT 1 FROM post_likes WHERE post_id = p.id AND user_id = ?) AS liked,
		       1 AS saved
		FROM post_saves s
		JOIN posts p ON s.post_id = p.id
		JOIN users u ON u.id = p.user_id
		WHERE s.user_id = ?
		ORDER BY s.created_at DESC
	`, userID, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	response.JSON(w, http.StatusOK, scanPosts(rows))
}

func GetPostComments(w http.ResponseWriter, r *http.Request) {
	me, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	postID, err := pathID(r, "posts")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT c.id, c.post_id, c.user_id, c.content, c.created_at,
		       (SELECT COUNT(*) FROM comment_likes WHERE comment_id = c.id) AS likes_count,
		       EXISTS(SELECT 1 FROM comment_likes WHERE comment_id = c.id AND user_id = ?) AS liked
		FROM comments c
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, me, postID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var comments []map[string]any
	for rows.Next() {
		var id, postIDv, authorID int
		var content, createdAt string
		var likes int
		var liked bool
		rows.Scan(&id, &postIDv, &authorID, &content, &createdAt, &likes, &liked)

		var imagePath sql.NullString
		sqlite.DB.QueryRow(`SELECT file_path FROM post_images WHERE comment_id = ? LIMIT 1`, id).Scan(&imagePath)
		comments = append(comments, map[string]any{
			"id": id, "postId": postIDv, "authorId": authorID,
			"text": content, "createdAt": createdAt, "likes": likes, "liked": liked,
			"image": func() string {
				if imagePath.Valid {
					return imagePath.String
				}
				return ""
			}(),
		})
	}
	if comments == nil {
		comments = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, comments)
}

func AddComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	postID, err := pathID(r, "posts")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	var req struct {
		Text     string `json:"text"`
		ParentID *int   `json:"parentId"`
		Image    string `json:"image"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Text == "" {
		response.Error(w, http.StatusBadRequest, "text is required")
		return
	}

	tx, err := sqlite.DB.Begin()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	var res sql.Result
	if req.ParentID != nil && *req.ParentID > 0 {
		res, err = tx.Exec(`INSERT INTO comments (post_id, user_id, content, parent_id) VALUES (?, ?, ?, ?)`, postID, userID, req.Text, *req.ParentID)
	} else {
		res, err = tx.Exec(`INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)`, postID, userID, req.Text)
	}
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	commentID, _ := res.LastInsertId()
	if req.Image != "" {
		tx.Exec(`INSERT INTO post_images (comment_id, file_path, mime_type) VALUES (?, ?, ?)`, commentID, req.Image, "image/jpeg")
	}
	tx.Commit()

	response.JSON(w, http.StatusCreated, map[string]any{
		"id": commentID, "postId": postID, "authorId": userID,
		"text": req.Text, "likes": 0, "liked": false, "image": req.Image,
	})
}

func ToggleCommentLike(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	commentID, err := pathID(r, "comments")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid comment id")
		return
	}

	var exists int
	sqlite.DB.QueryRow("SELECT 1 FROM comment_likes WHERE user_id = ? AND comment_id = ?", userID, commentID).Scan(&exists)
	if exists == 1 {
		sqlite.DB.Exec("DELETE FROM comment_likes WHERE user_id = ? AND comment_id = ?", userID, commentID)
	} else {
		sqlite.DB.Exec("INSERT INTO comment_likes (user_id, comment_id) VALUES (?, ?)", userID, commentID)
	}

	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func GetAuthorDetails(w http.ResponseWriter, r *http.Request) {
	postID, err := pathID(r, "posts")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	var authorID int
	err = sqlite.DB.QueryRow("SELECT user_id FROM posts WHERE id = ?", postID).Scan(&authorID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "post not found")
		return
	}

	var fn, ln string
	var nickname, avatarPath sql.NullString
	err = sqlite.DB.QueryRow("SELECT first_name, last_name, nickname, avatar_path FROM users WHERE id = ?", authorID).Scan(&fn, &ln, &nickname, &avatarPath)
	if err != nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}

	u := map[string]any{
		"id": authorID, "firstName": fn, "lastName": ln, "name": fn + " " + ln,
	}
	if nickname.Valid {
		u["nickname"] = nickname.String
		u["handle"] = nickname.String
	} else {
		u["handle"] = toLower(fn) + "_" + toLower(ln)
	}
	if avatarPath.Valid {
		u["avatar"] = avatarPath.String
	} else {
		u["avatar"] = ""
	}
	response.JSON(w, http.StatusOK, u)
}

func DeletePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	postID, err := pathID(r, "posts")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	var authorID int
	err = sqlite.DB.QueryRow("SELECT user_id FROM posts WHERE id = ?", postID).Scan(&authorID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "post not found")
		return
	}
	if authorID != userID {
		response.Error(w, http.StatusForbidden, "cannot delete this post")
		return
	}

	sqlite.DB.Exec("DELETE FROM posts WHERE id = ?", postID)
	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func ListPosts(w http.ResponseWriter, r *http.Request) {
	GetFeed(w, r)
}

func scanPosts(rows *sql.Rows) []map[string]any {
	var posts []map[string]any
	for rows.Next() {
		var id, authorID int
		var content, privacy, createdAt string
		var firstName, lastName string
		var avatarPath sql.NullString
		var likes, comments int
		var liked, saved bool
		rows.Scan(&id, &authorID, &content, &privacy, &createdAt, &firstName, &lastName, &avatarPath, &likes, &comments, &liked, &saved)

		author := map[string]any{
			"firstName": firstName,
			"lastName":  lastName,
		}
		if avatarPath.Valid {
			author["avatar"] = avatarPath.String
		} else {
			author["avatar"] = ""
		}

		p := map[string]any{
			"id": id, "authorId": authorID, "text": content,
			"privacy": privacy, "createdAt": createdAt,
			"likes": likes, "comments": comments, "shares": 0,
			"liked": liked, "saved": saved,
			"author": author,
		}

		var imgPath sql.NullString
		sqlite.DB.QueryRow(`SELECT file_path FROM post_images WHERE post_id = ? LIMIT 1`, id).Scan(&imgPath)
		if imgPath.Valid {
			p["image"] = imgPath.String
		}
		posts = append(posts, p)
	}
	if posts == nil {
		posts = []map[string]any{}
	}
	return posts
}

func toLower(s string) string {
	return strings.ToLower(s)
}

func ListUserPosts(w http.ResponseWriter, r *http.Request) {
	GetUserPosts(w, r)
}
