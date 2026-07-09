package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func (hm *HandlerManager) GetTargets(w http.ResponseWriter, r *http.Request) {
	aStatus := hm.am.AuthRequest(r)
	if !aStatus {
		log.Println("Unauthorized access prevented")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	tgs := hm.tm.GetTargets()
	if err := json.NewEncoder(w).Encode(tgs); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	log.Println("Prometheus HTTP CD: ok")
}
