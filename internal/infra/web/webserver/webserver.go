package webserver

import (
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type WebServer struct {
	Router        chi.Router
	Handlers      map[string]http.HandlerFunc
	WebServerPort string
}

func NewWebServer(serverPort string) *WebServer {
	return &WebServer{
		Router:        chi.NewRouter(),
		Handlers:      make(map[string]http.HandlerFunc),
		WebServerPort: serverPort,
	}
}

func (s *WebServer) AddHandler(path string, handler http.HandlerFunc) {
	s.Handlers[path] = handler
}

func (s *WebServer) Start() {
	s.Router.Use(middleware.Logger)
	for path, handler := range s.Handlers {
		parts := strings.Split(path, " ")
		if len(parts) == 2 {
			method := parts[0]
			pattern := parts[1]
			s.Router.Method(method, pattern, handler)
		} else {
			s.Router.Handle(path, handler)
		}
	}
	log.Printf("Listening on %s", s.WebServerPort)
	err := http.ListenAndServe(s.WebServerPort, s.Router)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
