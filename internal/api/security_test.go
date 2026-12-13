// API WhatsApp BOB - Desenvolvido por Edton Braz.

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityHeaders(t *testing.T) {
	h := newServer(t)
	r := httptest.NewRequest("GET", "/server/ok", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	for name, want := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "no-referrer"} {
		if got := w.Header().Get(name); got != want {
			t.Errorf("%s = %q, esperado %q", name, got, want)
		}
	}
}

func TestWrongKeysBlockPublicAddress(t *testing.T) {
	h := newServer(t)
	hit := func(remote, key, xff string) int {
		r := httptest.NewRequest("GET", "/instance/all", nil)
		r.RemoteAddr = remote
		r.Header.Set("apikey", key)
		if xff != "" {
			r.Header.Set("X-Forwarded-For", xff)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for i := 0; i < authMaxFails; i++ {
		if c := hit("203.0.113.7:5000", "errada", ""); c != http.StatusUnauthorized {
			t.Fatalf("tentativa %d: %d", i, c)
		}
	}
	// bloqueado, mesmo com a chave certa e mesmo inventando outro IP no cabeçalho
	if c := hit("203.0.113.7:5000", key, ""); c != http.StatusTooManyRequests {
		t.Fatalf("esperava 429, veio %d", c)
	}
	if c := hit("203.0.113.7:5000", key, "198.51.100.1"); c != http.StatusTooManyRequests {
		t.Fatalf("X-Forwarded-For de acesso direto não pode trocar o IP: %d", c)
	}
	// outro endereço segue normal; a rede interna (Omniflow) nunca é bloqueada
	if c := hit("198.51.100.9:5000", key, ""); c != http.StatusOK {
		t.Fatalf("outro IP: %d", c)
	}
	for i := 0; i < authMaxFails+5; i++ {
		hit("172.18.0.3:5000", "errada", "")
	}
	if c := hit("172.18.0.3:5000", key, ""); c != http.StatusOK {
		t.Fatalf("rede interna não deve ser bloqueada: %d", c)
	}
	// atrás do proxy interno vale o IP real informado por ele
	for i := 0; i < authMaxFails; i++ {
		hit("172.18.0.2:5000", "errada", "192.0.2.50")
	}
	if c := hit("172.18.0.2:5000", key, "192.0.2.50"); c != http.StatusTooManyRequests {
		t.Fatalf("IP real atrás do proxy deveria estar bloqueado: %d", c)
	}
	if c := hit("172.18.0.2:5000", key, "192.0.2.51"); c != http.StatusOK {
		t.Fatalf("outro visitante atrás do proxy: %d", c)
	}
}
