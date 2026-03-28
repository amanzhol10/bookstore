package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

var authors = make(map[int]models.Author)
var authorID = 1

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	var list []models.Author
	for _, a := range authors {
		list = append(list, a)
	}
	json.NewEncoder(w).Encode(list)
}

func AddAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author

	if err := json.NewDecoder(r.Body).Decode(&author); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if author.Name == "" {
		http.Error(w, "Name required", http.StatusBadRequest)
		return
	}

	author.ID = authorID
	authorID++
	authors[author.ID] = author

	json.NewEncoder(w).Encode(author)
}
