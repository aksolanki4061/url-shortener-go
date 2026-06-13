package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type URL struct {
	ID          string    `json:"id"`
	OriginalURL string    `json:"original_url"`
	ShortURL    string    `json:"short_url"`
	CreatedDate time.Time `json:"created_at"`
}

var urlDB = make(map[string]URL)

func generateShortURL(OriginalURL string) string {
	hasher := md5.New()
	hasher.Write([]byte(OriginalURL)) //It converts the original URL into a byte slice and writes it to the hasher.
	fmt.Println("hasher:", hasher)
	data := hasher.Sum(nil) //	It computes the hash and returns the resulting byte slice.
	fmt.Println("hasherdata:", data)
	hash := hex.EncodeToString(data) //	It converts the byte slice into a hexadecimal string representation.
	fmt.Println("EncodeToString:", hash)
	fmt.Println("final string:", hash[:8])
	return hash[:8] //	It takes the first 8 characters of the hexadecimal string to create a short URL.
}

func createURL(OriginalURL string) string {
	shortURL := generateShortURL(OriginalURL)
	id := shortURL // Use the short URL as the ID for simplicity
	urlDB[id] = URL{
		ID:          id,
		OriginalURL: OriginalURL,
		ShortURL:    shortURL,
		CreatedDate: time.Now(),
	}
	return shortURL
}

func getURL(id string) (URL, error) {
	url, ok := urlDB[id]
	if !ok {
		return URL{}, errors.New("URL not found")
	}
	return url, nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "GET method")

}

func ShortURLHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	shortURL_ := createURL(data.URL)
	//fmt.Fprintln(w, "Short URL:", shortURL)
	response := struct {
		ShortURL string `json:"short_url"`
	}{ShortURL: shortURL_}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
func redirectHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/redirect/"):]
	url, err := getURL(id)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusNotFound)
	}
	http.Redirect(w, r, url.OriginalURL, http.StatusFound)

}
func main() {
	//fmt.Println("Starting URL Shortener Service...")

	http.HandleFunc("/", handler)
	http.HandleFunc("/shorten", ShortURLHandler)

	fmt.Println("Starting server on port 3000...")
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Error on starting server:", err)
	}
}
