package game

import (
	"fmt"
	"math"
	"testing"
)

// weatherGame: i. haritada, n. dalganın havası w olacak şekilde sürmekte
// olan bir oyun. İklimde w yoksa testi durdurur.
func weatherGame(t *testing.T, w weatherKind) *Game {
	t.Helper()
	for i := range maps {
		g := New(nil)
		g.loadMap(i)
		g.screen = screenPlaying
		for n := 2; n < 200; n++ {
			if g.weatherFor(n) == w {
				g.wave, g.waveActive = n, true
				return g
			}
		}
	}
	t.Fatalf("%s hiçbir haritada gelmiyor", w.Spec().Name)
	return nil
}

func TestWeatherIsDeterministicAndFromClimate(t *testing.T) {
	seen := map[weatherKind]bool{}
	for i := range maps {
		g := New(nil)
		g.loadMap(i)
		if g.weatherFor(1) != weatherClear {
			t.Errorf("%s: ilk dalga açık havada gelmeli", maps[i].Name)
		}
		kinds := map[weatherKind]bool{}
		for n := 2; n <= 60; n++ {
			w := g.weatherFor(n)
			if w != g.weatherFor(n) {
				t.Fatalf("%s: aynı dalganın havası değişmemeli", maps[i].Name)
			}
			in := false
			for _, c := range maps[i].Theme.Climate {
				in = in || c == w
			}
			if !in {
				t.Errorf("%s: %s iklimde yok", maps[i].Name, w.Spec().Name)
			}
			kinds[w], seen[w] = true, true
		}
		if len(kinds) < 2 {
			t.Errorf("%s: hava hiç değişmiyor", maps[i].Name)
		}
	}
	for w := range weatherKindCount {
		if !seen[w] {
			t.Errorf("%s hiçbir haritada gelmiyor", w.Spec().Name)
		}
	}
	g := New(nil)
	g.load(testMapIndex, testMap)
	if g.weatherFor(5) != weatherClear {
		t.Error("test haritasında hava hep açık olmalı")
	}
}

func TestWeatherDoesNotTouchLootRandomness(t *testing.T) {
	a, b := New(nil), New(nil)
	a.loadMap(0)
	b.loadMap(0)
	for n := range 50 {
		a.weatherFor(n)
	}
	if a.rng.Uint64() != b.rng.Uint64() {
		t.Error("hava ganimetin rastgeleliğini tüketmemeli")
	}
}

func TestSnowSlowsGroundButNotUnstoppable(t *testing.T) {
	g := weatherGame(t, weatherSnow)
	ground := NewEnemy(g.level, waveSpecOf(1, EnemyLeafbug))
	blazing := NewEnemy(g.level, waveSpecOf(1, EnemyBlazing))
	air := NewEnemy(g.level, waveSpecOf(1, EnemyLocust))
	g.enemies = []*Enemy{ground, blazing, air}
	g.applyWeather()
	if ground.envSpeed != 0.8 || blazing.envSpeed != 1 || air.envSpeed != 1 {
		t.Errorf("karda hız çarpanları: yer %v, alev ruhu %v, uçan %v", ground.envSpeed, blazing.envSpeed, air.envSpeed)
	}
	start := ground.Pos
	ground.Update(g.level)
	if got, want := ground.Pos.Dist(start), ground.Speed*0.8; got < want-1e-9 || got > want+1e-9 {
		t.Errorf("karda bir tickte %.3f yol aldı, beklenen %.3f", got, want)
	}
}

func TestWindSpeedsUpFlyers(t *testing.T) {
	g := weatherGame(t, weatherWind)
	air := NewEnemy(g.level, waveSpecOf(1, EnemyLocust))
	ground := NewEnemy(g.level, waveSpecOf(1, EnemyLeafbug))
	g.enemies = []*Enemy{air, ground}
	g.applyWeather()
	if air.envSpeed != 1.25 || ground.envSpeed != 1 {
		t.Errorf("rüzgârda hız çarpanları: uçan %v, yer %v", air.envSpeed, ground.envSpeed)
	}
}

func TestFogShortensAttackingTowersOnly(t *testing.T) {
	g := weatherGame(t, weatherFog)
	arrow, totem := NewTower(TowerArrow, 3, 3), NewTower(TowerTotem, 6, 3)
	g.towers = []*Tower{arrow, totem}
	g.applyWeather()
	if want := levelStats(TowerArrow, 0, 0).Range * 0.85; arrow.Stats().Range != want {
		t.Errorf("siste okçu menzili %v, beklenen %v", arrow.Stats().Range, want)
	}
	if totem.Stats().Range != levelStats(TowerTotem, 0, 0).Range {
		t.Error("sis totemin etki alanını kısaltmamalı")
	}
	// Hava açılınca menzil geri gelir.
	g.wave = 1
	g.applyWeather()
	if arrow.Stats().Range != levelStats(TowerArrow, 0, 0).Range {
		t.Error("açık havada menzil tam olmalı")
	}
}

func TestHeatDoublesWear(t *testing.T) {
	g := weatherGame(t, weatherHeat)
	tw := NewTower(TowerArrow, 3, 3)
	g.towers = []*Tower{tw}
	g.wearTowers()
	if want := 1 - 2.0/towerLifeTicks; tw.Life() != want {
		t.Errorf("sıcakta can %v, beklenen %v", tw.Life(), want)
	}
}

func TestLightningStrikesFrontEnemy(t *testing.T) {
	g := weatherGame(t, weatherRain)
	back := NewEnemy(g.level, waveSpecOf(1, EnemyLeafbug))
	front := NewEnemy(g.level, waveSpecOf(1, EnemyLeafbug))
	front.traveled = 200
	boss := NewEnemy(g.level, waveSpecOf(1, EnemyBoss))
	g.enemies = []*Enemy{back, front}
	g.weatherAge = lightningEvery - 1
	g.applyWeather()
	if back.HP != back.MaxHP || front.HP != front.MaxHP*(1-lightningDamage) {
		t.Errorf("şimşek en öndekine düşmeli: arka %v/%v, ön %v/%v", back.HP, back.MaxHP, front.HP, front.MaxHP)
	}
	boss.traveled = 400
	g.enemies = append(g.enemies, boss)
	g.strikeLightning()
	if math.Abs(boss.HP-boss.MaxHP*(1-lightningBoss)) > 1e-9 {
		t.Errorf("boss şimşekten %v can kaybetmeli: %v/%v", lightningBoss, boss.HP, boss.MaxHP)
	}
	// Dalga arasında şimşek düşmez.
	g.waveActive = false
	g.wave--
	hp := boss.HP
	g.weatherAge = lightningEvery - 1
	g.applyWeather()
	if boss.HP != hp {
		t.Error("dalga yokken şimşek düşmemeli")
	}
}

// Hava adı dalga başlığına, açıklaması kutusuna sığar.
func TestWeatherTextsFit(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		for w := range weatherKindCount {
			s := w.Spec()
			title := textW(fmt.Sprintf(T("Sıradaki: Dalga %d"), 22)+T(" (son!)")) + 16
			if title+textW(s.Name) > col3X-col2X-panelPad*2 {
				t.Errorf("%s: hava adı dalga başlığına çarpıyor", s.Name)
			}
			if textW(s.Desc)+16 > col3X-panelPad*2 {
				t.Errorf("%s: açıklama kutusu ekrandan taşıyor", s.Name)
			}
		}
	})
}
