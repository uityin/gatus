package client

import (
	"net"
	"testing"
	"time"
)

func TestCanCreateNetworkConnectionMulti(t *testing.T) {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	cfg := &Config{Timeout: time.Second, Count: 4}
	st := CanCreateNetworkConnectionMulti("tcp", l.Addr().String(), "", cfg)
	ok, loss := st.Connected, st.PacketLoss
	if !ok || loss != 0 || st.Min > st.Max || st.Avg < st.Min {
		t.Fatalf("expected ok/0 got %v/%v", ok, loss)
	}
	st = CanCreateNetworkConnectionMulti("tcp", "127.0.0.1:1", "", cfg)
	ok, loss = st.Connected, st.PacketLoss
	if ok || loss != 100 {
		t.Fatalf("expected fail/100 got %v/%v", ok, loss)
	}
}
