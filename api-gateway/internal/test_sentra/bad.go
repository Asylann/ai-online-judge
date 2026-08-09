package test_sentra

import (
	"database/sql"
	"fmt"
	"net/http"
)

// BadCodeTest simulates a function with multiple severity issues for Sentra to analyze.
func BadCodeTest(w http.ResponseWriter, r *http.Request) {
	// [CRITICAL] Hardcoded AWS Credentials
	awsAccessKeyID := "AKIAIOSFODNN7EXAMPLE"
	awsSecretAccessKey := "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"

	// [HIGH] SQL Injection vulnerability
	userID := r.URL.Query().Get("user_id")
	db, _ := sql.Open("postgres", "user=pqgotest dbname=pqgotest sslmode=verify-full")
	
	// Unsafe concatenation
	query := "SELECT * FROM users WHERE id = " + userID
	rows, _ := db.Query(query)
	defer rows.Close()

	// [MEDIUM/LOW] Poor error handling and extreme cyclomatic complexity
	if awsAccessKeyID != "" {
		if awsSecretAccessKey != "" {
			if db != nil {
				if rows != nil {
					for rows.Next() {
						if userID != "" {
							fmt.Println("This is a deeply nested block of code that is hard to read.")
							// [INFO] Unused variable or bad variable naming style
							a := 1
							b := 2
							c := a + b
							fmt.Println(c)
						}
					}
				}
			}
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Test successful!"))
}
