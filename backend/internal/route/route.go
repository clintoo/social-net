package route

import (
	"net/http"
	"strings"
	"log"

	"social-net/internal/handlers"
	"social-net/internal/middlewares"
)

func UsersMe(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPatch {
		middlewares.RequireAuth(handlers.UpdateMe)(w, r)
		return
	}
	if r.Method == http.MethodGet {
		middlewares.RequireAuth(handlers.Me)(w, r)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func Users(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	parts := strings.Split(path, "/")

	if len(parts) == 1 {
		if r.Method == http.MethodGet {
			middlewares.OptionalAuth(handlers.GetUser)(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	switch parts[1] {
	case "follow":
		if r.Method == http.MethodPost {
			middlewares.RequireAuth(handlers.FollowUser)(w, r)
		} else if r.Method == http.MethodDelete {
			middlewares.RequireAuth(handlers.UnfollowUser)(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			log.Printf("ERROR: method not allowed. Status code: %d", http.StatusMethodNotAllowed)
		}
	case "followers":
		middlewares.RequireAuth(handlers.ListFollowers)(w, r)
	case "following":
		middlewares.RequireAuth(handlers.ListFollowing)(w, r)
	case "posts":
		middlewares.RequireAuth(handlers.ListUserPosts)(w, r)
	case "follow-state":
		middlewares.RequireAuth(handlers.GetFollowState)(w, r)
	case "suggested":
		middlewares.RequireAuth(handlers.GetSuggestedUsers)(w, r)
	default:
		http.NotFound(w, r)
	}
}

func FollowRequests(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/follow-requests/")
	if strings.HasSuffix(path, "/accept") {
		middlewares.RequireAuth(handlers.AcceptFollowRequest)(w, r)
	} else if strings.HasSuffix(path, "/decline") {
		middlewares.RequireAuth(handlers.DeclineFollowRequest)(w, r)
	} else {
		http.NotFound(w, r)
	}
}

func Posts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		middlewares.RequireAuth(handlers.GetFeed)(w, r)
	case http.MethodPost:
		middlewares.RequireAuth(handlers.CreatePost)(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func PostsID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/posts/")

	if strings.HasSuffix(path, "/like") {
		middlewares.RequireAuth(handlers.ToggleLike)(w, r)
		return
	}
	if strings.HasSuffix(path, "/save") {
		middlewares.RequireAuth(handlers.ToggleSave)(w, r)
		return
	}
	if strings.Contains(path, "/comments") {
		if r.Method == http.MethodGet {
			middlewares.RequireAuth(handlers.GetPostComments)(w, r)
		} else if r.Method == http.MethodPost {
			middlewares.RequireAuth(handlers.AddComment)(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	if strings.Contains(path, "/author") {
		handlers.GetAuthorDetails(w, r)
		return
	}

	if r.Method == http.MethodGet {
		handlers.GetPost(w, r)
	} else if r.Method == http.MethodDelete {
		middlewares.RequireAuth(handlers.DeletePost)(w, r)
	} else {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func CommentsID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/comments/")
	if strings.HasSuffix(path, "/like") {
		middlewares.RequireAuth(handlers.ToggleCommentLike)(w, r)
		return
	}
	http.NotFound(w, r)
}

func SavedPosts(w http.ResponseWriter, r *http.Request) {
	middlewares.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.GetSavedPosts(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})(w, r)
}

func Groups(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		middlewares.RequireAuth(handlers.ListGroups)(w, r)
	case http.MethodPost:
		middlewares.RequireAuth(handlers.CreateGroup)(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func GroupsID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/groups/")

	if strings.Contains(path, "/invitations/") {
		if strings.HasSuffix(path, "/accept") {
			middlewares.RequireAuth(handlers.AcceptGroupInvitation)(w, r)
		} else if strings.HasSuffix(path, "/decline") {
			middlewares.RequireAuth(handlers.DeclineGroupInvitation)(w, r)
		}
		return
	}

	if strings.Contains(path, "/join-requests/") {
		if strings.HasSuffix(path, "/accept") {
			middlewares.RequireAuth(handlers.AcceptJoinRequest)(w, r)
		} else if strings.HasSuffix(path, "/decline") {
			middlewares.RequireAuth(handlers.DeclineJoinRequest)(w, r)
		}
		return
	}

	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		if r.Method == http.MethodGet {
			middlewares.RequireAuth(handlers.GetGroup)(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	switch parts[1] {
	case "join":
		middlewares.RequireAuth(handlers.JoinGroup)(w, r)
	case "leave":
		middlewares.RequireAuth(handlers.LeaveGroup)(w, r)
	case "invite":
		middlewares.RequireAuth(handlers.InviteGroupMember)(w, r)
	case "members":
		middlewares.RequireAuth(handlers.GetGroupMembers)(w, r)
	case "events":
		if r.Method == http.MethodGet {
			q := r.URL.Query()
			if q.Get("groupId") == "" {
				q.Set("groupId", parts[0])
				r.URL.RawQuery = q.Encode()
			}
			middlewares.RequireAuth(handlers.ListEvents)(w, r)
		} else if r.Method == http.MethodPost {
			middlewares.RequireAuth(handlers.CreateGroupEvent)(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	case "request":
		middlewares.RequireAuth(handlers.RequestJoinGroup)(w, r)
	case "posts":
		// Check for sub-routes: /api/groups/{id}/posts/{postID}/...
		if len(parts) > 3 && parts[2] != "" {
			sub := parts[3]
			switch sub {
			case "comments":
				if r.Method == http.MethodGet {
					middlewares.RequireAuth(handlers.ListGroupComments)(w, r)
				} else if r.Method == http.MethodPost {
					middlewares.RequireAuth(handlers.CreateGroupComment)(w, r)
				} else {
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				}
			case "like":
				middlewares.RequireAuth(handlers.ToggleGroupPostLike)(w, r)
			default:
				http.NotFound(w, r)
			}
			return
		}
		if r.Method == http.MethodGet {
			middlewares.RequireAuth(handlers.GetGroupPosts)(w, r)
		} else if r.Method == http.MethodPost {
			middlewares.RequireAuth(handlers.CreateGroupPost)(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	case "messages":
		switch r.Method {
		case http.MethodGet:
			middlewares.RequireAuth(handlers.GetGroupMessages)(w, r)
		case http.MethodPost:
			middlewares.RequireAuth(handlers.SendGroupMessageHTTP)(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	case "conversation":
		middlewares.RequireAuth(handlers.GetOrCreateGroupConversation)(w, r)
	default:
		http.NotFound(w, r)
	}
}

func Notifications(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/read-all") {
		middlewares.RequireAuth(handlers.MarkAllNotificationsRead)(w, r)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/notifications/")
	if strings.HasSuffix(path, "/read") {
		middlewares.RequireAuth(handlers.MarkNotificationRead)(w, r)
	} else {
		// Assume it's a notification ID with /read suffix
		if strings.Contains(path, "/read") {
			middlewares.RequireAuth(handlers.MarkNotificationRead)(w, r)
		} else {
			http.NotFound(w, r)
		}
	}
}

func Chats(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		middlewares.RequireAuth(handlers.ListChats)(w, r)
	case http.MethodPost:
		middlewares.RequireAuth(handlers.SendPrivateMessageHTTP)(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func Conversations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		middlewares.RequireAuth(handlers.ListConversations)(w, r)
	case http.MethodPost:
		middlewares.RequireAuth(handlers.StartConversation)(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func ConversationsID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/conversations/")
	if strings.HasSuffix(path, "/messages") {
		if r.Method == http.MethodGet {
			middlewares.RequireAuth(handlers.GetMessages)(w, r)
		} else if r.Method == http.MethodPost {
			middlewares.RequireAuth(handlers.PostMessage)(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	// Assume it's a conversation ID for getting conversation info
	if r.Method == http.MethodGet {
		middlewares.RequireAuth(handlers.GetConversation)(w, r)
	} else if r.Method == http.MethodPost {
		middlewares.RequireAuth(handlers.PostMessage)(w, r)
	} else {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func Events(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/respond") {
		middlewares.RequireAuth(handlers.ToggleEventGoing)(w, r)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/events/")
	parts := strings.Split(path, "/")
	if len(parts) == 1 && parts[0] != "" {
		// Single event ID - get it or respond
		if r.Method == http.MethodGet {
			middlewares.RequireAuth(handlers.GetEvent)(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	if r.Method == http.MethodGet {
		middlewares.RequireAuth(handlers.ListEvents)(w, r)
	} else {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func Search(w http.ResponseWriter, r *http.Request) {
	middlewares.RequireAuth(handlers.SearchUsers)(w, r)
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		middlewares.RequireAuth(handlers.UploadFile)(w, r)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}
