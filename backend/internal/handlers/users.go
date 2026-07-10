package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"

	"social-net/internal/db/sqlite"
	"social-net/internal/middlewares"
	"social-net/internal/response"
)

func GetUser(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middlewares.GetUserID(r)
	profileID, err := pathID(r, "users")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var firstName, lastName, email, dob, createdAt string
	var nickname, aboutMe, avatarPath sql.NullString
	var isPublic int
	err = sqlite.DB.QueryRow(`
		SELECT first_name, last_name, email, date_of_birth, nickname, about_me, avatar_path, is_public, created_at
		FROM users WHERE id = ?
	`, profileID).Scan(&firstName, &lastName, &email, &dob, &nickname, &aboutMe, &avatarPath, &isPublic, &createdAt)
	if err != nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}

	isPrivate := isPublic == 0
	bioText := aboutMe.String
	if isPrivate && viewerID != profileID {
		var status string
		sqlite.DB.QueryRow(`SELECT status FROM followers WHERE follower_id = ? AND following_id = ?`, viewerID, profileID).Scan(&status)
		if status != "accepted" {
			email = ""
			dob = ""
			bioText = "This profile is private."
		}
	} else if !aboutMe.Valid {
		bioText = ""
	}

	var followers, following int
	sqlite.DB.QueryRow(`SELECT COUNT(*) FROM followers WHERE following_id = ? AND status = 'accepted'`, profileID).Scan(&followers)
	sqlite.DB.QueryRow(`SELECT COUNT(*) FROM followers WHERE follower_id = ? AND status = 'accepted'`, profileID).Scan(&following)

	handle := nickname.String
	if handle == "" {
		handle = strings.ToLower(firstName) + "_" + strings.ToLower(lastName)
	}
	name := firstName + " " + lastName

	profile := map[string]any{
		"id":          profileID,
		"firstName":   firstName,
		"lastName":    lastName,
		"name":        name,
		"email":       email,
		"dateOfBirth": dob,
		"handle":      handle,
		"isPrivate":   isPrivate,
		"followers":   followers,
		"following":   following,
		"cover":       "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?w=1200&auto=format&fit=crop&q=80",
		"bio":         bioText,
		"joinedAt":    createdAt,
	}
	if nickname.Valid {
		profile["nickname"] = nickname.String
	}
	if aboutMe.Valid {
		profile["aboutMe"] = aboutMe.String
	}
	if avatarPath.Valid {
		profile["avatar"] = avatarPath.String
	} else {
		profile["avatar"] = ""
	}

	if viewerID > 0 {
		var status string
		sqlite.DB.QueryRow(`SELECT status FROM followers WHERE follower_id = ? AND following_id = ? AND status = 'accepted'`, viewerID, profileID).Scan(&status)
		profile["isFollowing"] = status == "accepted"
	}

	fmt.Println(viewerID, profileID)

	response.JSON(w, http.StatusOK, profile)
}

func UpdateMe(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Content-Type:", r.Header.Get("Content-Type"))
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid form data")
			return
		}
		nickname := r.FormValue("nickname")
		aboutMe := r.FormValue("aboutMe")
		if nickname != "" {
			sqlite.DB.Exec("UPDATE users SET nickname = ? WHERE id = ?", nickname, userID)
		}
		if aboutMe != "" {
			sqlite.DB.Exec("UPDATE users SET about_me = ? WHERE id = ?", aboutMe, userID)
		}
		if file, header, err := r.FormFile("avatar"); err == nil {
			log.Println("avatar file received:", header.Filename)
			defer file.Close()
			path, _, saveErr := saveAvatar(file, header)
			if saveErr != nil {
				log.Println("saveAvatar failed:", saveErr)
				response.Error(w, http.StatusBadRequest, saveErr.Error())
				return
			}
			log.Println("avatar saved at path:", path)
			if _, execErr := sqlite.DB.Exec("UPDATE users SET avatar_path = ? WHERE id = ?", path, userID); execErr != nil {
				log.Println("avatar_path update failed:", execErr)
			}
		} else {
			log.Println("FormFile avatar error:", err)
		}
		response.JSON(w, http.StatusOK, userRow(userID))
		return
	}

	var req struct {
		Nickname string `json:"nickname"`
		AboutMe  string `json:"aboutMe"`
		Avatar   string `json:"avatar"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Nickname != "" {
		sqlite.DB.Exec("UPDATE users SET nickname = ? WHERE id = ?", req.Nickname, userID)
	}
	if req.AboutMe != "" {
		sqlite.DB.Exec("UPDATE users SET about_me = ? WHERE id = ?", req.AboutMe, userID)
	}
	if req.Avatar != "" {
		sqlite.DB.Exec("UPDATE users SET avatar_path = ? WHERE id = ?", req.Avatar, userID)
	}
	response.JSON(w, http.StatusOK, userRow(userID))
}

func ToggleProfilePrivacy(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	var req struct {
		IsPrivate bool `json:"isPrivate"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	isPublic := 0
	if !req.IsPrivate {
		isPublic = 1
	}
	sqlite.DB.Exec("UPDATE users SET is_public = ? WHERE id = ?", isPublic, userID)
	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func SearchUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	query = "%" + strings.ToLower(strings.TrimSpace(query)) + "%"

	var rows *sql.Rows
	var err error
	if query == "%%" {
		rows, err = sqlite.DB.Query(`SELECT id, first_name, last_name, nickname, avatar_path, is_public FROM users`)
	} else {
		rows, err = sqlite.DB.Query(`
			SELECT id, first_name, last_name, nickname, avatar_path, is_public FROM users
			WHERE LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ? OR LOWER(nickname) LIKE ?
		`, query, query, query)
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	users := scanUserList(rows)
	response.JSON(w, http.StatusOK, users)
}

func GetSuggestedUsers(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 5
	if limitStr != "" {
		if l, err := parseInt(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	rows, err := sqlite.DB.Query(`
		SELECT id, first_name, last_name, nickname, avatar_path, is_public FROM users
		WHERE id != ? AND id NOT IN (
			SELECT following_id FROM followers WHERE follower_id = ? AND status = 'accepted'
		)
		LIMIT ?
	`, userID, userID, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	users := scanUserList(rows)
	response.JSON(w, http.StatusOK, users)
}

func GetFollowState(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	targetID, err := pathID(r, "users")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	state := determineFollowState(userID, targetID)
	response.JSON(w, http.StatusOK, map[string]string{"state": state})
}

func FollowUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	targetID, err := pathID(r, "users")
	if err != nil || targetID == userID {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var isPublic int
	err = sqlite.DB.QueryRow("SELECT is_public FROM users WHERE id = ?", targetID).Scan(&isPublic)
	if err != nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}

	status := "accepted"
	if isPublic == 0 {
		status = "pending"
	}

	_, err = sqlite.DB.Exec(`
		INSERT INTO followers (follower_id, following_id, status)
		VALUES (?, ?, ?)
		ON CONFLICT(follower_id, following_id) DO UPDATE SET status = excluded.status
	`, userID, targetID, status)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	if status == "pending" {
		var fn, ln string
		sqlite.DB.QueryRow("SELECT first_name, last_name FROM users WHERE id = ?", userID).Scan(&fn, &ln)
		createNotification(targetID, "follow_request", userID, userID, "follow_request")
	}

	state := determineFollowState(userID, targetID)
	response.JSON(w, http.StatusOK, map[string]string{"state": state})
}

func UnfollowUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	targetID, err := pathID(r, "users")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	sqlite.DB.Exec(`DELETE FROM followers WHERE follower_id = ? AND following_id = ?`, userID, targetID)
	state := determineFollowState(userID, targetID)
	response.JSON(w, http.StatusOK, map[string]string{"state": state})
}

func CancelFollowRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	targetID, err := pathID(r, "users")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	sqlite.DB.Exec(`UPDATE followers SET status = 'declined' WHERE follower_id = ? AND following_id = ?`, userID, targetID)
	state := determineFollowState(userID, targetID)
	response.JSON(w, http.StatusOK, map[string]string{"state": state})
}

func ListFollowers(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middlewares.GetUserID(r)
	profileID, err := pathID(r, "users")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if !canViewProfile(viewerID, profileID) {
		response.Error(w, http.StatusForbidden, "profile is private")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, u.nickname, u.avatar_path, u.is_public
		FROM followers f
		JOIN users u ON u.id = f.follower_id
		WHERE f.following_id = ? AND f.status = 'accepted'
	`, profileID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	users := scanUserList(rows)
	response.JSON(w, http.StatusOK, users)
}

func ListFollowing(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middlewares.GetUserID(r)
	profileID, err := pathID(r, "users")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if !canViewProfile(viewerID, profileID) {
		response.Error(w, http.StatusForbidden, "profile is private")
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, u.nickname, u.avatar_path, u.is_public
		FROM followers f
		JOIN users u ON u.id = f.following_id
		WHERE f.follower_id = ? AND f.status = 'accepted'
	`, profileID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	defer rows.Close()

	users := scanUserList(rows)
	response.JSON(w, http.StatusOK, users)
}

func scanUserList(rows *sql.Rows) []map[string]any {
	var users []map[string]any
	for rows.Next() {
		var id int
		var firstName, lastName string
		var nickname, avatarPath sql.NullString
		var isPublic int
		rows.Scan(&id, &firstName, &lastName, &nickname, &avatarPath, &isPublic)

		handle := nickname.String
		if handle == "" {
			handle = strings.ToLower(firstName) + "_" + strings.ToLower(lastName)
		}

		u := map[string]any{
			"id":        id,
			"firstName": firstName,
			"lastName":  lastName,
			"name":      firstName + " " + lastName,
			"handle":    handle,
			"isPrivate": isPublic == 0,
		}
		if nickname.Valid {
			u["nickname"] = nickname.String
		}
		if avatarPath.Valid {
			u["avatar"] = avatarPath.String
		} else {
			u["avatar"] = ""
		}
		users = append(users, u)
	}
	if users == nil {
		users = []map[string]any{}
	}
	return users
}

func determineFollowState(myID, targetID int) string {
	if myID == targetID {
		return "mutual"
	}

	var status string
	err := sqlite.DB.QueryRow("SELECT status FROM followers WHERE follower_id = ? AND following_id = ?", myID, targetID).Scan(&status)
	if err == nil {
		switch status {
		case "pending":
			return "request_sent"

		case "accepted":
			var backStatus string
			errBack := sqlite.DB.QueryRow(
				"SELECT status FROM followers WHERE follower_id = ? AND following_id = ?",
				targetID, myID,
			).Scan(&backStatus)

			if errBack == nil && backStatus == "accepted" {
				return "mutual"
			}

			return "following"

		default:
			return "not_following"
		}
	}

	var backStatus string
	errBack := sqlite.DB.QueryRow("SELECT status FROM followers WHERE follower_id = ? AND following_id = ?", targetID, myID).Scan(&backStatus)
	if errBack == nil && backStatus == "accepted" {
		return "follows_you"
	}

	return "not_following"
}

func UpdatePrivacy(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	var req struct {
		IsPrivate bool `json:"isPrivate"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	isPublic := 0
	if !req.IsPrivate {
		isPublic = 1
	}
	sqlite.DB.Exec("UPDATE users SET is_public = ? WHERE id = ?", isPublic, userID)
	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
