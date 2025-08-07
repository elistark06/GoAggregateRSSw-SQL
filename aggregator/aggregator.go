package aggregator

import (
	"RSSAggregator/db"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

type RefreshTracker struct {
	LastRefresh int64 `json:"lastRefresh"`
}

type SourcesList struct {
	Sources []string `json:"sources"`
}

type Article struct {
	Title         string
	Link          string
	Content       string
	PublishedDate int64
	ReceivedDate  int64
	Source        string
}

const (
	WEEK_IN_SECONDS = 7 * 24 * 60 * 60 // One week in seconds
	REFRESH_FILE    = "./variables/refreshed.json"
	SOURCES_FILE    = "./variables/sources.json"
)

func AggregateRefresher() {
	log.Println("RSS Aggregator: Checking refresh schedule...")

	shouldRefresh, err := shouldRunAggregator()
	if err != nil {
		log.Printf("Error checking refresh schedule: %v", err)
		return
	}

	if !shouldRefresh {
		log.Println("RSS Aggregator: Refresh not needed yet (less than a week since last run)")
		return
	}

	log.Println("RSS Aggregator: Starting RSS feed aggregation...")

	sources, err := loadSources()
	if err != nil {
		log.Printf("Error loading sources: %v", err)
		return
	}

	databaseConnection, err := db.OpenDB()
	if err != nil {
		log.Printf("Error connecting to database: %v", err)
		return
	}
	defer databaseConnection.Close()

	totalArticles := 0
	for _, source := range sources {
		count, err := processFeed(source, databaseConnection)
		if err != nil {
			log.Printf("Error processing feed %s: %v", source, err)
			continue
		}
		totalArticles += count
		log.Printf("Processed %d articles from %s", count, source)
	}

	err = updateRefreshTimestamp()
	if err != nil {
		log.Printf("Error updating refresh timestamp: %v", err)
		return
	}

	log.Printf("RSS Aggregator: Successfully aggregated %d total articles from %d sources", totalArticles, len(sources))
}

func shouldRunAggregator() (bool, error) {

	refreshData, err := os.ReadFile(REFRESH_FILE)
	if err != nil {
		if os.IsNotExist(err) {
			log.Println("RSS Aggregator: First run detected (no refresh file found)")
			return true, nil
		}
		return false, fmt.Errorf("error reading refresh file: %v", err)
	}

	var tracker RefreshTracker
	if len(refreshData) == 0 {
		log.Println("RSS Aggregator: First run detected (empty refresh file)")
		return true, nil
	}

	err = json.Unmarshal(refreshData, &tracker)
	if err != nil {
		log.Printf("RSS Aggregator: Error parsing refresh file, treating as first run: %v", err)
		return true, nil
	}

	currentTime := time.Now().Unix()
	timeSinceRefresh := currentTime - tracker.LastRefresh

	log.Printf("RSS Aggregator: Last refresh was %d seconds ago (%.1f days)", timeSinceRefresh, float64(timeSinceRefresh)/86400)

	return timeSinceRefresh >= WEEK_IN_SECONDS, nil
}

func loadSources() ([]string, error) {
	sourcesData, err := os.ReadFile(SOURCES_FILE)
	if err != nil {
		return nil, fmt.Errorf("error reading sources file: %v", err)
	}

	var sourcesList SourcesList
	err = json.Unmarshal(sourcesData, &sourcesList)
	if err != nil {
		return nil, fmt.Errorf("error parsing sources file: %v", err)
	}

	return sourcesList.Sources, nil
}

func processFeed(feedURL string, db *sql.DB) (int, error) {
	log.Printf("Processing feed: %s", feedURL)

	fp := gofeed.NewParser()

	feed, err := fp.ParseURL(feedURL)
	if err != nil {
		return 0, fmt.Errorf("error parsing feed URL: %v", err)
	}

	articlesAdded := 0
	for _, item := range feed.Items {
		article := convertToArticle(item, feedURL)

		exists, err := articleExists(db, article.Link)
		if err != nil {
			log.Printf("Error checking if article exists: %v", err)
			continue
		}

		if exists {
			log.Printf("Article already exists, skipping: %s", article.Title)
			continue
		}

		err = insertArticle(db, article)
		if err != nil {
			log.Printf("Error inserting article: %v", err)
			continue
		}

		articlesAdded++
		log.Printf("Added article: %s", article.Title)
	}

	return articlesAdded, nil
}

// convertToArticle converts a gofeed item to our Article struct
func convertToArticle(item *gofeed.Item, source string) Article {

	var publishedDate int64
	if item.PublishedParsed != nil {
		publishedDate = item.PublishedParsed.Unix() * 1000 // Convert to milliseconds
	} else {
		publishedDate = time.Now().Unix() * 1000
	}

	content := ""
	if item.Description != "" {
		content = item.Description
	} else if item.Content != "" {
		content = item.Content
	}

	content = strings.ReplaceAll(content, "<", "&lt;")
	content = strings.ReplaceAll(content, ">", "&gt;")

	return Article{
		Title:         item.Title,
		Link:          item.Link,
		Content:       content,
		PublishedDate: publishedDate,
		ReceivedDate:  time.Now().Unix() * 1000, // Current time in milliseconds
		Source:        source,
	}
}

func articleExists(db *sql.DB, link string) (bool, error) {
	query := "SELECT COUNT(*) FROM articles WHERE link = ?"
	var count int
	err := db.QueryRow(query, link).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func insertArticle(db *sql.DB, article Article) error {
	query := `INSERT INTO articles (title, link, content, publishedDate, receivedDate, source) 
			  VALUES (?, ?, ?, ?, ?, ?)`

	_, err := db.Exec(query,
		article.Title,
		article.Link,
		article.Content,
		article.PublishedDate,
		article.ReceivedDate,
		article.Source,
	)

	return err
}

func updateRefreshTimestamp() error {
	tracker := RefreshTracker{
		LastRefresh: time.Now().Unix(),
	}

	data, err := json.MarshalIndent(tracker, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling refresh data: %v", err)
	}

	err = os.WriteFile(REFRESH_FILE, data, 0644)
	if err != nil {
		return fmt.Errorf("error writing refresh file: %v", err)
	}

	log.Printf("Updated refresh timestamp to: %d", tracker.LastRefresh)
	return nil
}
