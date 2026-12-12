// Package sound, oyunun bütün seslerini ve müziğini kodla üretir: hiçbir
// ses dosyası yoktur. Sentez (bu dosya) saf fonksiyonlardır ve ses kartı
// olmadan test edilebilir; çalma işini bank.go yapar.
package sound

import (
	"math"
	"math/rand/v2"
)

// SampleRate, üretilen seslerin örnekleme hızı (saniyedeki örnek).
const SampleRate = 44100

// buffer, tek kanallı (mono) ses örnekleri, -1..1 arası.
type buffer []float32

func newBuffer(seconds float64) buffer {
	return make(buffer, int(seconds*SampleRate))
}

// sec, i. örneğin zamanı (saniye).
func sec(i int) float64 { return float64(i) / SampleRate }

// --- Dalga biçimleri (faz 0..1) -------------------------------------------

func sine(phase float64) float64 { return math.Sin(2 * math.Pi * phase) }

// square, duty oranlı kare dalga (0.5 = klasik, 0.125 = ince "çiptün").
func square(phase, duty float64) float64 {
	if phase-math.Floor(phase) < duty {
		return 1
	}
	return -1
}

func saw(phase float64) float64 { return 2*(phase-math.Floor(phase)) - 1 }

func triangle(phase float64) float64 {
	p := phase - math.Floor(phase)
	return 4*math.Abs(p-0.5) - 1
}

// osc, frekansı zamanla değişen bir osilatör: fazı biriktirir, böylece
// frekans kayarken dalgada kırılma (tık sesi) olmaz.
type osc struct{ phase float64 }

func (o *osc) step(freq float64) float64 {
	o.phase += freq / SampleRate
	return o.phase
}

// lowpass, tek kutuplu alçak geçiren süzgeç: gürültüyü "boğuklaştırır".
type lowpass struct{ y float64 }

func (l *lowpass) step(x, cutoff float64) float64 {
	a := 1 - math.Exp(-2*math.Pi*cutoff/SampleRate)
	l.y += a * (x - l.y)
	return l.y
}

// --- Zarflar ------------------------------------------------------------

// decay, t anında üstel sönüm: t=0'da 1, her "half" saniyede yarıya iner.
func decay(t, half float64) float64 { return math.Exp(-t * math.Ln2 / half) }

// fadeEdges, sesin başına ve sonuna kısa bir yumuşatma uygular; ani
// başlayıp biten dalga hoparlörde "tık" diye duyulur.
func (b buffer) fadeEdges(seconds float64) buffer {
	n := min(int(seconds*SampleRate), len(b)/2)
	for i := range n {
		g := float32(i) / float32(n)
		b[i] *= g
		b[len(b)-1-i] *= g
	}
	return b
}

// gain, bütün örnekleri g ile çarpar.
func (b buffer) gain(g float64) buffer {
	for i := range b {
		b[i] *= float32(g)
	}
	return b
}

// mixAt, src'yi b'nin at. saniyesinden itibaren üstüne ekler.
func (b buffer) mixAt(src buffer, at float64) buffer {
	start := int(at * SampleRate)
	for i, v := range src {
		if j := start + i; j >= 0 && j < len(b) {
			b[j] += v
		}
	}
	return b
}

// clip, taşan örnekleri yumuşakça -1..1 aralığına sıkıştırır.
func (b buffer) clip() buffer {
	for i, v := range b {
		b[i] = float32(math.Tanh(float64(v)))
	}
	return b
}

// midiFreq, MIDI nota numarasının frekansı (69 = La4 = 440 Hz).
func midiFreq(n int) float64 { return 440 * math.Pow(2, float64(n-69)/12) }

// tone, sabit frekanslı, üstel sönen basit bir nota.
func tone(freq, seconds, half float64, wave func(float64) float64) buffer {
	b := newBuffer(seconds)
	var o osc
	for i := range b {
		b[i] = float32(wave(o.step(freq)) * decay(sec(i), half))
	}
	return b.fadeEdges(0.003)
}

// sweep, frekansı from'dan to'ya üstel kayan bir ses (pew, düşüş...).
func sweep(from, to, seconds, half float64, wave func(float64) float64) buffer {
	b := newBuffer(seconds)
	var o osc
	for i := range b {
		t := sec(i) / seconds
		f := from * math.Pow(to/from, t)
		b[i] = float32(wave(o.step(f)) * decay(sec(i), half))
	}
	return b.fadeEdges(0.003)
}

// noise, alçak geçiren süzgeçten geçmiş, sönen beyaz gürültü (patlama,
// fısıltı, darbe). cutoff saniye boyunca from'dan to'ya kayar.
func noise(seed uint64, seconds, half, from, to float64) buffer {
	r := rand.New(rand.NewPCG(seed, seed*31+7))
	b := newBuffer(seconds)
	var lp lowpass
	for i := range b {
		t := sec(i) / seconds
		cut := from + (to-from)*t
		b[i] = float32(lp.step(r.Float64()*2-1, cut) * decay(sec(i), half))
	}
	return b.fadeEdges(0.002)
}
