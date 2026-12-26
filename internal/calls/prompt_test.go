// API WhatsApp BOB - Desenvolvido por Edton Braz.

package calls

import (
	"context"
	"testing"
	"time"
)

// tone gera um WAV mono de 16 kHz com ms milissegundos de som.
func wavTone(ms int) []byte {
	n := 16 * ms
	pcm := make([]byte, n*2)
	for i := 0; i < n; i++ {
		v := int16(8000)
		if i%20 < 10 {
			v = -8000
		}
		pcm[i*2], pcm[i*2+1] = byte(v), byte(uint16(v)>>8)
	}
	h := wavHeader(int64(n)) // estéreo: ajusta para mono
	h[22], h[32] = 1, 2
	h[28], h[29], h[30], h[31] = 0x00, 0x7d, 0x00, 0x00 // 32000 bytes/s
	h[40], h[41], h[42], h[43] = byte(len(pcm)), byte(len(pcm)>>8), byte(len(pcm)>>16), byte(len(pcm)>>24)
	sz := 36 + len(pcm)
	h[4], h[5], h[6], h[7] = byte(sz), byte(sz>>8), byte(sz>>16), byte(sz>>24)
	return append(h, pcm...)
}

func TestPromptPlaysThenStops(t *testing.T) {
	src, err := openPrompt(context.Background(), wavTone(150))
	if err != nil {
		t.Fatal(err)
	}
	l := &liveSource{}
	l.push(make([]float32, 960)) // áudio do navegador não toca por cima do menu
	done := make(chan struct{})
	l.setPrompt(src, func() { close(done) })
	loud := 0
	for i := 0; i < 6; i++ {
		f, _ := l.ReadFrame()
		for _, v := range f {
			if v > 0.1 || v < -0.1 {
				loud++
				break
			}
		}
	}
	if loud < 2 {
		t.Fatalf("o menu deveria ter tocado: %d quadros com som", loud)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("o fim do áudio deveria avisar")
	}
	if l.prompt != nil {
		t.Fatal("áudio terminado continua preso")
	}

	// Trocar ou parar não chama o aviso do áudio anterior
	src, _ = openPrompt(context.Background(), wavTone(500))
	called := false
	l.setPrompt(src, func() { called = true })
	l.stopPrompt()
	if f, _ := l.ReadFrame(); f[0] != 0 || called {
		t.Fatal("parar deveria silenciar sem avisar")
	}
}

func TestPromptRejectsGarbage(t *testing.T) {
	if _, err := openPrompt(context.Background(), []byte("isto não é áudio")); err == nil {
		t.Fatal("deveria recusar")
	}
}
