package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fakebook/backend/pkg/db/sqlite"
	"fakebook/backend/pkg/handlers"
	"fakebook/backend/pkg/models"

	"github.com/google/uuid"
)

func main() {
	// Initialize Database and run Migrations
	dbPath := "./fakebook.db"
	migrationsDir := "./pkg/db/migrations/sqlite"
	_, err := sqlite.OpenDB(dbPath, migrationsDir)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	// Create uploads directory if not exists
	os.MkdirAll("./uploads", 0755)

	// Run Websocket Hub in background
	go handlers.ActiveHub.Run()

	// Create a new ServeMux for API and Static routes
	mux := http.NewServeMux()

	// File server for uploaded images
	fileServer := http.FileServer(http.Dir("./uploads"))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", fileServer))



	// Define our API Router mapping HTTP methods and paths
	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle CORS headers
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		path := r.URL.Path

		// Public Routes (No Auth needed)
		if path == "/api/register" && r.Method == http.MethodPost {
			handlers.Register(w, r)
			return
		}
		if path == "/api/login" && r.Method == http.MethodPost {
			handlers.Login(w, r)
			return
		}
		if path == "/api/logout" {
			handlers.Logout(w, r)
			return
		}

		// Auth status check
		if path == "/api/me" && r.Method == http.MethodGet {
			handlers.Me(w, r)
			return
		}

		// Check Auth for all other routes
		user, ok := r.Context().Value(handlers.UserContextKey).(models.User)
		if !ok || user.ID == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Upload route
		if path == "/api/upload" && r.Method == http.MethodPost {
			handleUpload(w, r)
			return
		}

		// Users Routes
		if path == "/api/users" && r.Method == http.MethodGet {
			handlers.SearchUsers(w, r)
			return
		}
		if path == "/api/users/suggested" && r.Method == http.MethodGet {
			handlers.GetSuggestedUsers(w, r)
			return
		}
		if path == "/api/users/privacy" && r.Method == http.MethodPut {
			handlers.ToggleProfilePrivacy(w, r)
			return
		}
		if strings.HasPrefix(path, "/api/users/") {
			parts := strings.Split(path, "/")
			if len(parts) >= 5 {
				subAction := parts[4]
				if subAction == "follow" && r.Method == http.MethodPost {
					handlers.FollowUser(w, r)
					return
				}
				if subAction == "unfollow" && r.Method == http.MethodPost {
					handlers.UnfollowUser(w, r)
					return
				}
				if subAction == "cancel" && r.Method == http.MethodPost {
					handlers.CancelRequest(w, r)
					return
				}
				if subAction == "follow-state" && r.Method == http.MethodGet {
					handlers.GetFollowState(w, r)
					return
				}
				if subAction == "followers" && r.Method == http.MethodGet {
					handlers.ListFollowers(w, r)
					return
				}
				if subAction == "following" && r.Method == http.MethodGet {
					handlers.ListFollowing(w, r)
					return
				}
			} else if len(parts) == 4 && r.Method == http.MethodGet {
				handlers.GetUserProfile(w, r)
				return
			}
		}

		// Feed, Saved, Create Post
		if path == "/api/posts/feed" && r.Method == http.MethodGet {
			handlers.GetFeed(w, r)
			return
		}
		if path == "/api/posts/saved" && r.Method == http.MethodGet {
			handlers.GetSavedPosts(w, r)
			return
		}
		if path == "/api/posts" && r.Method == http.MethodPost {
			handlers.CreatePost(w, r)
			return
		}
		if strings.HasPrefix(path, "/api/posts/") {
			parts := strings.Split(path, "/")
			if len(parts) >= 5 {
				subAction := parts[4]
				if subAction == "like" && r.Method == http.MethodPost {
					handlers.ToggleLike(w, r)
					return
				}
				if subAction == "save" && r.Method == http.MethodPost {
					handlers.ToggleSave(w, r)
					return
				}
				if subAction == "comments" {
					if r.Method == http.MethodGet {
						handlers.GetComments(w, r)
						return
					}
					if r.Method == http.MethodPost {
						handlers.AddComment(w, r)
						return
					}
				}
			} else if len(parts) == 4 {
				if strings.HasPrefix(parts[2], "author") {
					handlers.GetAuthorDetails(w, r)
					return
				}
				if strings.HasPrefix(parts[2], "user") {
					handlers.GetUserPosts(w, r)
					return
				}
				if r.Method == http.MethodGet {
					handlers.GetPost(w, r)
					return
				}
			}
		}
		// Special paths for user/author post mappings
		if strings.HasPrefix(path, "/api/posts/user/") && r.Method == http.MethodGet {
			handlers.GetUserPosts(w, r)
			return
		}
		if strings.HasPrefix(path, "/api/posts/author/") && r.Method == http.MethodGet {
			handlers.GetAuthorDetails(w, r)
			return
		}

		// Group & Event Routes
		if path == "/api/groups" {
			if r.Method == http.MethodGet {
				handlers.ListGroups(w, r)
				return
			}
			if r.Method == http.MethodPost {
				handlers.CreateGroup(w, r)
				return
			}
		}
		if path == "/api/events" && r.Method == http.MethodGet {
			handlers.ListEvents(w, r)
			return
		}
		if strings.HasPrefix(path, "/api/groups/") {
			parts := strings.Split(path, "/")
			if len(parts) >= 5 {
				subAction := parts[4]
				if subAction == "join" && r.Method == http.MethodPost {
					handlers.JoinGroup(w, r)
					return
				}
				if subAction == "leave" && r.Method == http.MethodPost {
					handlers.LeaveGroup(w, r)
					return
				}
				if subAction == "invite" && r.Method == http.MethodPost {
					handlers.InviteGroupMember(w, r)
					return
				}
				if subAction == "events" && r.Method == http.MethodPost {
					handlers.CreateEvent(w, r)
					return
				}
				if subAction == "members" && r.Method == http.MethodGet {
					handlers.GetGroupMembers(w, r)
					return
				}
				if subAction == "posts" && r.Method == http.MethodGet {
					handlers.GetGroupPosts(w, r)
					return
				}
			} else if len(parts) == 4 && r.Method == http.MethodGet {
				handlers.GetGroup(w, r)
				return
			}
		}
		if strings.HasPrefix(path, "/api/comments/") {
			parts := strings.Split(path, "/")
			if len(parts) == 5 && parts[4] == "like" && r.Method == http.MethodPost {
				handlers.ToggleCommentLike(w, r)
				return
			}
		}
		if strings.HasPrefix(path, "/api/events/") {
			parts := strings.Split(path, "/")
			if len(parts) == 5 && parts[4] == "rsvp" && r.Method == http.MethodPost {
				handlers.ToggleEventGoing(w, r)
				return
			}
		}

		// Notifications Routes
		if path == "/api/notifications" && r.Method == http.MethodGet {
			handlers.ListNotifications(w, r)
			return
		}
		if path == "/api/notifications/read-all" && r.Method == http.MethodPost {
			handlers.MarkAllNotificationsRead(w, r)
			return
		}
		if path == "/api/notifications/unread-count" && r.Method == http.MethodGet {
			handlers.UnreadNotificationsCount(w, r)
			return
		}
		if strings.HasPrefix(path, "/api/notifications/") {
			parts := strings.Split(path, "/")
			if len(parts) == 4 && r.Method == http.MethodPost {
				handlers.MarkNotificationRead(w, r)
				return
			}
		}

		// Chat & Conversation Routes
		if path == "/api/conversations" {
			if r.Method == http.MethodGet {
				handlers.ListConversations(w, r)
				return
			}
			if r.Method == http.MethodPost {
				handlers.StartConversation(w, r)
				return
			}
		}
		if strings.HasPrefix(path, "/api/conversations/") {
			parts := strings.Split(path, "/")
			if len(parts) >= 5 {
				subAction := parts[4]
				if subAction == "messages" {
					if r.Method == http.MethodGet {
						handlers.GetMessages(w, r)
						return
					}
					if r.Method == http.MethodPost {
						handlers.PostMessage(w, r)
						return
					}
				}
			} else if len(parts) == 4 && r.Method == http.MethodGet {
				handlers.GetConversation(w, r)
				return
			}
		}

		http.NotFound(w, r)
	})

	// Wrap apiHandler with AuthMiddleware
	mux.Handle("/api/", handlers.AuthMiddleware(apiHandler))

	// WebSockets Route (authenticates itself internally during connection upgrade)
	mux.HandleFunc("/ws", handlers.ServeWs)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	log.Println("Go Backend Server listening on http://localhost:8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}
}

// handleUpload parses a file from form-data and saves it to ./uploads/
func handleUpload(w http.ResponseWriter, r *http.Request) {
	// Parse input up to 10MB
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "File exceeds max size limit", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to retrieve file from form-data", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Verify allowed extensions
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
		http.Error(w, "Only JPEG, PNG, and GIF image types are allowed", http.StatusBadRequest)
		return
	}

	// Generate a unique file name
	fileName := uuid.New().String() + ext
	filePath := filepath.Join("./uploads", fileName)

	out, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Failed to write file to disk", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	// Return image URL
	imgURL := "/uploads/" + fileName
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": imgURL})
}
