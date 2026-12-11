package server

import (
	"crypto/tls"
	"net/http"
	"time"
)

// Timeouts for the HTTP listeners. Python (uvicorn) had none; on a public
// host they stop slow or idle clients from holding connections open.
// WriteTimeout covers the handler too, so it is longer than any game request
// should take.
const (
	ReadHeaderTimeout = 30 * time.Second
	ReadTimeout       = 60 * time.Second
	WriteTimeout      = 120 * time.Second
	IdleTimeout       = 120 * time.Second
)

// NewHTTPServer returns an http.Server for h with the timeouts above.
func NewHTTPServer(h http.Handler, tlsCfg *tls.Config) *http.Server {
	return &http.Server{
		Handler:           h,
		TLSConfig:         tlsCfg,
		ReadHeaderTimeout: ReadHeaderTimeout,
		ReadTimeout:       ReadTimeout,
		WriteTimeout:      WriteTimeout,
		IdleTimeout:       IdleTimeout,
	}
}
