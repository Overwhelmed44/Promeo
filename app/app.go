package app

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Overwhelmed44/promeo/app/handlers/prometheus"
	"github.com/Overwhelmed44/promeo/app/handlers/server"
)

type App struct {
	host string
	port uint
}

func (app *App) attachHandlers(mux *http.ServeMux, hm *server.HandlerManager) {
	log.Println("Attaching handlers")

	mux.HandleFunc("/register", hm.Register)
	mux.HandleFunc("/targets", prometheus.GetTargets)
}

func (app *App) getServer(mux *http.ServeMux) *http.Server {
	log.Println("Building server")

	addr := fmt.Sprintf("%s:%d", app.host, app.port)

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}

func NewApp() *App {
	log.Println("Initializing app")

	return &App{
		host: "",
		port: 0,
	}
}

func (app *App) Run(host string, port uint) {
	app.host = host
	app.port = port

	mux := http.NewServeMux()
	hm := server.NewHandlerManager(os.Getenv("API_SECRET_KEY"))
	app.attachHandlers(mux, hm)
	server := app.getServer(mux)

	log.Println("Listening")
	server.ListenAndServe()
}
