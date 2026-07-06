package main

import (
	"log"
	"net/http"

	"social-net/internal/db/sqlite"
	"social-net/internal/handlers"
	"social-net/internal/middlewares"
	"social-net/internal/route"
	"social-net/internal/ws"
)

func main() {
	if err := sqlite.Open(); err != nil {
		log.Fatal(err)
	}
	if err := sqlite.RunMigrations(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// Auth
	mux.HandleFunc("/api/register", methodPOST(handlers.Register))
	mux.HandleFunc("/api/login", methodPOST(handlers.Login))
	mux.HandleFunc("/api/logout", middlewares.RequireAuth(handlers.Logout))
	mux.HandleFunc("/api/me", middlewares.RequireAuth(handlers.Me))

	// Users
	mux.HandleFunc("/api/users/me", route.UsersMe)
	mux.HandleFunc("/api/users/me/privacy", middlewares.RequireAuth(methodPATCH(handlers.UpdatePrivacy)))
	mux.HandleFunc("/api/users/", route.Users)
	mux.HandleFunc("/api/search", route.Search)

	// Follow requests
	mux.HandleFunc("/api/follow-requests/", route.FollowRequests)

	// Posts
	mux.HandleFunc("/api/posts", route.Posts)
	mux.HandleFunc("/api/posts/", route.PostsID)
	mux.HandleFunc("/api/saved", route.SavedPosts)

	// Comments
	mux.HandleFunc("/api/comments/", route.CommentsID)

	// Groups
	mux.HandleFunc("/api/groups", route.Groups)
	mux.HandleFunc("/api/groups/", route.GroupsID)

	// Notifications
	mux.HandleFunc("/api/notifications", middlewares.RequireAuth(methodGET(handlers.ListNotifications)))
	mux.HandleFunc("/api/notifications/unread", middlewares.RequireAuth(methodGET(handlers.UnreadNotificationsCount)))
	mux.HandleFunc("/api/notifications/read-all", middlewares.RequireAuth(methodPOST(handlers.MarkAllNotificationsRead)))
	mux.HandleFunc("/api/notifications/", route.Notifications)

	// Chats (legacy private messages)
	mux.HandleFunc("/api/chats", middlewares.RequireAuth(methodGET(handlers.ListChats)))
	mux.HandleFunc("/api/chats/", route.Chats)

	// Conversations (new chat system)
	mux.HandleFunc("/api/conversations", route.Conversations)
	mux.HandleFunc("/api/conversations/", route.ConversationsID)

	// Events
	mux.HandleFunc("/api/events", middlewares.RequireAuth(methodGET(handlers.ListEvents)))
	mux.HandleFunc("/api/events/", route.Events)

	// Uploads
	mux.HandleFunc("/api/upload", route.UploadFile)
	mux.HandleFunc("/api/uploads/", handlers.ServeUpload)

	// WebSocket
	mux.HandleFunc("/api/ws", ws.HandleWS)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", middlewares.EnableCORS(mux)))
}

func methodGET(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func methodPOST(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func methodPATCH(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func methodDELETE(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}
