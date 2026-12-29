package main

import (
	"encoding/json"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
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

	mux.HandleFunc("GET /api/frases", handlerFrases)
	mux.HandleFunc("POST /api/agregar_frases", handlerAgregar)

	srv := http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}

func handlerFrases(w http.ResponseWriter, r *http.Request) {
	listaFrases, err := abrirArchivo()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "El archivo no cargo correctamente", err)
		return
	}
	fraseRandom := rand.IntN(len(listaFrases))
	seleccionada := listaFrases[fraseRandom].Frase
	respondWithJSON(w, http.StatusOK, FrasesResponse{
		Frase: seleccionada,
	})

}

func handlerAgregar(w http.ResponseWriter, r *http.Request) {
	listaFrases, err := abrirArchivo()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "El archivo no cargo correctamente", err)
		return
	}

	var frase Frases

	decode := json.NewDecoder(r.Body)
	err = decode.Decode(&frase)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "El archivo no cargo correctamente", err)
		return
	}
	if strings.TrimSpace(frase.Frase) == "" {
		respondWithError(w, http.StatusBadRequest, "El archivo no cargo correctamente", err)
		return
	}

	frase.ID = len(listaFrases) + 1

	nuevaLista := append(listaFrases, frase)
	archivoMarshal, err := json.Marshal(nuevaLista)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "El archivo modifico correctamente", err)
		return
	}

	err = os.WriteFile("frases.json", archivoMarshal, 0644)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "El archivo no se guardo correctamente", err)
		return
	}
	respondWithJSON(w, http.StatusCreated, "")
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
