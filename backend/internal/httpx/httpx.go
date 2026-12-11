// Package httpx has the response helpers that match what the Python
// handlers sent (Starlette Response, PlainTextResponse, JSONResponse).
package httpx

import (
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/PolarisPyra/diana/backend/internal/jsonx"
)

// Raw writes body with status 200 and no Content-Type, like
// starlette.responses.Response(body).
func Raw(w http.ResponseWriter, body []byte) { RawStatus(w, http.StatusOK, body) }

// RawStatus writes body with a status code and no Content-Type.
func RawStatus(w http.ResponseWriter, status int, body []byte) {
	w.Header()["Content-Type"] = nil // stop net/http sniffing one
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// Typed writes body with a media type.
func Typed(w http.ResponseWriter, status int, mediaType string, body []byte) {
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// Text is PlainTextResponse.
func Text(w http.ResponseWriter, status int, s string) {
	Typed(w, status, "text/plain; charset=utf-8", []byte(s))
}

// JSON is JSONResponse / JSONResponseNoASCII (both keep insertion order;
// non-ASCII text is written as UTF-8).
func JSON(w http.ResponseWriter, status int, v any) {
	Typed(w, status, "application/json", jsonx.MustMarshal(v))
}

// Empty is Response() with a status code.
func Empty(w http.ResponseWriter, status int) { RawStatus(w, status, nil) }

// Body reads the whole request body. On an error (including a body over
// MaxBody) it returns no data, so callers that ignore the error see an empty
// request rather than a truncated one.
func Body(r *http.Request) ([]byte, error) {
	defer r.Body.Close()
	var b []byte
	var err error
	if r.ContentLength > 0 && r.ContentLength <= MaxBody {
		// Known length: one allocation instead of io.ReadAll's doubling.
		b = make([]byte, r.ContentLength)
		_, err = io.ReadFull(r.Body, b)
	} else {
		b, err = io.ReadAll(r.Body)
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

// ClientIP is Utils.get_ip_addr: the first X-Forwarded-For entry, else the
// peer address.
func ClientIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		ip = host
	}
	return strings.Split(ip, ", ")[0]
}

// PathInt returns an int path parameter (router converts {x:int}).
func PathInt(r *http.Request, name string) int {
	n, _ := strconv.Atoi(r.PathValue(name))
	return n
}
