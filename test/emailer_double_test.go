package dontforget_test

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/dontforget"
	"github.com/onsi/ginkgo/v2"
)

// emailerDouble is a stand-in for the Emailer. It answers POST /Emailer/email with 204 and keeps each email.
// It listens on every interface, so the Proxy, which runs in Docker, can reach it through host.docker.internal.
type emailerDouble struct {
	server   *httptest.Server
	port     int
	mu       sync.Mutex
	received []dontforget.EmailRequest
}

func startEmailerDouble(t ginkgoTB) *emailerDouble {
	t.Helper()
	double := &emailerDouble{}
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	double.port = listener.Addr().(*net.TCPAddr).Port
	double.server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var email dontforget.EmailRequest
		if err := json.Unmarshal(body, &email); err == nil && r.URL.Path == dontforget.EmailPath {
			double.mu.Lock()
			double.received = append(double.received, email)
			double.mu.Unlock()
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	double.server.Listener.Close()
	double.server.Listener = listener
	double.server.Start()
	ginkgo.DeferCleanup(double.stop)
	return double
}

// Port is the double's port on this machine.
func (d *emailerDouble) Port() int {
	return d.port
}

// Received returns the emails received so far.
func (d *emailerDouble) Received() []dontforget.EmailRequest {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]dontforget.EmailRequest(nil), d.received...)
}

func (d *emailerDouble) stop() {
	d.server.Close()
}
