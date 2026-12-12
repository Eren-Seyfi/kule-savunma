package sound

import (
	"math"
	"math/rand/v2"
)

// ID, bir ses efekti.
type ID int

const (
	// Kule atışları (her kule türünün kendi sesi var).
	ShotArrow ID = iota
	ShotCannon
	ShotTesla
	ShotMage
	ShotMissile
	ShotShock
	ShotPoison
	ShotBallista
	ShotIce
	ShotSniper
	ShotBomber

	Explosion // alan hasarlı merminin patlaması
	EnemyDie
	BossDie
	BossRoar
	LifeLost
	Heal
	Build     // inşaat başladı (çekiç)
	BuildDone // inşaat/yükseltme bitti
	Sell
	Coins // toplanan altın
	WaveStart
	WaveClear
	Victory
	GameOver
	Click // arayüz düğmesi

	idCount // her zaman en sonda kalmalı
)

// normalize, en yüksek örneği peak olacak şekilde ölçekler: süzgeçli
// gürültü ile saf ton farklı yüksekliklerde çıkar, böylece efektlerin
// ses düzeyini tek sayıyla (peak) ayarlarız.
func (b buffer) normalize(peak float64) buffer {
	var m float32
	for _, v := range b {
		m = max(m, abs32(v))
	}
	if m == 0 {
		return b
	}
	return b.gain(peak / float64(m))
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// generate, efektin sesini üretir. Her efekt birkaç basit parçanın
// (ton, kayma, gürültü) karışımıdır.
func generate(id ID) buffer {
	switch id {
	case ShotArrow: // yay teli: kısa tıkırtı + aşağı kayan ince ton
		b := sweep(1400, 500, 0.09, 0.03, func(p float64) float64 { return square(p, 0.25) })
		return b.mixAt(noise(1, 0.03, 0.008, 6000, 2000).gain(0.6), 0).normalize(0.35)
	case ShotCannon: // mancınık: tok bir gümleme
		b := sweep(140, 45, 0.35, 0.1, sine)
		return b.mixAt(noise(2, 0.3, 0.08, 900, 150), 0).normalize(0.6)
	case ShotTesla: // elektrik çatırtısı: titreyen testere dalgası + gürültü
		b := newBuffer(0.16)
		r := rand.New(rand.NewPCG(3, 3))
		var o osc
		f := 1200.0
		for i := range b {
			if i%200 == 0 {
				f = 900 + r.Float64()*1500
			}
			b[i] = float32(saw(o.step(f)) * decay(sec(i), 0.05))
		}
		return b.mixAt(noise(4, 0.16, 0.05, 8000, 3000), 0).fadeEdges(0.003).normalize(0.35)
	case ShotMage: // büyü: titreşen iki sinüs, çan gibi
		b := newBuffer(0.3)
		var o1, o2 osc
		for i := range b {
			v := 1 + 0.01*math.Sin(2*math.Pi*7*sec(i))
			b[i] = float32((sine(o1.step(880*v)) + 0.5*sine(o2.step(1320*v))) * decay(sec(i), 0.08))
		}
		return b.fadeEdges(0.003).normalize(0.3)
	case ShotMissile: // füze: yükselen fısıltı
		return noise(5, 0.3, 0.15, 400, 5000).normalize(0.35)
	case ShotShock: // şok dalgası: dalgalanan alçak ton
		b := newBuffer(0.35)
		var o osc
		for i := range b {
			f := 180 - 100*sec(i)/0.35 + 25*math.Sin(2*math.Pi*18*sec(i))
			b[i] = float32(sine(o.step(f)) * decay(sec(i), 0.12))
		}
		return b.fadeEdges(0.003).normalize(0.45)
	case ShotPoison: // zehir: fokurdayan kabarcık
		b := newBuffer(0.22)
		var o osc
		for i := range b {
			f := 320 + 200*math.Abs(math.Sin(2*math.Pi*22*sec(i)))
			b[i] = float32(sine(o.step(f)) * decay(sec(i), 0.07))
		}
		return b.fadeEdges(0.003).normalize(0.3)
	case ShotBallista: // balista: kalın tel + tok darbe
		b := sweep(300, 90, 0.18, 0.05, triangle)
		return b.mixAt(noise(6, 0.05, 0.015, 3000, 800), 0).normalize(0.45)
	case ShotIce: // buz: yüksek, kristal tınılı iki nota
		b := tone(1568, 0.25, 0.06, sine).mixAt(tone(2349, 0.2, 0.05, sine).gain(0.6), 0.03)
		return b.normalize(0.28)
	case ShotSniper: // nişancı: keskin çat + hızlı düşen ıslık
		// mixAt kaynağı hedefin boyuna keser: uzun parça (ıslık) taban olmalı.
		b := sweep(2600, 300, 0.14, 0.04, func(p float64) float64 { return square(p, 0.5) }).gain(0.4)
		return b.mixAt(noise(7, 0.04, 0.01, 12000, 4000), 0).normalize(0.45)
	case ShotBomber: // bombacı: kolun gıcırtısı + havaya kalkan bombanın yükselen ıslığı
		b := sweep(220, 900, 0.3, 0.12, sine).gain(0.5)
		return b.mixAt(noise(12, 0.08, 0.03, 1200, 300), 0).normalize(0.4)

	case Explosion:
		return noise(8, 0.4, 0.1, 1500, 100).mixAt(sweep(90, 35, 0.3, 0.1, sine), 0).normalize(0.5)
	case EnemyDie: // böcek ezilmesi: kısa, aşağı kayan ton
		return sweep(520, 110, 0.12, 0.04, func(p float64) float64 { return square(p, 0.5) }).normalize(0.22)
	case BossDie: // dev patlama, uzun gümbürtü
		b := noise(9, 0.9, 0.3, 2000, 60).mixAt(sweep(70, 25, 0.9, 0.3, sine), 0)
		return b.mixAt(noise(10, 0.4, 0.1, 3000, 300).gain(0.6), 0.15).normalize(0.75)
	case BossRoar: // bölüm sonu bossu: titreyen, boğuk bir kükreme + davul
		b := newBuffer(1.6)
		var o1, o2 osc
		var lp lowpass
		for i := range b {
			t := sec(i)
			f := 95 - 35*t/1.6 + 6*math.Sin(2*math.Pi*9*t) // homurtu titreşimi
			v := saw(o1.step(f)) + 0.6*saw(o2.step(f*1.51))
			env := math.Min(1, t/0.25) * decay(t, 0.6) // yavaş kabarır, uzun söner
			b[i] = float32(lp.step(v, 700) * env)
		}
		b.mixAt(noise(11, 1.2, 0.4, 600, 120).gain(0.5), 0.05)
		for _, at := range []float64{0, 0.35, 0.7} { // üç ağır davul vuruşu
			b.mixAt(sweep(80, 35, 0.4, 0.12, sine), at)
		}
		return b.fadeEdges(0.01).normalize(0.7)
	case LifeLost: // uyarı: iki düşen nota
		sq := func(p float64) float64 { return square(p, 0.5) }
		b := newBuffer(0.36)
		b.mixAt(tone(midiFreq(72), 0.16, 0.1, sq), 0)
		b.mixAt(tone(midiFreq(66), 0.2, 0.12, sq), 0.15)
		return b.normalize(0.35)
	case Heal: // yumuşak yükselen ton
		return sweep(500, 900, 0.25, 0.12, sine).normalize(0.15)
	case Build: // çekiç: üç kısa vuruş
		b := newBuffer(0.36)
		for k := range 3 {
			b.mixAt(noise(uint64(11+k), 0.05, 0.012, 2500, 900), float64(k)*0.12)
			b.mixAt(tone(220, 0.05, 0.015, triangle).gain(0.5), float64(k)*0.12)
		}
		return b.normalize(0.4)
	case BuildDone: // tamam: yükselen majör arpej
		return arpeggio([]int{72, 76, 79, 84}, 0.06, 0.18).normalize(0.3)
	case Sell: // satış: inen arpej + bozuk para
		return arpeggio([]int{84, 79, 76}, 0.06, 0.12).normalize(0.28)
	case Coins: // altın: iki hızlı tiz "çing"
		return arpeggio([]int{88, 93}, 0.07, 0.18).normalize(0.3)
	case WaveStart: // boru: kabaran iki testere dalgası
		b := newBuffer(0.7)
		var o1, o2 osc
		for i := range b {
			t := sec(i)
			env := math.Min(1, t/0.15) * decay(math.Max(0, t-0.35), 0.1)
			b[i] = float32((saw(o1.step(220)) + 0.7*saw(o2.step(330))) * env)
		}
		var lp lowpass
		for i := range b {
			b[i] = float32(lp.step(float64(b[i]), 1800))
		}
		return b.fadeEdges(0.01).normalize(0.35)
	case WaveClear:
		return arpeggio([]int{67, 72, 76, 79}, 0.09, 0.3).normalize(0.32)
	case Victory: // zafer fanfarı
		return melody([]note{{72, 1}, {72, 1}, {72, 1}, {76, 3}, {74, 1}, {76, 1}, {79, 4}}, 0.11).normalize(0.38)
	case GameOver: // yenilgi: yavaş inen minör
		return melody([]note{{69, 2}, {68, 2}, {67, 2}, {64, 6}}, 0.16).normalize(0.36)
	case Click:
		return tone(1800, 0.03, 0.008, func(p float64) float64 { return square(p, 0.5) }).normalize(0.12)
	}
	return nil
}

// arpeggio, notaları step saniye arayla çalar; her nota ring saniyede
// yarıya söner.
func arpeggio(notes []int, step, ring float64) buffer {
	b := newBuffer(float64(len(notes))*step + ring*3)
	for i, n := range notes {
		b.mixAt(tone(midiFreq(n), ring*3, ring, func(p float64) float64 { return square(p, 0.25) }), float64(i)*step)
	}
	return b
}

// note, kısa ezgilerde bir nota: MIDI numarası ve süresi (birim cinsinden).
type note struct{ n, len int }

// melody, notaları birim saniyelik vuruşlarla art arda çalar.
func melody(notes []note, unit float64) buffer {
	total := 0
	for _, n := range notes {
		total += n.len
	}
	b := newBuffer(float64(total)*unit + 0.4)
	at := 0.0
	for _, n := range notes {
		d := float64(n.len) * unit
		b.mixAt(tone(midiFreq(n.n), d+0.3, d*0.6+0.05, func(p float64) float64 { return square(p, 0.5) }).gain(0.6), at)
		b.mixAt(tone(midiFreq(n.n-12), d+0.3, d*0.6+0.05, triangle).gain(0.5), at)
		at += d
	}
	return b
}
