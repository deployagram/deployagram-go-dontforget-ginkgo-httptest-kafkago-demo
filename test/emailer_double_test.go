package dontforget_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/dontforget"
)

// emailerDouble is a stand-in for the Emailer. It answers POST /Emailer/email with 204 and keeps each email.
type emailerDouble struct {
	server   *httptest.Server
	mu       sync.Mutex
	received []dontforget.EmailRequest
}

func startEmailerDouble(t ginkgoTB) *emailerDouble {
	t.Helper()
	double := &emailerDouble{}
	double.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var email dontforget.EmailRequest
		if err := json.Unmarshal(body, &email); err == nil && r.URL.Path == dontforget.EmailPath {
			double.mu.Lock()
			double.received = append(double.received, email)
			double.mu.Unlock()
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	return double
}

// URL is the double's address, which the application calls.
func (d *emailerDouble) URL() string {
	return d.server.URL
}

// Received returns the emails received so far.
func (d *emailerDouble) Received() []dontforget.EmailRequest {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]dontforget.EmailRequest(nil), d.received...)
}
