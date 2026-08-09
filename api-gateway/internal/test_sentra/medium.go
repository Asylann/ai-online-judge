package test_sentra

import (
	"fmt"
	"net/http"
	"os"
)

// MediumCodeTest simulates code with medium and low severity issues.
func MediumCodeTest(w http.ResponseWriter, r *http.Request) {
	// [MEDIUM] Unchecked error return value
	file, _ := os.Open("config.json")
	defer file.Close()

	// [MEDIUM] Inefficient looping
	for i := 0; i < 1000; i++ {
		// [LOW] Bad practice: creating useless strings inside a hot loop
		_ = fmt.Sprintf("Iteration %d", i)
	}

	// [INFO] Poorly named variables
	xyz123 := "Hello"
	abc := "World"

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(xyz123 + " " + abc))
}
