package test_sentra

import (
	"fmt"
	"net/http"
	"os"
)


func MediumCodeTest(w http.ResponseWriter, r *http.Request) {
file, err := os.Open("config.json")
	if err != nil {
		http.Error(w, "Failed to open config", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	for i := 0; i < 1000; i++ {
		_ = fmt.Sprintf("Iteration %d", i)
	}

	xyz123 := "Hello"
	abc := "World"

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(xyz123 + " " + abc))
}
