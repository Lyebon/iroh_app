package main

import (
	"encoding/json"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
)

type Frases struct {
	ID    int    `json:"id"`
	Frase string `json:"frase"`
}

type FrasesResponse struct {
	Frase string `json:"frase"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func main() {
	const dir = "./docs"
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(dir)))

	mux.HandleFunc("GET /api/frase", handlerFrases)

	srv := http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}

func handlerFrases(w http.ResponseWriter, r *http.Request) {

	file, err := os.Open("frases.json")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "El archivo no cargo correctamente", err)
		return
	}
	defer file.Close()

	listaFrases := []Frases{}
	decode := json.NewDecoder(file)
	err = decode.Decode(&listaFrases)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "El se descomprimio correctamente", err)
		return
	}

	fraseRandom := rand.IntN(len(listaFrases)) + 1
	seleccionada := listaFrases[fraseRandom].Frase
	respondWithJSON(w, http.StatusOK, FrasesResponse{
		Frase: seleccionada,
	})

}

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		log.Println(err)
	}
	if code > 499 {
		log.Printf("Responding with 5XX error: %s", msg)
	}

	respondWithJSON(w, code, errorResponse{
		Error: msg,
	})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(code)
	w.Write(dat)
}
