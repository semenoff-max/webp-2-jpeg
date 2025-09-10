package main

import (
	"fmt"
	"image/jpeg"
	"log"
	"net/http"
	"strings"

	"github.com/chai2010/webp"
)

func main() {
	http.HandleFunc("/convert", convertHandler)

	port := ":8081"
	fmt.Printf("cервер запущен на http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func convertHandler(w http.ResponseWriter, r *http.Request) {
	webpURL := r.URL.Query().Get("url")
	if webpURL == "" {
		http.Error(w, "параметр 'url' обязателен", http.StatusBadRequest)
		return
	}

	if !strings.HasSuffix(strings.ToLower(webpURL), ".webp") {
		http.Error(w, "URL должен вести на .webp файл", http.StatusBadRequest)
		return
	}

	resp, err := http.Get(webpURL)
	if err != nil {
		http.Error(w, fmt.Sprintf("ошибка загрузки изображения: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		http.Error(w, fmt.Sprintf("ошибка HTTP: %s", resp.Status), resp.StatusCode)
		return
	}

	img, err := webp.Decode(resp.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("ошибка декодирования WebP: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")

	err = jpeg.Encode(w, img, &jpeg.Options{Quality: 85})
	if err != nil {
		http.Error(w, fmt.Sprintf("ошибка кодирования JPEG: %v", err), http.StatusInternalServerError)
		return
	}
}
