package endpoint

import (
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TwiN/gatus/v5/client"
)

func TestEndpoint_HTTPMultiReusesOneConnection(t *testing.T) {
	client.InjectHTTPClient(nil)
	var conns int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	srv.Config.ConnState = func(c net.Conn, s http.ConnState) {
		if s == http.StateNew {
			atomic.AddInt32(&conns, 1)
		}
	}
	srv.StartTLS()
	defer srv.Close()
	e := Endpoint{Name: "x", URL: srv.URL, Method: "HEAD", Conditions: []Condition{"[STATUS] == 200"}, ClientConfig: &client.Config{Insecure: true, Timeout: 5 * time.Second, Count: 5}}
	if err := e.ValidateAndSetDefaults(); err != nil {
		t.Fatal(err)
	}
	e.ClientConfig.Count = 5
	r := e.EvaluateHealth()
	t.Logf("conns=%d success=%v status=%d avg=%v min=%v max=%v loss=%v errs=%v", conns, r.Success, r.HTTPStatus, r.Duration, r.MinDuration, r.MaxDuration, *r.PacketLoss, r.Errors)
	if conns != 1 || !r.Success || *r.PacketLoss != 0 {
		t.Fatal("bad")
	}
}

