package driver

import (
	"net"
	"testing"
	"time"
)

func requireTCP(t *testing.T, addr string) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
	if err != nil {
		t.Skipf("skipping registry test: %s unreachable (%v)", addr, err)
	}
	_ = conn.Close()
}

func TestKratosDriver_RegisterGrpcService_Consul(t *testing.T) {
	requireTCP(t, "127.0.0.1:8500")
	target := "consul://127.0.0.1:8500/dtm-service"
	endpoint := "localhost:36790"
	driver := new(kratosDriver)
	if err := driver.RegisterService(target, endpoint); err != nil {
		t.Errorf("register consul fail err :%+v", err)
	}

	time.Sleep(2 * time.Second)
}

func TestKratosDriver_RegisterGrpcService_Etcd(t *testing.T) {
	requireTCP(t, "127.0.0.1:2379")
	target := "etcd://127.0.0.1:2379/dtm-service"
	endpoint := "localhost:36790"
	driver := new(kratosDriver)
	if err := driver.RegisterService(target, endpoint); err != nil {
		t.Errorf("register etcd fail err :%+v", err)
	}

	time.Sleep(2 * time.Second)
}
