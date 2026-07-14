package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"social-net/internal/db/sqlite"
	"social-net/internal/middlewares"
	"social-net/internal/response"

	"github.com/gofrs/uuid"

	imginternal "social-net/internal/images"
)

func CreateGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Title == "" || req.Description == "" {
		response.Error(w, http.StatusBadRequest, "title and description are required")
		return
	}

	tx, _ := sqlite.DB.Begin()
	res, err := tx.Exec(`INSERT INTO groups (creator_id, title, description) VALUES (?, ?, ?)`, userID, req.Title, req.Description)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	groupID, _ := res.LastInsertId()
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	_, err = tx.Exec(`INSERT INTO group_members (group_id, user_id, role, status, joined_at) VALUES (?, ?, 'creator', 'active', ?)`, groupID, userID, now)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	// Auto-create a conversation for the group
	convID := uuid.Must(uuid.NewV4()).String()
	_, err = tx.Exec("INSERT INTO conversations (id, kind, title) VALUES (?, 'group', ?)", convID, req.Title)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	_, err = tx.Exec("INSERT INTO conversation_participants (conversation_id, user_id) VALUES (?, ?)", convID, userID)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	_, err = tx.Exec("UPDATE groups SET conversation_id = ? WHERE id = ?", convID, groupID)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	if err := tx.Commit(); err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{"id": groupID, "message": "group created"})
}

func ListGroups(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	filter := r.URL.Query().Get("filter")

	query := `
		SELECT g.id, g.title, g.description, g.creator_id, g.created_at, g.conversation_id,
		       (SELECT COUNT(*) FROM group_members WHERE group_id = g.id AND status = 'active') AS members_count,
		       COALESCE((SELECT CASE WHEN user_id = ? AND role = 'creator' THEN 'owner' WHEN status = 'active' THEN 'member' ELSE status END FROM group_members WHERE group_id = g.id AND user_id = ?), 'none') AS membership
		FROM groups g
	`
	if filter == "yours" {
		query += " WHERE g.creator_id = ? OR EXISTS(SELECT 1 FROM group_members WHERE group_id = g.id AND user_id = ? AND status = 'active')"
	}
	query += " ORDER BY g.created_at DESC"

	var rows *sql.Rows
	var err error
	if filter == "yours" {
		rows, err = sqlite.DB.Query(query, userID, userID, userID, userID)
	} else {
		rows, err = sqlite.DB.Query(query, userID, userID)
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var groups []map[string]any
	for rows.Next() {
		var id, creatorID, members int
		var title, desc, createdAt, membership string
		var convID sql.NullString
		rows.Scan(&id, &title, &desc, &creatorID, &createdAt, &convID, &members, &membership)
		groups = append(groups, map[string]any{
			"id": id, "name": title, "description": desc,
			"creatorId": creatorID, "createdAt": createdAt,
			"members": members, "membership": membership,
			"conversationId": convID.String,
			"online":   0,
			"category": "General", "privacy": "public",
			"activity": "medium",
			"cover":    "/placeholder-cover.jpg",
			"icon":     "/placeholder-icon.jpg",
		})
	}
	if groups == nil {
		groups = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, groups)
}

func GetGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}

	var title, desc, createdAt string
	var creatorID, members int
	var membership string
	var convID sql.NullString
	err = sqlite.DB.QueryRow(`
		SELECT g.title, g.description, g.created_at, g.creator_id, g.conversation_id,
		       (SELECT COUNT(*) FROM group_members WHERE group_id = g.id AND status = 'active') AS members_count,
		       COALESCE((SELECT CASE WHEN user_id = ? AND role = 'creator' THEN 'owner' WHEN status = 'active' THEN 'member' ELSE status END FROM group_members WHERE group_id = g.id AND user_id = ?), 'none') AS membership
		FROM groups g WHERE g.id = ?
	`, userID, userID, groupID).Scan(&title, &desc, &createdAt, &creatorID, &convID, &members, &membership)
	if err != nil {
		response.Error(w, http.StatusNotFound, "group not found")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"id": groupID, "name": title, "description": desc,
		"creatorId": creatorID, "createdAt": createdAt,
		"members": members, "membership": membership,
		"conversationId": convID.String,
		"online":   0,
		"category": "General", "privacy": "public",
		"activity": "medium",
		"cover":    "/placeholder-cover.jpg",
		"icon":     "/placeholder-icon.jpg",
	})
}

func InviteToGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}

	var creatorID int
	err = sqlite.DB.QueryRow(`SELECT creator_id FROM groups WHERE id = ?`, groupID).Scan(&creatorID)
	if err != nil || creatorID != userID {
		response.Error(w, http.StatusForbidden, "only the group owner can invite members")
		return
	}

	var req struct {
		InviteeID int `json:"invitee_id"`
	}
	if err := decodeJSON(r, &req); err != nil || req.InviteeID == 0 {
		response.Error(w, http.StatusBadRequest, "invitee_id is required")
		return
	}

	var existingID int
	var existingStatus string
	err = sqlite.DB.QueryRow(`
		SELECT id, status FROM group_invitations WHERE group_id = ? AND invitee_id = ?
	`, groupID, req.InviteeID).Scan(&existingID, &existingStatus)
	if err == nil {
		if existingStatus == "pending" {
			response.Error(w, http.StatusConflict, "invitation already exists")
			return
		}
		if existingStatus == "accepted" {
			response.Error(w, http.StatusConflict, "user is already a member")
			return
		}
		sqlite.DB.Exec(`UPDATE group_invitations SET status = 'pending', inviter_id = ? WHERE id = ?`, userID, existingID)
		createNotification(req.InviteeID, "group_invite", userID, existingID, "group_invite")
		response.JSON(w, http.StatusOK, map[string]string{"message": "invitation sent"})
		return
	}

	res, err := sqlite.DB.Exec(`
		INSERT INTO group_invitations (group_id, inviter_id, invitee_id, status) VALUES (?, ?, ?, 'pending')
	`, groupID, userID, req.InviteeID)
	if err != nil {
		response.Error(w, http.StatusConflict, "invitation already exists")
		return
	}
	invID, _ := res.LastInsertId()
	createNotification(req.InviteeID, "group_invite", userID, int(invID), "group_invite")
	response.JSON(w, http.StatusOK, map[string]string{"message": "invitation sent"})
}

func AcceptGroupInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	invID, err := pathID(r, "invitations")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid invitation id")
		return
	}

	var groupID int
	err = sqlite.DB.QueryRow(`
		SELECT group_id FROM group_invitations WHERE id = ? AND invitee_id = ? AND status = 'pending'
	`, invID, userID).Scan(&groupID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "invitation not found")
		return
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	tx, _ := sqlite.DB.Begin()
	tx.Exec(`UPDATE group_invitations SET status = 'accepted' WHERE id = ?`, invID)
	tx.Exec(`INSERT OR REPLACE INTO group_members (group_id, user_id, role, status, joined_at) VALUES (?, ?, 'member', 'active', ?)`, groupID, userID, now)
	tx.Exec(`UPDATE notifications SET is_read = 1 WHERE entity_id = ? AND entity_type = 'group_invite'`, invID)
	tx.Commit()

	addUserToGroupConversation(groupID, userID)
	response.JSON(w, http.StatusOK, map[string]string{"message": "invitation accepted"})
}

func DeclineGroupInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	invID, err := pathID(r, "invitations")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid invitation id")
		return
	}

	res, _ := sqlite.DB.Exec(`
		UPDATE group_invitations SET status = 'declined' WHERE id = ? AND invitee_id = ? AND status = 'pending'
	`, invID, userID)
	n, _ := res.RowsAffected()
	if n == 0 {
		response.Error(w, http.StatusNotFound, "invitation not found")
		return
	}
	sqlite.DB.Exec(`UPDATE notifications SET is_read = 1 WHERE entity_id = ? AND entity_type = 'group_invite'`, invID)
	response.JSON(w, http.StatusOK, map[string]string{"message": "invitation declined"})
}

func RequestJoinGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}

	var creatorID int
	err = sqlite.DB.QueryRow(`SELECT creator_id FROM groups WHERE id = ?`, groupID).Scan(&creatorID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "group not found")
		return
	}

	res, err := sqlite.DB.Exec(`
		INSERT INTO group_join_requests (group_id, user_id, status) VALUES (?, ?, 'pending')
	`, groupID, userID)
	if err != nil {
		response.Error(w, http.StatusConflict, "join request already exists")
		return
	}
	reqID, _ := res.LastInsertId()
	createNotification(creatorID, "group_join_request", userID, int(reqID), "group_join_request")
	response.JSON(w, http.StatusOK, map[string]string{"message": "join request sent"})
}

func AcceptJoinRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	reqID, err := pathID(r, "join-requests")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request id")
		return
	}

	var groupID, requesterID, creatorID int
	err = sqlite.DB.QueryRow(`
		SELECT gjr.group_id, gjr.user_id, g.creator_id
		FROM group_join_requests gjr
		JOIN groups g ON g.id = gjr.group_id
		WHERE gjr.id = ? AND gjr.status = 'pending'
	`, reqID).Scan(&groupID, &requesterID, &creatorID)
	if err != nil || creatorID != userID {
		response.Error(w, http.StatusForbidden, "not authorized")
		return
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	tx, _ := sqlite.DB.Begin()
	tx.Exec(`UPDATE group_join_requests SET status = 'accepted' WHERE id = ?`, reqID)
	tx.Exec(`INSERT OR REPLACE INTO group_members (group_id, user_id, role, status, joined_at) VALUES (?, ?, 'member', 'active', ?)`, groupID, requesterID, now)
	tx.Exec(`UPDATE notifications SET is_read = 1 WHERE entity_id = ? AND entity_type = 'group_join_request'`, reqID)
	tx.Commit()

	addUserToGroupConversation(groupID, requesterID)
	response.JSON(w, http.StatusOK, map[string]string{"message": "join request accepted"})
}

func DeclineJoinRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	reqID, err := pathID(r, "join-requests")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request id")
		return
	}

	var creatorID int
	err = sqlite.DB.QueryRow(`
		SELECT g.creator_id FROM group_join_requests gjr
		JOIN groups g ON g.id = gjr.group_id
		WHERE gjr.id = ? AND gjr.status = 'pending'
	`, reqID).Scan(&creatorID)
	if err != nil || creatorID != userID {
		response.Error(w, http.StatusForbidden, "not authorized")
		return
	}

	sqlite.DB.Exec(`UPDATE group_join_requests SET status = 'declined' WHERE id = ?`, reqID)
	sqlite.DB.Exec(`UPDATE notifications SET is_read = 1 WHERE entity_id = ? AND entity_type = 'group_join_request'`, reqID)
	response.JSON(w, http.StatusOK, map[string]string{"message": "join request declined"})
}

func JoinGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	tx, _ := sqlite.DB.Begin()

	// Accept any pending invitation
	tx.Exec(`UPDATE group_invitations SET status = 'accepted' WHERE group_id = ? AND invitee_id = ? AND status = 'pending'`, groupID, userID)

	_, err = tx.Exec(`
		INSERT OR REPLACE INTO group_members (group_id, user_id, role, status, joined_at)
		VALUES (?, ?, 'member', 'active', ?)
	`, groupID, userID, now)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	tx.Commit()
	addUserToGroupConversation(groupID, userID)
	response.JSON(w, http.StatusOK, map[string]string{"message": "joined group"})
}

func LeaveGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}

	sqlite.DB.Exec(`DELETE FROM group_members WHERE group_id = ? AND user_id = ? AND role != 'creator'`, groupID, userID)
	removeUserFromGroupConversation(groupID, userID)
	response.JSON(w, http.StatusOK, map[string]string{"message": "left group"})
}

func GetGroupMembers(w http.ResponseWriter, r *http.Request) {
	_, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, u.nickname, u.avatar_path, u.is_public,
		       CASE WHEN gm.role = 'creator' THEN 'owner' ELSE 'member' END AS role
		FROM group_members gm
		JOIN users u ON gm.user_id = u.id
		WHERE gm.group_id = ? AND gm.status = 'active'
	`, groupID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var members []map[string]any
	for rows.Next() {
		var id int
		var fn, ln string
		var nickname, avatarPath sql.NullString
		var isPublic int
		var role string
		rows.Scan(&id, &fn, &ln, &nickname, &avatarPath, &isPublic, &role)

		m := map[string]any{
			"id": id, "firstName": fn, "lastName": ln,
			"name": fn + " " + ln, "role": role,
			"isPrivate": isPublic == 0,
		}
		if nickname.Valid {
			m["nickname"] = nickname.String
			m["handle"] = nickname.String
		} else {
			m["handle"] = strings.ToLower(fn) + "_" + strings.ToLower(ln)
		}
		if avatarPath.Valid {
			m["avatar"] = avatarPath.String
		} else {
			m["avatar"] = ""
		}
		members = append(members, m)
	}
	if members == nil {
		members = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, members)
}

func InviteGroupMember(w http.ResponseWriter, r *http.Request) {
	InviteToGroup(w, r)
}

func GetGroupPosts(w http.ResponseWriter, r *http.Request) {
	ListGroupPosts(w, r)
}

func CreateGroupPost(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}
	if !isGroupMember(groupID, userID) {
		response.Error(w, http.StatusForbidden, "not a group member")
		return
	}

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid form data")
			return
		}
		content := r.FormValue("content")
		if content == "" {
			response.Error(w, http.StatusBadRequest, "content is required")
			return
		}

		res, err := sqlite.DB.Exec(`INSERT INTO group_posts (group_id, user_id, content) VALUES (?, ?, ?)`, groupID, userID, content)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "something went wrong")
			return
		}
		postID, _ := res.LastInsertId()

		if file, header, err := r.FormFile("image"); err == nil {
			defer file.Close()
			path, mime, saveErr := imginternal.Save(file, header, "group-posts")
			if saveErr != nil {
				response.Error(w, http.StatusBadRequest, saveErr.Error())
				return
			}
			sqlite.DB.Exec(`INSERT INTO group_post_images (group_post_id, file_path, mime_type) VALUES (?, ?, ?)`, postID, path, mime)
		}

		response.JSON(w, http.StatusCreated, map[string]any{"id": postID})
		return
	}

	var req struct {
		Text  string `json:"text"`
		Image string `json:"image"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Text == "" {
		response.Error(w, http.StatusBadRequest, "text is required")
		return
	}

	res, err := sqlite.DB.Exec(`INSERT INTO group_posts (group_id, user_id, content) VALUES (?, ?, ?)`, groupID, userID, req.Text)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	postID, _ := res.LastInsertId()

	if req.Image != "" {
		sqlite.DB.Exec(`INSERT INTO group_post_images (group_post_id, file_path, mime_type) VALUES (?, ?, ?)`, postID, req.Image, "image/jpeg")
	}

	response.JSON(w, http.StatusCreated, map[string]any{"id": postID})
}

func ListGroupPosts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}
	if !isGroupMember(groupID, userID) {
		response.Error(w, http.StatusForbidden, "not a group member")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT gp.id, gp.content, gp.created_at, gp.user_id, u.first_name, u.last_name, u.avatar_path,
		       (SELECT COUNT(*) FROM group_post_likes WHERE group_post_id = gp.id) AS likes_count,
		       (SELECT COUNT(*) FROM group_comments WHERE group_post_id = gp.id) AS comments_count,
		       EXISTS(SELECT 1 FROM group_post_likes WHERE group_post_id = gp.id AND user_id = ?) AS liked
		FROM group_posts gp JOIN users u ON u.id = gp.user_id
		WHERE gp.group_id = ? ORDER BY gp.created_at DESC
	`, userID, groupID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var posts []map[string]any
	for rows.Next() {
		var id, authorID int
		var content, createdAt, fn, ln string
		var avatarPath sql.NullString
		var likes, comments int
		var liked bool
		rows.Scan(&id, &content, &createdAt, &authorID, &fn, &ln, &avatarPath, &likes, &comments, &liked)
		author := map[string]any{
			"firstName": fn, "lastName": ln,
		}
		if avatarPath.Valid {
			author["avatar"] = avatarPath.String
		} else {
			author["avatar"] = ""
		}
		posts = append(posts, map[string]any{
			"id": id, "text": content, "createdAt": createdAt,
			"authorId": authorID, "privacy": "public",
			"likes": likes, "comments": comments, "shares": 0,
			"liked": liked, "saved": false, "groupId": groupID,
			"author": author,
			"image": func() string {
				var imagePath sql.NullString
				sqlite.DB.QueryRow(`SELECT file_path FROM group_post_images WHERE group_post_id = ? LIMIT 1`, id).Scan(&imagePath)
				if imagePath.Valid {
					return imagePath.String
				}
				return ""
			}(),
		})
	}
	if posts == nil {
		posts = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, posts)
}

func CreateGroupComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}
	if !isGroupMember(groupID, userID) {
		response.Error(w, http.StatusForbidden, "not a group member")
		return
	}

	postID, err := pathID(r, "posts")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	var req struct {
		Content string `json:"content"`
		Image   string `json:"image"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Content == "" {
		response.Error(w, http.StatusBadRequest, "content is required")
		return
	}

	tx, err := sqlite.DB.Begin()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	res, err := tx.Exec(`
		INSERT INTO group_comments (group_post_id, user_id, content) VALUES (?, ?, ?)
	`, postID, userID, req.Content)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	commentID, _ := res.LastInsertId()
	if req.Image != "" {
		tx.Exec(`INSERT INTO group_post_images (group_comment_id, file_path, mime_type) VALUES (?, ?, ?)`, commentID, req.Image, "image/jpeg")
	}
	tx.Commit()
	response.JSON(w, http.StatusCreated, map[string]any{"id": commentID})
}

func ListGroupComments(w http.ResponseWriter, r *http.Request) {
	_, ok := middlewares.GetUserID(r)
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
		SELECT gc.id, gc.group_post_id, gc.user_id, gc.content, gc.created_at,
		       u.first_name, u.last_name, u.avatar_path
		FROM group_comments gc
		JOIN users u ON u.id = gc.user_id
		WHERE gc.group_post_id = ?
		ORDER BY gc.created_at ASC
	`, postID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var comments []map[string]any
	for rows.Next() {
		var id, postIDv, authorID int
		var content, createdAt, fn, ln string
		var avatarPath sql.NullString
		rows.Scan(&id, &postIDv, &authorID, &content, &createdAt, &fn, &ln, &avatarPath)
		var imagePath sql.NullString
		sqlite.DB.QueryRow(`SELECT file_path FROM group_post_images WHERE group_comment_id = ? LIMIT 1`, id).Scan(&imagePath)
		author := map[string]any{
			"firstName": fn, "lastName": ln,
		}
		if avatarPath.Valid {
			author["avatar"] = avatarPath.String
		} else {
			author["avatar"] = ""
		}
		comments = append(comments, map[string]any{
			"id": id, "postId": postIDv, "authorId": authorID,
			"text": content, "createdAt": createdAt,
			"image": func() string {
				if imagePath.Valid {
					return imagePath.String
				}
				return ""
			}(),
			"author": author,
		})
	}
	if comments == nil {
		comments = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, comments)
}

func ToggleGroupPostLike(w http.ResponseWriter, r *http.Request) {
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
	sqlite.DB.QueryRow("SELECT 1 FROM group_post_likes WHERE user_id = ? AND group_post_id = ?", userID, postID).Scan(&exists)
	if exists == 1 {
		sqlite.DB.Exec("DELETE FROM group_post_likes WHERE user_id = ? AND group_post_id = ?", userID, postID)
	} else {
		sqlite.DB.Exec("INSERT INTO group_post_likes (user_id, group_post_id) VALUES (?, ?)", userID, postID)
	}

	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func CreateGroupEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}
	if !isGroupMember(groupID, userID) {
		response.Error(w, http.StatusForbidden, "not a group member")
		return
	}

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		StartsAt    string `json:"startsAt"`
		EndsAt      string `json:"endsAt"`
		Location    string `json:"location"`
		Online      bool   `json:"online"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Title == "" {
		response.Error(w, http.StatusBadRequest, "title is required")
		return
	}

	startsAt := req.StartsAt
	if startsAt == "" {
		startsAt = time.Now().UTC().Format("2006-01-02 15:04:05")
	}

	onlineVal := 0
	if req.Online {
		onlineVal = 1
	}

	res, err := sqlite.DB.Exec(`
		INSERT INTO group_events (group_id, creator_id, title, description, event_at, starts_at, location, online, ends_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, groupID, userID, req.Title, req.Description, startsAt, startsAt, req.Location, onlineVal, req.EndsAt)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	eventID, _ := res.LastInsertId()

	rows, _ := sqlite.DB.Query(`SELECT user_id FROM group_members WHERE group_id = ? AND status = 'active' AND user_id != ?`, groupID, userID)
	for rows.Next() {
		var memberID int
		rows.Scan(&memberID)
		createNotification(memberID, "event", userID, int(eventID), "group_event")
	}
	rows.Close()

	response.JSON(w, http.StatusCreated, map[string]any{
		"id": eventID, "title": req.Title, "description": req.Description,
		"startsAt": startsAt, "endsAt": req.EndsAt,
		"location": req.Location, "online": req.Online,
		"groupId": groupID, "hostId": userID, "attendees": 0, "going": false,
	})
}

func ListEvents(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	filter := r.URL.Query().Get("filter")
	groupIDFilter := r.URL.Query().Get("groupId")

	query := `
		SELECT ge.id, ge.group_id, ge.title, ge.description, ge.starts_at, ge.ends_at, ge.location, ge.online, ge.creator_id,
		       (SELECT COUNT(*) FROM event_responses WHERE event_id = ge.id AND response = 'going') AS attendees_count,
		       EXISTS(SELECT 1 FROM event_responses WHERE event_id = ge.id AND user_id = ? AND response = 'going') AS going,
		       (SELECT response FROM event_responses WHERE event_id = ge.id AND user_id = ?)
		FROM group_events ge WHERE 1=1
	`
	args := []any{userID, userID}

	if groupIDFilter != "" {
		gid, err := parseInt(groupIDFilter)
		if err == nil {
			query += " AND ge.group_id = ?"
			args = append(args, gid)
		}
	}

	if filter == "joined" {
		query += " AND EXISTS(SELECT 1 FROM event_responses WHERE event_id = ge.id AND user_id = ? AND (response = 'going' OR response = 'not_going'))"
		args = append(args, userID)
	} else if filter == "created" {
		query += " AND ge.creator_id = ?"
		args = append(args, userID)
	} else {
		query += " AND ge.starts_at > datetime('now', '-1 day')"
	}

	query += " ORDER BY ge.starts_at ASC"

	rows, err := sqlite.DB.Query(query, args...)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var events []map[string]any
	for rows.Next() {
		var id, groupID, creatorID, attendees int
		var title, desc, startsAt string
		var endsAt, location sql.NullString
		var online int
		var going bool
		var userResp sql.NullString
		rows.Scan(&id, &groupID, &title, &desc, &startsAt, &endsAt, &location, &online, &creatorID, &attendees, &going, &userResp)

		e := map[string]any{
			"id": id, "groupId": groupID, "title": title,
			"description": desc, "startsAt": startsAt,
			"online": online == 1, "hostId": creatorID,
			"attendees": attendees, "going": going,
		}
		if userResp.Valid {
			e["response"] = userResp.String
		}
		if endsAt.Valid {
			e["endsAt"] = endsAt.String
		} else {
			e["endsAt"] = ""
		}
		if location.Valid {
			e["location"] = location.String
		} else {
			e["location"] = ""
		}
		events = append(events, e)
	}
	if events == nil {
		events = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, events)
}

func GetEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	eventID, err := pathID(r, "events")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid event id")
		return
	}

	var id, groupID, creatorID, attendees int
	var title, desc, startsAt string
	var endsAt, location sql.NullString
	var online int
	var going bool
	var userResp sql.NullString
	err = sqlite.DB.QueryRow(`
		SELECT ge.id, ge.group_id, ge.title, ge.description, ge.starts_at, ge.ends_at, ge.location, ge.online, ge.creator_id,
		       (SELECT COUNT(*) FROM event_responses WHERE event_id = ge.id AND response = 'going') AS attendees_count,
		       EXISTS(SELECT 1 FROM event_responses WHERE event_id = ge.id AND user_id = ? AND response = 'going') AS going,
		       (SELECT response FROM event_responses WHERE event_id = ge.id AND user_id = ?)
		FROM group_events ge WHERE ge.id = ?
	`, userID, userID, eventID).Scan(&id, &groupID, &title, &desc, &startsAt, &endsAt, &location, &online, &creatorID, &attendees, &going, &userResp)
	if err != nil {
		response.Error(w, http.StatusNotFound, "event not found")
		return
	}

	e := map[string]any{
		"id": id, "groupId": groupID, "title": title,
		"description": desc, "startsAt": startsAt,
		"online": online == 1, "hostId": creatorID,
		"attendees": attendees, "going": going,
	}
	if userResp.Valid {
		e["response"] = userResp.String
	}
	if endsAt.Valid {
		e["endsAt"] = endsAt.String
	} else {
		e["endsAt"] = ""
	}
	if location.Valid {
		e["location"] = location.String
	} else {
		e["location"] = ""
	}
	response.JSON(w, http.StatusOK, e)
}

func ToggleEventGoing(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	eventID, err := pathID(r, "events")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid event id")
		return
	}

	var req struct {
		Response string `json:"response"`
	}
	if err := decodeJSON(r, &req); err != nil || (req.Response != "going" && req.Response != "not_going") {
		response.Error(w, http.StatusBadRequest, "response must be 'going' or 'not_going'")
		return
	}

	var existing string
	sqlite.DB.QueryRow("SELECT response FROM event_responses WHERE event_id = ? AND user_id = ?", eventID, userID).Scan(&existing)
	if existing == req.Response {
		sqlite.DB.Exec("DELETE FROM event_responses WHERE event_id = ? AND user_id = ?", eventID, userID)
	} else {
		sqlite.DB.Exec(`INSERT OR REPLACE INTO event_responses (event_id, user_id, response) VALUES (?, ?, ?)`, eventID, userID, req.Response)
	}

	GetEvent(w, r)
}

func GetOrCreateGroupConversation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	groupID, err := pathID(r, "groups")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group id")
		return
	}

	if !isGroupMember(groupID, userID) {
		response.Error(w, http.StatusForbidden, "not a group member")
		return
	}

	// Check if conversation already exists
	var convID string
	err = sqlite.DB.QueryRow("SELECT COALESCE(conversation_id, '') FROM groups WHERE id = ?", groupID).Scan(&convID)
	if err == nil && convID != "" {
		// Return existing conversation
		r.URL.Path = "/api/conversations/" + convID
		GetConversation(w, r)
		return
	}

	// Create new conversation
	convID = uuid.Must(uuid.NewV4()).String()
	var title string
	sqlite.DB.QueryRow("SELECT title FROM groups WHERE id = ?", groupID).Scan(&title)

	tx, err := sqlite.DB.Begin()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	_, err = tx.Exec("INSERT INTO conversations (id, kind, title) VALUES (?, 'group', ?)", convID, title)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	// Add all active members
	mRows, err := sqlite.DB.Query("SELECT user_id FROM group_members WHERE group_id = ? AND status = 'active'", groupID)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer mRows.Close()

	var participantIDs []int
	for mRows.Next() {
		var uid int
		mRows.Scan(&uid)
		participantIDs = append(participantIDs, uid)
		_, err = tx.Exec("INSERT INTO conversation_participants (conversation_id, user_id) VALUES (?, ?)", convID, uid)
		if err != nil {
			tx.Rollback()
			response.Error(w, http.StatusInternalServerError, "something went wrong")
			return
		}
	}

	// Update group's conversation_id
	_, err = tx.Exec("UPDATE groups SET conversation_id = ? WHERE id = ?", convID, groupID)
	if err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	if err := tx.Commit(); err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"id": convID, "kind": "group", "title": title,
		"participantIds": participantIDs, "unread": 0,
	})
}
