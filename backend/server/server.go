package main 

import (
	"context"
	"fmt"
	"net/http"
	"log"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"time"
)

type Message struct{
	Title string `json:"title"`
	Body string	`json:"body"`
}

var db *pgx.Conn

func main(){

	var err error

	db, err = pgx.Connect(context.Background(), "postgresql://vishwesh:Iphone.%401786@localhost:5432/godb")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close(context.Background())

	mux := http.NewServeMux()
	mux.HandleFunc("/api/", handle)

	fmt.Println("Server is running at http://localhost:6969")
	
    log.Fatal(http.ListenAndServe(":6969", mux))
}

func handle(w http.ResponseWriter, r *http.Request){
	if r.Method == http.MethodGet {
		rows, err := db.Query(
		context.Background(),
		"SELECT id, title, body, created_at FROM public.messages ORDER BY created_at DESC",
	)
	if err != nil {
		fmt.Println("DB query error:", err)
		http.Error(w, "Database query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type MessageResponse struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

	var messages []MessageResponse

	for rows.Next() {
		var msg MessageResponse

		err := rows.Scan(&msg.ID, &msg.Title, &msg.Body, &msg.CreatedAt)
		if err != nil {
			fmt.Println("Row scan error:", err)
			http.Error(w, "Failed to read messages", http.StatusInternalServerError)
			return
		}

		messages = append(messages, msg)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
	}else{

	var data Message

	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		fmt.Println("Decode error:", err)
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	
	if data.Title == "" {
		data.Title = "Message"
	}

	_, err = db.Exec(
		context.Background(),
		"INSERT INTO public.messages (title, body) VALUES ($1, $2)",
		data.Title,
		data.Body,
	)
	
if err != nil {
	fmt.Println("DB error:", err)
	http.Error(w, "Database insert failed", http.StatusInternalServerError)
	return
}
	fmt.Println(data)
	w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(data)
}
}

