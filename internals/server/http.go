package server

import "github.com/gin-gonic/gin"

type Route struct {
	Method  string
	Pattern string
	Handler gin.HandlerFunc
}

type Server struct {
	Engine *gin.Engine
	Port   string
}

func NewServer(port string) *Server {
	return &Server{
		Engine: gin.Default(),
		Port:   port,
	}
}

func (s *Server) RegisterRoutes(routes []Route) {
	for _, r := range routes {
		switch r.Method {
		case "GET":
			s.Engine.GET(r.Pattern, r.Handler)
		case "POST":
			s.Engine.POST(r.Pattern, r.Handler)
		case "PUT":
			s.Engine.PUT(r.Pattern, r.Handler)
		case "DELETE":
			s.Engine.DELETE(r.Pattern, r.Handler)
		default:
			s.Engine.GET(r.Pattern, r.Handler)
		}
	}
}

func (s *Server) Run() error {
	return s.Engine.Run(s.Port)
}

func (s *Server) RunTLS(certFile, keyFile string) error {
	return s.Engine.RunTLS(s.Port, certFile, keyFile)
}
