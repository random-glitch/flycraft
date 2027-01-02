package main

import (
	"encoding/json"
	"net"
	"sync"
)

type server struct {
	service *service

	mu       sync.Mutex
	active   net.Conn
	listener net.Listener
}

func newServer(s *service) *server {
	return &server{service: s}
}

func (s *server) Serve(listener net.Listener) error {
	s.mu.Lock()
	s.listener = listener
	s.mu.Unlock()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go s.handleConn(conn)
	}
}

func (s *server) handleConn(conn net.Conn) {
	s.mu.Lock()
	if s.active != nil {
		s.mu.Unlock()
		_ = json.NewEncoder(conn).Encode(map[string]any{
			"type": "error", "ok": false,
			"error": "another client is already connected",
		})
		_ = conn.Close()
		return
	}
	s.active = conn
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		if s.active == conn {
			s.active = nil
		}
		s.mu.Unlock()
		_ = conn.Close()
	}()
	s.service.handleConn(conn)
}

// Close stops accepting connections and disconnects the current client.  The
// brain itself is left untouched, which is what makes a later reconnect a
// continuation of the same life.
func (s *server) Close() error {
	s.mu.Lock()
	listener, active := s.listener, s.active
	s.listener, s.active = nil, nil
	s.mu.Unlock()
	var err error
	if listener != nil {
		err = listener.Close()
	}
	if active != nil {
		_ = active.Close()
	}
	return err
}
