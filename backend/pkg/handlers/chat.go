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

// ListConversations lists conversations for current user
func ListConversations(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	query := `
		SELECT c.id, c.kind, c.title, c.icon, c.created_at
		FROM conversations c
		JOIN conversation_participants cp ON c.id = cp.conversation_id
		WHERE cp.user_id = ?
		ORDER BY c.created_at DESC
	`

	rows, err := sqlite.DB.Query(query, me.ID)
	if err != nil {
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	conversations := []models.Conversation{}
	for rows.Next() {
		var c models.Conversation
		var title sql.NullString
		var icon sql.NullString
		err := rows.Scan(&c.ID, &c.Kind, &title, &icon, &c.CreatedAt)
		if err == nil {
			if title.Valid {
				c.Title = title.String
			}
			if icon.Valid {
				c.Icon = icon.String
			}

			// Fetch participant IDs
			pRows, err := sqlite.DB.Query("SELECT user_id FROM conversation_participants WHERE conversation_id = ?", c.ID)
			if err == nil {
				for pRows.Next() {
					var pID string
					if pRows.Scan(&pID) == nil {
						c.ParticipantIDs = append(c.ParticipantIDs, pID)
					}
				}
				pRows.Close()
			}

			// Fetch last message
			var msg models.Message
			errLast := sqlite.DB.QueryRow(`
				SELECT id, conversation_id, author_id, text, created_at
				FROM messages
				WHERE conversation_id = ?
				ORDER BY created_at DESC
				LIMIT 1
			`, c.ID).Scan(&msg.ID, &msg.ConversationID, &msg.AuthorID, &msg.Text, &msg.CreatedAt)
			if errLast == nil {
				c.LastMessage = &msg
			}

			// Get unread count
			_ = sqlite.DB.QueryRow(`
				SELECT COUNT(*) FROM messages m
				LEFT JOIN message_views mv ON m.id = mv.message_id AND mv.user_id = ?
				WHERE m.conversation_id = ? AND m.author_id != ? AND mv.message_id IS NULL
			`, me.ID, c.ID, me.ID).Scan(&c.Unread)

			conversations = append(conversations, c)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(conversations)
}

// GetConversation returns a single conversation details
func GetConversation(w http.ResponseWriter, r *http.Request) {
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
	convID := parts[3]

	var c models.Conversation
	var title sql.NullString
	var icon sql.NullString
	err := sqlite.DB.QueryRow(`
		SELECT id, kind, title, icon, created_at
		FROM conversations
		WHERE id = ?
	`, convID).Scan(&c.ID, &c.Kind, &title, &icon, &c.CreatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Conversation not found", http.StatusNotFound)
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	if title.Valid {
		c.Title = title.String
	}
	if icon.Valid {
		c.Icon = icon.String
	}

	// Fetch participants
	pRows, err := sqlite.DB.Query("SELECT user_id FROM conversation_participants WHERE conversation_id = ?", c.ID)
	if err == nil {
		for pRows.Next() {
			var pID string
			if pRows.Scan(&pID) == nil {
				c.ParticipantIDs = append(c.ParticipantIDs, pID)
			}
		}
		pRows.Close()
	}

	// Verify participant status
	isParticipant := false
	for _, pID := range c.ParticipantIDs {
		if pID == me.ID {
			isParticipant = true
			break
		}
	}
	if !isParticipant {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Fetch last message
	var msg models.Message
	errLast := sqlite.DB.QueryRow(`
		SELECT id, conversation_id, author_id, text, created_at
		FROM messages
		WHERE conversation_id = ?
		ORDER BY created_at DESC
		LIMIT 1
	`, c.ID).Scan(&msg.ID, &msg.ConversationID, &msg.AuthorID, &msg.Text, &msg.CreatedAt)
	if errLast == nil {
		c.LastMessage = &msg
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

// GetMessages returns messages of a conversation
func GetMessages(w http.ResponseWriter, r *http.Request) {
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
	convID := parts[3]

	// Verify participation
	var exists bool
	err := sqlite.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM conversation_participants WHERE conversation_id = ? AND user_id = ?)", convID, me.ID).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT id, conversation_id, author_id, text, created_at
		FROM messages
		WHERE conversation_id = ?
		ORDER BY created_at ASC
	`, convID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	messages := []models.Message{}
	for rows.Next() {
		var m models.Message
		err := rows.Scan(&m.ID, &m.ConversationID, &m.AuthorID, &m.Text, &m.CreatedAt)
		if err == nil {
			// Mark message as seen by current user
			_, _ = sqlite.DB.Exec(`
				INSERT INTO message_views (message_id, user_id)
				VALUES (?, ?)
				ON CONFLICT DO NOTHING
			`, m.ID, me.ID)
			m.Seen = true
			messages = append(messages, m)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

// PostMessage sends a message in a conversation via HTTP
func PostMessage(w http.ResponseWriter, r *http.Request) {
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
	convID := parts[3]

	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input data", http.StatusBadRequest)
		return
	}

	// Verify participant status and get other participant(s)
	pRows, err := sqlite.DB.Query("SELECT user_id FROM conversation_participants WHERE conversation_id = ?", convID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	participants := []string{}
	for pRows.Next() {
		var pID string
		if pRows.Scan(&pID) == nil {
			participants = append(participants, pID)
		}
	}
	pRows.Close()

	isParticipant := false
	for _, pID := range participants {
		if pID == me.ID {
			isParticipant = true
		}
	}
	if !isParticipant {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	msgID := uuid.New().String()
	_, err = sqlite.DB.Exec(`
		INSERT INTO messages (id, conversation_id, author_id, text)
		VALUES (?, ?, ?, ?)
	`, msgID, convID, me.ID, req.Text)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Mark as seen by author
	_, _ = sqlite.DB.Exec("INSERT INTO message_views (message_id, user_id) VALUES (?, ?)", msgID, me.ID)

	msg := models.Message{
		ID:             msgID,
		ConversationID: convID,
		AuthorID:       me.ID,
		Text:           req.Text,
		CreatedAt:      time.Now(),
		Seen:           true,
	}

	// Broadcast via WebSocket Hub (if running)
	BroadcastMessageToConversation(convID, msg)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msg)
}

// StartConversation creates a new dm or group conversation
func StartConversation(w http.ResponseWriter, r *http.Request) {
	me, ok := getCurrentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Kind           string   `json:"kind"` // "dm" or "group"
		ParticipantIDs []string `json:"participantIds"`
		Title          string   `json:"title"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input data", http.StatusBadRequest)
		return
	}

	// For DMs, check if a conversation already exists between these 2 users
	if req.Kind == "dm" && len(req.ParticipantIDs) == 1 {
		otherID := req.ParticipantIDs[0]

		// Check if we follow each other (or at least one follows the other) as required in PROJECT.md:
		// "Users should be able to send private messages to other users that they are following or being followed, in other words, at least one of the users must be following the other."
		var followExists bool
		_ = sqlite.DB.QueryRow(`
			SELECT EXISTS(
				SELECT 1 FROM followers
				WHERE (follower_id = ? AND following_id = ? AND status = 'accepted')
				   OR (follower_id = ? AND following_id = ? AND status = 'accepted')
			)
		`, me.ID, otherID, otherID, me.ID).Scan(&followExists)

		if !followExists {
			http.Error(w, "Cannot chat with non-followed users", http.StatusForbidden)
			return
		}

		var existingConvID string
		err := sqlite.DB.QueryRow(`
			SELECT c.id FROM conversations c
			JOIN conversation_participants cp1 ON c.id = cp1.conversation_id AND cp1.user_id = ?
			JOIN conversation_participants cp2 ON c.id = cp2.conversation_id AND cp2.user_id = ?
			WHERE c.kind = 'dm'
		`, me.ID, otherID).Scan(&existingConvID)

		if err == nil {
			// Found existing, return it
			r.URL.Path = "/api/conversations/" + existingConvID
			GetConversation(w, r)
			return
		}
	}

	convID := uuid.New().String()
	tx, err := sqlite.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	_, err = tx.Exec("INSERT INTO conversations (id, kind, title) VALUES (?, ?, ?)", convID, req.Kind, req.Title)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Failed to create conversation", http.StatusInternalServerError)
		return
	}

	// Insert me
	_, err = tx.Exec("INSERT INTO conversation_participants (conversation_id, user_id) VALUES (?, ?)", convID, me.ID)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Insert other participants
	for _, pID := range req.ParticipantIDs {
		if pID == me.ID {
			continue
		}
		_, err = tx.Exec("INSERT INTO conversation_participants (conversation_id, user_id) VALUES (?, ?)", convID, pID)
		if err != nil {
			tx.Rollback()
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Database commit error", http.StatusInternalServerError)
		return
	}

	c := models.Conversation{
		ID:             convID,
		Kind:           req.Kind,
		ParticipantIDs: append(req.ParticipantIDs, me.ID),
		Title:          req.Title,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}
