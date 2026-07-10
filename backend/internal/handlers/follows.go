package handlers

import (
	"log"
	"net/http"

	"social-net/internal/db/sqlite"
	"social-net/internal/middlewares"
	"social-net/internal/response"
)

func AcceptFollowRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		log.Printf("WARNING: user not authenticated. Status code: %d", http.StatusUnauthorized)
		return
	}

	followerID, err := pathID(r, "follow-requests")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid follower id")
		return
	}

	res, err := sqlite.DB.Exec(`
		UPDATE followers SET status = 'accepted'
		WHERE follower_id = ? AND following_id = ? AND status = 'pending'
	`, followerID, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		response.Error(w, http.StatusNotFound, "follow request not found")
		log.Printf("ERROR: follow request not found. follower=%d, following=%d", followerID, userID)
		return
	}

	createNotification(followerID, "follow_accepted", userID, 0, "follow_accepted")
	sqlite.DB.Exec(`DELETE FROM notifications WHERE user_id = ? AND actor_id = ? AND type = 'follow_request'`, userID, followerID)

	response.JSON(w, http.StatusOK, map[string]string{"message": "follow request accepted"})
}

func DeclineFollowRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}

	followerID, err := pathID(r, "follow-requests")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid follower id")
		log.Printf("ERROR: Invalid follow request. Status code: %d", http.StatusBadRequest)
		return
	}

	res, err := sqlite.DB.Exec(`
		UPDATE followers SET status = 'declined'
		WHERE follower_id = ? AND following_id = ? AND status = 'pending'
	`, followerID, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		log.Printf("ERROR: Something bad happened. Status code: %d", http.StatusInternalServerError)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		response.Error(w, http.StatusNotFound, "follow request not found")
		log.Printf("ERROR: Can't process follow request. Status code: %d", http.StatusNotFound)
		return
	}

	sqlite.DB.Exec(`DELETE FROM notifications WHERE user_id = ? AND actor_id = ? AND type = 'follow_request'`, userID, followerID)

	response.JSON(w, http.StatusOK, map[string]string{"message": "follow request declined"})
}
