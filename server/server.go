package server

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/omidnikrah/go-tidis/auth"
	"github.com/omidnikrah/go-tidis/cmd"
	"github.com/omidnikrah/go-tidis/storage"
)

type Server struct {
	authManager auth.AuthManager
	storage     *storage.Storage
}

func NewServer() (*Server, error) {
	authManager, err := auth.NewAuthManager()
	if err != nil {
		return nil, fmt.Errorf("failed to create auth manager: %w", err)
	}

	return &Server{
		authManager: authManager,
		storage:     storage.NewStorage(),
	}, nil
}

func StartServer(port string) {
	if port == "" {
		if envPort := os.Getenv("SERVER_PORT"); envPort != "" {
			port = envPort
		} else {
			port = "8080"
		}
	}

	server, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Error listening:", err)
		return
	}

	defer server.Close()

	fmt.Printf("Tidis server listening on port %s\n", port)

	tidisServer, err := NewServer()
	if err != nil {
		fmt.Printf("Error creating tidis server: %v\n", err)
		return
	}

	for {
		conn, err := server.Accept()
		if err != nil {
			fmt.Println("Error accepting:", err)
			continue
		}
		go tidisServer.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	
	fmt.Printf("New connection from: %s\n", conn.RemoteAddr())
	
	scanner := bufio.NewReader(conn)

	ctx := &cmd.CommandContext{
		Storage:      s.storage,
		AuthManager:  s.authManager,
		Authenticated: false,
	}

	for {
		line, err := scanner.ReadString('\n')
		if err != nil {
			fmt.Printf("Connection closed by %s: %v\n", conn.RemoteAddr(), err)
			break
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		
		command := strings.Split(line, " ")

		response := cmd.ExecuteCommand(ctx, command)
		conn.Write([]byte(response + "\n"))
		fmt.Printf("Command from %s: %s -> %s\n", conn.RemoteAddr(), line, response)
	}
}
