package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/Lyebon/iroh_app/internal/database"
	_ "github.com/lib/pq"
)

type Frases struct {
	ID    int    `json:"id"`
	Frase string `json:"frase"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type apiConfig struct {
	db   *database.Queries
	port string
}

func main() {
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	dbQueries := database.New(db)
	if err != nil {
		log.Fatalf("La base de datos no cargo correctamente %v", err)
	}

	const dir = "./docs"
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	apiCfg := apiConfig{
		db:   dbQueries,
		port: port,
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(dir)))

	mux.HandleFunc("GET /api/frases", handlerFrases)
	mux.HandleFunc("POST /api/agregar_frases", handlerAgregar)

	srv := http.Server{
		Addr:    ":" + apiCfg.port,
		Handler: mux,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}

func abrirArchivo() ([]Frases, error) {
	file, err := os.Open("frases.json")
	if err != nil {
		return []Frases{}, err
	}
	defer file.Close()

	listaFrases := []Frases{}
	decode := json.NewDecoder(file)
	err = decode.Decode(&listaFrases)
	if err != nil {
		return []Frases{}, err
	}
	return listaFrases, err
}
