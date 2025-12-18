package main

import (
	"crypto/rand"
	_"encoding/base64"
	"encoding/json"
	"fmt"
	_ "fmt"
	"math/big"
	_ "math/rand"
	"net/http"
	_ "time"

)

type URLShortener struct {
	urls map[string]string
}

type URLItem struct{
	Key string  "json:key"
	Site string "json:site"
}

func (us *URLShortener) Service(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid Request Method", http.StatusBadRequest)
		return
	}

	originalUrl := r.FormValue("url")
	if originalUrl == "" {
		http.Error(w, "Url is missing", http.StatusBadRequest)
		return
	}

	shortenKey := generateKey(6)
	us.urls[shortenKey] = originalUrl

	shortenUrl := fmt.Sprintf("http://localhost:8080/short/%s", shortenKey)

	w.Header().Set("Content-type", "text/html")
	response := fmt.Sprintf(`
	 <h2>URL Shortener</h2>
        <p>Original URL: %s</p>
        <p>Shortened URL: <a href="%s">%s</a></p>
        <form method="post" action="/shorten">
            <input type="text" name="url" placeholder="Enter a URL">
            <input type="submit" value="Shorten">
        </form>
	`, originalUrl, shortenKey, shortenUrl)

	fmt.Fprintf(w, response)
}

func (us *URLShortener) handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortKey := r.URL.Path[len("/short/"):]

	if shortKey == "" {
		fmt.Sprintf("Cannot be found")
		return
	}

	originalUrl, found := us.urls[shortKey]
	if !found {
		http.Error(w,"key is not found in the urls",http.StatusNotFound)
	}

	http.Redirect(w, r, originalUrl, http.StatusMovedPermanently)
}

func (us *URLShortener) handleKeys(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	items := make([]URLItem, 0, len(us.urls))

	for key, site := range us.urls {
		items = append(items, URLItem{
			Key:  key,
			Site: site,
		})
	}

	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "failed to encode json", http.StatusInternalServerError)
		return
	}
}


const base62 = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateKey(n int) string {
	b := make([]byte, n)
	for i := 0; i < n; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(base62))))
		if err != nil {
			return ""
		}
		b[i] = base62[num.Int64()]
	}
	return string(b)
}

func main() {
	shortener := &URLShortener{
		urls: make(map[string]string),
	}
	http.HandleFunc("/shorten", shortener.Service)
	http.HandleFunc("/short/", shortener.handleRedirect)
	http.HandleFunc("/keys",shortener.handleKeys)

	http.ListenAndServe(":8080", nil)
}
