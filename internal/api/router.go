package api

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/wyw14/cry-135/internal/service"
)

type Server struct {
	runtime *service.Runtime
	webRoot string
	router  chi.Router
}

func NewServer(runtime *service.Runtime, webRoot string) *Server {
	server := &Server{runtime: runtime, webRoot: webRoot}
	server.router = server.routes()
	return server
}

func (s *Server) routes() chi.Router {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Get("/healthz", s.health)
	router.Route("/api", func(api chi.Router) {
		api.Get("/dashboard", s.dashboard)
		api.Get("/operations", s.operations)
		api.Post("/operations", s.createOperation)
		api.Get("/equipment", s.equipment)
		api.Get("/interlocks", s.interlocks)
		api.Get("/incidents", s.incidents)
		api.Post("/incidents", s.createIncident)
		api.Post("/incidents/{id}/resolve", s.resolveIncident)
	})
	router.Get("/", s.page("operations.html"))
	for _, name := range []string{"operations.html", "equipment.html", "interlocks.html", "incidents.html", "app.css", "app.js"} {
		router.Get("/web/"+name, s.page(name))
	}
	return router
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) page(name string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		clean := filepath.Clean(name)
		if strings.Contains(clean, "..") {
			http.NotFound(writer, request)
			return
		}
		path := filepath.Join(s.webRoot, clean)
		if name == "operations.html" && request.URL.Path == "/" {
			path = filepath.Join(s.webRoot, "operations.html")
		}
		http.ServeFile(writer, request, path)
	}
}

func (s *Server) ListenAndServe(address string) error {
	server := &http.Server{Addr: address, Handler: s.Handler(), ReadHeaderTimeout: defaultReadTimeout(), WriteTimeout: defaultWriteTimeout(), IdleTimeout: defaultIdleTimeout()}
	return server.ListenAndServe()
}
