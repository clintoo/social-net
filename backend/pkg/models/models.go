package models

import (
	"strings"
	"time"
)

type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	Password    string    `json:"password,omitempty"`
	FirstName   string    `json:"firstName"`
	LastName    string    `json:"lastName"`
	Name        string    `json:"name"`
	DateOfBirth string    `json:"dateOfBirth"`
	Avatar      string    `json:"avatar"`
	Nickname    string    `json:"nickname"`
	AboutMe     string    `json:"aboutMe"`
	IsPrivate   bool      `json:"isPrivate"`
	CreatedAt   time.Time `json:"createdAt"`
	Followers   int       `json:"followers"`
	Following   int       `json:"following"`
	Handle      string    `json:"handle"`
	Cover       string    `json:"cover"`
	Bio         string    `json:"bio"`
	Location    string    `json:"location"`
	Pronouns    string    `json:"pronouns"`
	IsVerified  bool      `json:"isVerified"`
}

func (u *User) PopulateDerived() {
	u.Name = u.FirstName + " " + u.LastName
	if u.Nickname != "" {
		u.Handle = u.Nickname
	} else {
		u.Handle = strings.ToLower(u.FirstName) + "_" + strings.ToLower(u.LastName)
	}
	if u.Avatar == "" {
		u.Avatar = "https://api.dicebear.com/7.x/avataaars/svg?seed=" + u.ID
	}
	u.Cover = "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?w=1200&auto=format&fit=crop&q=80"
}

type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type FollowState string

const (
	NotFollowing FollowState = "not_following"
	Following    FollowState = "following"
	RequestSent  FollowState = "request_sent"
	FollowsYou   FollowState = "follows_you"
	Mutual       FollowState = "mutual"
)

type Post struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"authorId"`
	GroupID   string    `json:"groupId,omitempty"`
	Text      string    `json:"text"`
	Image     string    `json:"image,omitempty"`
	Privacy   string    `json:"privacy"` // 'public', 'followers', 'private'
	CreatedAt time.Time `json:"createdAt"`
	Likes     int       `json:"likes"`
	Comments  int       `json:"comments"`
	Shares    int       `json:"shares"`
	Liked     bool      `json:"liked"`
	Saved     bool      `json:"saved"`
}

type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"postId"`
	AuthorID  string    `json:"authorId"`
	ParentID  string    `json:"parentId,omitempty"`
	Text      string    `json:"text"`
	Image     string    `json:"image,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	Likes     int       `json:"likes"`
	Liked     bool      `json:"liked"`
}

type Group struct {
	ID          string    `json:"id"`
	Title       string    `json:"name"` // Frontend expects "name"
	Handle      string    `json:"handle"`
	Description string    `json:"description"`
	CreatorID   string    `json:"creatorId"`
	CreatedAt   time.Time `json:"createdAt"`
	Members     int       `json:"members"`
	Online      int       `json:"online"`
	Category    string    `json:"category"`
	Privacy     string    `json:"privacy"`    // 'public', 'private'
	Membership  string    `json:"membership"` // 'none', 'member', 'pending', 'invited', 'owner'
	Activity    string    `json:"activity"`   // 'low', 'medium', 'high'
	Cover       string    `json:"cover"`
	Icon        string    `json:"icon"`
}

type EventItem struct {
	ID          string    `json:"id"`
	GroupID     string    `json:"groupId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
	Location    string    `json:"location"`
	Online      bool      `json:"online"`
	HostID      string    `json:"hostId"`
	Attendees   int       `json:"attendees"`
	Going       bool      `json:"going"`
	CreatedAt   time.Time `json:"createdAt"`
}

type NotificationType string

const (
	NotificationFollowRequest  NotificationType = "follow_request"
	NotificationFollowAccepted NotificationType = "follow_accepted"
	NotificationGroupInvite    NotificationType = "group_invite"
	NotificationGroupRequest   NotificationType = "group_request"
	NotificationEventCreated   NotificationType = "event"
	NotificationLike           NotificationType = "like"
	NotificationComment        NotificationType = "comment"
	NotificationMention        NotificationType = "mention"
	NotificationMessage        NotificationType = "message"
)

type Notification struct {
	ID        string           `json:"id"`
	UserID    string           `json:"userId"`
	Type      NotificationType `json:"type"`
	ActorID   string           `json:"actorId"`
	TargetID  string           `json:"targetId,omitempty"`
	Text      string           `json:"text"`
	Read      bool             `json:"read"`
	CreatedAt time.Time        `json:"createdAt"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	AuthorID       string    `json:"authorId"`
	Text           string    `json:"text"`
	CreatedAt      time.Time `json:"createdAt"`
	Seen           bool      `json:"seen"`
}

type Conversation struct {
	ID             string    `json:"id"`
	Kind           string    `json:"kind"` // 'dm', 'group'
	ParticipantIDs []string  `json:"participantIds"`
	Title          string    `json:"title,omitempty"`
	Icon           string    `json:"icon,omitempty"`
	LastMessage    *Message  `json:"lastMessage,omitempty"`
	Unread         int       `json:"unread"`
	CreatedAt      time.Time `json:"createdAt"`
}
