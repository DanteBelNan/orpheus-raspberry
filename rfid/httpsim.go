//go:build !linux

package rfid

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

type HTTPSimReader struct {
	tagCh          chan string
	removeCh       chan struct{}
	server         *http.Server
	addr           string
	removalTimeout time.Duration
}

func New() RFIDReader {
	r, err := newSim(":9090")
	if err != nil {
		panic(fmt.Sprintf("rfid: failed to start sim server: %v", err))
	}
	return r
}

func newSim(addr string) (*HTTPSimReader, error) {
	r := &HTTPSimReader{
		tagCh:          make(chan string, 1),
		removeCh:       make(chan struct{}, 1),
		removalTimeout: 3 * time.Second,
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	r.addr = ln.Addr().String()
	mux := http.NewServeMux()
	mux.HandleFunc("/simulate", r.handleSimulate)
	mux.HandleFunc("/remove", r.handleRemove)
	r.server = &http.Server{Handler: mux}
	go r.server.Serve(ln)
	return r, nil
}

func (r *HTTPSimReader) WaitForTag(ctx context.Context) (string, error) {
	select {
	case tag := <-r.tagCh:
		return tag, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (r *HTTPSimReader) WaitForRemoval(ctx context.Context) error {
	select {
	case <-r.removeCh:
		return nil
	case <-time.After(r.removalTimeout):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *HTTPSimReader) handleSimulate(w http.ResponseWriter, req *http.Request) {
	if req.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		TagID string `json:"tag_id"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	select {
	case r.tagCh <- body.TagID:
		w.WriteHeader(http.StatusOK)
	default:
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}

func (r *HTTPSimReader) handleRemove(w http.ResponseWriter, req *http.Request) {
	if req.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	select {
	case r.removeCh <- struct{}{}:
		w.WriteHeader(http.StatusOK)
	default:
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
