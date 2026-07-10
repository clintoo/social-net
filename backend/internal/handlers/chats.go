package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"social-net/internal/chat"
	"social-net/internal/db/sqlite"
	"social-net/internal/middlewares"
	"social-net/internal/response"
	"social-net/internal/ws"

	"github.com/gofrs/uuid"
)

func ListConversations(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT c.id, c.kind, c.title, c.icon, c.created_at
		FROM conversations c
		JOIN conversation_participants cp ON c.id = cp.conversation_id
		WHERE cp.user_id = ?
		ORDER BY c.created_at DESC
	`, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var conversations []map[string]any
	for rows.Next() {
		var id, kind, createdAt string
		var title, icon sql.NullString
		rows.Scan(&id, &kind, &title, &icon, &createdAt)

		conv := map[string]any{
			"id": id, "kind": kind, "createdAt": createdAt,
			"participantIds": []int{}, "unread": 0,
		}
		if title.Valid {
			conv["title"] = title.String
		}
		if icon.Valid {
			conv["icon"] = icon.String
		}

		// Get participants
		pRows, _ := sqlite.DB.Query("SELECT user_id FROM conversation_participants WHERE conversation_id = ?", id)
		var pIDs []int
		for pRows.Next() {
			var pid int
			pRows.Scan(&pid)
			pIDs = append(pIDs, pid)
		}
		pRows.Close()
		conv["participantIds"] = pIDs

		// Get last message
		var msgID, authorID int
		var msgText, msgCreatedAt string
		err := sqlite.DB.QueryRow(`
			SELECT id, author_id, text, created_at FROM messages
			WHERE conversation_id = ? ORDER BY created_at DESC LIMIT 1
		`, id).Scan(&msgID, &authorID, &msgText, &msgCreatedAt)
		if err == nil {
			conv["lastMessage"] = map[string]any{
				"id": msgID, "conversationId": id,
				"authorId": authorID, "text": msgText,
				"createdAt": msgCreatedAt,
			}
		}

		// Get unread count
		var unread int
		sqlite.DB.QueryRow(`
			SELECT COUNT(*) FROM messages m
			LEFT JOIN message_views mv ON m.id = mv.message_id AND mv.user_id = ?
			WHERE m.conversation_id = ? AND m.author_id != ? AND mv.message_id IS NULL
		`, userID, id, userID).Scan(&unread)
		conv["unread"] = unread

		conversations = append(conversations, conv)
	}
	if conversations == nil {
		conversations = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, conversations)
}

func GetConversation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/conversations/")
	parts := strings.Split(path, "/")
	convID := parts[0]
	if convID == "" {
		response.Error(w, http.StatusBadRequest, "invalid conversation id")
		return
	}

	// Verify participant
	var exists int
	sqlite.DB.QueryRow("SELECT 1 FROM conversation_participants WHERE conversation_id = ? AND user_id = ?", convID, userID).Scan(&exists)
	if exists == 0 {
		response.Error(w, http.StatusUnauthorized, "not a participant")
		return
	}

	var kind, createdAt string
	var title, icon sql.NullString
	err := sqlite.DB.QueryRow("SELECT kind, title, icon, created_at FROM conversations WHERE id = ?", convID).Scan(&kind, &title, &icon, &createdAt)
	if err != nil {
		response.Error(w, http.StatusNotFound, "conversation not found")
		return
	}

	conv := map[string]any{
		"id": convID, "kind": kind, "createdAt": createdAt,
		"participantIds": []int{}, "unread": 0,
	}
	if title.Valid {
		conv["title"] = title.String
	}
	if icon.Valid {
		conv["icon"] = icon.String
	}

	pRows, _ := sqlite.DB.Query("SELECT user_id FROM conversation_participants WHERE conversation_id = ?", convID)
	var pIDs []int
	for pRows.Next() {
		var pid int
		pRows.Scan(&pid)
		pIDs = append(pIDs, pid)
	}
	pRows.Close()
	conv["participantIds"] = pIDs

	var msgID, authorID int
	var msgText, msgCreatedAt string
	err = sqlite.DB.QueryRow(`
		SELECT id, author_id, text, created_at FROM messages
		WHERE conversation_id = ? ORDER BY created_at DESC LIMIT 1
	`, convID).Scan(&msgID, &authorID, &msgText, &msgCreatedAt)
	if err == nil {
		conv["lastMessage"] = map[string]any{
			"id": msgID, "conversationId": convID,
			"authorId": authorID, "text": msgText,
			"createdAt": msgCreatedAt,
		}
	}

	response.JSON(w, http.StatusOK, conv)
}

func GetMessages(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/conversations/")
	parts := strings.Split(path, "/")
	convID := parts[0]

	var exists int
	sqlite.DB.QueryRow("SELECT 1 FROM conversation_participants WHERE conversation_id = ? AND user_id = ?", convID, userID).Scan(&exists)
	if exists == 0 {
		response.Error(w, http.StatusUnauthorized, "not a participant")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT id, author_id, text, created_at FROM messages
		WHERE conversation_id = ? ORDER BY created_at ASC
	`, convID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var messages []map[string]any
	for rows.Next() {
		var id, authorID int
		var text, createdAt string
		rows.Scan(&id, &authorID, &text, &createdAt)

		// Mark as seen
		sqlite.DB.Exec("INSERT OR IGNORE INTO message_views (message_id, user_id) VALUES (?, ?)", id, userID)

		messages = append(messages, map[string]any{
			"id": id, "conversationId": convID,
			"authorId": authorID, "text": text,
			"createdAt": createdAt, "seen": true,
		})
	}
	if messages == nil {
		messages = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, messages)
}

func PostMessage(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/conversations/")
	parts := strings.Split(path, "/")
	convID := parts[0]

	var exists int
	sqlite.DB.QueryRow("SELECT 1 FROM conversation_participants WHERE conversation_id = ? AND user_id = ?", convID, userID).Scan(&exists)
	if exists == 0 {
		response.Error(w, http.StatusUnauthorized, "not a participant")
		return
	}

	var req struct {
		Text string `json:"text"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Text == "" {
		response.Error(w, http.StatusBadRequest, "text is required")
		return
	}

	res, err := sqlite.DB.Exec(`INSERT INTO messages (conversation_id, author_id, text) VALUES (?, ?, ?)`, convID, userID, req.Text)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	msgID, _ := res.LastInsertId()

	// Mark as seen by author
	sqlite.DB.Exec("INSERT OR IGNORE INTO message_views (message_id, user_id) VALUES (?, ?)", msgID, userID)

	msg := map[string]any{
		"id": msgID, "conversationId": convID,
		"authorId": userID, "text": req.Text,
		"seen": true,
	}

	// Broadcast to other participants
	payload := map[string]any{"type": "message", "data": msg}
	pRows, _ := sqlite.DB.Query("SELECT user_id FROM conversation_participants WHERE conversation_id = ? AND user_id != ?", convID, userID)
	for pRows.Next() {
		var uid int
		pRows.Scan(&uid)
		ws.GlobalHub.SendToUser(uid, payload)
	}
	pRows.Close()

	response.JSON(w, http.StatusCreated, msg)
}

func StartConversation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	var req struct {
		Kind           string `json:"kind"`
		ParticipantIDs []int  `json:"participantIds"`
		Title          string `json:"title"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Kind == "dm" && len(req.ParticipantIDs) == 1 {
		otherID := req.ParticipantIDs[0]

		// Check follow relationship
		var followExists int
		sqlite.DB.QueryRow(`
			SELECT 1 FROM followers
			WHERE (follower_id = ? AND following_id = ? AND status = 'accepted')
			   OR (follower_id = ? AND following_id = ? AND status = 'accepted')
		`, userID, otherID, otherID, userID).Scan(&followExists)
		if followExists == 0 {
			response.Error(w, http.StatusForbidden, "cannot chat with non-followed users")
			return
		}

		// Check if DM already exists
		var existingConvID string
		err := sqlite.DB.QueryRow(`
			SELECT c.id FROM conversations c
			JOIN conversation_participants cp1 ON c.id = cp1.conversation_id AND cp1.user_id = ?
			JOIN conversation_participants cp2 ON c.id = cp2.conversation_id AND cp2.user_id = ?
			WHERE c.kind = 'dm'
		`, userID, otherID).Scan(&existingConvID)
		if err == nil {
			// Return existing
			r.URL.Path = "/api/conversations/" + existingConvID
			GetConversation(w, r)
			return
		}
	}

	convID := uuid.Must(uuid.NewV4()).String()
	tx, err := sqlite.DB.Begin()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	_, err = tx.Exec("INSERT INTO conversations (id, kind, title) VALUES (?, ?, ?)", convID, req.Kind, req.Title)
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

	for _, pID := range req.ParticipantIDs {
		if pID == userID {
			continue
		}
		_, err = tx.Exec("INSERT INTO conversation_participants (conversation_id, user_id) VALUES (?, ?)", convID, pID)
		if err != nil {
			tx.Rollback()
			response.Error(w, http.StatusInternalServerError, "something went wrong")
			return
		}
	}

	tx.Commit()

	pIDs := append(req.ParticipantIDs, userID)
	response.JSON(w, http.StatusCreated, map[string]any{
		"id": convID, "kind": req.Kind, "title": req.Title,
		"participantIds": pIDs, "unread": 0,
	})
}

// Legacy chat support
func ListChats(w http.ResponseWriter, r *http.Request) {
	ListConversations(w, r)
}

func GetPrivateMessages(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	otherID, err := pathID(r, "chats")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT id, sender_id, recipient_id, content, created_at
		FROM private_messages
		WHERE (sender_id = ? AND recipient_id = ?) OR (sender_id = ? AND recipient_id = ?)
		ORDER BY created_at ASC
	`, userID, otherID, otherID, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	msgs := scanMessages(rows)
	response.JSON(w, http.StatusOK, msgs)
}

func GetGroupMessages(w http.ResponseWriter, r *http.Request) {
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

	// Try conversation-based messages first, fall back to group_messages
	var convID string
	err = sqlite.DB.QueryRow("SELECT COALESCE(conversation_id, '') FROM groups WHERE id = ?", groupID).Scan(&convID)
	if err == nil && convID != "" {
		r.URL.Path = "/api/conversations/" + convID + "/messages"
		GetMessages(w, r)
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT id, sender_id, content, created_at
		FROM group_messages WHERE group_id = ? ORDER BY created_at ASC
	`, groupID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	var msgs []map[string]any
	for rows.Next() {
		var id, senderID int
		var content, createdAt string
		rows.Scan(&id, &senderID, &content, &createdAt)
		msgs = append(msgs, map[string]any{
			"id": id, "sender_id": senderID, "content": content, "created_at": createdAt,
		})
	}
	if msgs == nil {
		msgs = []map[string]any{}
	}
	response.JSON(w, http.StatusOK, msgs)
}

func SendPrivateMessageHTTP(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	recipientID, err := pathID(r, "chats")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Content == "" {
		response.Error(w, http.StatusBadRequest, "content is required")
		return
	}

	msgID, err := chat.SendPrivateMessage(userID, recipientID, req.Content)
	if err != nil {
		if _, ok := err.(*chat.Error); ok {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	payload := map[string]any{
		"type": "private_message",
		"data": map[string]any{
			"id": msgID, "sender_id": userID, "recipient_id": recipientID,
			"content": req.Content,
		},
	}
	ws.GlobalHub.SendToUser(recipientID, payload)

	response.JSON(w, http.StatusCreated, map[string]any{"id": msgID})
}

func SendGroupMessageHTTP(w http.ResponseWriter, r *http.Request) {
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
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Content == "" {
		response.Error(w, http.StatusBadRequest, "content is required")
		return
	}

	res, err := sqlite.DB.Exec(`INSERT INTO group_messages (group_id, sender_id, content) VALUES (?, ?, ?)`, groupID, userID, req.Content)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	msgID, _ := res.LastInsertId()

	payload := map[string]any{
		"type": "group_message",
		"data": map[string]any{
			"id": msgID, "group_id": groupID, "sender_id": userID, "content": req.Content,
		},
	}
	ws.GlobalHub.SendToGroup(groupID, payload, userID)

	response.JSON(w, http.StatusCreated, map[string]any{"id": msgID})
}

func scanMessages(rows *sql.Rows) []map[string]any {
	var msgs []map[string]any
	for rows.Next() {
		var id, senderID, recipientID int
		var content, createdAt string
		rows.Scan(&id, &senderID, &recipientID, &content, &createdAt)
		msgs = append(msgs, map[string]any{
			"id": id, "sender_id": senderID, "recipient_id": recipientID,
			"content": content, "created_at": createdAt,
		})
	}
	if msgs == nil {
		msgs = []map[string]any{}
	}
	return msgs
}
