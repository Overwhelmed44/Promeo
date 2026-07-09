package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/dmitrymomot/saaskit/pkg/clientip"
)

func (hm *HandlerManager) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

		return
	}

	aStatus := hm.am.AuthRequest(r.Header)
	if !aStatus {
		log.Println("Unauthorized access prevented")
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

	var host string
	var ports []uint
	if rData.Addr != nil {
		addrF := *rData.Addr

		if addrF.Host == nil {
			host = clientip.GetIP(r)
		} else {
			host = *addrF.Host
		}

		ports = addrF.Ports
	} else {
		host = clientip.GetIP(r)
		ports = []uint{9100}
	}

	ex := hm.tm.AddTarget(host, ports, rData.Labels)

	if ex {
		log.Printf("Node refreshed: %s\n", host)
	} else {
		log.Printf("Node registered: %s\n", host)
	}
}
