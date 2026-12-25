// Package documents stores files that users upload, and hands them out again. Each user has a
// directory, and can overwrite their own files.
package documents

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type Server struct {
	Root string
	// User returns who has sent the request, or "".
	User func(*http.Request) string
}

func (s *Server) path(r *http.Request) string {
	return filepath.Join(s.Root, s.User(r), r.PathValue("name"))
}

// Upload answers PUT /documents/{name...}.
func (s *Server) Upload(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	path := s.path(r)
	if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	f, err := os.Create(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "stored %d bytes in %s", len(data), path)
}

// Download answers GET /documents/{name...}.
func (s *Server) Download(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(s.path(r))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
	}
	_, _ = w.Write(data)
}
