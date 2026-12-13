// API WhatsApp BOB - Desenvolvido por Edton Braz.

package api

import (
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Proxies cujo cabeçalho X-Forwarded-For vale como IP do cliente: a própria máquina e a rede interna
// (Docker, Caddy, Nginx). Quem acessa direto não forja o IP para escapar da trava de chaves erradas.
var trustedProxies = []string{"127.0.0.1", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}

// maxBody limita o corpo de cada requisição (mídia em base64 de até 100 MB cabe com folga).
const maxBody = 160 << 20

// securityHeaders acrescenta os cabeçalhos de segurança e limita o tamanho do corpo.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-site")
		if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		if c.Request.Body != nil && c.Request.ContentLength != 0 {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
		}
		c.Next()
	}
}

// authGuard conta as chaves erradas por IP: depois de authMaxFails erros em authWindow, o IP fica
// bloqueado até a janela passar (adivinhar a chave global ou o token de uma instância fica inviável).
type authGuard struct {
	mu    sync.Mutex
	fails map[string]*authFails
	now   func() time.Time
}

type authFails struct {
	count int
	since time.Time
}

const (
	authMaxFails = 20
	authWindow   = 10 * time.Minute
)

var errTooManyFails = errors.New("muitas chaves inválidas deste endereço; tente de novo em alguns minutos")

func newAuthGuard() *authGuard {
	return &authGuard{fails: map[string]*authFails{}, now: time.Now}
}

func (g *authGuard) blocked(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	f := g.fails[ip]
	if f == nil {
		return false
	}
	if g.now().Sub(f.since) > authWindow {
		delete(g.fails, ip)
		return false
	}
	return f.count >= authMaxFails
}

func (g *authGuard) fail(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	f := g.fails[ip]
	if f == nil || now.Sub(f.since) > authWindow {
		f = &authFails{since: now}
		g.fails[ip] = f
	}
	f.count++
	// limpeza simples para a memória não crescer com muitos endereços
	if len(g.fails) > 10000 {
		for k, v := range g.fails {
			if now.Sub(v.since) > authWindow {
				delete(g.fails, k)
			}
		}
	}
}

// middleware recusa o IP bloqueado e conta as respostas 401 (chave errada) de quem passou.
// A rede interna (o Omniflow e o proxy na mesma máquina) nunca é bloqueada: um token antigo que o
// sistema ainda usa não pode derrubar todas as instâncias. AUTH_GUARD=false desliga a trava.
func (g *authGuard) middleware() gin.HandlerFunc {
	off := strings.EqualFold(strings.TrimSpace(os.Getenv("AUTH_GUARD")), "false")
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if off || internalIP(ip) {
			c.Next()
			return
		}
		if g.blocked(ip) {
			fail(c, http.StatusTooManyRequests, errTooManyFails)
			return
		}
		c.Next()
		if c.Writer.Status() == http.StatusUnauthorized {
			g.fail(ip)
		}
	}
}

func internalIP(ip string) bool {
	p := net.ParseIP(ip)
	return p != nil && (p.IsLoopback() || p.IsPrivate())
}
