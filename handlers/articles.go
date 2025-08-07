package handlers

import (
	"RSSAggregator/aggregator"
	"RSSAggregator/db"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// enableCORS sets CORS headers
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "*")
}

type Article struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Link          string `json:"link"`
	Content       string `json:"content"`
	PublishedDate int64  `json:"publishedDate"`
	ReceivedDate  int64  `json:"receivedDate"`
	Source        string `json:"source"`
}

// ArticlesHandler handles the /articles endpoint
func ArticlesHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	aggregator.AggregateRefresher()

	databaseConnection, _ := db.OpenDB()
	defer databaseConnection.Close()

	log.Println("articles route has been hit")

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		get(w, r, databaseConnection)
	default:
		WriteError(w, 405, "Method not allowed for /articles route")
	}
}

func get(w http.ResponseWriter, r *http.Request, databaseConnection *sql.DB) {
	queryParameters := r.URL.Query()

	// Default values matching OpenAPI spec
	page := 1
	limit := 10
	order := "DESC"
	sortBy := "publishedDate"
	filterBy := ""
	keyword := ""

	// Parse page parameter
	if p := queryParameters.Get("page"); p != "" {
		if parsedPage, err := strconv.Atoi(p); err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}

	// Parse limit parameter (max 100 as per OpenAPI spec)
	if l := queryParameters.Get("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}

	// Parse order parameter (ASC or DESC)
	if o := queryParameters.Get("order"); o != "" {
		upperO := strings.ToUpper(o)
		if upperO == "ASC" || upperO == "DESC" {
			order = upperO
		}
	}

	// Valid sortBy fields as per OpenAPI spec
	validSortFields := map[string]bool{
		"title": true, "publishedDate": true, "receivedDate": true, "source": true,
	}

	if sb := queryParameters.Get("sortBy"); sb != "" {
		lowerSb := strings.ToLower(sb)
		if validSortFields[lowerSb] {
			sortBy = lowerSb
		}
	}

	// Parse filterBy and keyword parameters
	if fb := queryParameters.Get("filterBy"); fb != "" {
		lowerFb := strings.ToLower(fb)
		// Valid filter fields as per OpenAPI spec
		validFilterFields := map[string]bool{
			"title": true, "content": true, "source": true,
		}

		if validFilterFields[lowerFb] {
			filterBy = lowerFb
			keyword = queryParameters.Get("keyword")
		}
	}

	// Build SQL query
	var sqlQuery strings.Builder
	var args []interface{}

	sqlQuery.WriteString("SELECT id, title, link, content, publishedDate, receivedDate, source FROM articles")

	// Add WHERE clause for filtering
	if filterBy != "" && keyword != "" {
		sqlQuery.WriteString(" WHERE " + filterBy + " LIKE ? ")
		args = append(args, "%"+keyword+"%")
	}

	// Add ORDER BY clause
	sqlQuery.WriteString(" ORDER BY " + sortBy + " " + order + " ")

	// Add LIMIT and OFFSET for pagination
	offset := (page - 1) * limit
	sqlQuery.WriteString("LIMIT ? OFFSET ?")
	args = append(args, limit, offset)

	log.Printf("Executing query: %s with args: %v", sqlQuery.String(), args)

	rows, err := databaseConnection.Query(sqlQuery.String(), args...)
	if err != nil {
		log.Printf("Error executing query: %v", err)
		WriteError(w, 500, "Failed to query articles")
		return
	}
	defer rows.Close()

	articlesMap := make(map[int64]Article)
	count := 0

	for rows.Next() {
		var article Article
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Link,
			&article.Content,
			&article.PublishedDate,
			&article.ReceivedDate,
			&article.Source,
		)
		if err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}
		articlesMap[article.ID] = article
		count++
	}

	if count == 0 {
		WriteError(w, 404, "No articles found matching criteria")
		return
	}

	// Send successful response - return ArticlesMap directly (per OpenAPI spec)
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(articlesMap)
	log.Printf("Successfully returned %d articles", count)
}

func ArticlesHandlerById(w http.ResponseWriter, r *http.Request) {
	// Simple CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "*")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	aggregator.AggregateRefresher()

	databaseConnection, err := db.OpenDB()
	if err != nil {
		log.Printf("Error opening database: %v", err)
		WriteError(w, 500, "Database connection failed")
		return
	}
	defer databaseConnection.Close()

	// Extract articleId from URL path parameter (Go 1.22+ routing)
	articleIdStr := r.PathValue("articleId")
	if articleIdStr == "" {
		WriteError(w, 400, "Article ID is required")
		return
	}

	// Convert string ID to int64
	articleId, err := strconv.ParseInt(articleIdStr, 10, 64)
	if err != nil {
		WriteError(w, 400, "Invalid article ID format")
		return
	}

	log.Printf("Article route with ID %d has been hit with method %s", articleId, r.Method)

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		getArticleById(w, articleId, databaseConnection)
	case "DELETE":
		deleteArticleById(w, articleId, databaseConnection)
	default:
		WriteError(w, 405, "Method not allowed for /articles/{id} route")
	}
}

func getArticleById(w http.ResponseWriter, articleId int64, databaseConnection *sql.DB) {
	query := "SELECT id, title, link, content, publishedDate, receivedDate, source FROM articles WHERE id = ?"

	var article Article
	err := databaseConnection.QueryRow(query, articleId).Scan(
		&article.ID,
		&article.Title,
		&article.Link,
		&article.Content,
		&article.PublishedDate,
		&article.ReceivedDate,
		&article.Source,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			WriteError(w, 404, "Article not found")
		} else {
			log.Printf("Error querying article by ID: %v", err)
			WriteError(w, 500, "Failed to retrieve article")
		}
		return
	}

	w.WriteHeader(200)
	json.NewEncoder(w).Encode(article)
	log.Printf("Article %d retrieved successfully", articleId)
}

func deleteArticleById(w http.ResponseWriter, articleId int64, databaseConnection *sql.DB) {

	var exists bool
	checkQuery := "SELECT EXISTS(SELECT 1 FROM articles WHERE id = ?)"
	err := databaseConnection.QueryRow(checkQuery, articleId).Scan(&exists)

	if err != nil {
		log.Printf("Error checking article existence: %v", err)
		WriteError(w, 500, "Failed to check article")
		return
	}

	if !exists {
		WriteError(w, 404, "Article not found")
		return
	}

	deleteQuery := "DELETE FROM articles WHERE id = ?"
	_, err = databaseConnection.Exec(deleteQuery, articleId)

	if err != nil {
		log.Printf("Error deleting article: %v", err)
		WriteError(w, 500, "Failed to delete article")
		return
	}

	w.WriteHeader(204)
	log.Printf("Article %d deleted successfully", articleId)
}
