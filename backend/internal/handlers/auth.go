package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"social-net/internal/db/sqlite"
	"social-net/internal/middlewares"
	"social-net/internal/response"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const sessionDuration = 30 * 24 * time.Hour

func createSession(w http.ResponseWriter, userID int) (string, error) {
	sessionID := uuid.NewString()
	expiry := time.Now().UTC().Add(sessionDuration)

	_, err := sqlite.DB.Exec(
		"INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)",
		sessionID, userID, expiry.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return "", err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionID,
		Expires:  expiry,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})
	return sessionID, nil
}

func Register(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		registerMultipart(w, r)
		return
	}

	var req struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		FirstName   string `json:"firstName"`
		LastName    string `json:"lastName"`
		Name        string `json:"name"`
		DateOfBirth string `json:"dateOfBirth"`
		Nickname    string `json:"nickname"`
		AboutMe     string `json:"aboutMe"`
		Avatar      string `json:"avatar"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.FirstName == "" && req.Name != "" {
		parts := strings.Fields(req.Name)
		if len(parts) > 0 {
			req.FirstName = parts[0]
		}
		if len(parts) > 1 {
			req.LastName = strings.Join(parts[1:], " ")
		} else {
			req.LastName = "User"
		}
	}
	if req.DateOfBirth == "" {
		req.DateOfBirth = "2000-01-01"
	}
	if req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		response.Error(w, http.StatusBadRequest, "email, password, first_name and last_name are required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	res, err := sqlite.DB.Exec(`
		INSERT INTO users (first_name, last_name, email, password_hash, date_of_birth, nickname, about_me, avatar_path)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, req.FirstName, req.LastName, req.Email, string(hash), req.DateOfBirth,
		nullStr(req.Nickname), nullStr(req.AboutMe), nullStr(req.Avatar))
	if err != nil {
		response.Error(w, http.StatusConflict, "email already registered")
		return
	}

	userID, _ := res.LastInsertId()
	sessionID, err := createSession(w, int(userID))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"user":  userRow(int(userID)),
		"token": sessionID,
	})
}

func registerMultipart(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid form data")
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")
	firstName := r.FormValue("first_name")
	lastName := r.FormValue("last_name")
	dateOfBirth := r.FormValue("date_of_birth")
	nickname := r.FormValue("nickname")
	aboutMe := r.FormValue("about_me")

	if email == "" || password == "" || firstName == "" || lastName == "" || dateOfBirth == "" {
		response.Error(w, http.StatusBadRequest, "email, password, first_name, last_name and date_of_birth are required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	var avatarPath sql.NullString
	if file, header, err := r.FormFile("avatar"); err == nil {
		defer file.Close()
		path, _, saveErr := saveAvatar(file, header)
		if saveErr != nil {
			response.Error(w, http.StatusBadRequest, saveErr.Error())
			return
		}
		avatarPath = sql.NullString{String: path, Valid: true}
	}

	res, err := sqlite.DB.Exec(`
		INSERT INTO users (first_name, last_name, email, password_hash, date_of_birth, nickname, about_me, avatar_path)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, firstName, lastName, email, string(hash), dateOfBirth,
		nullStr(nickname), nullStr(aboutMe), avatarPath)
	if err != nil {
		response.Error(w, http.StatusConflict, "email already registered")
		return
	}

	userID, _ := res.LastInsertId()
	sessionID, err := createSession(w, int(userID))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"user":  userRow(int(userID)),
		"token": sessionID,
	})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var id int
	var passwordHash string
	err := sqlite.DB.QueryRow(
		"SELECT id, password_hash FROM users WHERE email = ?", req.Email,
	).Scan(&id, &passwordHash)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		response.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	sqlite.DB.Exec("DELETE FROM sessions WHERE user_id = ?", id)
	sessionID, err := createSession(w, id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"message": "login successful",
		"user":    userRow(id),
		"token":   sessionID,
	})
}

func Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
		sqlite.DB.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Path:     "/",
	})
	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}
	response.JSON(w, http.StatusOK, userRow(userID))
}

func userRow(id int) map[string]any {
	var firstName, lastName, email, dob, createdAt string
	var nickname, aboutMe, avatarPath sql.NullString
	var isPublic int
	sqlite.DB.QueryRow(`
		SELECT first_name, last_name, email, date_of_birth, nickname, about_me, avatar_path, is_public, created_at
		FROM users WHERE id = ?
	`, id).Scan(&firstName, &lastName, &email, &dob, &nickname, &aboutMe, &avatarPath, &isPublic, &createdAt)

	handle := nickname.String
	if handle == "" {
		handle = strings.ToLower(firstName) + "_" + strings.ToLower(lastName)
	}
	name := firstName + " " + lastName

	avatar := avatarPath.String
	if avatar == "" {
		avatar = "https://api.dicebear.com/7.x/avataaars/svg?seed=" + itoa(id)
	}

	var followers, following int
	sqlite.DB.QueryRow(`SELECT COUNT(*) FROM followers WHERE following_id = ? AND status = 'accepted'`, id).Scan(&followers)
	sqlite.DB.QueryRow(`SELECT COUNT(*) FROM followers WHERE follower_id = ? AND status = 'accepted'`, id).Scan(&following)

	bioText := aboutMe.String
	if !aboutMe.Valid {
		bioText = ""
	}

	u := map[string]any{
		"id":         id,
		"firstName":  firstName,
		"lastName":   lastName,
		"name":       name,
		"email":      email,
		"dateOfBirth": dob,
		"avatar":     avatar,
		"handle":     handle,
		"isPrivate":  isPublic == 0,
		"followers":  followers,
		"following":  following,
		"bio":        bioText,
		"joinedAt":   createdAt,
		"cover":      "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?w=1200&auto=format&fit=crop&q=80",
	}
	if nickname.Valid {
		u["nickname"] = nickname.String
	}
	if aboutMe.Valid {
		u["aboutMe"] = aboutMe.String
	}
	if avatarPath.Valid {
		u["avatar"] = avatarPath.String
	}
	if isPublic == 1 {
		u["isPrivate"] = false
	}
	return u
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
