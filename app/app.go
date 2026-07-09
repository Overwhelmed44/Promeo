package app

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Overwhelmed44/promeo/app/auth"
	"github.com/Overwhelmed44/promeo/app/handlers"
	"github.com/Overwhelmed44/promeo/app/targets"
)

type App struct{}

func NewApp() *App {
	log.Println("Initializing app")

	return &App{}
}

func (app *App) getServer(mux *http.ServeMux, host string, port uint) *http.Server {
	log.Println("Building server")
	addr := fmt.Sprintf("%s:%d", host, port)

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}

func (app *App) Run(host string, port uint) {
	am := auth.NewAuthManager(os.Getenv("SECRET_KEY"))
	tm := targets.NewTargetManager(os.Getenv("EXPIRES_AFTER"))

	mux := http.NewServeMux()
	hm := handlers.NewHandlerManager(mux, am, tm)
	hm.AttachHandlers()
	server := app.getServer(mux, host, port)

	log.Println("Listening")
	server.ListenAndServe()
}
