package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Exercise the actual download. A staged source file may be referenced by
// multiple task names, but each exported path must be unique and portable.
func TestDocumentDownload(t *testing.T) {
	var catalog []artifact
	data, err := reportFiles.ReadFile("report/library/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}

	header := httptest.NewRecorder()
	downloadDocuments(header, httptest.NewRequest(http.MethodHead, "/documents.zip", nil))
	if header.Body.Len() != 0 || header.Header().Get("Content-Type") != "application/zip" {
		t.Fatal("HEAD must describe the archive without generating it")
	}

	server := httptest.NewServer(http.HandlerFunc(downloadDocuments))
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/documents.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Disposition") != "attachment; filename=silkpay-documents.zip" {
		t.Fatal("expected a document download")
	}

	// Stream to disk so the test doesn't retain a second copy of all media.
	out, err := os.CreateTemp(t.TempDir(), "artifacts-*.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	size, err := io.Copy(out, response.Body)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := zip.NewReader(out, size)
	if err != nil {
		t.Fatal(err)
	}
	if len(reader.File) != len(catalog) {
		t.Fatalf("got %d entries for %d artifacts", len(reader.File), len(catalog))
	}
	seen := make(map[string]bool)
	for i, entry := range reader.File {
		name := "silkpay-documents/" + catalog[i].ID
		if strings.HasSuffix(name, ".js") || strings.HasSuffix(name, ".mjs") {
			name += ".txt"
		}
		key := strings.ToLower(name)
		if entry.Name != name || seen[key] || strings.ContainsAny(name, "\\:") || !entry.Mode().IsRegular() {
			t.Fatalf("invalid archive entry %q for %q", entry.Name, name)
		}
		seen[key] = true
		source, err := reportFiles.ReadFile("report/library/" + catalog[i].File)
		if err != nil {
			t.Fatal(err)
		}
		file, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		actual, err := io.ReadAll(file)
		file.Close()
		if err != nil || !bytes.Equal(source, actual) {
			t.Fatalf("downloaded %q does not match the catalog", name)
		}
	}
}
