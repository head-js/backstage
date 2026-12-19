package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"backstage.lisitede.com/hub/internal/config"
	mcpwhiteboard "backstage.lisitede.com/hub/internal/mcp-whiteboard"
	"backstage.lisitede.com/hub/internal/mcpserver"
	"backstage.lisitede.com/hub/internal/typing"
	"backstage.lisitede.com/hub/internal/vault"
)

type VersionResponse struct {
	Body struct {
		Version   string `json:"version"`
		APIPrefix string `json:"api_prefix"`
	}
}

func newAPI(mux *http.ServeMux) huma.API {
	humaConfig := huma.DefaultConfig("backstage-hub", config.Version)
	humaConfig.OpenAPIPath = "/api/openapi"
	humaConfig.DocsPath = ""
	humaConfig.SchemasPath = ""
	humaConfig.CreateHooks = nil

	api := humago.New(mux, humaConfig)

	huma.Register(api, huma.Operation{
		OperationID: "version",
		Summary:     "Get hub version info",
		Method:      http.MethodGet,
		Path:        "/api/v1/version",
		Tags:        []string{"system"},
	}, func(ctx context.Context, input *struct{}) (*VersionResponse, error) {
		resp := VersionResponse{}
		resp.Body.Version = config.Version
		resp.Body.APIPrefix = config.APIPrefix
		return &resp, nil
	})

	return api
}

type Server struct {
	httpServer      *http.Server
	mcpServer       *mcpserver.Server
	whiteboardMCP   *mcpwhiteboard.Server
	listener        net.Listener
	host            string
	baseURL         string
	serveDone       chan struct{}
	serveErr        error
	errCh           chan error
	shutdownTimeout time.Duration
	stopOnce        sync.Once
	stopDone        chan struct{}
}

func Start(cfg config.Config, vaultStore *vault.Store, receiver typing.TextReceiver) (*Server, error) {
	mux := http.NewServeMux()
	newAPI(mux)
	mcpServer := mcpserver.New(config.Version)
	whiteboardMCP := mcpwhiteboard.New(config.Version, cfg.VikunjaURL, cfg.VikunjaToken)
	mux.Handle("/mcp-other", mcpServer.Handler())
	mux.Handle("/mcp-whiteboard", whiteboardMCP.Handler())
	mux.Handle("GET /vault-api/get", vault.NewHandler(vaultStore))
	typingHandler := typing.NewHandler(receiver)
	mux.Handle("/ping", typingHandler)
	mux.Handle("/typing", typingHandler)

	listener, err := net.Listen("tcp", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)))
	if err != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if shutdownErr := mcpServer.Shutdown(ctx); shutdownErr != nil {
			log.Printf("backstage-hub MCP cleanup after listen failure: %v", shutdownErr)
		}
		if shutdownErr := whiteboardMCP.Shutdown(ctx); shutdownErr != nil {
			log.Printf("backstage-hub Whiteboard MCP cleanup after listen failure: %v", shutdownErr)
		}
		return nil, fmt.Errorf("listen: %w", err)
	}

	s := &Server{
		httpServer: &http.Server{
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		mcpServer:       mcpServer,
		whiteboardMCP:   whiteboardMCP,
		listener:        listener,
		host:            cfg.Host,
		serveDone:       make(chan struct{}),
		errCh:           make(chan error, 1),
		shutdownTimeout: 10 * time.Second,
		stopDone:        make(chan struct{}),
	}
	connection := s.ConnectionInfo()
	if connection.UnavailableReason != "" {
		_ = listener.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if shutdownErr := mcpServer.Shutdown(ctx); shutdownErr != nil {
			log.Printf("backstage-hub MCP cleanup after address failure: %v", shutdownErr)
		}
		if shutdownErr := whiteboardMCP.Shutdown(ctx); shutdownErr != nil {
			log.Printf("backstage-hub Whiteboard MCP cleanup after address failure: %v", shutdownErr)
		}
		return nil, fmt.Errorf("connection address: %s", connection.UnavailableReason)
	}
	s.baseURL = connection.BaseURL
	go s.serve()
	log.Printf("backstage-hub listening on http://%s", s.Addr())
	return s, nil
}

func (s *Server) serve() {
	defer close(s.serveDone)
	err := s.httpServer.Serve(s.listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.serveErr = err
		s.errCh <- err
	}
}

func (s *Server) Addr() string {
	return s.listener.Addr().String()
}

func (s *Server) BaseURL() string {
	return s.baseURL
}

func (s *Server) ConnectionInfo() ConnectionInfo {
	_, portValue, err := net.SplitHostPort(s.listener.Addr().String())
	if err != nil {
		return ConnectionInfo{UnavailableReason: fmt.Sprintf("读取实际监听端口失败：%v", err)}
	}
	port, err := strconv.Atoi(portValue)
	if err != nil {
		return ConnectionInfo{UnavailableReason: fmt.Sprintf("读取实际监听端口失败：%v", err)}
	}
	return connectionInfo(s.host, port, systemInterfaces)
}

func (s *Server) Err() <-chan error {
	return s.errCh
}

func (s *Server) Running() bool {
	select {
	case <-s.serveDone:
		return false
	default:
		return true
	}
}

func (s *Server) Failure() error {
	select {
	case <-s.serveDone:
		return s.serveErr
	default:
		return nil
	}
}

func (s *Server) Stop() {
	s.stopOnce.Do(func() {
		go s.shutdown()
	})
	<-s.stopDone
}

func (s *Server) shutdown() {
	defer close(s.stopDone)
	mcpCtx, mcpCancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	if err := s.mcpServer.Shutdown(mcpCtx); err != nil {
		log.Printf("backstage-hub MCP shutdown: %v", err)
	}
	if err := s.whiteboardMCP.Shutdown(mcpCtx); err != nil {
		log.Printf("backstage-hub Whiteboard MCP shutdown: %v", err)
	}
	mcpCancel()

	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()
	if err := s.httpServer.Shutdown(ctx); err != nil {
		log.Printf("backstage-hub shutdown: %v; forcing close", err)
		_ = s.httpServer.Close()
	}
	<-s.serveDone
}
