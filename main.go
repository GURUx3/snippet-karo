package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/google/uuid"
)

type Snippet struct {
	Id   int    `json : "id"`
	Code string `json : "code"`
}

type Database struct {
	Snippets []Snippet `json: "snippets"`
}

func rootHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, `{"status": "success", "user": "%s"}`, "system")
}

func snippetHandler(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid snippet ID", http.StatusBadRequest)
		return
	}

	data, err := os.ReadFile("db.json")

	if err != nil {
		fmt.Println("Error Reading file :", err)

	}

	// `fmt.Println`(string(data))

	var db Database

	err = json.Unmarshal(data, &db)
	if err != nil {
		fmt.Println("Error Parsing JSON : ", err)
	}

	for i := 0; i < len(db.Snippets); i++ {
		currSnip := db.Snippets[i]

		if currSnip.Id == id {
			fmt.Fprintln(w, currSnip.Code)
			fmt.Println(currSnip.Code)
		}
	}
}

func getAllSnippets(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("db.json")
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func createNewSnippet(w http.ResponseWriter, r *http.Request) {

	// create unqiue id
	randomID := uuid.New()
	fmt.Println("id:", randomID.String())

	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, "Cant read body", http.StatusInternalServerError)
		return
	}

	var s Snippet

	err = json.Unmarshal(body, &s)

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("id", randomID)
	fmt.Println("Code", s.Code)
	fmt.Fprintln(w, "new resource created")
}

func main() {

	http.HandleFunc("/", rootHandler)
	http.HandleFunc("GET /app/snippet/{id}", snippetHandler)
	http.HandleFunc("GET /app/snippets", getAllSnippets)

	http.HandleFunc("POST /app/snippet", createNewSnippet)

	log.Fatal(http.ListenAndServe(":8080", nil))

}
