package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func (hm *HandlerManager) GetTargets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	tgs := hm.tm.GetTargets()
	if err := json.NewEncoder(w).Encode(tgs); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	log.Println("Prometheus HTTP CD: ok")
}
