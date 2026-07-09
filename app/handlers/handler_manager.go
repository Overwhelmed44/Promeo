package handlers

import (
	"log"
	"net/http"

	"github.com/Overwhelmed44/promeo/app/auth"
	"github.com/Overwhelmed44/promeo/app/targets"
)

type HandlerManager struct {
	mux *http.ServeMux
	am  *auth.AuthManager
	tm  *targets.TargetManager
}

func NewHandlerManager(mux *http.ServeMux, am *auth.AuthManager, tm *targets.TargetManager) *HandlerManager {
	return &HandlerManager{
		mux: mux,
		am:  am,
		tm:  tm,
	}
}

func (hm *HandlerManager) AttachHandlers() {
	log.Println("Attaching handlers")

	hm.mux.HandleFunc("/register", hm.Register)
	hm.mux.HandleFunc("/targets", hm.GetTargets)
}
