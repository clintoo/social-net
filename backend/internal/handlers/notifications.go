package handlers

import (
	"database/sql"
	"net/http"

	"social-net/internal/db/sqlite"
	"social-net/internal/middlewares"
	"social-net/internal/response"
)

func ListNotifications(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	filter := r.URL.Query().Get("filter")

	query := `
		SELECT n.id, n.type, n.actor_id, n.entity_id, n.entity_type, n.is_read, n.created_at,
		       u.first_name, u.last_name,
		       gi.group_id,
		       gjr.group_id
		FROM notifications n
		LEFT JOIN users u ON u.id = n.actor_id
		LEFT JOIN group_invitations gi ON gi.id = n.entity_id AND n.type = 'group_invite'
		LEFT JOIN group_join_requests gjr ON gjr.id = n.entity_id AND n.type = 'group_join_request'
		WHERE n.user_id = ?
	`
	if filter == "unread" {
		query += " AND n.is_read = 0"
	} else if filter != "" && filter != "all" && filter != "follow" {
		query += " AND n.type = ?"
	}
	query += " ORDER BY n.created_at DESC LIMIT 50"

	var rows *sql.Rows
	var err error
	if filter != "" && filter != "all" && filter != "unread" && filter != "follow" {
		rows, err = sqlite.DB.Query(query, userID, filter)
	} else {
		rows, err = sqlite.DB.Query(query, userID)
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	notifs := scanNotifications(rows)
	response.JSON(w, http.StatusOK, notifs)
}

func MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	notifID, err := pathID(r, "notifications")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid notification id")
		return
	}

	sqlite.DB.Exec(`UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?`, notifID, userID)

	var notifType, createdAt string
	var actorID, entityID sql.NullInt64
	var entityType sql.NullString
	sqlite.DB.QueryRow(`
		SELECT type, actor_id, entity_id, entity_type, created_at FROM notifications WHERE id = ?
	`, notifID).Scan(&notifType, &actorID, &entityID, &entityType, &createdAt)

	n := map[string]any{
		"id": notifID, "type": notifType, "read": true, "createdAt": createdAt,
	}
	if actorID.Valid {
		n["actorId"] = actorID.Int64
	}
	if entityID.Valid {
		n["targetId"] = entityID.Int64
	}
	response.JSON(w, http.StatusOK, n)
}

func MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	sqlite.DB.Exec(`UPDATE notifications SET is_read = 1 WHERE user_id = ?`, userID)
	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func UnreadNotificationsCount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	var count int
	sqlite.DB.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0", userID).Scan(&count)
	response.JSON(w, http.StatusOK, map[string]int{"count": count})
}

func scanNotifications(rows *sql.Rows) []map[string]any {
	var notifs []map[string]any
	for rows.Next() {
		var id int
		var notifType, createdAt string
		var actorID, entityID sql.NullInt64
		var entityType sql.NullString
		var isRead int
		var fn, ln sql.NullString
		var inviteGroupID, joinRequestGroupID sql.NullInt64
		rows.Scan(&id, &notifType, &actorID, &entityID, &entityType, &isRead, &createdAt, &fn, &ln, &inviteGroupID, &joinRequestGroupID)

		n := map[string]any{
			"id": id, "type": notifType, "read": isRead == 1, "createdAt": createdAt,
		}
		if actorID.Valid {
			n["actorId"] = actorID.Int64
		}
		if entityID.Valid {
			n["targetId"] = entityID.Int64
		}
		if inviteGroupID.Valid {
			n["groupId"] = inviteGroupID.Int64
		} else if joinRequestGroupID.Valid {
			n["groupId"] = joinRequestGroupID.Int64
		}
		if fn.Valid && ln.Valid {
			text := fn.String + " " + ln.String
			switch notifType {
			case "follow_request":
				text += " sent you a follow request"
			case "follow_accepted":
				text += " accepted your follow request"
			case "group_invite":
				text += " invited you to a group"
			case "group_join_request":
				text += " wants to join your group"
			case "group_event_created", "event":
				text += " created an event"
			}
			n["text"] = text
		}
		notifs = append(notifs, n)
	}
	if notifs == nil {
		notifs = []map[string]any{}
	}
	return notifs
}
