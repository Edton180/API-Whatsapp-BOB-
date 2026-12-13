// API WhatsApp BOB - Desenvolvido por Edton Braz.

// Package netguard protege as chamadas que a BOB faz para endereços informados por quem usa a API
// (mídia por URL, webhooks, Chatwoot/Typebot/N8N): ninguém usa o servidor como ponte para os
// metadados da nuvem (169.254.169.254 e similares), que guardam credenciais da máquina. Com
// BLOCK_PRIVATE_URLS=true, também recusa a própria máquina e a rede interna.
//
// A conferência é feita no IP de verdade, na hora de conectar: vale também para redirecionamentos e
// para nomes que trocam de IP (DNS rebinding).
package netguard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"syscall"
	"time"
)

// ErrBlocked é devolvido quando o destino não é permitido.
var ErrBlocked = errors.New("endereço não permitido")

// Sempre recusados: link-local (metadados da AWS, GCP, Azure, Oracle), metadados da Alibaba e da AWS em IPv6.
var always = mustCIDRs("169.254.0.0/16", "fe80::/10", "100.100.100.200/32", "fd00:ec2::254/128", "0.0.0.0/8")

// Recusados só com BLOCK_PRIVATE_URLS=true (na instalação padrão a BOB fala com o Omniflow pela rede interna).
var private = mustCIDRs("127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7", "100.64.0.0/10")

func mustCIDRs(list ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(list))
	for _, c := range list {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}

// BlockPrivate diz se a rede interna também está bloqueada (variável BLOCK_PRIVATE_URLS).
func BlockPrivate() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("BLOCK_PRIVATE_URLS")))
	return v == "1" || v == "true" || v == "sim" || v == "yes"
}

// Allowed confere um IP.
func Allowed(ip net.IP, blockPrivate bool) bool {
	if ip == nil {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsUnspecified() || ip.IsMulticast() {
		return false
	}
	for _, n := range always {
		if n.Contains(ip) {
			return false
		}
	}
	if blockPrivate {
		for _, n := range private {
			if n.Contains(ip) {
				return false
			}
		}
	}
	return true
}

// Dialer devolve um dialer que só conecta em IPs permitidos.
func Dialer(timeout time.Duration) *net.Dialer {
	block := BlockPrivate()
	return &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if !Allowed(net.ParseIP(host), block) {
				return fmt.Errorf("%w: %s", ErrBlocked, host)
			}
			return nil
		},
	}
}

// Client devolve um cliente HTTP protegido, com no máximo 5 redirecionamentos.
func Client(timeout time.Duration) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	d := Dialer(15 * time.Second)
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return d.DialContext(ctx, network, addr)
	}
	tr.Proxy = nil
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("redirecionamentos demais")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return ErrBlocked
			}
			return nil
		},
	}
}
