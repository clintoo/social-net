package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"fakebook/backend/pkg/db/sqlite"
	"fakebook/backend/pkg/models"
)

// ListNotifications returns notifications for current user
func ListNotifications(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := r.URL.Query().Get("filter") // "all", "unread" or specific NotificationType

	query := `
		SELECT id, user_id, type, actor_id, target_id, text, read, created_at
		FROM notifications
		WHERE user_id = ?
	`
	if filter == "unread" {
		query += " AND read = 0"
	} else if filter != "" && filter != "all" {
		query += " AND type = ?"
	}
	query += " ORDER BY created_at DESC"

	var rows *sql.Rows
	var err error
	if filter != "" && filter != "all" && filter != "unread" {
		rows, err = sqlite.DB.Query(query, me.ID, filter)
	} else {
		rows, err = sqlite.DB.Query(query, me.ID)
	}

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	notifications := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		var readVal int
		var targetID sql.NullString
		err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.ActorID, &targetID, &n.Text, &readVal, &n.CreatedAt)
		if err == nil {
			n.Read = readVal == 1
			if targetID.Valid {
				n.TargetID = targetID.String
			}
			notifications = append(notifications, n)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notifications)
}

// MarkAllNotificationsRead marks all notifications as read
func MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	_, err := sqlite.DB.Exec("UPDATE notifications SET read = 1 WHERE user_id = ?", me.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

// MarkNotificationRead marks a single notification as read
func MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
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
	notifyID := parts[3]

	_, err := sqlite.DB.Exec("UPDATE notifications SET read = 1 WHERE id = ? AND user_id = ?", notifyID, me.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Fetch updated notification
	var n models.Notification
	var readVal int
	var targetID sql.NullString
	err = sqlite.DB.QueryRow(`
		SELECT id, user_id, type, actor_id, target_id, text, read, created_at
		FROM notifications WHERE id = ? AND user_id = ?
	`, notifyID, me.ID).Scan(&n.ID, &n.UserID, &n.Type, &n.ActorID, &targetID, &n.Text, &readVal, &n.CreatedAt)

	if err == nil {
		n.Read = readVal == 1
		if targetID.Valid {
			n.TargetID = targetID.String
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(n)
}

// UnreadNotificationsCount returns count of unread notifications
func UnreadNotificationsCount(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var count int
	err := sqlite.DB.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_id = ? AND read = 0", me.ID).Scan(&count)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"count": count})
}
