package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/Overwhelmed44/promeo/app/targets"
	"github.com/dmitrymomot/saaskit/pkg/clientip"
)

func (h *HandlerManager) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

		return
	}

	aStatus := h.AuthRequest(r.Header)
	if !aStatus {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)

		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Bad request: Can not read body", http.StatusBadRequest)

		return
	}
	defer r.Body.Close()

	var rData RegisterModel
	err = json.Unmarshal(body, &rData)
	if err != nil {
		http.Error(w, "Bad request: Invalid JSON", http.StatusBadRequest)

		return
	}

	var addr string
	if rData.Addr != nil {
		addr = *rData.Addr

		if !strings.Contains(addr, ":") {
			http.Error(w, "Bad request: Port is not present", http.StatusBadRequest)

			return
		}
	} else {
		addr = fmt.Sprintf("%s:9100", clientip.GetIP(r))
	}

	ex := targets.AddTarget(addr, rData.Labels)

	if ex {
		log.Printf("Node verified: %s\n", addr)
	} else {
		log.Printf("Node registered: %s\n", addr)
	}
}
