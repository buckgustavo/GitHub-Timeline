package main

import (
	"html/template"
	"log"
	"net/http"

	"github-timeline/internal/apresentacao/handler"
	"github-timeline/internal/casodeuso"
	"github-timeline/internal/infra/github"
)

func main() {
	tmpl, err := template.ParseFiles("internal/apresentacao/templates/index.html")
	if err != nil {
		log.Fatalf("erro ao carregar template: %v", err)
	}

	clienteGithub := github.NovoClienteGithub()
	buscarTimeline := casodeuso.NovoBuscarTimeline(clienteGithub)
	timelineHandler := handler.NovoTimelineHandler(buscarTimeline, tmpl)

	mux := http.NewServeMux()
	mux.HandleFunc("/", timelineHandler.Index)

	addr := ":8080"
	log.Printf("servidor iniciado em http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}
