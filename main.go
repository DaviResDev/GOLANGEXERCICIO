package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

// Substitua pela sua chave de API do Google Books
const apiKey = "SUA_API_KEY_AQUI"

func main() {
	http.HandleFunc("/books", getBooksHandler)

	fmt.Println("Servidor rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func getBooksHandler(w http.ResponseWriter, r *http.Request) {
	bookName := r.URL.Query().Get("q")
	if bookName == "" {
		http.Error(w, "Parâmetro 'q' (nome do livro) é obrigatório", http.StatusBadRequest)
		return
	}

	url := fmt.Sprintf("https://www.googleapis.com/books/v1/volumes?q=%s&key=%s", bookName, apiKey)
	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, "Erro ao consultar API do Google Books", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Erro ao ler resposta da API", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
