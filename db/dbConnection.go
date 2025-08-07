package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func InitializeDatabase() {

	dbExists := false

	_, err := os.Open("./rss-aggregator.db")
	if err == nil {
		log.Println("database already exists!!")
		dbExists = true
	}

	if !dbExists {
		dbFile, err := os.Create("rss-aggregator.db")
		if err != nil {
			log.Printf("unable to create `rss-aggregator.db`")
			return
		}
		dbFile.Close()
	}

	db, _ := OpenDB()
	defer db.Close()

	createTable(db)
}

func createTable(db *sql.DB) {

	createArticlesTable := `CREATE TABLE IF NOT EXISTS articles(
		"id" INTEGER PRIMARY KEY AUTOINCREMENT,
		"title" TEXT NOT NULL,
		"link" TEXT NOT NULL,
		"content" TEXT NOT NULL,
		"publishedDate" INTEGER NOT NULL,
		"receivedDate" INTEGER NOT NULL,
		"source" TEXT NOT NULL
	)`

	dbAction, err := db.Prepare(createArticlesTable)
	if err != nil {
		log.Printf("unable to prepare your statements, error:%v ", err)
		return
	}
	dbAction.Exec()
}

func OpenDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./rss-aggregator.db")
	if err != nil {
		log.Printf("Failed DB Connection in articles route")
		return nil, err
	}

	return db, nil
}
