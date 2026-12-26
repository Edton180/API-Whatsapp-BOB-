// API WhatsApp BOB - Desenvolvido por Edton Braz.

package calls

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/purpshell/meowcaller"

	"github.com/edton180/api-whatsapp-bob/internal/media"
)

// Menu de voz (URA): a BOB atende a chamada recebida e toca um áudio para o contato enquanto
// nenhum atendente atende (saudação, "aguarde", "não podemos atender agora"). O WhatsApp não
// tem teclas nas chamadas: quem decide o que tocar e quando desligar é o sistema que usa a BOB
// (rota /call/play). Quando um atendente atende, o áudio para e a conversa segue normal.

// ErrAnswered é devolvido quando a chamada já está com um atendente: o áudio não pode tapar a conversa.
var ErrAnswered = errors.New("a chamada já foi atendida por um atendente")

// maxMenuWait desliga a chamada atendida pelo menu de voz que ficou sem atendente (o sistema
// que manda os áudios caiu e ninguém mandou desligar).
const maxMenuWait = 10 * time.Minute

// openPrompt decodifica o áudio (WAV, MP3, Ogg/Opus ou, com ffmpeg, qualquer formato) em
// quadros de 16 kHz para o motor de chamadas.
func openPrompt(ctx context.Context, data []byte) (meowcaller.AudioSource, error) {
	open := map[string]func(string) (meowcaller.AudioSource, error){
		"audio/wav": meowcaller.WAVFile, "audio/x-wav": meowcaller.WAVFile, "audio/wave": meowcaller.WAVFile,
		"audio/mpeg": meowcaller.MP3File, "audio/ogg": meowcaller.OpusFile,
	}[media.Detect(data)]
	if open == nil || media.Detect(data) == "audio/ogg" && media.HasFFmpeg() {
		// Ogg pode ser Vorbis: com ffmpeg tudo vira Ogg/Opus, que o motor lê
		if !media.HasFFmpeg() {
			return nil, errors.New("formato de áudio não suportado sem ffmpeg: use WAV (16 bits), MP3 ou Ogg/Opus")
		}
		ogg, _, err := media.VoiceNote(ctx, data)
		if err != nil {
			return nil, fmt.Errorf("não consegui converter o áudio: %w", err)
		}
		data, open = ogg, meowcaller.OpusFile
	}
	f, err := os.CreateTemp("", "bob-ura-*")
	if err != nil {
		return nil, err
	}
	path := f.Name()
	// O decodificador lê o arquivo aos poucos; apagar o nome não fecha o que já está aberto
	defer os.Remove(path)
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	src, err := open(path)
	if err != nil {
		return nil, fmt.Errorf("áudio inválido: %w", err)
	}
	return src, nil
}

// setPrompt troca o áudio que toca para o contato. done roda quando o áudio acaba (não roda se
// for trocado ou parado antes).
func (l *liveSource) setPrompt(src meowcaller.AudioSource, done func()) {
	l.mu.Lock()
	old := l.prompt
	l.prompt, l.promptDone = src, done
	l.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
}

func (l *liveSource) stopPrompt() { l.setPrompt(nil, nil) }

// nextPrompt lê o próximo quadro do áudio do menu (com l.mu travado). false: não há áudio tocando.
func (l *liveSource) nextPrompt(frame []float32) bool {
	if l.prompt == nil {
		return false
	}
	f, err := l.prompt.ReadFrame()
	if err == nil {
		copy(frame, f)
		return true
	}
	_ = l.prompt.Close()
	done := l.promptDone
	l.prompt, l.promptDone = nil, nil
	if done != nil {
		go done()
	}
	if !errors.Is(err, io.EOF) {
		return false
	}
	return true // último quadro: silêncio
}

// Play toca um áudio para o contato. A chamada recebida que ainda está tocando é atendida pela
// BOB (sem atendente: continua livre para o primeiro que atender). hangup desliga quando o
// áudio acaba (mensagem de "não podemos atender agora").
func (m *Manager) Play(ctx context.Context, inst, callID string, audio []byte, hangup bool) (map[string]any, error) {
	lc, err := m.get(inst, callID)
	if err != nil {
		return nil, err
	}
	lc.mu.Lock()
	busy := lc.connected
	lc.mu.Unlock()
	if busy {
		return nil, ErrAnswered
	}
	src, err := openPrompt(ctx, audio)
	if err != nil {
		return nil, err
	}
	lc.mu.Lock()
	first := !lc.menu && !lc.fromMe
	lc.menu = true
	lc.mu.Unlock()
	if first {
		if err := lc.call.Answer(); err != nil {
			_ = src.Close()
			lc.mu.Lock()
			lc.menu = false
			lc.mu.Unlock()
			return nil, fmt.Errorf("o WhatsApp não aceitou atender: %w", err)
		}
		lc.sess.Logf("INFO", "chamada %s atendida pelo menu de voz", lc.id)
		time.AfterFunc(maxMenuWait, func() {
			lc.mu.Lock()
			waiting := !lc.connected && !lc.ended
			lc.mu.Unlock()
			if waiting {
				lc.sess.Logf("INFO", "chamada %s sem atendente no menu de voz: desligando", lc.id)
				_ = lc.call.Hangup()
			}
		})
	}
	var done func()
	if hangup {
		done = func() {
			lc.mu.Lock()
			still := !lc.connected
			lc.mu.Unlock()
			if still {
				_ = lc.call.Hangup()
			}
		}
	}
	lc.src.setPrompt(src, done)
	lc.emitMedia(map[string]any{"menu": true})
	rec, err := m.Repo.CallByID(inst, lc.id)
	if err != nil {
		return nil, err
	}
	return callJSON(rec, lc), nil
}
