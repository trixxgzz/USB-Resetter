package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"runtime"

	"usb-resetter/internal/admin"
	"usb-resetter/internal/diskpart"
	"usb-resetter/internal/drives"
	"usb-resetter/internal/explorer"
	"usb-resetter/internal/label"
	"usb-resetter/internal/model"
	"usb-resetter/internal/reset"
	"usb-resetter/ui"
)

// Config controls demo/preview behavior.
type Config struct {
	Demo    bool
	Preview bool
	Lister  drives.Lister
	Engine  *reset.Engine
}

// Server is the localhost API + UI host.
type Server struct {
	cfg Config
	mux *http.ServeMux
}

func New(cfg Config) *Server {
	s := &Server{cfg: cfg, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) ListenAndServe(addr string) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	go http.Serve(ln, s.mux)
	return "http://" + ln.Addr().String(), nil
}

func (s *Server) routes() {
	static, err := fs.Sub(ui.FS, ".")
	if err != nil {
		panic(err)
	}
	s.mux.Handle("/", http.FileServer(http.FS(static)))
	s.mux.HandleFunc("/api/status", s.handleStatus)
	s.mux.HandleFunc("/api/drives", s.handleDrives)
	s.mux.HandleFunc("/api/validate-label", s.handleValidate)
	s.mux.HandleFunc("/api/reset", s.handleReset)
	s.mux.HandleFunc("/api/progress", s.handleProgress)
	s.mux.HandleFunc("/api/open-explorer", s.handleExplorer)
	s.mux.HandleFunc("/api/elevate", s.handleElevate)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"demo":     s.cfg.Demo,
		"preview":  s.cfg.Preview,
		"admin":    admin.IsAdmin(),
		"os":       runtime.GOOS,
		"canReset": admin.IsAdmin() || s.cfg.Demo,
	})
}

func (s *Server) handleDrives(w http.ResponseWriter, r *http.Request) {
	list, err := s.cfg.Lister.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{"drives": list})
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FileSystem string `json:"fileSystem"`
		Label      string `json:"label"`
		SizeBytes  uint64 `json:"sizeBytes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	res := label.Validate(body.FileSystem, body.Label)
	writeJSON(w, map[string]any{
		"label":           res,
		"needsLargeFAT32": diskpart.NeedsLargeFAT32(body.FileSystem, body.SizeBytes),
	})
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if !s.cfg.Demo && !admin.IsAdmin() {
		writeError(w, http.StatusForbidden, "Administrator privileges are required to reset a USB drive")
		return
	}
	var req model.ResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := s.cfg.Engine.Start(req); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, map[string]any{"started": true})
}

func (s *Server) handleProgress(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.cfg.Engine.Progress())
}

func (s *Server) handleExplorer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Letter string `json:"letter"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	raw := body.Letter
	if raw == "" {
		raw = s.cfg.Engine.Progress().DriveLetter
	}
	letter, err := explorer.NormalizeLetter(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if runtime.GOOS == "windows" && !s.cfg.Demo {
		if err := explorer.Open(letter); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(w, map[string]any{"opened": letter, "path": letter + `:\`, "demo": s.cfg.Demo})
}

func (s *Server) handleElevate(w http.ResponseWriter, r *http.Request) {
	if admin.IsAdmin() {
		writeJSON(w, map[string]any{"admin": true})
		return
	}
	if err := admin.RelaunchElevated(); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	writeJSON(w, map[string]any{"relaunching": true})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// MustStart is a helper for tests.
func MustStart(cfg Config) (string, *Server) {
	s := New(cfg)
	url, err := s.ListenAndServe("127.0.0.1:0")
	if err != nil {
		panic(fmt.Sprintf("listen: %v", err))
	}
	return url, s
}
