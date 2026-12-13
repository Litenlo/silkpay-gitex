//go:build !js

package main

import (
	"archive/zip"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

type artifact struct {
	ID   string
	File string
}

// Restore the task directory structure in the download. The web library
// stores identical screenshots only once and can reuse them across tasks.
func downloadDocuments(w http.ResponseWriter, r *http.Request) {
	index, err := reportFiles.ReadFile("report/library/catalog.json")
	var files []artifact
	if err != nil || json.Unmarshal(index, &files) != nil {
		http.Error(w, "Library unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=silkpay-documents.zip")
	if r.Method == http.MethodHead {
		return
	}
	archive := zip.NewWriter(w)
	for _, item := range files {
		if r.Context().Err() != nil {
			return
		}
		if !fs.ValidPath(item.ID) || !fs.ValidPath(item.File) {
			log.Print("Invalid library path")
			return
		}
		name := item.ID
		if strings.HasSuffix(item.File, ".txt") {
			name += ".txt"
		}
		body, err := reportFiles.ReadFile("report/library/" + item.File)
		if err != nil {
			log.Print(err)
			return
		}
		// PNGs are already compressed.
		method := uint16(zip.Deflate)
		if strings.HasSuffix(name, ".png") {
			method = zip.Store
		}
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: "silkpay-documents/" + name, Method: method})
		if err != nil {
			return
		}
		if _, err = entry.Write(body); err != nil {
			return
		}
	}
	if err := archive.Close(); err != nil && r.Context().Err() == nil {
		log.Print(err)
	}
}
