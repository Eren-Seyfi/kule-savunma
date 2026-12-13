package game

import (
	"image"
	"math"
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

func TestDifficultyKeysRoundTrip(t *testing.T) {
	for d := range difficultyCount {
		if difficultyByKey(d.Spec().Key) != d {
			t.Errorf("%s kimliğinden geri okunmadı", d.Spec().Name)
		}
	}
	if difficultyByKey("") != diffNormal || difficultyByKey("bozuk") != diffNormal {
		t.Fatal("boş ya da bilinmeyen kimlik Normal olmalı")
	}
}

// Zorluk oyun başlarken kopyalanır ve dalgaların canını/hızını çarpar.
func TestDifficultyScalesWaves(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	normal := g.waveFor(3)
	g.setDifficulty(diffNightmare)
	if g.diff != diffNormal {
		t.Fatal("süren oyunun zorluğu seçimle değişmemeli")
	}
	g.restart()
	hard := g.waveFor(3)
	d := diffNightmare.Spec()
	if math.Abs(hard.EnemyHP-normal.EnemyHP*d.HP) > 1e-9 || math.Abs(hard.EnemySpeed-normal.EnemySpeed*d.Speed) > 1e-9 {
		t.Fatalf("Kabus dalgası ölçeklenmedi: %+v / %+v", hard, normal)
	}
}

func TestEasyCapsStarsAndScalesGems(t *testing.T) {
	g := New(nil)
	g.progress.Difficulty = diffEasy.Spec().Key
	g.loadMap(0)
	g.win()
	if g.wonStars != diffEasy.Spec().MaxStars {
		t.Fatalf("Kolay'da kusursuz zafer %d yıldız verdi, %d olmalı", g.wonStars, diffEasy.Spec().MaxStars)
	}
	if want := diffEasy.scaleGems(victoryGems(maps[0], g.lives, true)); g.wonGems != want {
		t.Fatalf("Kolay elmas %d, beklenen %d", g.wonGems, want)
	}
}

// Sonsuz modda son dalgadan sonra oyun bitmez; canlar üstel artar, bölüm
// sonu bossu her m.Waves dalgada döner.
func TestEndlessKeepsGoing(t *testing.T) {
	g := New(nil)
	g.sys.endless = true
	g.loadMap(0)
	m := g.mapDef()
	g.wave = m.Waves
	if !g.wavesLeft() {
		t.Fatal("sonsuz modda dalga bitmemeli")
	}
	g.startWave()
	if g.wave != m.Waves+1 || !g.waveActive {
		t.Fatal("son dalgadan sonra yeni dalga başlamalı")
	}
	g.enemies, g.toSpawn = nil, 0
	g.updateWave()
	if g.screen == screenVictory {
		t.Fatal("sonsuz modda zafer ekranı açılmamalı")
	}
	if boss, ok := m.FinalBoss(); ok && g.waveFor(2*m.Waves).Kind != boss {
		t.Fatal("bölüm sonu bossu 2. turda da gelmeli")
	}
	base := waveSpec(m.Waves+5).EnemyHP * m.HPScale
	if got := g.waveFor(m.Waves + 5).EnemyHP; math.Abs(got-base*math.Pow(endlessGrowth, 5)) > 1e-6 {
		t.Fatalf("sonsuz dalga canı %v, beklenen %v", got, base*math.Pow(endlessGrowth, 5))
	}
}

func TestEndlessGemsOnlyForNewRecord(t *testing.T) {
	g := New(nil)
	var saved save.Progress
	g.saveProgress = func(p save.Progress) error { saved = p; return nil }
	g.sys.endless = true
	g.loadMap(0)
	g.wave = 30
	g.endEndless()
	if g.wonGems != 30 || g.progress.Endless[g.def.ID] != 30 || saved.Endless[g.def.ID] != 30 {
		t.Fatalf("ilk sonsuz oyun 30 elmas vermeli ve kaydedilmeli: %d", g.wonGems)
	}
	gems := g.progress.Gems
	g.loadMap(0)
	g.wave, g.waveActive = 26, true // 25 dalga atlatıldı: rekorun altında
	g.endEndless()
	if g.wonGems != 0 || g.progress.Gems != gems || g.progress.Endless[g.def.ID] != 30 {
		t.Fatal("rekorun altında kalan oyun elmas vermemeli")
	}
	g.loadMap(0)
	g.wave = 34
	g.endEndless()
	if g.wonGems != 4 {
		t.Fatalf("rekoru 4 dalga aşmak 4 elmas vermeli, %d", g.wonGems)
	}
}

func TestModeSelectorsAvoidCards(t *testing.T) {
	g := New(nil)
	g.screen = screenMapSelect
	bs := g.mapSelectButtons()
	for _, sel := range g.modeSelectButtons() {
		if !sel.rect.In(image.Rect(0, 0, ScreenWidth, ScreenHeight)) {
			t.Errorf("%q ekrandan taşıyor", sel.label)
		}
		for _, b := range bs[:len(maps)] {
			if sel.rect.Overlaps(b.rect) {
				t.Errorf("%q harita kartıyla çakışıyor", sel.label)
			}
		}
	}
}
