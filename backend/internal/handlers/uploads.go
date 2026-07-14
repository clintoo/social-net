package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	imginternal "social-net/internal/images"
	"social-net/internal/middlewares"
	"social-net/internal/response"
)

func ServeUpload(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/uploads/")
	if path == "" || strings.Contains(path, "..") {
		http.NotFound(w, r)
		return
	}

	fullPath := filepath.Join("uploads", filepath.FromSlash(path))
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, fullPath)
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "not logged in")
		return
	}
	_ = userID

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid form data")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	folder := r.FormValue("folder")
	if folder == "" {
		folder = "uploads"
	}

	path, mime, saveErr := imginternal.Save(file, header, folder)
	if saveErr != nil {
		response.Error(w, http.StatusBadRequest, saveErr.Error())
		return
	}
	relativePath := strings.TrimPrefix(path, "uploads/")

	response.JSON(w, http.StatusCreated, map[string]string{
		"path": path,
		"mime": mime,
		"url":  "/api/uploads/" + relativePath,
	})
}
