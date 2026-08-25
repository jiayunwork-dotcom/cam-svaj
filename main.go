package main

import (
	"embed"
	"flag"
	"log"
	"net/http"

	"cam-svaj/internal/web"
)

//go:embed web
var webFS embed.FS

//go:embed example/cycloid-30.json
var cycloid30JSON []byte

func main() {
	httpAddr := flag.String("http", ":8080", "serve the web console on this address (e.g. :8080)")
	flag.Parse()

	handler := web.NewServer(web.Assets{
		WebFS: webFS,
		Examples: map[string][]byte{
			"cycloid-30": cycloid30JSON,
		},
	})

	log.Printf("cam-svaj web console on http://localhost%s", *httpAddr)
	if err := http.ListenAndServe(*httpAddr, handler); err != nil {
		log.Fatal(err)
	}
}
