package game

import (
	"fmt"
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// skillSetup: bir kule ve hemen yanında (menzil içinde) kind türünden bir
// düşman. Düşman yürümesin diye sadece enemySkills çağrılır.
func skillSetup(kind EnemyKind, tower TowerKind) (*Game, *Tower, *Enemy) {
	g := playing()
	tw := NewTower(tower, 5, 5)
	g.towers = append(g.towers, tw)
	e := NewEnemy(g.level, waveSpecOf(1, kind))
	e.Pos = tw.Pos.Add(geom.Vec{X: TileSize})
	g.enemies = append(g.enemies, e)
	return g, tw, e
}

func TestHexerSilencesNearbyTower(t *testing.T) {
	g, tw, _ := skillSetup(EnemyHexer, TowerArrow)
	for range hexEvery - 1 {
		g.enemySkills()
	}
	if tw.Stunned() {
		t.Fatal("lanet hexEvery dolmadan tutmamalı")
	}
	g.enemySkills()
	if !tw.Stunned() {
		t.Fatal("lanetçi menzildeki kuleyi susturmalı")
	}

	// Susmuş kule, menzilindeki düşmana rağmen ateş etmez.
	target := groundEnemy(tw.Pos.Add(geom.Vec{X: 20}), 100)
	for range hexStunTicks - 1 {
		if p, _ := tw.Update([]*Enemy{target}); p != nil {
			t.Fatal("susturulmuş kule ateş etmemeli")
		}
	}
	tw.Update([]*Enemy{target}) // son susturma tick'i: çözülür
	if tw.Stunned() {
		t.Fatal("susturma hexStunTicks sonra bitmeli")
	}
	// Çözülen kule hemen yeniden susturulamaz (kilitlenmesin).
	if tw.Stun(hexStunTicks) {
		t.Error("çözülen kule bağışıklık süresinde yeniden susturulmamalı")
	}
	if p, _ := tw.Update([]*Enemy{target}); p == nil {
		t.Error("çözülen kule yeniden ateş etmeli")
	}
}

func TestHexerIgnoresSupportAndFarTowers(t *testing.T) {
	g, totem, e := skillSetup(EnemyHexer, TowerTotem)
	far := NewTower(TowerArrow, 15, 5)
	g.towers = append(g.towers, far)
	for range 2 * hexEvery {
		g.enemySkills()
	}
	if totem.Stunned() || far.Stunned() {
		t.Error("lanet totemi ve menzil dışındaki kuleyi tutmamalı")
	}
	if e.skillTimer != hexEvery {
		t.Errorf("hedef yokken lanet dolu beklemeli: sayaç %d", e.skillTimer)
	}
}

func TestSiegeRockBattersAndTopplesTower(t *testing.T) {
	g, tw, _ := skillSetup(EnemySiege, TowerArrow)
	for range siegeEvery {
		g.enemySkills()
	}
	if len(g.rocks) != 1 {
		t.Fatalf("kuşatmacı bir taş atmalı, havada %d taş var", len(g.rocks))
	}
	if tw.Life() != 1 {
		t.Fatal("taş düşmeden kule hasar almamalı")
	}
	for range rockTicks {
		g.updateRocks()
	}
	if len(g.rocks) != 0 || tw.Life() != 1-siegeDamage {
		t.Fatalf("düşen taş kuleden %v can götürmeli: can %v, taş %d", siegeDamage, tw.Life(), len(g.rocks))
	}

	// Yıpranmış kule taşla yıkılır.
	tw.life = siegeDamage / 2
	g.rocks = append(g.rocks, &rock{from: tw.Pos, to: tw.Pos, tower: tw})
	for range rockTicks {
		g.updateRocks()
	}
	if g.hasTower(tw) {
		t.Error("canı biten kule taşla yıkılmalı")
	}
}

func TestRockOnSoldTowerIsHarmless(t *testing.T) {
	g, tw, _ := skillSetup(EnemySiege, TowerArrow)
	g.rocks = append(g.rocks, &rock{from: tw.Pos, to: tw.Pos, tower: tw})
	g.removeTower(tw)
	retired := len(g.retired)
	for range rockTicks {
		g.updateRocks()
	}
	if len(g.retired) != retired {
		t.Error("kaldırılmış kuleye düşen taş onu ikinci kez yıkmamalı")
	}
}

func TestLeaperJumpsOverBlockingSoldier(t *testing.T) {
	l := testLevel()
	block := func(e *Enemy) *Unit {
		u := &Unit{Pos: e.Pos, HP: 100, MaxHP: 100, Target: e}
		e.blocker = u
		return u
	}

	// Sıradan düşman askerin önünde bekler.
	plain := NewEnemy(l, waveSpecOf(1, EnemyLeafbug))
	plain.Pos, plain.next = l.Routes[0].Waypoints[1], 2
	block(plain)
	before := plain.Pos
	plain.Update(l)
	if plain.Pos != before {
		t.Fatal("tutulan sıradan düşman yürümemeli")
	}

	e := NewEnemy(l, waveSpecOf(1, EnemyLeaper))
	block(e)
	start := e.traveled
	e.Update(l)
	if !e.Leaping() || e.blocker != nil {
		t.Fatal("tutulan sıçrayan havalanmalı ve askerden kurtulmalı")
	}
	if canBlock(e) {
		t.Error("havadaki sıçrayan tutulamamalı")
	}
	if e.HitPos() == e.Pos {
		t.Error("havadaki sıçrayan yerden yüksekte çizilmeli")
	}
	for e.Leaping() {
		e.Update(l)
	}
	if got := e.traveled - start; got < leapDist*0.9 {
		t.Errorf("sıçrama %.0f piksel ilerletti, beklenen ~%.0f", got, leapDist)
	}

	// İndikten hemen sonra yeniden tutulursa bekler: askerler onu oyalar.
	block(e)
	landed := e.Pos
	e.Update(l)
	if e.Pos != landed || e.Leaping() {
		t.Error("sıçrayan leapEvery dolmadan yeniden sıçramamalı")
	}
}

// Yeni düşmanların adı ve etiketi HUD satırlarına sığar.
func TestEnemyLinesFitHUD(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		for k := range enemyKindCount {
			s := k.Spec()
			name := s.Name
			if s.Tag != "" {
				name += " (" + s.Tag + ")"
			}
			// 2. sütunun satırı 3. sütuna kadar uzayabilir. Bölüm sonu bossu
			// tek gelir; ötekiler en çok iki basamaklı sayılarla.
			n := 99
			if s.Chapter {
				n = 1
			}
			if w := textW(fmt.Sprintf("Kalan %d / %d ", n, n) + name); w > col3X-col2X-panelPad {
				t.Errorf("%s: dalga satırı taşıyor (%.0f)", s.Name, w)
			}
			stats := "Can 9999  Hız 9.9"
			if s.Tag != "" {
				stats += "  " + s.Tag
			}
			if w := textW(stats); w > ScreenWidth-col3X-panelPad {
				t.Errorf("%s: test çubuğu satırı taşıyor (%.0f)", s.Name, w)
			}
		}
	})
}
