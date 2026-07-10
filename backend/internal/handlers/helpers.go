package handlers

import (
	"database/sql"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"social-net/internal/db/sqlite"
	imginternal "social-net/internal/images"
	"social-net/internal/ws"
)

func decodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func pathID(r *http.Request, segment string) (int, error) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	for i, p := range parts {
		if p == segment && i+1 < len(parts) {
			return strconv.Atoi(parts[i+1])
		}
	}
	return 0, strconv.ErrSyntax
}

func saveAvatar(file multipart.File, header *multipart.FileHeader) (string, string, error) {
	return imginternal.Save(file, header, "avatars")
}

func saveImage(file multipart.File, header *multipart.FileHeader, folder string) (string, string, error) {
	return imginternal.Save(file, header, folder)
}

func canViewProfile(viewerID, profileID int) bool {
	if viewerID == profileID {
		return true
	}
	var isPublic int
	err := sqlite.DB.QueryRow("SELECT is_public FROM users WHERE id = ?", profileID).Scan(&isPublic)
	if err != nil {
		return false
	}
	if isPublic == 1 {
		return true
	}
	var status string
	sqlite.DB.QueryRow(`
		SELECT status FROM followers WHERE follower_id = ? AND following_id = ?
	`, viewerID, profileID).Scan(&status)
	return status == "accepted"
}

func isGroupMember(groupID, userID int) bool {
	var exists int
	sqlite.DB.QueryRow(`
		SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'active'
	`, groupID, userID).Scan(&exists)
	return exists == 1
}

func addUserToGroupConversation(groupID, userID int) {
	var convID string
	err := sqlite.DB.QueryRow("SELECT COALESCE(conversation_id, '') FROM groups WHERE id = ?", groupID).Scan(&convID)
	if err == nil && convID != "" {
		sqlite.DB.Exec("INSERT OR IGNORE INTO conversation_participants (conversation_id, user_id) VALUES (?, ?)", convID, userID)
	}
}

func removeUserFromGroupConversation(groupID, userID int) {
	var convID string
	err := sqlite.DB.QueryRow("SELECT COALESCE(conversation_id, '') FROM groups WHERE id = ?", groupID).Scan(&convID)
	if err == nil && convID != "" {
		sqlite.DB.Exec("DELETE FROM conversation_participants WHERE conversation_id = ? AND user_id = ?", convID, userID)
	}
}

func createNotification(recipientID int, notifType string, actorID, entityID int, entityType string) {
	sqlite.DB.Exec(`
		INSERT INTO notifications (user_id, type, actor_id, entity_id, entity_type)
		VALUES (?, ?, ?, ?, ?)
	`, recipientID, notifType, actorID, entityID, entityType)

	var fn, ln sql.NullString
	sqlite.DB.QueryRow("SELECT first_name, last_name FROM users WHERE id = ?", actorID).Scan(&fn, &ln)
	text := ""
	if fn.Valid && ln.Valid {
		text = fn.String + " " + ln.String
		switch notifType {
		case "follow_request":
			text += " sent you a follow request"
		case "follow_accepted":
			text += " accepted your follow request"
		case "group_invite":
			text += " invited you to a group"
		case "group_join_request":
			text += " wants to join your group"
		case "event":
			text += " created an event"
		}
	}

	ws.GlobalHub.SendToUser(recipientID, map[string]any{
		"type": "notification",
		"data": map[string]any{
			"type":    notifType,
			"actorId": actorID,
			"text":    text,
		},
	})
}
