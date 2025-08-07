package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type SourceRequest struct {
	Source string `json:"source"`
}

type SourcesList []string

const sourcesFile = "./variables/sources.json"

func SourcesHandler(w http.ResponseWriter, r *http.Request) {
	// Simple CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "*")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	log.Printf("Sources route has been hit with method %s", r.Method)

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		getSources(w, r)
	case "POST":
		postSource(w, r)
	case "DELETE":
		deleteSource(w, r)
	default:
		WriteError(w, 405, "Method not allowed for /sources route")
	}
}

func getSources(w http.ResponseWriter, r *http.Request) {
	sources, err := loadSources()
	if err != nil {
		log.Printf("Error loading sources: %v", err)
		WriteError(w, 500, "Failed to load RSS feed sources")
		return
	}

	w.WriteHeader(200)
	json.NewEncoder(w).Encode(sources)
}

func postSource(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		WriteError(w, 400, "Failed to read request body")
		return
	}

	if len(body) == 0 {
		WriteError(w, 400, "Request body cannot be empty")
		return
	}

	var sourceRequest SourceRequest
	err = json.Unmarshal(body, &sourceRequest)
	if err != nil {
		WriteError(w, 400, "Invalid JSON format")
		return
	}

	sourceRequest.Source = strings.TrimSpace(sourceRequest.Source)
	if sourceRequest.Source == "" {
		WriteError(w, 400, "Source URL cannot be empty")
		return
	}

	sources, err := loadSources()
	if err != nil {
		WriteError(w, 500, "Failed to load existing sources")
		return
	}

	for _, existingSource := range sources {
		if existingSource == sourceRequest.Source {
			w.WriteHeader(409)
			json.NewEncoder(w).Encode(sources)
			return
		}
	}

	sources = append(sources, sourceRequest.Source)

	err = saveSources(sources)
	if err != nil {
		WriteError(w, 500, "Failed to save RSS feed source")
		return
	}

	w.WriteHeader(200)
	json.NewEncoder(w).Encode(sources)
}

func deleteSource(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		WriteError(w, 400, "Failed to read request body")
		return
	}

	if len(body) == 0 {
		WriteError(w, 400, "Request body cannot be empty")
		return
	}

	var sourceRequest SourceRequest
	err = json.Unmarshal(body, &sourceRequest)
	if err != nil {
		WriteError(w, 400, "Invalid JSON format")
		return
	}

	sourceRequest.Source = strings.TrimSpace(sourceRequest.Source)
	if sourceRequest.Source == "" {
		WriteError(w, 400, "Source URL cannot be empty")
		return
	}

	sources, err := loadSources()
	if err != nil {
		WriteError(w, 500, "Failed to load existing sources")
		return
	}

	sourceFound := false
	var updatedSources SourcesList
	for _, existingSource := range sources {
		if existingSource != sourceRequest.Source {
			updatedSources = append(updatedSources, existingSource)
		} else {
			sourceFound = true
		}
	}

	if !sourceFound {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(sources)
		return
	}

	err = saveSources(updatedSources)
	if err != nil {
		WriteError(w, 500, "Failed to save updated sources")
		return
	}

	w.WriteHeader(200)
	json.NewEncoder(w).Encode(updatedSources)
}

func loadSources() (SourcesList, error) {
	data, err := os.ReadFile(sourcesFile)
	if err != nil {
		return nil, err
	}

	var sourcesData struct {
		Sources SourcesList `json:"sources"`
	}

	err = json.Unmarshal(data, &sourcesData)
	if err != nil {
		return nil, err
	}

	return sourcesData.Sources, nil
}

func saveSources(sources SourcesList) error {
	sourcesData := struct {
		Sources SourcesList `json:"sources"`
	}{
		Sources: sources,
	}

	data, err := json.MarshalIndent(sourcesData, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(sourcesFile, data, 0644)
}
