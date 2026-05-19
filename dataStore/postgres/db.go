package postgres

import (
    "database/sql"
    "os"
    _ "github.com/lib/pq"
)

var Db *sql.DB

func init() {
    // Get database URL from environment variable
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        // Local development fallback
        databaseURL = "host=db port=5432 user=postgres password=postgres dbname=my_db sslmode=disable"
    }
    
    var err error
    Db, err = sql.Open("postgres", databaseURL)
    if err != nil {
        panic(err)
    }
    
    err = Db.Ping()
    if err != nil {
        panic(err)
    }
    
    println("Database successfully connected")
}