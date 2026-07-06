package main

import (
	"os"
	"strconv"

	"github.com/Overwhelmed44/promeo/app"
)

func main() {
	ds_server := app.NewApp()

	host := os.Getenv("host")
	if len(host) == 0 {
		host = "0.0.0.0"
	}

	portStr := os.Getenv("port")
	var port uint = 9009
	if len(portStr) != 0 {
		p, err := strconv.Atoi(portStr)

		if err == nil {
			port = uint(p)
		}
	}

	ds_server.Run(host, port)
}
