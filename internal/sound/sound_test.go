package sound

import (
	"math"
	"testing"
)

// Her efekt üretilmeli, duyulabilir olmalı ve hoparlörü patlatmamalı:
// örnekler -1..1 arasında, NaN/sonsuz yok, en fazla birkaç saniye.
func TestEveryEffectIsAudibleAndSafe(t *testing.T) {
	for id := range idCount {
		b := generate(id)
		if len(b) == 0 {
			t.Errorf("efekt %d: ses yok", id)
			continue
		}
		if d := float64(len(b)) / SampleRate; d > 3 {
			t.Errorf("efekt %d: %.1f sn, kısa olmalı (en uzunu zafer/yenilgi ezgisi)", id, d)
		}
		peak := checkSamples(t, b)
		if peak < 0.05 || peak > 0.8 {
			t.Errorf("efekt %d: tepe düzeyi %.2f, 0.05..0.8 arası olmalı", id, peak)
		}
		// Baştaki ve sondaki örnek sıfıra yakın: tık sesi olmasın.
		if math.Abs(float64(b[0])) > 0.01 || math.Abs(float64(b[len(b)-1])) > 0.01 {
			t.Errorf("efekt %d: ani başlıyor/bitiyor (tık sesi)", id)
		}
	}
}

func TestSongLoopsCleanly(t *testing.T) {
	total := 0
	for _, n := range lead {
		total += n.len
	}
	if want := len(chords) * 2 * 8; total != want {
		t.Fatalf("ezgi %d sekizlik, akorlar %d sekizlik: döngü kayar", total, want)
	}
	l, r := Song()
	if len(l) != len(r) || len(l) != int(LoopSeconds()*SampleRate) {
		t.Fatalf("kanal uzunlukları %d/%d, beklenen %d", len(l), len(r), int(LoopSeconds()*SampleRate))
	}
	if checkSamples(t, l) < 0.2 || checkSamples(t, r) < 0.2 {
		t.Error("şarkı çok sessiz")
	}
}

func TestNilBankIsSilent(t *testing.T) {
	var b *Bank
	b.Play(ShotArrow) // panik olmamalı
	b.Update()
	b.SetVolumes(1, 1, 1)
	b.PlayMusic()
	(&Bank{}).Play(ShotArrow)
}

func checkSamples(t *testing.T, b buffer) float64 {
	t.Helper()
	peak := 0.0
	for i, v := range b {
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > 1 {
			t.Fatalf("örnek %d geçersiz: %v", i, v)
		}
		peak = max(peak, math.Abs(f))
	}
	return peak
}
