package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// ===== MODEL =====
type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ===== DATA IN-MEMORY =====
var categories = []Category{
	{ID: 1, Name: "Food", Description: "Makanan & Minuman"},
	{ID: 2, Name: "Electronics", Description: "Barang Elektronik"},
}

func main() {
	http.HandleFunc("/categories", categoryHandler)
	http.HandleFunc("/categories/", categoryHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

// ===== HANDLER =====
func categoryHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	path := strings.TrimPrefix(r.URL.Path, "/categories")

	// =====================
	// /categories
	// =====================
	if path == "" || path == "/" {
		switch r.Method {

		case http.MethodGet:
			json.NewEncoder(w).Encode(categories)

		case http.MethodPost:
			var newCategory Category
			err := json.NewDecoder(r.Body).Decode(&newCategory)
			if err != nil || newCategory.Name == "" {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}

			newCategory.ID = len(categories) + 1
			categories = append(categories, newCategory)

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(newCategory)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	// =====================
	// /categories/{id}
	// =====================
	idStr := strings.TrimPrefix(path, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {

	case http.MethodGet:
		for _, c := range categories {
			if c.ID == id {
				json.NewEncoder(w).Encode(c)
				return
			}
		}
		http.Error(w, "Category not found", http.StatusNotFound)

	case http.MethodPut:
		var updated Category
		err := json.NewDecoder(r.Body).Decode(&updated)
		if err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		for i, c := range categories {
			if c.ID == id {
				updated.ID = id
				categories[i] = updated
				json.NewEncoder(w).Encode(updated)
				return
			}
		}
		http.Error(w, "Category not found", http.StatusNotFound)

	case http.MethodDelete:
		for i, c := range categories {
			if c.ID == id {
				categories = append(categories[:i], categories[i+1:]...)
				json.NewEncoder(w).Encode(map[string]string{
					"message": "Category deleted",
				})
				return
			}
		}
		http.Error(w, "Category not found", http.StatusNotFound)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
