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

// Helper to get current user from context
func getCurrentUser(r *http.Request) (models.User, bool) {
	u, ok := r.Context().Value(UserContextKey).(models.User)
	return u, ok
}

// GetUserProfile gets profile info for a user
func GetUserProfile(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract user id from path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	targetID := parts[3]

	var target models.User
	err := sqlite.DB.QueryRow(`
		SELECT id, email, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_private, created_at
		FROM users WHERE id = ?
	`, targetID).Scan(
		&target.ID, &target.Email, &target.FirstName, &target.LastName, &target.DateOfBirth,
		&target.Avatar, &target.Nickname, &target.AboutMe, &target.IsPrivate, &target.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	// Check profile privacy rules
	if target.IsPrivate && target.ID != me.ID {
		var isFollowing bool
		_ = sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM followers WHERE follower_id = ? AND following_id = ? AND status = 'accepted')", me.ID, targetID).Scan(&isFollowing)
		if !isFollowing {
			// Private profile, viewer not following. Hide private info.
			target.Email = ""
			target.DateOfBirth = ""
			target.AboutMe = "This profile is private."
		}
	}

	_ = sqlite.DB.QueryRow("SELECT COUNT(*) FROM followers WHERE following_id = ? AND status = 'accepted'", targetID).Scan(&target.Followers)
	_ = sqlite.DB.QueryRow("SELECT COUNT(*) FROM followers WHERE follower_id = ? AND status = 'accepted'", targetID).Scan(&target.Following)

	target.PopulateDerived()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(target)
}

// SearchUsers list or searches users
func SearchUsers(w http.ResponseWriter, r *http.Request) {
	_, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	query := r.URL.Query().Get("q")
	query = "%" + strings.ToLower(strings.TrimSpace(query)) + "%"

	var rows *sql.Rows
	var err error
	if query == "%%" {
		rows, err = sqlite.DB.Query(`
			SELECT id, email, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_private, created_at
			FROM users
		`)
	} else {
		rows, err = sqlite.DB.Query(`
			SELECT id, email, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_private, created_at
			FROM users
			WHERE LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ? OR LOWER(nickname) LIKE ?
		`, query, query, query)
	}

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.DateOfBirth,
			&u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPrivate, &u.CreatedAt,
		); err == nil {
			// Get follower counts
			_ = sqlite.DB.QueryRow("SELECT COUNT(*) FROM followers WHERE following_id = ? AND status = 'accepted'", u.ID).Scan(&u.Followers)
			_ = sqlite.DB.QueryRow("SELECT COUNT(*) FROM followers WHERE follower_id = ? AND status = 'accepted'", u.ID).Scan(&u.Following)
			u.PopulateDerived()
			users = append(users, u)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// GetSuggestedUsers suggests users not already followed
func GetSuggestedUsers(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT id, email, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_private, created_at
		FROM users
		WHERE id != ? AND id NOT IN (
			SELECT following_id FROM followers WHERE follower_id = ?
		)
		LIMIT 5
	`, me.ID, me.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.DateOfBirth,
			&u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPrivate, &u.CreatedAt,
		); err == nil {
			_ = sqlite.DB.QueryRow("SELECT COUNT(*) FROM followers WHERE following_id = ? AND status = 'accepted'", u.ID).Scan(&u.Followers)
			_ = sqlite.DB.QueryRow("SELECT COUNT(*) FROM followers WHERE follower_id = ? AND status = 'accepted'", u.ID).Scan(&u.Following)
			u.PopulateDerived()
			users = append(users, u)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// GetFollowState gets follow state from me to target
func GetFollowState(w http.ResponseWriter, r *http.Request) {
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
	targetID := parts[3]

	state := determineFollowState(me.ID, targetID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"state": string(state)})
}

func determineFollowState(myID, targetID string) models.FollowState {
	if myID == targetID {
		return models.Mutual
	}

	var status string
	err := sqlite.DB.QueryRow("SELECT status FROM followers WHERE follower_id = ? AND following_id = ?", myID, targetID).Scan(&status)
	if err == nil {
		if status == "pending" {
			return models.RequestSent
		}
		// Accepted following. Check if mutual
		var backStatus string
		errBack := sqlite.DB.QueryRow("SELECT status FROM followers WHERE follower_id = ? AND following_id = ?", targetID, myID).Scan(&backStatus)
		if errBack == nil && backStatus == "accepted" {
			return models.Mutual
		}
		return models.Following
	}

	// Check if target follows me
	var backStatus string
	errBack := sqlite.DB.QueryRow("SELECT status FROM followers WHERE follower_id = ? AND following_id = ?", targetID, myID).Scan(&backStatus)
	if errBack == nil && backStatus == "accepted" {
		return models.FollowsYou
	}

	return models.NotFollowing
}

// FollowUser creates follow record (pending or accepted)
func FollowUser(w http.ResponseWriter, r *http.Request) {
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
	targetID := parts[3]

	var isPrivate bool
	err := sqlite.DB.QueryRow("SELECT is_private FROM users WHERE id = ?", targetID).Scan(&isPrivate)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	status := "accepted"
	if isPrivate {
		status = "pending"
	}

	_, err = sqlite.DB.Exec(`
		INSERT INTO followers (follower_id, following_id, status)
		VALUES (?, ?, ?)
		ON CONFLICT(follower_id, following_id) DO UPDATE SET status = excluded.status
	`, me.ID, targetID, status)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// If pending follow request, create a notification
	if status == "pending" {
		notifyID := uuid.New().String()
		_, _ = sqlite.DB.Exec(`
			INSERT INTO notifications (id, user_id, type, actor_id, text)
			VALUES (?, ?, 'follow_request', ?, ?)
		`, notifyID, targetID, me.ID, me.FirstName+" "+me.LastName+" sent you a follow request.")

		BroadcastNotification(targetID, models.Notification{
			ID:        notifyID,
			UserID:    targetID,
			Type:      models.NotificationFollowRequest,
			ActorID:   me.ID,
			Text:      me.FirstName + " " + me.LastName + " sent you a follow request.",
			Read:      false,
			CreatedAt: time.Now(),
		})
	}

	state := determineFollowState(me.ID, targetID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"state": string(state)})
}

// UnfollowUser removes follow relationship
func UnfollowUser(w http.ResponseWriter, r *http.Request) {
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
	targetID := parts[3]

	_, err := sqlite.DB.Exec("DELETE FROM followers WHERE follower_id = ? AND following_id = ?", me.ID, targetID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	state := determineFollowState(me.ID, targetID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"state": string(state)})
}

// CancelRequest cancels follow request
func CancelRequest(w http.ResponseWriter, r *http.Request) {
	UnfollowUser(w, r)
}

// ListFollowers returns followers of a user
func ListFollowers(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	targetID := parts[3]

	rows, err := sqlite.DB.Query(`
		SELECT u.id, u.email, u.first_name, u.last_name, u.date_of_birth, u.avatar, u.nickname, u.about_me, u.is_private, u.created_at
		FROM followers f
		JOIN users u ON f.follower_id = u.id
		WHERE f.following_id = ? AND f.status = 'accepted'
	`, targetID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.DateOfBirth,
			&u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPrivate, &u.CreatedAt,
		); err == nil {
			u.PopulateDerived()
			users = append(users, u)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// ListFollowing returns users followed by a user
func ListFollowing(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	targetID := parts[3]

	rows, err := sqlite.DB.Query(`
		SELECT u.id, u.email, u.first_name, u.last_name, u.date_of_birth, u.avatar, u.nickname, u.about_me, u.is_private, u.created_at
		FROM followers f
		JOIN users u ON f.following_id = u.id
		WHERE f.follower_id = ? AND f.status = 'accepted'
	`, targetID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.DateOfBirth,
			&u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPrivate, &u.CreatedAt,
		); err == nil {
			u.PopulateDerived()
			users = append(users, u)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// ToggleProfilePrivacy updates the is_private field for the current user
func ToggleProfilePrivacy(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		IsPrivate bool `json:"isPrivate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid data", http.StatusBadRequest)
		return
	}

	isPrivateVal := 0
	if req.IsPrivate {
		isPrivateVal = 1
	}

	_, err := sqlite.DB.Exec("UPDATE users SET is_private = ? WHERE id = ?", isPrivateVal, me.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}
