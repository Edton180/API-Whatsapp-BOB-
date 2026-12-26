// API WhatsApp BOB - Desenvolvido por Edton Braz.

package calls

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

// Gravação das chamadas de voz (opcional, por instância em /call/settings "record").
//
// O arquivo é um WAV PCM de 16 kHz em estéreo: o canal esquerdo é o contato (o que chega do
// WhatsApp) e o direito é o atendente (o que vai do navegador). Separar as vozes por canal
// permite transcrever cada lado e saber quem falou o quê. O motor entrega os dois sentidos em
// quadros de 60 ms no mesmo ritmo; se um lado atrasar mais de 1 s, o outro segue com silêncio.

var safeName = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// recordingPath é o arquivo da gravação da chamada (nomes limpos: nada de "../").
func recordingPath(dir, inst, callID string) string {
	return filepath.Join(dir, safeName.ReplaceAllString(inst, "_"), safeName.ReplaceAllString(callID, "_")+".wav")
}

type recorder struct {
	mu       sync.Mutex
	f        *os.File
	contact  []int16
	agent    []int16
	samples  int64 // amostras por canal já gravadas
	closed   bool
	writeErr error
}

func newRecorder(path string) (*recorder, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, err
	}
	r := &recorder{f: f}
	if _, err := f.Write(wavHeader(0)); err != nil {
		_ = f.Close()
		return nil, err
	}
	return r, nil
}

// fromContact recebe o áudio que chegou do WhatsApp; fromAgent, o que foi para o WhatsApp.
func (r *recorder) fromContact(frame []float32) { r.add(frame, true) }
func (r *recorder) fromAgent(frame []float32)   { r.add(frame, false) }

func (r *recorder) add(frame []float32, contact bool) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	if contact {
		r.contact = append(r.contact, toInt16(frame)...)
	} else {
		r.agent = append(r.agent, toInt16(frame)...)
	}
	n := min(len(r.contact), len(r.agent))
	// Um lado parou (rede ou microfone): o outro não pode esperar para sempre
	if lag := max(len(r.contact), len(r.agent)) - n; lag > rate {
		n += lag - rate
	}
	r.flush(n)
}

// flush grava n amostras de cada canal, completando com silêncio o lado que não chegou.
func (r *recorder) flush(n int) {
	if n <= 0 || r.writeErr != nil {
		return
	}
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		var c, a int16
		if i < len(r.contact) {
			c = r.contact[i]
		}
		if i < len(r.agent) {
			a = r.agent[i]
		}
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(c))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(a))
	}
	r.contact = r.contact[min(n, len(r.contact)):]
	r.agent = r.agent[min(n, len(r.agent)):]
	if _, err := r.f.Write(buf); err != nil {
		r.writeErr = err
		return
	}
	r.samples += int64(n)
}

// Close grava o que sobrou, acerta o cabeçalho e diz quantos segundos ficaram gravados.
// Gravação vazia é apagada (a chamada não chegou a passar áudio).
func (r *recorder) Close() (seconds int, err error) {
	if r == nil {
		return 0, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return int(r.samples / rate), nil
	}
	r.closed = true
	r.flush(max(len(r.contact), len(r.agent)))
	name := r.f.Name()
	if r.writeErr == nil {
		_, r.writeErr = r.f.WriteAt(wavHeader(r.samples), 0)
	}
	err = errors.Join(r.writeErr, r.f.Close())
	if err != nil || r.samples == 0 {
		_ = os.Remove(name)
		return 0, err
	}
	return int(r.samples / rate), nil
}

// wavHeader monta o cabeçalho de um WAV PCM 16 bits, 16 kHz, estéreo.
func wavHeader(samples int64) []byte {
	const channels, bits = 2, 16
	data := uint32(samples * channels * bits / 8)
	h := make([]byte, 44)
	copy(h[0:], "RIFF")
	binary.LittleEndian.PutUint32(h[4:], 36+data)
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], channels)
	binary.LittleEndian.PutUint32(h[24:], rate)
	binary.LittleEndian.PutUint32(h[28:], rate*channels*bits/8)
	binary.LittleEndian.PutUint16(h[32:], channels*bits/8)
	binary.LittleEndian.PutUint16(h[34:], bits)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], data)
	return h
}
