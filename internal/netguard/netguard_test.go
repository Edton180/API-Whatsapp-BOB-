// API WhatsApp BOB - Desenvolvido por Edton Braz.

package netguard

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAllowed(t *testing.T) {
	cases := []struct {
		ip           string
		open, strict bool
	}{
		{"169.254.169.254", false, false},
		{"::ffff:169.254.169.254", false, false},
		{"fd00:ec2::254", false, false},
		{"100.100.100.200", false, false},
		{"0.0.0.0", false, false},
		{"127.0.0.1", true, false},
		{"10.1.2.3", true, false},
		{"172.18.0.5", true, false},
		{"::1", true, false},
		{"8.8.8.8", true, true},
		{"2606:4700::1111", true, true},
	}
	for _, c := range cases {
		ip := net.ParseIP(c.ip)
		if got := Allowed(ip, false); got != c.open {
			t.Errorf("%s (padrão): %v, esperado %v", c.ip, got, c.open)
		}
		if got := Allowed(ip, true); got != c.strict {
			t.Errorf("%s (BLOCK_PRIVATE_URLS): %v, esperado %v", c.ip, got, c.strict)
		}
	}
}

func TestClientBlocksPrivateWhenAsked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()

	t.Setenv("BLOCK_PRIVATE_URLS", "")
	res, err := Client(5 * time.Second).Get(srv.URL)
	if err != nil {
		t.Fatalf("rede interna liberada por padrão: %v", err)
	}
	res.Body.Close()

	t.Setenv("BLOCK_PRIVATE_URLS", "true")
	_, err = Client(5 * time.Second).Get(srv.URL)
	if err == nil || !errors.Is(err, ErrBlocked) {
		t.Fatalf("esperava bloqueio da rede interna, veio %v", err)
	}
}

func TestRedirectToMetadataIsBlocked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
	}))
	defer srv.Close()
	t.Setenv("BLOCK_PRIVATE_URLS", "")
	_, err := Client(5 * time.Second).Get(srv.URL)
	if err == nil || !errors.Is(err, ErrBlocked) {
		t.Fatalf("redirecionamento para os metadados deveria ser recusado, veio %v", err)
	}
}
