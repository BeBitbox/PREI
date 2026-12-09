// Package ui serves a local status page for non-technical users.
//
// The page is served on 127.0.0.1 only, behind a random token in the URL,
// and the Host header is checked to block DNS-rebinding. The server stops by
// itself shortly after the browser tab is closed.
package ui

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/BeBitbox/PREI/internal/assess"
	"github.com/BeBitbox/PREI/internal/collector/detect"
)

//go:embed static/index.html
var static embed.FS

const (
	// The page pings every 10 s; browsers may slow that to once a minute for
	// background tabs, so allow a generous margin before stopping.
	idleTimeout = 3 * time.Minute
	// Stop if the browser never opened the page.
	firstVisitTimeout = 5 * time.Minute
)

// Options configures Serve.
type Options struct {
	Version     string
	OpenBrowser bool
	Out         io.Writer
}

type server struct {
	version string
	token   string
	host    string // "127.0.0.1:<port>"

	mu       sync.Mutex
	lastSeen time.Time
	visited  bool
}

// Serve runs the status page until the browser is closed or ctx is done.
func Serve(ctx context.Context, opts Options) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("kan geen lokale server starten: %w", err)
	}
	token, err := newToken()
	if err != nil {
		return err
	}
	s := &server{
		version:  opts.Version,
		token:    token,
		host:     "127.0.0.1:" + strconv.Itoa(ln.Addr().(*net.TCPAddr).Port),
		lastSeen: time.Now(),
	}
	url := "http://" + s.host + "/" + token + "/"

	srv := &http.Server{Handler: s.handler(), ReadHeaderTimeout: 10 * time.Second}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go s.watchIdle(ctx, cancel)
	go func() {
		<-ctx.Done()
		shutdownCtx, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		_ = srv.Shutdown(shutdownCtx)
	}()

	fmt.Fprintln(opts.Out, "PREI-statuspagina:", url)
	if opts.OpenBrowser {
		if err := openBrowser(url); err != nil {
			fmt.Fprintln(opts.Out, "Open bovenstaande link in je browser.")
		} else {
			fmt.Fprintln(opts.Out, "De pagina opent in je browser.")
		}
	}
	fmt.Fprintln(opts.Out, "Laat dit venster open. Het stopt vanzelf als je de pagina sluit.")

	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	fmt.Fprintln(opts.Out, "PREI-statuspagina gestopt. Je kunt dit venster sluiten.")
	return nil
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	prefix := "/" + s.token
	mux.HandleFunc("GET "+prefix+"/{$}", s.handleIndex)
	mux.HandleFunc("GET "+prefix+"/api/status", s.handleStatus)
	mux.HandleFunc("GET "+prefix+"/api/ping", s.handlePing)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only accept requests addressed to our own loopback address.
		if r.Host != s.host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		mux.ServeHTTP(w, r)
	})
}

func (s *server) touch() {
	s.mu.Lock()
	s.lastSeen = time.Now()
	s.visited = true
	s.mu.Unlock()
}

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.touch()
	b, _ := static.ReadFile("static/index.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
	_, _ = w.Write(b)
}

func (s *server) handlePing(w http.ResponseWriter, r *http.Request) {
	s.touch()
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleStatus(w http.ResponseWriter, r *http.Request) {
	s.touch()
	rep := detect.Collect(r.Context(), s.version)
	resp := struct {
		Assessment assess.Result `json:"assessment"`
		Report     any           `json:"report"`
		Version    string        `json:"version"`
	}{assess.Assess(rep, time.Now()), rep, s.version}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *server) watchIdle(ctx context.Context, stop func()) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.mu.Lock()
			idle := time.Since(s.lastSeen)
			visited := s.visited
			s.mu.Unlock()
			if (visited && idle > idleTimeout) || (!visited && idle > firstVisitTimeout) {
				stop()
				return
			}
		}
	}
}

func newToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
