// API WhatsApp BOB - Desenvolvido por Edton Braz.

package calls

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/edton180/api-whatsapp-bob/internal/store"
)

func TestRecorderWritesStereoWav(t *testing.T) {
	path := recordingPath(t.TempDir(), "inst/../x", "ABC:1")
	if filepath.Base(path) != "ABC_1.wav" || filepath.Base(filepath.Dir(path)) != "inst____x" {
		t.Fatalf("nome inseguro: %s", path)
	}
	r, err := newRecorder(path)
	if err != nil {
		t.Fatal(err)
	}
	frame := func(v float32) []float32 {
		f := make([]float32, 960) // 60 ms
		for i := range f {
			f[i] = v
		}
		return f
	}
	for i := 0; i < 5; i++ {
		r.fromContact(frame(0.5))
		r.fromAgent(frame(-0.25))
	}
	// O atendente parou de mandar áudio por 2 s: o contato segue gravado com silêncio no outro canal
	for i := 0; i < 34; i++ {
		r.fromContact(frame(0.5))
	}
	secs, err := r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if secs != 2 {
		t.Fatalf("segundos = %d", secs)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	samples := (39 * 960)
	if len(b) != 44+samples*4 || string(b[0:4]) != "RIFF" || string(b[8:16]) != "WAVEfmt " {
		t.Fatalf("WAV inválido: %d bytes", len(b))
	}
	if ch := binary.LittleEndian.Uint16(b[22:]); ch != 2 {
		t.Fatalf("canais = %d", ch)
	}
	if got := binary.LittleEndian.Uint32(b[40:]); int(got) != samples*4 {
		t.Fatalf("tamanho de dados = %d", got)
	}
	left, right := int16(binary.LittleEndian.Uint16(b[44:])), int16(binary.LittleEndian.Uint16(b[46:]))
	if left <= 0 || right >= 0 {
		t.Fatalf("canais trocados: contato %d, atendente %d", left, right)
	}
	last := b[len(b)-4:]
	if int16(binary.LittleEndian.Uint16(last[2:])) != 0 {
		t.Fatal("o canal do atendente deveria terminar em silêncio")
	}
}

func TestRecorderEmptyIsRemoved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b.wav")
	r, err := newRecorder(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("gravação vazia deveria ser apagada")
	}
	var nilRec *recorder
	nilRec.fromContact([]float32{1}) // sem gravação ligada: não faz nada
}

func TestRecordingFileAndJSON(t *testing.T) {
	m := &Manager{RecordDir: t.TempDir()}
	if _, ok := m.RecordingFile("i1", "C1"); ok {
		t.Fatal("sem arquivo")
	}
	p := recordingPath(m.RecordDir, "i1", "C1")
	_ = os.MkdirAll(filepath.Dir(p), 0o750)
	if err := os.WriteFile(p, wavHeader(0), 0o640); err != nil {
		t.Fatal(err)
	}
	if got, ok := m.RecordingFile("i1", "C1"); !ok || got != p {
		t.Fatalf("arquivo: %s %v", got, ok)
	}
	var none *Manager
	if _, ok := none.RecordingFile("i1", "C1"); ok {
		t.Fatal("sem gerenciador não há gravação")
	}
	out := CallJSON(&store.Call{CallID: "C 1", RemoteJid: "5511@s.whatsapp.net", Recorded: true})
	if out["recorded"] != true || out["recordingUrl"] != "/call/recording/C%201" {
		t.Fatalf("json: %v", out)
	}
	if out := CallJSON(&store.Call{CallID: "C2"}); out["recordingUrl"] != nil {
		t.Fatalf("sem gravação não tem endereço: %v", out)
	}
}
