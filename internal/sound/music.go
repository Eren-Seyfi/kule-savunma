package sound

import (
	"math"
	"math/rand/v2"
)

// Şarkı: La minör, 16 ölçülük bir döngü (her akor 2 ölçü). Dört ses
// katmanı var: bas, arpej, ana ezgi ve davul. Bütün notalar aşağıdaki
// tablolarda; değiştirmek için sadece onlara dokunmak yeter.
const (
	musicBPM  = 112
	beatSec   = 60.0 / musicBPM
	eighthSec = beatSec / 2
	barBeats  = 4
)

// chords: her 2 ölçünün akoru (kök + üçlü + beşli, MIDI).
// Am - F - C - G - Am - F - G - E (son akor La'ya geri çeker).
var chords = [][3]int{
	{57, 60, 64}, {53, 57, 60}, {48, 52, 55}, {55, 59, 62},
	{57, 60, 64}, {53, 57, 60}, {55, 59, 62}, {52, 56, 59},
}

// lead: ana ezgi; uzunluk sekizlik nota cinsinden (8 = bir ölçü).
// n = -1 sus demektir. Her satır iki ölçü (bir akor) sürer.
var lead = []note{
	{69, 2}, {72, 2}, {76, 2}, {74, 1}, {72, 1}, {71, 2}, {72, 2}, {69, 4}, // Am
	{69, 2}, {72, 2}, {77, 2}, {76, 1}, {74, 1}, {72, 2}, {74, 2}, {72, 4}, // F
	{67, 2}, {72, 2}, {76, 2}, {79, 2}, {77, 1}, {76, 1}, {74, 2}, {76, 4}, // C
	{74, 2}, {71, 2}, {67, 2}, {71, 2}, {74, 2}, {76, 1}, {74, 1}, {71, 4}, // G
	{76, 2}, {81, 2}, {79, 2}, {76, 2}, {74, 2}, {76, 2}, {72, 4}, // Am
	{72, 2}, {77, 2}, {76, 2}, {72, 2}, {69, 2}, {72, 2}, {77, 4}, // F
	{79, 2}, {77, 2}, {76, 2}, {74, 2}, {71, 2}, {74, 2}, {79, 4}, // G
	{68, 2}, {71, 2}, {76, 2}, {80, 2}, {76, 4}, {-1, 4}, // E
}

// LoopSeconds, şarkının bir döngüsünün süresi.
func LoopSeconds() float64 { return float64(len(chords)*2*barBeats) * beatSec }

// Song, şarkının bir döngüsünü stereo olarak üretir (sol, sağ). Sonu
// başına kusursuz eklenir: hiçbir nota döngü sınırından taşmaz.
func Song() (left, right buffer) {
	n := int(LoopSeconds() * SampleRate)
	left, right = make(buffer, n), make(buffer, n)

	// Katmanlar farklı yönlerden gelir: bas ve davul ortada, arpej
	// solda, ezgi hafif sağda. Bu küçük fark sesi "geniş" yapar.
	add := func(b buffer, at, pan float64) {
		l, r := float32(1-max(0, pan)), float32(1+min(0, pan))
		start := int(at * SampleRate)
		for i, v := range b {
			j := (start + i) % n // döngü sonunu aşan kuyruk başa sarar
			left[j] += v * l
			right[j] += v * r
		}
	}

	bar := 0.0
	for _, c := range chords {
		for b := range 2 * barBeats * 2 { // 2 ölçü, sekizlikler
			at := bar + float64(b)*eighthSec
			// Bas: kök, her dördüncü sekizlikte beşliye sıçrar.
			root := c[0] - 12
			if b%4 == 3 {
				root = c[2] - 12
			}
			add(pluck(midiFreq(root), eighthSec*0.9, triangle, 0.15).gain(0.5), at, 0)
			// Arpej: akor notaları yukarı aşağı, onaltılık değil sekizlik
			// (sakin bir arka plan), ince kare dalga.
			arp := c[[]int{0, 1, 2, 1}[b%4]] + 12
			add(pluck(midiFreq(arp), eighthSec*0.8, func(p float64) float64 { return square(p, 0.125) }, 0.06).gain(0.12), at, 0.5)
		}
		bar += 2 * barBeats * beatSec
	}

	at := 0.0
	for _, nt := range lead {
		d := float64(nt.len) * eighthSec
		if nt.n >= 0 {
			add(leadNote(midiFreq(nt.n), d).gain(0.2), at, -0.25)
		}
		at += d
	}

	addDrums(add, n)
	return left.clip(), right.clip()
}

// pluck, çabuk sönen bir nota (bas, arpej).
func pluck(freq, seconds float64, wave func(float64) float64, half float64) buffer {
	b := newBuffer(seconds)
	var o osc
	for i := range b {
		b[i] = float32(wave(o.step(freq)) * decay(sec(i), half))
	}
	return b.fadeEdges(0.004)
}

// leadNote, ezgi notası: hafif vibratolu kare dalga, nota boyunca
// tutulup sonunda kısa bir sönümle biter.
func leadNote(freq, seconds float64) buffer {
	b := newBuffer(seconds)
	var o osc
	for i := range b {
		t := sec(i)
		vib := 1 + 0.004*math.Sin(2*math.Pi*5.5*t)*math.Min(1, t/0.15)
		env := 0.7 + 0.3*decay(t, 0.08) // vuruşta biraz parlak, sonra tutulur
		b[i] = float32(square(o.step(freq*vib), 0.5) * env)
	}
	// Kare dalga sert; alçak geçiren süzgeçle yumuşatılır.
	var lp lowpass
	for i := range b {
		b[i] = float32(lp.step(float64(b[i]), 2600))
	}
	return b.fadeEdges(0.012)
}

// addDrums: 1. ve 3. vuruşta davul, 2. ve 4.'de trampet, her sekizlikte zil.
func addDrums(add func(b buffer, at, pan float64), n int) {
	kick := sweep(120, 45, 0.18, 0.06, sine).gain(0.55)
	snare := noise(21, 0.15, 0.04, 5000, 1500).normalize(0.25)
	hat := noise(22, 0.04, 0.008, 12000, 9000).normalize(0.08)
	r := rand.New(rand.NewPCG(23, 23))

	eighths := int(float64(n) / SampleRate / eighthSec)
	for e := range eighths {
		at := float64(e) * eighthSec
		switch e % 8 {
		case 0, 4:
			add(kick, at, 0)
		case 2, 6:
			add(snare, at, 0)
		}
		// Zil hafifçe insan eli gibi değişsin: aynı ses tekrar tekrar
		// makine gibi duyulmasın.
		add(hat.clone().gain(0.7+0.3*r.Float64()), at, 0.3)
	}
}

func (b buffer) clone() buffer { return append(buffer(nil), b...) }
