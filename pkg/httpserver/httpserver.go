package httpserver

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

type Config struct {
	Port string `default:"8080" envconfig:"HTTP_PORT"`
}

type Server struct {
	server *http.Server
}

func New(handler http.Handler, c Config) *Server {
	httpServer := &http.Server{
		Handler:      handler,
		ReadTimeout:  20 * time.Second,
		WriteTimeout: 20 * time.Second,
		Addr:         net.JoinHostPort("", c.Port),
	}

	s := &Server{
		server: httpServer,
	}

	go s.start()

	return s
}

func (s *Server) start() {
	err := s.server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}

func (s *Server) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*25)
	defer cancel()

	err := s.server.Shutdown(ctx)
	if err != nil {
		fmt.Println("http server: s.server.Shutdown", err.Error())
	}

	fmt.Println("httpserver: closed")
}
