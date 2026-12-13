package game

import "testing"

func TestEarlyCallPaysFullBonusAtOnce(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	money, want := g.money, g.waveFor(1).ClearBonus
	if g.earlyBonus() != want {
		t.Fatalf("hiç beklemeden ödül %d, beklenen %d", g.earlyBonus(), want)
	}
	g.startWave()
	if g.money != money+want {
		t.Fatalf("altın %d, beklenen %d", g.money, money+want)
	}
}

func TestEarlyBonusShrinksWithCountdown(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	full := g.earlyBonus()
	for range firstWaveDelay / 2 {
		g.updateCountdown()
	}
	if half := g.earlyBonus(); half != full/2 {
		t.Fatalf("sayımın yarısında ödül %d, beklenen %d", half, full/2)
	}
	money := g.money
	for g.countdown > 0 { // sayım kendiliğinden biterse ödül yok
		g.updateCountdown()
	}
	if !g.waveActive || g.money != money {
		t.Fatal("kendiliğinden başlayan dalga erken ödül vermemeli")
	}
	if g.earlyBonus() != 0 {
		t.Fatal("dalga sürerken erken ödül olmamalı")
	}
}

// İki dalga arasındaki sayım da ödül verir; oran o sayımın kendi süresine göre.
func TestEarlyBonusBetweenWaves(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	g.startWave()
	g.enemies, g.toSpawn = nil, 0
	g.updateWave() // dalga bitti: sayım başlar
	if g.countdown != waveDelay {
		t.Fatalf("dalga arası sayım %d, beklenen %d", g.countdown, waveDelay)
	}
	if g.earlyBonus() != g.waveFor(2).ClearBonus {
		t.Fatal("dalga arası sayımda da tam ödül olmalı")
	}
}

func TestNoEarlyBonusOnTestMap(t *testing.T) {
	g := New(nil)
	g.testMode = true
	g.loadMap(testMapIndex)
	g.countdown, g.countFrom = 100, 100
	if g.earlyBonus() != 0 {
		t.Fatal("test haritasında erken ödül olmamalı")
	}
}

func TestEarlyBonusLabelFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := New(nil)
		g.sys.endless = true // sonsuz modda bitiş ödülü (ve yazı) büyür
		g.loadMap(0)
		for _, w := range []int{1, 50, 400} {
			g.wave = w - 1
			g.startCountdown(firstWaveDelay)
			if g.earlyBonus() == 0 {
				t.Fatalf("%d. dalgada ödül olmalı", w)
			}
			if lw := textW(g.waveButtonLabel()); lw > waveBtnW-8 {
				t.Errorf("%q taşıyor (%.0f)", g.waveButtonLabel(), lw)
			}
		}
	})
}
