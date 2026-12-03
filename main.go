package main

import (
  "github.com/gin-gonic/gin"
  
  "context"
  "fmt"
  "os"
  "strconv"
  "database/sql"

  _ "modernc.org/sqlite"
  
)

func main() {

  r := gin.Default()
  r.SetTrustedProxies(nil)

  // Open database
  db, err := sql.Open("sqlite", os.Getenv("DATABASE_PATH"))
  if err != nil {
        fmt.Fprintf(os.Stderr, "Unable to open database: %v\n", err)
	os.Exit(1)
  }
  defer db.Close()

  // Transactions endpoint
  r.GET("/api/v1/transactions", func(c *gin.Context) {

    queryResults, queryErr := db.Query("SELECT id, description, amount, category, paid_by, paid_split, paid_date FROM transactions ORDER BY paid_date ASC")
    if queryErr != nil {
     fmt.Fprintf(os.Stderr, "Query failed: %v\n", queryErr)
     os.Exit(1)
    }
    defer queryResults.Close()

    var transactions []Transaction
    
    for queryResults.Next() {
      var t Transaction
      if err := queryResults.Scan(&t.Id, &t.Description, &t.Amount, &t.Category, &t.PaidBy, &t.PaidSplit, &t.PaidDate); err != nil {
	      fmt.Fprintf(os.Stderr, "Unable to scan result: %v\n", err)
	      os.Exit(1)
      }
    
      transactions = append(transactions, t) 

    }
    
    c.JSON(200, TransactionArr{transactions})
  })

  r.POST("/api/v1/transactions", func(c *gin.Context) {
    var req CreateTransactionRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    var id int
    queryErr := db.QueryRowContext(context.Background(), "INSERT INTO transactions(amount, description, category, paid_by, paid_split, paid_date) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
    	 req.Amount,
	 req.Description,
	 req.Category,
	 req.PaidBy,
	 req.PaidSplit,
	 req.PaidDate).Scan(&id)
    if queryErr != nil {
     fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", queryErr)
     os.Exit(1)
    }

    c.String(201, strconv.Itoa(id)) 

  })

  r.Run()
}
