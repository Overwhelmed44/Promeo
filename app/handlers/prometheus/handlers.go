package prometheus

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Overwhelmed44/promeo/app/targets"
)

func GetTargets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	tgs := targets.GetTargets()
	if err := json.NewEncoder(w).Encode(tgs); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	log.Println("Prometheus HTTP CD: ok")
}
