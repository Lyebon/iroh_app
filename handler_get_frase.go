package main

import (
	"math/rand/v2"
	"net/http"
)

func handlerFrases(w http.ResponseWriter, r *http.Request) {
	listaFrases, err := abrirArchivo()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "El archivo no cargo correctamente", err)
		return
	}
	fraseRandom := rand.IntN(len(listaFrases))
	seleccionada := listaFrases[fraseRandom].Frase
	respondWithJSON(w, http.StatusOK, Frases{
		ID:    fraseRandom,
		Frase: seleccionada,
	})

}
