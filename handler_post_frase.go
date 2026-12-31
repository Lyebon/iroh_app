package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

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
