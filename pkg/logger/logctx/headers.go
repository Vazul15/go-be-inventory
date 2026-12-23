package logctx

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
)

const (
	CorrelationIDHeaderName = "X-Correlation-ID"
	RequestIDHeaderName     = "X-Request-ID"
)

func SanitizeHeaderID(raw string) (string, bool) {
	id := strings.Trim(raw, " ")
	if len(id) == 0 || len(id) > 128 {
		return "", false
	}
	for _, char := range id {
		if char < 0x21 || char > 0x7e {
			return "", false
		}
	}
	return id, true
}

// ExtendHeaders propagates correlation and assigns a fresh outbound request ID.
func ExtendHeaders(ctx context.Context, header http.Header) {
	if header == nil {
		return
	}
	if id, present := GetCorrelationID(ctx); present {
		if safe, valid := SanitizeHeaderID(id); valid {
			header.Set(CorrelationIDHeaderName, safe)
		}
	}
	header.Set(RequestIDHeaderName, NewID())
}

// NewID returns a fresh UUID v4 for HTTP correlation or request metadata.
func NewID() string {
	var id [16]byte
	rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
}
