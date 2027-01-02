package flyview

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func renderPage() ([]byte, error) {
	winnersDemo, err := json.Marshal(winnersDemoJSON)
	if err != nil {
		return nil, fmt.Errorf("flyview: encode winner demonstration: %w", err)
	}
	placeholders := []string{"%%FLYVIEW_CSS%%", "%%FLYVIEW_LIVE_JS%%", "%%FLYVIEW_GROWTH_JS%%", "%%FLYVIEW_CURVES_JS%%", "%%FLYVIEW_WINNERS_JS%%", "%%FLYVIEW_WINNERS_DEMO%%", "%%FLYVIEW_PAGE_JS%%"}
	for _, placeholder := range placeholders {
		if !strings.Contains(pageHTML, placeholder) {
			return nil, fmt.Errorf("flyview: page template is missing %s", placeholder)
		}
	}
	page := strings.NewReplacer(
		"%%FLYVIEW_CSS%%", pageCSS,
		"%%FLYVIEW_LIVE_JS%%", liveJS,
		"%%FLYVIEW_GROWTH_JS%%", growthJS,
		"%%FLYVIEW_CURVES_JS%%", curvesJS,
		"%%FLYVIEW_WINNERS_JS%%", winnersJS,
		"%%FLYVIEW_WINNERS_DEMO%%", string(winnersDemo),
		"%%FLYVIEW_PAGE_JS%%", pageJS,
	).Replace(pageHTML)
	return []byte(page), nil
}

func commonHeaders(writer http.ResponseWriter) {
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("Referrer-Policy", "no-referrer")
}

func methodNotAllowed(writer http.ResponseWriter) {
	writer.Header().Set("Allow", "GET, HEAD")
	http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
}

func (h *Hub) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	commonHeaders(writer)
	switch request.URL.Path {
	case "/", "/index.html":
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			methodNotAllowed(writer)
			return
		}
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		writer.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'self'; font-src 'none'; base-uri 'none'; form-action 'none'")
		writer.Header().Set("Content-Length", strconv.Itoa(len(h.page)))
		writer.WriteHeader(http.StatusOK)
		if request.Method != http.MethodHead {
			_, _ = writer.Write(h.page)
		}
	case "/snapshot":
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			methodNotAllowed(writer)
			return
		}
		h.serveJSON(writer, request, h.Snapshot())
	case "/metrics":
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			methodNotAllowed(writer)
			return
		}
		h.serveJSON(writer, request, h.Metrics())
	case "/events", "/ticks", "/api/events", "/api/ticks":
		h.serveStream(writer, request, tickStream)
	case "/frames", "/api/frames":
		h.serveStream(writer, request, frameStream)
	case "/growth", "/api/growth":
		h.serveStream(writer, request, growthStream)
	default:
		http.NotFound(writer, request)
	}
}

func (h *Hub) serveJSON(writer http.ResponseWriter, request *http.Request, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		http.Error(writer, "could not encode snapshot", http.StatusInternalServerError)
		return
	}
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.Header().Set("Content-Length", strconv.Itoa(len(data)))
	writer.WriteHeader(http.StatusOK)
	if request.Method != http.MethodHead {
		_, _ = writer.Write(data)
	}
}

func withStreamDeadline(writer http.ResponseWriter, timeout time.Duration, write func(*http.ResponseController) error) error {
	controller := http.NewResponseController(writer)
	if timeout > 0 {
		_ = controller.SetWriteDeadline(time.Now().Add(timeout))
	}
	defer func() {
		if timeout > 0 {
			_ = controller.SetWriteDeadline(time.Time{})
		}
	}()
	return write(controller)
}

func writeStreamHeader(writer http.ResponseWriter, timeout time.Duration) error {
	return withStreamDeadline(writer, timeout, func(controller *http.ResponseController) error {
		writer.WriteHeader(http.StatusOK)
		return controller.Flush()
	})
}

func writeStreamData(writer http.ResponseWriter, timeout time.Duration, data []byte) error {
	return withStreamDeadline(writer, timeout, func(controller *http.ResponseController) error {
		if _, err := writer.Write(data); err != nil {
			return err
		}
		return controller.Flush()
	})
}

func (h *Hub) serveStream(writer http.ResponseWriter, request *http.Request, kind streamKind) {
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", "GET")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := writer.(http.Flusher); !ok {
		http.Error(writer, "streaming is not supported", http.StatusInternalServerError)
		return
	}
	sub := h.subscribe(kind)
	defer h.unsubscribe(sub)
	writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-cache, no-store")
	writer.Header().Set("Connection", "keep-alive")
	writer.Header().Set("X-Accel-Buffering", "no")
	if err := writeStreamHeader(writer, h.config.WriteTimeout); err != nil {
		return
	}
	heartbeat := time.NewTicker(h.config.Heartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-sub.done:
			return
		case <-request.Context().Done():
			return
		default:
		}
		select {
		case wire := <-sub.events:
			if err := writeStreamData(writer, h.config.WriteTimeout, wire); err != nil {
				return
			}
			continue
		default:
		}
		select {
		case wire := <-sub.events:
			if err := writeStreamData(writer, h.config.WriteTimeout, wire); err != nil {
				return
			}
		case <-sub.done:
			return
		case <-request.Context().Done():
			return
		case <-h.done:
			for {
				select {
				case wire := <-sub.events:
					if err := writeStreamData(writer, h.config.WriteTimeout, wire); err != nil {
						return
					}
				default:
					return
				}
			}
		case <-heartbeat.C:
			if err := writeStreamData(writer, h.config.WriteTimeout, []byte(": heartbeat\n\n")); err != nil {
				return
			}
		}
	}
}

func ValidateListenAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("flyview: invalid listen address %q: %w", address, err)
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("flyview: refusing non-loopback listen address %q", address)
	}
	return nil
}

func ListenLoopback(address string) (net.Listener, error) {
	if err := ValidateListenAddress(address); err != nil {
		return nil, err
	}
	return net.Listen("tcp", address)
}

func ServeLoopback(address string, handler http.Handler) error {
	listener, err := ListenLoopback(address)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
