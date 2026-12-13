package game

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/save"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

func TestLevelPathTiles(t *testing.T) {
	l := NewLevel(fallbackPath)
	// Köşeler ve aradaki kareler yol olmalı, rastgele bir çim karesi olmamalı.
	for _, c := range [][2]int{{0, 2}, {4, 2}, {4, 5}, {4, 7}, {19, 8}} {
		if !l.IsPath(c[0], c[1]) {
			t.Errorf("(%d,%d) yol olmalıydı", c[0], c[1])
		}
	}
	if l.IsPath(0, 0) {
		t.Error("(0,0) yol olmamalıydı")
	}
	if l.IsPath(-1, 2) {
		t.Error("harita dışı kare yol sayılmamalı")
	}
}

func TestEnemyWalksPathAndEscapes(t *testing.T) {
	l := NewLevel(fallbackPath)
	e := NewEnemy(l, WaveSpec{EnemyHP: 10, EnemySpeed: 5})
	for range 10_000 {
		if e.Escaped {
			break
		}
		e.Update(l)
	}
	if !e.Escaped {
		t.Fatal("düşman yolun sonuna ulaşmadı")
	}
	if got, want := e.Pos, l.Waypoints[len(l.Waypoints)-1]; got != want {
		t.Fatalf("son konum = %v, beklenen %v", got, want)
	}
}

func TestEnemyHit(t *testing.T) {
	e := &Enemy{HP: 10, MaxHP: 10}
	e.Hit(4)
	if e.Dead || e.HP != 6 {
		t.Fatalf("4 hasardan sonra HP=%v Dead=%v", e.HP, e.Dead)
	}
	e.Hit(100)
	if !e.Dead || e.HP != 0 {
		t.Fatalf("ölümcül vuruştan sonra HP=%v Dead=%v", e.HP, e.Dead)
	}
}

func TestTowerTargetsFurthestEnemyInRange(t *testing.T) {
	tw := NewTower(TowerArrow, 5, 5)
	near := &Enemy{Pos: tw.Pos.Add(geom.Vec{X: 20}), traveled: 100}
	ahead := &Enemy{Pos: tw.Pos.Add(geom.Vec{Y: 40}), traveled: 300}
	outOfRange := &Enemy{Pos: tw.Pos.Add(geom.Vec{X: 500}), traveled: 900}

	p, _ := tw.Update([]*Enemy{near, ahead, outOfRange})
	if p == nil {
		t.Fatal("kule ateş etmedi")
	}
	if p.target != ahead {
		t.Fatal("kule menzildeki en öndeki düşmanı hedeflemeli")
	}
	if p, _ := tw.Update([]*Enemy{ahead}); p != nil {
		t.Fatal("bekleme süresi dolmadan ikinci atış yapılmamalı")
	}
}

func TestCannonSplashDamage(t *testing.T) {
	center := geom.Vec{X: 100, Y: 100}
	target := &Enemy{Pos: center, HP: 100, MaxHP: 100}
	nearby := &Enemy{Pos: center.Add(geom.Vec{X: 20}), HP: 100, MaxHP: 100}
	far := &Enemy{Pos: center.Add(geom.Vec{X: 200}), HP: 100, MaxHP: 100}
	enemies := []*Enemy{target, nearby, far}

	p := newProjectile(center, target, NewTower(TowerCannon, 0, 0)) // hedefin üstünde doğar
	fx := p.Update(enemies)

	if fx == nil || !p.Done {
		t.Fatal("top mermisi patlamalıydı")
	}
	dmg := towerSpecs[TowerCannon].Levels[0].Damage
	if target.HP != 100-dmg || nearby.HP != 100-dmg {
		t.Fatalf("alan içindekiler hasar almalı: hedef=%v yakın=%v", target.HP, nearby.HP)
	}
	if far.HP != 100 {
		t.Fatalf("alan dışındaki hasar almamalı: %v", far.HP)
	}
}

// playing, süslemesiz haritada oynanmakta olan bir oyun döndürür;
// testler belirli karelere kule kurabilsin diye.
// playing, kule mantığını sınayan testler için oynanan bir oyun. Bütün
// kuleler ve seviyeler açıktır: ağaç kilitleri kendi testlerinde sınanır.
func playing() *Game {
	g := New(nil)
	g.level = NewLevel(fallbackPath)
	g.screen = screenPlaying
	unlockAllTowers(g)
	return g
}

// unlockAllTowers, gelişim ağacının bütün düğümlerini açar.
func unlockAllTowers(g *Game) {
	g.progress.Towers = []string{}
	for k := range towerKindCount {
		for lvl := range maxLevel {
			g.progress.Towers = append(g.progress.Towers, levelKey(k, lvl))
		}
	}
}

func TestBuildRules(t *testing.T) {
	g := playing()
	g.money = 60

	if g.canBuild(0, 2) {
		t.Error("yola kule kurulamamalı")
	}
	if g.canBuild(-1, 0) || g.canBuild(GridW, 0) {
		t.Error("harita dışına kule kurulamamalı")
	}

	g.tryBuild(TowerArrow, 0, 0)
	if len(g.towers) != 1 || g.money != 10 {
		t.Fatalf("kurulum sonrası kule=%d altın=%d", len(g.towers), g.money)
	}
	if g.canBuild(0, 0) {
		t.Error("dolu kareye kule kurulamamalı")
	}

	g.tryBuild(TowerArrow, 1, 0) // yetersiz altın
	if len(g.towers) != 1 {
		t.Error("altın yetmezken kule kurulmamalı")
	}
}

func TestWaveLifecycle(t *testing.T) {
	g := playing()
	g.startWave()
	spec := waveSpec(1)

	for range spec.Count * spawnInterval {
		g.updateWave()
	}
	if len(g.enemies) != spec.Count || g.toSpawn != 0 {
		t.Fatalf("çıkan düşman=%d kalan=%d, beklenen %d/0", len(g.enemies), g.toSpawn, spec.Count)
	}

	// Hepsini öldür: ödüller verilmeli, dalga bitince bonus eklenmeli.
	before := g.money
	for _, e := range g.enemies {
		e.Hit(e.MaxHP)
	}
	g.removeFinished()
	g.updateWave()

	want := before + spec.Count*spec.Reward + spec.ClearBonus
	if g.waveActive || g.money != want {
		t.Fatalf("waveActive=%v altın=%d, beklenen false/%d", g.waveActive, g.money, want)
	}
}

func TestEscapedEnemyCostsLife(t *testing.T) {
	g := New(nil)
	g.enemies = []*Enemy{{Escaped: true}}
	g.removeFinished()
	if g.lives != startLives-1 || len(g.enemies) != 0 {
		t.Fatalf("can=%d düşman=%d", g.lives, len(g.enemies))
	}
}

func TestFloorDiv(t *testing.T) {
	for _, tc := range [][3]int{{31, 32, 0}, {32, 32, 1}, {-1, 32, -1}, {-32, 32, -1}, {-33, 32, -2}} {
		if got := floorDiv(tc[0], tc[1]); got != tc[2] {
			t.Errorf("floorDiv(%d,%d)=%d, beklenen %d", tc[0], tc[1], got, tc[2])
		}
	}
}

func TestFacing(t *testing.T) {
	tests := []struct {
		name     string
		dir      geom.Vec
		facesL   bool
		wantFace int
		wantFlip bool
	}{
		{"sağa, sprite sağa bakıyor", geom.Vec{X: 1}, false, assets.FaceSide, false},
		{"sola, sprite sağa bakıyor", geom.Vec{X: -1}, false, assets.FaceSide, true},
		{"sağa, sprite sola bakıyor", geom.Vec{X: 1}, true, assets.FaceSide, true},
		{"aşağı", geom.Vec{Y: 1}, false, assets.FaceDown, false},
		{"yukarı", geom.Vec{Y: -1}, true, assets.FaceUp, false},
	}
	for _, tt := range tests {
		face, flip := facing(tt.dir, tt.facesL)
		if face != tt.wantFace || flip != tt.wantFlip {
			t.Errorf("%s: (%d,%v), beklenen (%d,%v)", tt.name, face, flip, tt.wantFace, tt.wantFlip)
		}
	}
}

func TestDeadEnemyLeavesCorpseUntilAnimationEnds(t *testing.T) {
	g := New(nil)
	g.enemies = []*Enemy{{Dead: true, Kind: EnemyFirebug}}
	g.removeFinished()
	if len(g.corpses) != 1 || g.corpses[0].Kind != EnemyFirebug {
		t.Fatalf("ölü beden oluşmadı: %v", g.corpses)
	}
	for range deathDuration {
		g.corpses[0].Update()
	}
	g.removeFinished()
	if len(g.corpses) != 0 {
		t.Fatal("ölüm animasyonu bitince beden silinmeli")
	}
}

func TestWavesFollowWaveOrder(t *testing.T) {
	// Boss dalgaları sırayı tüketmez: boss olmayan dalgalar waveOrder'ı
	// baştan sona, atlamadan izler.
	i := 0
	for n := 1; i < len(waveOrder)*2; n++ {
		w := waveSpec(n)
		if n%bossEvery == 0 {
			if w.Kind != EnemyBoss || w.Count != n/bossEvery {
				t.Errorf("dalga %d: %s ×%d, beklenen %d boss", n, w.Kind.Spec().Name, w.Count, n/bossEvery)
			}
			continue
		}
		if want := waveOrder[i%len(waveOrder)]; w.Kind != want {
			t.Errorf("dalga %d türü = %s, beklenen %s", n, w.Kind.Spec().Name, want.Spec().Name)
		}
		i++
	}
}

func TestEveryEnemyKindAppearsInWaves(t *testing.T) {
	seen := map[EnemyKind]bool{}
	for n := 1; n <= 2*len(waveOrder); n++ {
		k := waveSpec(n).Kind
		seen[k] = true
		if s := k.Spec(); s.SplitCount > 0 {
			seen[s.SplitInto] = true // parçalar dalgada değil, bölünmeyle gelir
		}
	}
	for _, m := range maps {
		if b, ok := m.FinalBoss(); ok {
			seen[b] = true // bölüm sonu bossları haritanın son dalgasında gelir
		}
	}
	for k := range enemyKindCount {
		if !seen[k] {
			t.Errorf("%s hiçbir dalgada çıkmıyor", k.Spec().Name)
		}
	}
}

// Her haritanın son dalgası kendine özgü, tek başına gelen bir bölüm
// sonu bossudur; o dalgadaki sıradan bosstan çok daha iri ve dayanıklıdır.
func TestEveryMapEndsWithItsOwnChapterBoss(t *testing.T) {
	used := map[EnemyKind]string{}
	for i, m := range maps {
		boss, ok := m.FinalBoss()
		if !ok {
			t.Errorf("%s haritasının bölüm sonu bossu yok", m.Name)
			continue
		}
		if other, dup := used[boss]; dup {
			t.Errorf("%s ve %s aynı bossu kullanıyor: %s", other, m.Name, boss.Spec().Name)
		}
		used[boss] = m.Name

		g := New(nil)
		g.loadMap(i)
		w := g.waveFor(m.Waves)
		if w.Kind != boss || w.Count != 1 {
			t.Errorf("%s son dalgası %d × %s, beklenen 1 × %s", m.Name, w.Count, w.Kind.Spec().Name, boss.Spec().Name)
		}
		if prev := g.waveFor(m.Waves - 1); prev.Kind.Spec().Chapter {
			t.Errorf("%s: bölüm sonu bossu son dalgadan önce geldi", m.Name)
		}
		mini := waveSpecOf(m.Waves, EnemyBoss)
		mini.EnemyHP *= m.HPScale
		// Uçanların canı flyingHPScale ile azalır; yine de belirgin fazla olmalı.
		if w.EnemyHP < 1.5*mini.EnemyHP {
			t.Errorf("%s canı %.0f, sıradan boss %.0f: en az 1.5 katı olmalı", boss.Spec().Name, w.EnemyHP, mini.EnemyHP)
		}
		if enemyScale(boss) <= enemyScale(EnemyBoss) {
			t.Errorf("%s sıradan bosstan büyük çizilmeli", boss.Spec().Name)
		}
		if a := boss.Spec().Aura; a == [3]uint8{} {
			t.Errorf("%s parıltı rengi yok", boss.Spec().Name)
		}
	}
	if _, ok := testMap.FinalBoss(); ok {
		t.Error("test haritasında bölüm sonu bossu olmamalı")
	}
}

func TestChapterBossWaveAnnouncesAndCostsManyLives(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	g.wave = maps[0].Waves - 1
	g.startWave()
	if !strings.Contains(g.message, "Bölüm sonu") {
		t.Errorf("boss dalgası duyurulmadı: %q", g.message)
	}
	for range 10 * TPS {
		g.step()
		if len(g.enemies) > 0 {
			break
		}
	}
	if b := g.chapterBoss(); b == nil || b.Kind != EnemyBossLeaf {
		t.Fatal("bölüm sonu bossu sahaya çıkmadı")
	}
	lives := g.lives
	g.enemies[0].Escaped = true
	g.removeFinished()
	if g.lives != lives-chapterBossLives {
		t.Errorf("kaçan boss %d can götürdü, beklenen %d", lives-g.lives, chapterBossLives)
	}
}

func TestTestBarBossButtonCyclesChapterBosses(t *testing.T) {
	g := New(nil)
	g.loadMap(testMapIndex)
	var seen []EnemyKind
	for range 8 {
		seen = append(seen, g.spawnSlotKind(bossSpawnSlot))
		for _, b := range g.buttons() {
			if b.rect == spawnButtonRect(bossSpawnSlot) {
				b.action()
			}
		}
	}
	want := []EnemyKind{EnemyBossLeaf, EnemyBossSting, EnemyBossWasp, EnemyBossGranite, EnemyBossFrost, EnemyBossMagma, EnemyBossDungeon, EnemyBossLeaf}
	if !slices.Equal(seen, want) {
		t.Errorf("boss düğmesi sırası %v, beklenen %v", seen, want)
	}
	if len(g.enemies) != 8 {
		t.Errorf("%d düşman gönderildi, beklenen 8", len(g.enemies))
	}
}

func TestWaveHPUsesKindMultiplier(t *testing.T) {
	for n := 1; n <= 2*len(waveOrder); n++ {
		w := waveSpec(n)
		s := w.Kind.Spec()
		want := (30 + float64(n-1)*12) * or1(s.HP)
		if s.Flying {
			want *= flyingHPScale
		}
		if math.Abs(w.EnemyHP-want) > 1e-9 {
			t.Errorf("dalga %d canı = %v, beklenen %v", n, w.EnemyHP, want)
		}
	}
}

func TestEnemySpecsAreComplete(t *testing.T) {
	for k := range enemyKindCount {
		s := k.Spec()
		if s.Name == "" {
			t.Errorf("tür %d adsız", k)
		}
		if s.Look >= enemyKindCount || s.Look.Spec().Look != s.Look {
			t.Errorf("%s: görünüşü (Look) paketteki bir görsel olmalı", s.Name)
		}
		if s.SplitCount > 0 && s.SplitInto.Spec().SplitCount > 0 {
			t.Errorf("%s: parçalar yeniden bölünmemeli (sonsuz döngü)", s.Name)
		}
	}
}

func TestArmorReducesButNeverBlocksDamage(t *testing.T) {
	e := &Enemy{Kind: EnemyArmored, HP: 100, MaxHP: 100}
	e.Hit(20)
	if want := 100 - (20 - EnemyArmored.Spec().Armor); e.HP != want {
		t.Errorf("büyük vuruş: can = %v, beklenen %v", e.HP, want)
	}
	before := e.HP
	e.Hit(2) // zırhtan küçük vuruş bile en az minArmorDamage oranında işler
	if got := before - e.HP; got != 2*minArmorDamage {
		t.Errorf("küçük vuruşun hasarı = %v, beklenen %v", got, 2*minArmorDamage)
	}
}

func TestHealerHealsNeighboursButNotItself(t *testing.T) {
	healer := &Enemy{Kind: EnemyHealer, HP: 10, MaxHP: 100}
	near := &Enemy{Kind: EnemyLeafbug, Pos: geom.Vec{X: TileSize}, HP: 50, MaxHP: 100}
	far := &Enemy{Kind: EnemyLeafbug, Pos: geom.Vec{X: 5 * TileSize}, HP: 50, MaxHP: 100}
	full := &Enemy{Kind: EnemyLeafbug, Pos: geom.Vec{Y: TileSize}, HP: 99.5, MaxHP: 100}
	all := []*Enemy{healer, near, far, full}

	if !healer.HealPulse(all) {
		t.Fatal("şifacı ilk tikte iyileştirmeli")
	}
	if near.HP != 50+100*EnemyHealer.Spec().Heal || far.HP != 50 || healer.HP != 10 {
		t.Errorf("can: yakın %v, uzak %v, şifacı %v", near.HP, far.HP, healer.HP)
	}
	if full.HP != 100 {
		t.Errorf("can azami canı aşmamalı: %v", full.HP)
	}
	for range healTicks {
		if healer.HealPulse(all) {
			t.Fatal("iyileştirme saniyede bir olmalı")
		}
	}
	if !healer.HealPulse(all) {
		t.Error("bekleme bitince yeniden iyileştirmeli")
	}
}

func TestSplitterSpawnsSparksOnDeath(t *testing.T) {
	g := New(nil)
	sp := EnemySplitter.Spec()
	e := &Enemy{Kind: EnemySplitter, Pos: geom.Vec{X: 300, Y: 200}, Dir: geom.Vec{X: 1},
		MaxHP: 100, Speed: 60 * or1(sp.Speed), Reward: 9, next: 3, traveled: 500}
	g.enemies = []*Enemy{e}
	e.Hit(1000)
	money := g.money
	g.removeFinished()

	if g.money != money+9 {
		t.Errorf("bölünenin ödülü verilmeli: %d", g.money-money)
	}
	if len(g.enemies) != sp.SplitCount {
		t.Fatalf("%d parça çıktı, beklenen %d", len(g.enemies), sp.SplitCount)
	}
	for _, c := range g.enemies {
		if c.Kind != EnemySpark || !c.Active() || c.next != 3 {
			t.Errorf("parça yanlış: %+v", c)
		}
		if c.MaxHP != 100*splitHPShare || c.HP != c.MaxHP {
			t.Errorf("parça canı = %v/%v", c.HP, c.MaxHP)
		}
		if c.Pos.X > e.Pos.X {
			t.Error("parçalar bölünenin önüne geçmemeli")
		}
	}
}

func TestBossCostsMoreLives(t *testing.T) {
	g := New(nil)
	lives := g.lives
	g.enemies = []*Enemy{{Kind: EnemyBoss, Escaped: true}, {Kind: EnemyLeafbug, Escaped: true}}
	g.removeFinished()
	if want := lives - EnemyBoss.Spec().Lives - 1; g.lives != want {
		t.Errorf("can = %d, beklenen %d", g.lives, want)
	}
}

func TestCannonIgnoresFlyers(t *testing.T) {
	ground := &Enemy{Kind: EnemyScorpion}
	air := &Enemy{Kind: EnemyFirewasp}
	if !TowerCannon.CanHit(ground) || TowerCannon.CanHit(air) {
		t.Error("top sadece yerdekileri vurabilmeli")
	}
	if !TowerArrow.CanHit(ground) || !TowerArrow.CanHit(air) {
		t.Error("okçu ikisini de vurabilmeli")
	}

	// Menzilde sadece uçan varsa top ateş etmemeli.
	tw := NewTower(TowerCannon, 5, 5)
	air.Pos = tw.Pos
	if p, _ := tw.Update([]*Enemy{air}); p != nil {
		t.Error("top uçana ateş etmemeli")
	}
}

func TestSplashSkipsFlyers(t *testing.T) {
	center := geom.Vec{X: 100, Y: 100}
	target := &Enemy{Kind: EnemyLeafbug, Pos: center, HP: 100, MaxHP: 100}
	flyer := &Enemy{Kind: EnemyLocust, Pos: center.Add(geom.Vec{Y: flyHeight}), HP: 100, MaxHP: 100}

	p := newProjectile(center, target, NewTower(TowerCannon, 0, 0))
	p.Update([]*Enemy{target, flyer})

	if target.HP == 100 {
		t.Error("yerdeki hedef hasar almalı")
	}
	if flyer.HP != 100 {
		t.Error("patlama uçana işlememeli (gövdesi patlamanın tam üstünde olsa bile)")
	}
}

func TestArrowAimsAtFlyerBody(t *testing.T) {
	air := &Enemy{Kind: EnemyVoidButterfly, Pos: geom.Vec{X: 200, Y: 200}, HP: 1, MaxHP: 1}
	p := newProjectile(geom.Vec{X: 200, Y: 100}, air, NewTower(TowerArrow, 0, 0))
	if p.dest != air.HitPos() || air.HitPos().Y != 200-flyHeight {
		t.Fatalf("ok %v noktasına gidiyor, gövde %v", p.dest, air.HitPos())
	}
	for range 100 {
		if p.Update([]*Enemy{air}) != nil {
			break
		}
	}
	if !air.Dead {
		t.Fatal("ok uçanı vurup öldürmeli")
	}
}

func TestEnemyDirFollowsPath(t *testing.T) {
	l := NewLevel(fallbackPath)
	e := NewEnemy(l, WaveSpec{EnemyHP: 1, EnemySpeed: 4})
	if e.Dir != (geom.Vec{X: 1}) {
		t.Fatalf("başlangıç yönü = %v, sağa olmalı", e.Dir)
	}
	// İlk köşeye (4,2) varıp aşağı dönene kadar yürüt.
	for range 1000 {
		e.Update(l)
		if e.next >= 3 {
			break
		}
	}
	if e.Dir.Y <= 0 {
		t.Fatalf("köşeden sonra yön = %v, aşağı olmalı", e.Dir)
	}
}

func TestUpgradeAndSell(t *testing.T) {
	g := playing()
	g.money = 1000
	g.clickTile(0, 0) // boş karo: sadece kurma menüsü açılır
	if len(g.towers) != 0 || g.selected != nil {
		t.Fatal("boş karoya tık kendiliğinden kule kurmamalı")
	}

	g.buildFromMenu(TowerArrow)
	g.cancel() // kurma modundan çık
	g.clickTile(0, 0)
	tw := g.selected
	finishWork(g, tw)
	if tw == nil || tw.Level != 0 {
		t.Fatalf("kule seçilemedi: %v", tw)
	}

	spec := towerSpecs[TowerArrow]
	for range maxLevel { // sonuncusu en üstte: etkisiz
		g.upgradeSelected()
		if g.branchPick { // III. seviye: önce dal seçilir, para seçince düşer
			g.upgradeSelectedBranch(1)
		}
		finishWork(g, tw)
	}
	if tw.Branch != 1 {
		t.Fatal("seçilen dal kuleye yazılmalı")
	}
	if tw.Level != maxLevel-1 {
		t.Fatalf("seviye = %d, beklenen %d", tw.Level, maxLevel-1)
	}
	spent := spec.Levels[0].Cost + spec.Levels[1].Cost + spec.Levels[2].Cost
	if tw.Invested != spent || g.money != 1000-spent {
		t.Fatalf("harcanan=%d altın=%d, beklenen %d/%d", tw.Invested, g.money, spent, 1000-spent)
	}
	if tw.Stats().Damage <= spec.Levels[0].Damage {
		t.Error("yükseltme hasarı artırmalı")
	}

	before := g.money
	g.sellSelected()
	if len(g.towers) != 0 || g.selected != nil || !g.canBuild(0, 0) {
		t.Fatal("satılan kule kaldırılmalı ve kare boşalmalı")
	}
	if want := before + int(float64(spent)*sellRefund+0.5); g.money != want {
		t.Fatalf("satış sonrası altın = %d, beklenen %d", g.money, want)
	}
}

func TestUpgradeNeedsMoney(t *testing.T) {
	g := playing()
	g.money = towerSpecs[TowerArrow].Levels[0].Cost
	g.tryBuild(TowerArrow, 0, 0)
	g.selected = g.towerAt(0, 0)
	g.upgradeSelected()
	if g.selected.Level != 0 || g.money != 0 {
		t.Fatal("parası yetmeyen yükseltme yapılmamalı")
	}
}

func TestBuildMenu(t *testing.T) {
	g := playing()
	g.money = 1000
	g.clickTile(0, 0)
	if !g.menuOpen || g.menuTX != 0 || g.menuTY != 0 {
		t.Fatal("boş karoya tık kurma menüsünü o karoda açmalı")
	}
	g.clickTile(1, 0)
	if !g.menuOpen || g.menuTX != 1 {
		t.Fatal("başka boş karoya tık menüyü oraya taşımalı")
	}
	g.clickTile(0, 2) // yol: menü kapanır, bir şey seçilmez
	if g.menuOpen || g.selected != nil {
		t.Fatal("kurulamaz karoya tık menüyü kapatmalı")
	}

	g.clickTile(1, 0)
	g.buildFromMenu(TowerCannon)
	tw := g.towerAt(1, 0)
	if tw == nil || tw.Kind != TowerCannon || g.menuOpen {
		t.Fatalf("menüden kurulmalı ve menü kapanmalı: %v açık=%v", tw, g.menuOpen)
	}
	g.clickTile(1, 0)
	if g.menuOpen || g.selected != tw {
		t.Fatal("kuleye tık menü açmamalı, kuleyi seçmeli")
	}

	g.clickTile(0, 0)
	if !g.cancel() || g.menuOpen {
		t.Fatal("cancel kurma menüsünü kapatmalı")
	}
	if g.cancel() {
		t.Fatal("kapatacak bir şey yokken cancel false dönmeli (Esc menüyü açar)")
	}

	g.money = 0
	g.clickTile(0, 0)
	g.buildFromMenu(TowerArrow)
	if g.towerAt(0, 0) != nil || !g.menuOpen {
		t.Fatal("altın yetmezse kurulmamalı, menü açık kalmalı")
	}
}

func TestBuildMenuStaysOnMapAndCoversEveryTower(t *testing.T) {
	g := playing()
	g.money = 1 << 20
	area := image.Rect(0, 0, ScreenWidth, hudTop)
	for _, tile := range [][2]int{{0, 0}, {GridW - 1, 0}, {0, GridH - 1}, {GridW - 1, GridH - 1}, {9, 5}} {
		g.menuOpen, g.menuTX, g.menuTY = true, tile[0], tile[1]
		m := g.buildMenuRect()
		if !m.In(area) {
			t.Errorf("karo %v: menü harita dışına taşıyor: %v", tile, m)
		}
		if m.Overlaps(image.Rect(tile[0]*TileSize, tile[1]*TileSize, (tile[0]+1)*TileSize, (tile[1]+1)*TileSize)) {
			t.Errorf("karo %v: menü kendi karosunu örtüyor", tile)
		}
		bs := g.buildMenuButtons()
		if len(bs) != int(towerKindCount) {
			t.Fatalf("%d düğme, beklenen %d", len(bs), towerKindCount)
		}
		for i, b := range bs {
			if !b.rect.In(m) {
				t.Errorf("%q menünün dışında", b.label)
			}
			for _, o := range bs[i+1:] {
				if b.rect.Overlaps(o.rect) {
					t.Errorf("%q ile %q üst üste", b.label, o.label)
				}
			}
		}
	}
	seen := map[ebiten.Key]bool{}
	for k := range towerKindCount {
		if seen[towerHotkeys[k].key] || towerHotkeys[k].label == "" {
			t.Errorf("%s: kısayol eksik ya da tekrar", k.Spec().Name)
		}
		seen[towerHotkeys[k].key] = true
	}
}

func TestDecorNeverBlocksPathOrItsNeighbours(t *testing.T) {
	for _, m := range maps {
		l := m.Level()
		blocking := 0
		for _, d := range l.Decor {
			if l.IsPath(d.TX, d.TY) {
				t.Errorf("%s: (%d,%d) yolun üstünde süsleme var", m.Name, d.TX, d.TY)
			}
			if d.Kind.Blocks() {
				blocking++
				if l.nearPath(d.TX, d.TY) {
					t.Errorf("%s: (%d,%d) yola komşu karoyu engelliyor", m.Name, d.TX, d.TY)
				}
			}
		}
		if blocking == 0 {
			t.Errorf("%s: haritada hiç ağaç/kaya yok", m.Name)
		}
	}
	g := New(nil)
	for _, d := range g.level.Decor {
		if d.Kind.Blocks() && g.canBuild(d.TX, d.TY) {
			t.Errorf("(%d,%d) ağaç/kaya üstüne kule kurulabiliyor", d.TX, d.TY)
		}
	}
}

func TestWaveDuration(t *testing.T) {
	w := WaveSpec{Count: 11, EnemySpeed: 2}
	// 10 aralık × 0.75 sn = 7.5 sn çıkış + 600 px / (2 px × 60) = 5 sn yürüyüş
	if got := w.Duration(600); got != 13 {
		t.Fatalf("süre = %v, beklenen 13 (12.5 yukarı yuvarlanır)", got)
	}
}

func TestPausedGameDoesNotAdvance(t *testing.T) {
	g := playing()
	g.startWave()
	g.screen = screenPaused
	g.startWave() // duraklatılmışken dalga başlamaz
	if g.wave != 1 {
		t.Fatalf("dalga = %d", g.wave)
	}
	g2 := New(nil) // ana menü
	g2.startWave()
	if g2.waveActive {
		t.Fatal("ana menüdeyken dalga başlamamalı")
	}
}

func TestButtonsFitAndDoNotOverlap(t *testing.T) {
	g := playing()
	g.money = 10000
	g.tryBuild(TowerArrow, 0, 0)
	g.clickTile(0, 0) // yükselt/sat düğmeleri görünsün
	screens := []Screen{screenMenu, screenHelp, screenMapSelect, screenPlaying, screenPaused, screenGameOver, screenVictory, screenSettings}
	for _, sc := range screens {
		g.screen = sc
		bs := g.buttons()
		if len(bs) == 0 {
			t.Errorf("ekran %d: düğme yok", sc)
		}
		for i, a := range bs {
			if !a.rect.In(image.Rect(0, 0, ScreenWidth, ScreenHeight)) {
				t.Errorf("ekran %d: %q ekran dışında: %v", sc, a.label, a.rect)
			}
			for _, b := range bs[i+1:] {
				if a.rect.Overlaps(b.rect) {
					t.Errorf("ekran %d: %q ile %q üst üste", sc, a.label, b.label)
				}
			}
		}
	}
}

func TestMenuButtonsDriveScreens(t *testing.T) {
	g := New(nil)
	g.progress.Record(maps[0].ID, 20) // 2. harita açık olsun
	press := func(label string) {
		t.Helper()
		for _, b := range g.buttons() {
			if b.label == label {
				if !b.enabled {
					t.Fatalf("%q düğmesi kapalı", label)
				}
				b.action()
				return
			}
		}
		t.Fatalf("ekran %d: %q düğmesi yok", g.screen, label)
	}
	press("Oyna")
	if g.screen != screenMapSelect {
		t.Fatal("Oyna harita seçimini açmalı")
	}
	press(maps[1].Name)
	if g.screen != screenPlaying || g.mapIndex != 1 || g.money != maps[1].StartMoney {
		t.Fatal("harita kartı o haritayı başlatmalı")
	}
	g.screen = screenPaused
	press("Devam Et")
	if g.screen != screenPlaying {
		t.Fatal("Devam Et oyuna dönmeli")
	}
	g.lives = 0
	g.step()
	if g.screen != screenGameOver {
		t.Fatal("can bitince oyun bitmeli")
	}
	press("Yeniden Başla")
	if g.screen != screenPlaying || g.lives != startLives || g.wave != 0 || g.mapIndex != 1 {
		t.Fatal("yeniden başla aynı haritayı sıfırlamalı")
	}
	g.screen = screenPaused
	press("Kaydet ve Çık")
	if !g.quit {
		t.Fatal("Kaydet ve Çık oyunu kapatmalı")
	}
}

// Haritaların yolları çizim ve oyun kurallarına uymalı (bkz. maps.go).
func TestMapPathsAreValid(t *testing.T) {
	for _, m := range append(slices.Clone(maps), testMap, tutorialMap) {
		checkPath(t, m.Name, m.Corners())
		if m.Waves < 1 || m.StartMoney < TowerArrow.BuildCost() || m.HPScale <= 0 {
			t.Errorf("%s: dalga/altın/zorluk değerleri geçersiz", m.Name)
		}
	}
}

// checkPath, yolun maps.go'daki kurallara uyduğunu denetler.
func checkPath(t *testing.T, name string, p [][2]int) {
	t.Helper()
	outside := func(c [2]int) bool { return !inBounds(c[0], c[1]) }
	if len(p) < 2 || !outside(p[0]) || !outside(p[len(p)-1]) {
		t.Errorf("%s: yol harita dışından girip harita dışına çıkmalı", name)
		return
	}
	// Yolu karo karo aç; her parça yatay/dikey ve en az 2 karo olmalı.
	var tiles [][2]int
	for i := 0; i+1 < len(p); i++ {
		a, b := p[i], p[i+1]
		if a[0] != b[0] && a[1] != b[1] {
			t.Errorf("%s: %v -> %v çapraz", name, a, b)
			continue
		}
		if n := abs(b[0]-a[0]) + abs(b[1]-a[1]); n < 2 {
			t.Errorf("%s: %v -> %v çok kısa, köşe yayı sığmaz", name, a, b)
		}
		dx, dy := sign(b[0]-a[0]), sign(b[1]-a[1])
		for c := a; c != b; c = [2]int{c[0] + dx, c[1] + dy} {
			tiles = append(tiles, c)
		}
	}
	// Yolda birbirinden uzak (3+ adım) iki karo yan yana olmamalı:
	// olursa kollar birleşir ya da yol kendini keser.
	for i := range tiles {
		for j := i + 3; j < len(tiles); j++ {
			a, b := tiles[i], tiles[j]
			if abs(a[0]-b[0])+abs(a[1]-b[1]) < 2 {
				t.Errorf("%s: %v ile %v arasında çim kalmıyor", name, a, b)
				return
			}
		}
	}
}

// Üretilen her yol kurallara uymalı, makul uzunlukta olmalı ve yedek
// yola düşmemeli (düşüyorsa üretici bir şeyi gözden kaçırıyor).
func TestGeneratedPathsAreValid(t *testing.T) {
	for seed := uint64(1); seed <= 2000; seed++ {
		p := GeneratePath(seed)
		name := fmt.Sprintf("seed %d", seed)
		checkPath(t, name, p)
		if slices.Equal(p, fallbackPath) {
			t.Errorf("%s: yedek yola düştü", name)
		}
		if n := pathTiles(p); n < pathMinTiles || n > pathMaxTiles {
			t.Errorf("%s: yol %d karo", name, n)
		}
		if turns := len(p) - 2; turns < pathMinTurns || turns > pathMaxTurns {
			t.Errorf("%s: %d dönüş", name, turns)
		}
		if p[0][1] == GridH {
			t.Errorf("%s: yol alttan (panelin altından) girmemeli", name)
		}
		if t.Failed() {
			return
		}
	}
}

// Aynı tohum hep aynı yolu verir; farklı tohumlar çoğunlukla farklı yollar.
func TestGeneratePathIsDeterministic(t *testing.T) {
	if !slices.Equal(GeneratePath(42), GeneratePath(42)) {
		t.Fatal("aynı tohum farklı yol verdi")
	}
	seen := map[string]bool{}
	for seed := uint64(1); seed <= 200; seed++ {
		seen[fmt.Sprint(GeneratePath(seed))] = true
	}
	if len(seen) < 195 {
		t.Fatalf("200 tohumdan sadece %d farklı yol çıktı", len(seen))
	}
}

// Bölümlerin tohumları açıklamalarına göre seçildi: değişirse oyuncunun
// kazandığı harita da değişir. Bu test, tohum ya da üretici değişince
// açıklamaların hâlâ doğru olduğunu hatırlatır.
func TestChapterPathsMatchDescriptions(t *testing.T) {
	byID := map[string][][2]int{}
	longest := ""
	for _, m := range maps {
		byID[m.ID] = m.Corners()
		if longest == "" || pathTiles(byID[m.ID]) > pathTiles(byID[longest]) {
			longest = m.ID
		}
	}
	if longest != "vadi" {
		t.Errorf("en uzun yol Yılan Vadisi'nin olmalı, %s'in", longest)
	}
	for _, id := range []string{"sonbahar", "buzul"} {
		if byID[id][0][1] != -1 {
			t.Errorf("%s: yol kuzeyden (üstten) girmeli", id)
		}
	}
	if n := pathTiles(byID["volkan"]); n > 45 {
		t.Errorf("Volkan Ağzı'nın yolu kısa olmalı (%d karo)", n)
	}
}

// Açıklama kartın genişliğine sığmalı.
func TestMapDescriptionsFitCard(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		for _, m := range maps {
			w, _ := text.Measure(m.Desc, uiFace, 0)
			if w*textBody > cardW-24 {
				t.Errorf("%s: açıklama karta sığmıyor (%v px)", m.Name, w*textBody)
			}
		}
	})
}

func TestMapScalesEnemyHP(t *testing.T) {
	g := New(nil)
	g.loadMap(len(maps) - 1)
	base, scaled := waveSpec(3).EnemyHP, g.waveFor(3).EnemyHP
	if want := base * maps[len(maps)-1].HPScale; scaled != want {
		t.Fatalf("can = %v, beklenen %v", scaled, want)
	}
}

// Son dalgayı atlatmak haritayı kazandırır; kazanılan haritalar
// başka haritaya geçince unutulmaz.
func TestClearingLastWaveWinsMap(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	g.wave = maps[0].Waves - 1
	g.startWave()
	g.toSpawn = 0 // düşman çıkmadan dalga bitsin
	g.step()
	if g.screen != screenVictory || !g.cleared(0) {
		t.Fatalf("ekran = %d, kazanıldı = %v", g.screen, g.cleared(0))
	}
	for _, b := range g.buttons() {
		if b.label == "Sonraki Harita" {
			b.action()
		}
	}
	if g.screen != screenPlaying || g.mapIndex != 1 || g.wave != 0 {
		t.Fatal("Sonraki Harita bir sonraki haritayı başlatmalı")
	}
	if !g.cleared(0) {
		t.Fatal("kazanılan harita unutuldu")
	}
}

func TestWaveBeforeLastDoesNotWin(t *testing.T) {
	g := playing()
	g.startWave()
	g.toSpawn = 0
	g.step()
	if g.screen != screenPlaying || g.waveActive {
		t.Fatal("ilk dalga bitince oyun sürmeli")
	}
}

// winMap, i. haritanın son dalgasını hemen bitirir.
func winMap(g *Game, i, lives int) {
	g.loadMap(i)
	g.lives = lives
	g.wave = maps[i].Waves - 1
	g.startWave()
	g.toSpawn = 0
	g.step()
}

func TestOnlyFirstMapIsUnlockedAtStart(t *testing.T) {
	g := New(nil)
	g.screen = screenMapSelect
	for i, b := range g.buttons()[:len(maps)] {
		if b.enabled != (i == 0) {
			t.Errorf("%s: açık = %v", maps[i].Name, b.enabled)
		}
	}
}

func TestWinningUnlocksNextMapAndPersists(t *testing.T) {
	g := New(nil)
	var saved []save.Progress
	g.UseProgress(withAllAchievements(save.New()), func(p save.Progress) error {
		if p.Run == nil { // dalga başı kayıtları değil, zafer kayıtları
			saved = append(saved, p)
		}
		return nil
	})
	winMap(g, 0, 12)
	if !g.unlocked(1) || g.unlocked(2) {
		t.Fatal("1. harita kazanılınca sadece 2. harita açılmalı")
	}
	// İlk zafer: 3 × 10 dalga × 1 + 12 can = 42 elmas.
	if len(saved) != 1 || saved[0].Best[maps[0].ID] != 12 || saved[0].Gems != 42 {
		t.Fatalf("zafer ve elması kaydedilmeli: %+v", saved)
	}
	winMap(g, 0, 5) // daha kötü sonuç: rekor değil ama elmas geldi, yine yazılır
	if len(saved) != 2 || saved[1].Best[maps[0].ID] != 12 || saved[1].Gems != 42+(30+5)/2 {
		t.Fatalf("tekrar zaferi yarım elmas vermeli, rekoru bozmamalı: %+v", saved[1])
	}
	winMap(g, 0, 20)
	if len(saved) != 3 || g.progress.Best[maps[0].ID] != 20 {
		t.Fatal("yeni rekor kaydedilmeli")
	}
}

func TestSaveErrorIsShownToPlayer(t *testing.T) {
	g := New(nil)
	g.UseProgress(save.New(), func(save.Progress) error { return errors.New("disk dolu") })
	winMap(g, 0, 10)
	if g.screen != screenVictory || g.message != "İlerleme kaydedilemedi!" {
		t.Fatalf("ekran = %d, mesaj = %q", g.screen, g.message)
	}
	if !g.unlocked(1) {
		t.Fatal("kayıt yazılamasa da bu oturumda sonraki harita açılmalı")
	}
}

func TestProgressSurvivesMapChanges(t *testing.T) {
	g := New(nil)
	p := save.New()
	p.Record(maps[1].ID, 9)
	g.UseProgress(p, nil)
	g.loadMap(0)
	g.restart()
	if !g.cleared(1) || !g.unlocked(2) {
		t.Fatal("harita değişince ilerleme kaybolmamalı")
	}
}

func TestMapIDsAreUniqueAndSet(t *testing.T) {
	seen := map[string]bool{}
	for _, m := range maps {
		if m.ID == "" || seen[m.ID] {
			t.Errorf("%s: kimlik boş ya da tekrar ediyor: %q", m.Name, m.ID)
		}
		seen[m.ID] = true
	}
}

// Hangi kule kimi vurabilir: tek kural CanHit'te.
func TestTowerTargetMatrix(t *testing.T) {
	ground := &Enemy{Kind: EnemyLeafbug}
	air := &Enemy{Kind: EnemyFirewasp}
	want := map[TowerKind][2]bool{ // {yer, hava}
		TowerArrow:    {true, true},
		TowerCannon:   {true, false},
		TowerTesla:    {true, true},
		TowerMage:     {true, true},
		TowerMissile:  {false, true},
		TowerShock:    {true, true},
		TowerPoison:   {true, true},
		TowerBallista: {true, true},
		TowerIce:      {true, true},
		TowerSniper:   {true, true},
		TowerTotem:    {false, false}, // saldırmaz
		TowerBomber:   {true, false},  // bomba yere düşer
		TowerBarracks: {true, false},  // askerler uçanlara yetişemez
	}
	for k := range towerKindCount {
		w, ok := want[k]
		if !ok {
			t.Errorf("%s: beklenen hedef türü yazılmamış", k.Spec().Name)
			continue
		}
		if got := [2]bool{k.CanHit(ground), k.CanHit(air)}; got != w {
			t.Errorf("%s: yer/hava = %v, beklenen %v", k.Spec().Name, got, w)
		}
	}
}

// Her kule türünün adı, açıklaması, tuşu ve mantıklı değerleri olmalı.
func TestTowerSpecsAreComplete(t *testing.T) {
	for k := range towerKindCount {
		s := k.Spec()
		if s.Name == "" || s.Desc == "" || towerHotkeys[k].label == "" {
			t.Errorf("tür %d: ad/açıklama/tuş eksik", k)
		}
		// Görünüş, paketteki sekiz setten birine (kendi kendini gösteren
		// bir türe) bağlı olmalı; yoksa towerArt sessizce okçuyu çizer.
		if s.Look.Spec().Look != s.Look || s.Look >= TowerIce {
			t.Errorf("%s: görünüş (Look) bir görsel seti değil", s.Name)
		}
		for i, lv := range s.Levels {
			switch {
			case lv.Cost <= 0:
				t.Errorf("%s seviye %d: bedel yok", s.Name, i+1)
			case k.Support():
				if lv.Buff <= 0 && (lv.Units <= 0 || lv.UnitHP <= 0 || lv.Damage <= 0) {
					t.Errorf("%s seviye %d: destek kulesinin etkisi yok", s.Name, i+1)
				}
			case lv.Range <= 0 || lv.Cooldown <= 0:
				t.Errorf("%s seviye %d: menzil/bekleme geçersiz", s.Name, i+1)
			}
			if i > 0 && lv.Range < s.Levels[i-1].Range {
				t.Errorf("%s seviye %d: yükseltme menzili küçültmemeli", s.Name, i+1)
			}
		}
		if s.Attack == attackBullet && s.BulletSpeed <= 0 {
			t.Errorf("%s: mermi hızı yok", s.Name)
		}
		if s.Attack == attackChain && s.Levels[0].Chain < 2 {
			t.Errorf("%s: zincir en az iki hedefe sekmeli", s.Name)
		}
	}
}

func TestTeslaChainsToNearbyEnemiesOnce(t *testing.T) {
	tw := NewTower(TowerTesla, 5, 5)
	stats := tw.Stats()
	at := func(dx float64, traveled float64) *Enemy {
		return &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: dx}), HP: 1000, MaxHP: 1000, traveled: traveled}
	}
	first := at(TileSize, 500) // en önde: ilk hedef
	second := at(2*TileSize, 100)
	third := at(3*TileSize, 50)
	far := at(3*TileSize+chainRange+1, 10) // zincirin erişemeyeceği kadar uzak

	p, fx := tw.Update([]*Enemy{second, first, third, far})
	if p != nil {
		t.Fatal("şimşek mermi atmamalı, anında vurmalı")
	}
	dmg := stats.Damage
	for i, e := range []*Enemy{first, second, third} {
		if want := 1000 - dmg; e.HP != want {
			t.Errorf("%d. hedef: can = %v, beklenen %v", i+1, e.HP, want)
		}
		dmg *= chainFalloff
	}
	if far.HP != 1000 {
		t.Error("zincir menzili dışındaki düşman vurulmamalı")
	}
	if bolts := countStyle(fx, effectBolt); bolts != 3 {
		t.Errorf("yıldırım sayısı = %d, beklenen 3", bolts)
	}
}

func TestTeslaChainStopsAtMaxTargets(t *testing.T) {
	tw := NewTower(TowerTesla, 5, 5)
	var enemies []*Enemy
	for i := range 10 {
		enemies = append(enemies, &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: float64(i * 20)}), HP: 1000, MaxHP: 1000})
	}
	tw.Update(enemies)
	hit := 0
	for _, e := range enemies {
		if e.HP < 1000 {
			hit++
		}
	}
	if hit != tw.Stats().Chain {
		t.Fatalf("%d düşman vuruldu, en çok %d olmalı", hit, tw.Stats().Chain)
	}
}

func TestMissileIgnoresGroundEnemies(t *testing.T) {
	tw := NewTower(TowerMissile, 5, 5)
	ground := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos, HP: 100, MaxHP: 100}
	if p, _ := tw.Update([]*Enemy{ground}); p != nil {
		t.Fatal("füze yerdekine ateş etmemeli")
	}
	air := &Enemy{Kind: EnemyFirewasp, Pos: tw.Pos, HP: 100, MaxHP: 100}
	if p, _ := tw.Update([]*Enemy{ground, air}); p == nil || p.target != air {
		t.Fatal("füze uçana ateş etmeli")
	}
}

func TestShockPulseDamagesAndSlowsEveryoneInRange(t *testing.T) {
	tw := NewTower(TowerShock, 5, 5)
	stats := tw.Stats()
	in1 := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos, HP: 100, MaxHP: 100, Speed: 2}
	in2 := &Enemy{Kind: EnemyFirewasp, Pos: tw.Pos.Add(geom.Vec{X: stats.Range - 1}), HP: 100, MaxHP: 100, Speed: 2}
	out := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: stats.Range + 1}), HP: 100, MaxHP: 100, Speed: 2}

	_, fx := tw.Update([]*Enemy{in1, in2, out})
	for _, e := range []*Enemy{in1, in2} {
		if e.HP != 100-stats.Damage || !e.Slowed() {
			t.Errorf("menzildeki düşman: can = %v, yavaş = %v", e.HP, e.Slowed())
		}
	}
	if out.HP != 100 || out.Slowed() {
		t.Error("menzil dışındaki etkilenmemeli")
	}
	if countStyle(fx, effectPulse) != 1 {
		t.Error("bir dalga efekti çıkmalı")
	}
}

func TestSlowReducesSpeedThenWearsOff(t *testing.T) {
	l := NewLevel(fallbackPath)
	e := NewEnemy(l, WaveSpec{EnemyHP: 10, EnemySpeed: 2})
	e.Slow(0.5, 3)
	before := e.Progress()
	e.Update(l)
	if got := e.Progress() - before; got != 1 {
		t.Fatalf("yavaşken adım = %v, beklenen 1", got)
	}
	e.Update(l)
	e.Update(l)
	before = e.Progress()
	e.Update(l)
	if got := e.Progress() - before; got != 2 || e.Slowed() {
		t.Fatalf("yavaşlık bitince adım = %v (yavaş=%v), beklenen 2", got, e.Slowed())
	}
}

// Üst üste yavaşlatma çarpılmaz: en güçlüsü geçerli, süre en uzunu.
func TestSlowDoesNotStack(t *testing.T) {
	e := &Enemy{}
	e.Slow(0.5, 60)
	e.Slow(0.5, 30)
	e.Slow(0.7, 90)
	if e.slowFactor != 0.5 || e.slowTicks != 90 {
		t.Fatalf("çarpan = %v, süre = %d", e.slowFactor, e.slowTicks)
	}
}

func countStyle(fx []*Effect, s effectStyle) int {
	n := 0
	for _, f := range fx {
		if f.Style == s {
			n++
		}
	}
	return n
}

// finishWork, kulenin inşaatı/yükseltmesi bitene kadar oyunu ilerletir.
func finishWork(g *Game, tw *Tower) {
	for tw.Busy() {
		g.step()
	}
}

func TestTowerIsBuiltOverTimeAndDoesNotFireMeanwhile(t *testing.T) {
	g := playing()
	g.money = 1000
	g.tryBuild(TowerArrow, 0, 0)
	tw := g.towerAt(0, 0)
	if !tw.Busy() {
		t.Fatal("kule hemen hazır olmamalı, önce inşa edilmeli")
	}
	enemy := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos, HP: 100, MaxHP: 100}
	for range workTicks[0] - 1 {
		if p, _ := tw.Update([]*Enemy{enemy}); p != nil {
			t.Fatal("inşaat sürerken kule ateş etmemeli")
		}
	}
	_, fx := tw.Update([]*Enemy{enemy})
	if tw.Busy() || countStyle(fx, effectPoof) != 1 {
		t.Fatal("süre dolunca kule hazır olmalı ve bitiş tozu kalkmalı")
	}
	if p, _ := tw.Update([]*Enemy{enemy}); p == nil {
		t.Fatal("hazır kule hemen ateş etmeli")
	}
}

func TestUpgradeTakesTimeAndCannotBeStacked(t *testing.T) {
	tw := NewTower(TowerArrow, 0, 0)
	tw.Upgrade()
	if tw.Level != 0 || !tw.Upgrading() {
		t.Fatal("yükseltme anında olmamalı")
	}
	invested := tw.Invested
	tw.Upgrade() // sürerken ikinci yükseltme etkisiz
	if tw.Invested != invested || tw.CanUpgrade() {
		t.Fatal("yükseltme sürerken yeniden yükseltilememeli")
	}
	for range workTicks[1] {
		tw.Update(nil)
	}
	if tw.Level != 1 || tw.Busy() {
		t.Fatalf("süre sonunda seviye = %d, meşgul = %v", tw.Level, tw.Busy())
	}
}

func TestCancellingConstructionRefundsEverything(t *testing.T) {
	g := playing()
	g.money = 500
	g.tryBuild(TowerMage, 0, 0)
	g.cancel()
	g.clickTile(0, 0)
	g.sellSelected()
	if g.money != 500 {
		t.Fatalf("kurulum iptali tam iade etmeli: altın = %d", g.money)
	}
	if len(g.effects) != 1 || g.effects[0].Style != effectCollapse {
		t.Fatal("satılan kule yıkılış efekti bırakmalı")
	}
}

func TestPoisonDamagesOverTimeAndIgnoresArmor(t *testing.T) {
	l := testLevel()
	e := &Enemy{Kind: EnemyArmored, HP: 100, MaxHP: 100, Speed: 0, next: 1}
	e.Poison(30, TPS)   // saniyede 30, 1 saniye
	e.Poison(10, 2*TPS) // zayıf zehir güçlüyü ezmez, sadece süreyi uzatır
	for range TPS {
		e.Update(l)
	}
	if math.Abs(e.HP-70) > 1e-6 {
		t.Errorf("1 sn sonra can = %v, beklenen 70 (zehir zırhı delmeli)", e.HP)
	}
	for range TPS * 3 {
		e.Update(l)
	}
	if e.Poisoned() || math.Abs(e.HP-40) > 1e-6 {
		t.Errorf("zehir 2 sn sürmeli: can %v, zehirli %v", e.HP, e.Poisoned())
	}
}

func TestPoisonCanKill(t *testing.T) {
	g := New(nil)
	e := &Enemy{Kind: EnemyLeafbug, HP: 5, MaxHP: 5, Reward: 7, next: 1}
	e.Poison(60, TPS)
	g.enemies = []*Enemy{e}
	money := g.money
	for range TPS {
		e.Update(testLevel())
	}
	g.removeFinished()
	if !e.Dead || g.money != money+7 {
		t.Errorf("zehirle ölen düşman ödül vermeli: ölü %v, altın +%d", e.Dead, g.money-money)
	}
}

func TestPoisonTowerPoisonsSplashArea(t *testing.T) {
	tw := NewTower(TowerPoison, 0, 0)
	center := geom.Vec{X: 300, Y: 300}
	target := &Enemy{Kind: EnemyLeafbug, Pos: center, HP: 100, MaxHP: 100}
	near := &Enemy{Kind: EnemyFirewasp, Pos: center.Add(geom.Vec{Y: flyHeight}), HP: 100, MaxHP: 100}
	far := &Enemy{Kind: EnemyLeafbug, Pos: center.Add(geom.Vec{X: 4 * TileSize}), HP: 100, MaxHP: 100}
	p := newProjectile(center, target, tw)
	p.Update([]*Enemy{target, near, far})
	if !target.Poisoned() || !near.Poisoned() || far.Poisoned() {
		t.Errorf("zehirli: hedef %v, yakın uçan %v, uzak %v", target.Poisoned(), near.Poisoned(), far.Poisoned())
	}
}

func TestBallistaPiercesALine(t *testing.T) {
	tw := NewTower(TowerBallista, 0, 0)
	stats := tw.Stats()
	from := geom.Vec{X: 100, Y: 100}
	var line []*Enemy
	for i := range stats.Pierce + 2 { // hakkından fazla düşman sırada
		line = append(line, &Enemy{Kind: EnemyLeafbug, Pos: from.Add(geom.Vec{X: float64(40 + i*20)}), HP: 1000, MaxHP: 1000})
	}
	aside := &Enemy{Kind: EnemyLeafbug, Pos: from.Add(geom.Vec{X: 80, Y: 2 * TileSize}), HP: 1000, MaxHP: 1000}
	enemies := append(slices.Clone(line), aside)

	p := newProjectile(from, line[0], tw)
	for i := 0; !p.Done && i < 1000; i++ {
		p.Update(enemies)
	}
	hit := 0
	for _, e := range line {
		switch e.HP {
		case 1000 - stats.Damage:
			hit++
		case 1000:
		default:
			t.Errorf("bir düşman birden çok vuruldu: can %v", e.HP)
		}
	}
	if hit != stats.Pierce {
		t.Errorf("%d düşman vuruldu, beklenen %d (delme hakkı)", hit, stats.Pierce)
	}
	if aside.HP != 1000 {
		t.Error("yolun dışındaki düşman vurulmamalı")
	}
}

func TestBallistaBoltStopsAtItsReach(t *testing.T) {
	tw := NewTower(TowerBallista, 0, 0)
	from := geom.Vec{X: 100, Y: 100}
	target := &Enemy{Kind: EnemyLeafbug, Pos: from.Add(geom.Vec{X: 2000}), HP: 10, MaxHP: 10}
	p := newProjectile(from, target, tw)
	for i := 0; !p.Done && i < 1000; i++ {
		p.Update([]*Enemy{target})
	}
	if !p.Done || target.HP != 10 {
		t.Fatalf("ok menzil dışına kadar uçmamalı: bitti %v, can %v", p.Done, target.HP)
	}
	if d := p.Pos.Dist(from); math.Abs(d-tw.Stats().Range*pierceReach) > 1e-6 {
		t.Errorf("ok %v piksel gitti, beklenen %v", d, tw.Stats().Range*pierceReach)
	}
}

func testLevel() *Level { return NewLevel(fallbackPath) }

func TestTestModeGivesUnlimitedGoldAndOpensMaps(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	g.SetTestMode(true)
	g.money = 0
	tx, ty := firstBuildableTile(t, g)
	g.tryBuild(TowerBallista, tx, ty)
	tw := g.towerAt(tx, ty)
	if tw == nil || g.money != 0 {
		t.Fatalf("test modunda parasız kurulabilmeli ve altın azalmamalı: kule %v, altın %d", tw, g.money)
	}
	finishWork(g, tw)
	g.selected = tw
	g.upgradeSelected()
	if !tw.Upgrading() || g.money != 0 {
		t.Errorf("test modunda parasız yükseltilebilmeli: yükseltiliyor %v, altın %d", tw.Upgrading(), g.money)
	}
	for i := range maps {
		if !g.unlocked(i) {
			t.Errorf("test modunda %s açık olmalı", maps[i].Name)
		}
	}
}

func TestTestModeDoesNotSaveProgress(t *testing.T) {
	g := New(nil)
	saved := false
	g.UseProgress(save.Progress{}, func(save.Progress) error { saved = true; return nil })
	g.loadMap(0)
	g.SetTestMode(true)
	g.win()
	g.SetTestMode(false)
	if saved || g.cleared(0) {
		t.Error("test modunda kazanılan harita ilerlemeye işlenmemeli")
	}
}

func firstBuildableTile(t *testing.T, g *Game) (int, int) {
	t.Helper()
	for tx := range GridW {
		for ty := range GridH {
			if g.canBuild(tx, ty) {
				return tx, ty
			}
		}
	}
	t.Fatal("kurulabilir karo yok")
	return 0, 0
}

// Test modu menüde açılır, sonra harita seçilir: yeni harita modu korumalı.
func TestTestModeSurvivesMapLoadAndRestart(t *testing.T) {
	g := New(nil)
	g.SetTestMode(true) // ana menüde
	g.loadMap(1)        // harita seçimi
	if !g.testMode {
		t.Fatal("harita yüklenince test modu kapanmamalı")
	}
	g.restart()
	if !g.testMode {
		t.Fatal("yeniden başlayınca test modu kapanmamalı")
	}
	if !g.canAfford(1_000_000) {
		t.Error("test modunda her bedel ödenebilmeli")
	}
}

func TestTestMapHasEveryTowerAtEveryLevel(t *testing.T) {
	g := New(nil)
	g.SetTestMode(true)
	g.loadMap(testMapIndex)
	if len(g.towers) != int(towerKindCount)*maxLevel {
		t.Fatalf("%d kule var, beklenen %d", len(g.towers), int(towerKindCount)*maxLevel)
	}
	for k := range towerKindCount {
		for lvl := range maxLevel {
			tx, ty := testTowerTile(k, lvl)
			tw := g.towerAt(tx, ty)
			if tw == nil || tw.Kind != k || tw.Level != lvl || tw.Busy() {
				t.Errorf("%s %d. seviye (%d,%d): %+v", k.Spec().Name, lvl+1, tx, ty, tw)
				continue
			}
			if g.level.IsPath(tx, ty) {
				t.Errorf("%s yolun üstünde", k.Spec().Name)
			}
			// En kısa menzilli kule de yola yetişmeli: altındaki karo yol.
			if !g.level.IsPath(tx, ty+1) {
				t.Errorf("%s %d. seviye: altından yol geçmiyor", k.Spec().Name, lvl+1)
			}
		}
	}
	if g.hasNextMap() {
		t.Error("test haritasından sonra harita olmamalı")
	}
	if g.lives != testMap.StartLives {
		t.Errorf("can = %d, beklenen %d", g.lives, testMap.StartLives)
	}
}

func TestTestMapIsOnlyOfferedInTestMode(t *testing.T) {
	g := New(nil)
	g.screen = screenMapSelect
	has := func() bool {
		for _, b := range g.buttons() {
			if strings.HasPrefix(b.label, "Test Haritası") {
				return true
			}
		}
		return false
	}
	if has() {
		t.Error("test modu kapalıyken test haritası görünmemeli")
	}
	g.SetTestMode(true)
	if !has() {
		t.Error("test modunda test haritası seçilebilmeli")
	}
}

func TestWinningTestMapDoesNotSave(t *testing.T) {
	g := New(nil)
	saved := false
	g.UseProgress(save.Progress{}, func(save.Progress) error { saved = true; return nil })
	g.loadMap(testMapIndex) // test modu kapalı olsa bile
	g.win()
	if saved {
		t.Error("test haritası kayda işlenmemeli")
	}
}

func TestSpawnTestEnemiesUsesChosenKindAndStrength(t *testing.T) {
	g := New(nil)
	g.SetTestMode(true)
	g.loadMap(testMapIndex)
	g.setTestWave(25)
	g.spawnTestEnemies(EnemyBoss, 3)

	if len(g.enemies) != 3 {
		t.Fatalf("%d düşman doğdu, beklenen 3", len(g.enemies))
	}
	want := waveSpecOf(25, EnemyBoss)
	for i, e := range g.enemies {
		if e.Kind != EnemyBoss || e.MaxHP != want.EnemyHP || e.Speed != want.EnemySpeed {
			t.Errorf("%d. düşman: tür %s, can %v (beklenen %v)", i, e.Kind.Spec().Name, e.MaxHP, want.EnemyHP)
		}
		if i > 0 && e.Pos == g.enemies[i-1].Pos {
			t.Error("aynı anda gönderilenler üst üste doğmamalı")
		}
	}
	// Gönderilenler yolu normal yürüyüp kaçabilmeli (kuleler kaldırılır,
	// yoksa 24 kule onları yolda öldürür).
	g.towers = nil
	for range 100_000 {
		g.step()
		if len(g.enemies) == 0 {
			break
		}
	}
	// Test modunda can sınırsız: kaçan düşman can götürmez.
	if len(g.enemies) != 0 || g.lives != testMap.StartLives {
		t.Errorf("kalan %d düşman, can %d", len(g.enemies), g.lives)
	}
}

func TestTestWaveIsClamped(t *testing.T) {
	g := New(nil)
	g.loadMap(testMapIndex)
	if g.testWave != 1 {
		t.Fatalf("başlangıç gücü = %d, beklenen 1", g.testWave)
	}
	g.setTestWave(0)
	if g.testWave != 1 {
		t.Errorf("güç 1'in altına inmemeli: %d", g.testWave)
	}
	g.setTestWave(1000)
	if g.testWave != testMap.Waves {
		t.Errorf("güç dalga sayısını aşmamalı: %d", g.testWave)
	}
}

func TestSpawnButtonsOnlyOnTestMap(t *testing.T) {
	count := func(g *Game) int {
		n := 0
		for _, b := range g.buttons() {
			for slot := range spawnSlots {
				if b.rect == spawnButtonRect(slot) {
					n++
				}
			}
		}
		return n
	}
	g := New(nil)
	g.loadMap(0)
	if n := count(g); n != 0 {
		t.Errorf("normal haritada %d gönderme düğmesi var", n)
	}
	g.loadMap(testMapIndex)
	if n := count(g); n != spawnSlots {
		t.Errorf("test haritasında %d gönderme düğmesi var, beklenen %d", n, spawnSlots)
	}
	_, _, plus := testWaveRects()
	if plus.Max.X > ScreenWidth {
		t.Errorf("güç düğmeleri ekrana sığmıyor: %d > %d", plus.Max.X, ScreenWidth)
	}
}

// Silah, seviyeyle uzayan kaidenin yuvasında kalmalı: her seviyede
// weaponLiftPerLevel kadar yukarı çıkar, yatayda karonun ortasında kalır.
func TestWeaponRisesWithLevel(t *testing.T) {
	for k := range towerKindCount {
		tw := NewTower(k, 5, 5)
		prev := tw.WeaponPos()
		for lvl := 1; lvl < maxLevel; lvl++ {
			tw.Level = lvl
			p := tw.WeaponPos()
			if p.X != tw.Pos.X || prev.Y-p.Y != weaponLiftPerLevel {
				t.Errorf("%s %d. seviye: silah %v, önceki %v", k.Spec().Name, lvl+1, p, prev)
			}
			prev = p
		}
	}
}

// Harita eklendikçe seçim ekranı taşmamalı: bütün kartlar ve "Geri" ekranda.
func TestMapSelectFitsOnScreen(t *testing.T) {
	g := New(nil)
	g.SetTestMode(true) // test haritası düğmesi de görünsün
	g.screen = screenMapSelect
	screen := image.Rect(0, 0, ScreenWidth, ScreenHeight)
	for _, b := range g.buttons() {
		if !b.rect.In(screen) {
			t.Errorf("%q ekrandan taşıyor: %v", b.label, b.rect)
		}
	}
}

// maps kolaydan zora sıralıdır: kilitler bu sırayla açılır. Zorluğu can
// çarpanı tek başına belirlemez (kısa yol da zorlaştırır; bkz. Sonbahar
// Ormanı), ama sonraki harita hiçbir zaman daha az dalga sürmez.
func TestMapsGetHarder(t *testing.T) {
	for i := 1; i < len(maps); i++ {
		if maps[i].Waves < maps[i-1].Waves {
			t.Errorf("%s, %s'den kolay olmamalı", maps[i].Name, maps[i-1].Name)
		}
	}
}

func TestWindowSizeFitsMonitorAndKeepsAspect(t *testing.T) {
	aspect := float64(ScreenWidth) / ScreenHeight
	for _, m := range [][2]int{{1920, 1080}, {1366, 768}, {2560, 1440}, {3840, 2160}, {1280, 1024}, {800, 600}} {
		w, h := WindowSize(m[0], m[1])
		if float64(w) > windowFillW*float64(m[0]) || float64(h) > windowFillH*float64(m[1]) {
			t.Errorf("%dx%d ekranda pencere %dx%d sığmıyor", m[0], m[1], w, h)
		}
		if got := float64(w) / float64(h); math.Abs(got-aspect) > 0.01 {
			t.Errorf("%dx%d ekranda oran bozuldu: %.3f (beklenen %.3f)", m[0], m[1], got, aspect)
		}
	}
	// Büyük ekranda pencere iç çözünürlükten büyük açılmalı (küçük kalmasın).
	if w, _ := WindowSize(1920, 1080); w <= ScreenWidth {
		t.Errorf("1920x1080 ekranda pencere büyümedi: %d", w)
	}
	if w, h := WindowSize(0, 0); w != ScreenWidth || h != ScreenHeight {
		t.Errorf("monitör bilinmiyorsa iç çözünürlük kullanılmalı: %dx%d", w, h)
	}
}

func TestIceFreezesWithoutPermaFreeze(t *testing.T) {
	l := testLevel()
	e := NewEnemy(l, WaveSpec{Kind: EnemyLeafbug, EnemyHP: 1000, EnemySpeed: 2})
	e.Freeze(10)
	start := e.Pos
	for range 10 {
		e.Update(l)
	}
	if e.Pos != start || e.Frozen() {
		t.Fatalf("donmuş düşman yürümemeli ve süre sonunda çözülmeli: konum %v→%v donuk=%v", start, e.Pos, e.Frozen())
	}
	e.Freeze(10)
	if e.Frozen() {
		t.Fatal("yeni çözülen düşman hemen yeniden donmamalı (bağışıklık)")
	}
	for range freezeImmuneTicks {
		e.Update(l)
	}
	if e.Pos == start {
		t.Fatal("çözülen düşman yürümeli")
	}
	e.Freeze(10)
	e.Freeze(100) // donukken süre uzamaz
	if e.freezeTicks != 10 {
		t.Fatalf("donma süresi üst üste binmemeli: %d", e.freezeTicks)
	}

	boss := NewEnemy(l, WaveSpec{Kind: EnemyBoss, EnemyHP: 1000, EnemySpeed: 2})
	boss.Freeze(100)
	if boss.freezeTicks >= 100 || boss.freezeTicks == 0 {
		t.Fatalf("boss daha kısa donmalı: %d", boss.freezeTicks)
	}
}

func TestIceProjectileFreezesTarget(t *testing.T) {
	tw := NewTower(TowerIce, 5, 5)
	e := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: TileSize}), HP: 1000, MaxHP: 1000}
	p, _ := tw.Update([]*Enemy{e})
	if p == nil {
		t.Fatal("buz kulesi mermi atmalı")
	}
	for range 120 {
		if p.Update([]*Enemy{e}); p.Done {
			break
		}
	}
	if !e.Frozen() || e.HP != 1000-tw.Stats().Damage {
		t.Fatalf("hedef donmalı ve hasar almalı: donuk=%v can=%v", e.Frozen(), e.HP)
	}
}

func TestSniperTargetsStrongest(t *testing.T) {
	tw := NewTower(TowerSniper, 5, 5)
	front := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: TileSize}), HP: 50, MaxHP: 50, traveled: 900}
	tank := &Enemy{Kind: EnemyLeafbug, Pos: tw.Pos.Add(geom.Vec{X: 3 * TileSize}), HP: 800, MaxHP: 800, traveled: 100}
	p, _ := tw.Update([]*Enemy{front, tank})
	if p == nil || p.target != tank {
		t.Fatal("nişancı canı en çok olanı hedeflemeli")
	}
	arrow := NewTower(TowerArrow, 5, 5)
	if got := arrow.findTarget([]*Enemy{front, tank}, 10*TileSize, targetFirst); got != front {
		t.Fatal("varsayılan hedefleme en öndekini seçmeli")
	}
}

func TestTotemBuffsNearbyTowersOnly(t *testing.T) {
	g := playing()
	near := NewTower(TowerArrow, 5, 0)
	far := NewTower(TowerArrow, 12, 0)
	totem := NewTower(TowerTotem, 6, 0)
	weak := NewTower(TowerTotem, 4, 0)
	weak.Level, totem.Level = 0, 2
	g.towers = []*Tower{near, far, totem, weak}
	g.applyTotems()
	if want := totem.Stats().Buff; near.Buff() != want {
		t.Fatalf("yakın kule güç = %v, beklenen en güçlü totem %v (toplanmaz)", near.Buff(), want)
	}
	if far.Buff() != 0 || totem.Buff() != 0 {
		t.Fatal("uzak kule ve totemin kendisi güçlenmemeli")
	}

	e := &Enemy{Kind: EnemyLeafbug, Pos: near.Pos.Add(geom.Vec{X: TileSize}), HP: 1000, MaxHP: 1000}
	p, _ := near.Update([]*Enemy{e})
	if want := near.Stats().Damage * (1 + near.Buff()); p == nil || p.fx.damage != want {
		t.Fatalf("güçlenmiş mermi hasarı %v, beklenen %v", p.fx.damage, want)
	}

	totem.StartConstruction() // inşaattaki totem güç vermez
	weak.StartConstruction()
	g.applyTotems()
	if near.Buff() != 0 {
		t.Fatal("kurulumu bitmemiş totem güç vermemeli")
	}
}

// Bombacı, eski madenin kayıt anahtarını korur ve bombası yay çizerek
// uçup düştüğü yerde geniş bir alanı vurur.
func TestBomberLobsWideBombs(t *testing.T) {
	if towerSpecs[TowerBomber].Key != "mine" {
		t.Fatal("bombacı eski madenin kayıt anahtarını (mine) korumalı")
	}
	b := NewTower(TowerBomber, 0, 0)
	stats := b.Stats()
	if stats.Splash <= towerSpecs[TowerCannon].Levels[0].Splash || stats.Range <= towerSpecs[TowerCannon].Levels[0].Range {
		t.Fatal("bombacı mancınıktan uzağa ve daha geniş alana atmalı")
	}
	far := &Enemy{Kind: EnemyLeafbug, Pos: b.Pos.Add(geom.Vec{X: 3 * TileSize}), HP: 1000, MaxHP: 1000}
	near := &Enemy{Kind: EnemyLeafbug, Pos: far.Pos.Add(geom.Vec{Y: TileSize}), HP: 1000, MaxHP: 1000}
	p := newProjectile(b.WeaponPos(), far, b)
	if p.Height() != 0 {
		t.Fatal("bomba atıldığı an yerde olmalı")
	}
	enemies := []*Enemy{far, near}
	peak := 0.0
	var fx []*Effect
	for range 10 * TPS {
		fx = append(fx, p.Update(enemies)...)
		peak = max(peak, p.Height())
		if p.Done {
			break
		}
	}
	if !p.Done || peak < lobMin {
		t.Fatalf("bomba düşmedi ya da yay çizmedi (tepe %.1f)", peak)
	}
	if far.HP >= far.MaxHP || near.HP >= near.MaxHP {
		t.Fatal("bomba düştüğü alandaki iki düşmanı da vurmalı")
	}
	blast := false
	for _, f := range fx {
		blast = blast || f.Style == effectBlast
	}
	if !blast {
		t.Error("bombanın patlama halkası çıkmalı")
	}
}

func TestShieldBlocksFirstHitsButNotPoison(t *testing.T) {
	l := testLevel()
	e := NewEnemy(l, WaveSpec{Kind: EnemyShielded, EnemyHP: 100, EnemySpeed: 1})
	n := EnemyShielded.Spec().Shield
	if e.Shield() != n || n == 0 {
		t.Fatalf("kalkan = %d, beklenen %d", e.Shield(), n)
	}
	for range n {
		e.Hit(50)
	}
	if e.HP != 100 || e.Shield() != 0 {
		t.Fatalf("ilk %d vuruş savuşturulmalı: can %v kalkan %d", n, e.HP, e.Shield())
	}
	e.Hit(30)
	if e.HP != 70 {
		t.Fatalf("kalkan bitince vuruş işlemeli: can %v", e.HP)
	}

	p := NewEnemy(l, WaveSpec{Kind: EnemyShielded, EnemyHP: 100, EnemySpeed: 1})
	p.Poison(TPS, 10) // saniyede TPS hasar: tick başına 1
	for range 10 {
		p.Update(l)
	}
	if p.HP != 90 || p.Shield() != n {
		t.Fatalf("zehir kalkanı aşmalı ve kalkanı harcamamalı: can %v kalkan %d", p.HP, p.Shield())
	}
}

func TestPhantomCannotBeTargetedWhilePhased(t *testing.T) {
	tw := NewTower(TowerArrow, 5, 5)
	e := &Enemy{Kind: EnemyPhantom, Pos: tw.Pos.Add(geom.Vec{X: TileSize, Y: flyHeight}), HP: 100, MaxHP: 100}
	if e.Phased() {
		t.Fatal("yeni çıkan hayalet önce görünür olmalı")
	}
	e.Age = phaseCycle - phaseTicks
	if !e.Phased() || tw.Kind.CanHit(e) {
		t.Fatal("görünmez hayalet hedef alınamamalı")
	}
	if p, _ := tw.Update([]*Enemy{e}); p != nil {
		t.Fatal("görünmez hayalete ateş edilmemeli")
	}
	e.Hit(50)
	if e.HP != 100 {
		t.Fatal("görünmez hayalet hasar almamalı")
	}
	e.Age = phaseCycle // döngü başı: yeniden görünür
	if e.Phased() || !tw.Kind.CanHit(e) {
		t.Fatal("hayalet döngü başında görünür olmalı")
	}
}

func TestEnragedSpeedsUpBelowHalfHP(t *testing.T) {
	l := testLevel()
	e := NewEnemy(l, WaveSpec{Kind: EnemyEnraged, EnemyHP: 100, EnemySpeed: 1})
	e.Update(l)
	calm := e.traveled
	e.HP = 49
	if !e.Enraged() {
		t.Fatal("canı yarının altındaki öfkeli düşman öfkelenmeli")
	}
	e.Update(l)
	if got, want := e.traveled-calm, calm*EnemyEnraged.Spec().Enrage; math.Abs(got-want) > 1e-9 {
		t.Fatalf("öfkeli adım = %v, beklenen %v", got, want)
	}
}

func TestBlazingIgnoresSlowAndFreeze(t *testing.T) {
	e := &Enemy{Kind: EnemyBlazing, HP: 100, MaxHP: 100}
	e.Slow(0.5, 60)
	e.Freeze(60)
	if e.Slowed() || e.Frozen() {
		t.Fatal("alev ruhu yavaşlamamalı ve donmamalı")
	}
	e.Poison(10, 60)
	if !e.Poisoned() {
		t.Fatal("alev ruhu zehirlenebilmeli")
	}
}

func TestSettingsScreenChangesAndSaves(t *testing.T) {
	g := New(nil)
	saves := 0
	var saved save.Progress
	g.UseProgress(save.New(), func(p save.Progress) error { saves++; saved = p; return nil })

	g.openSettings(screenMenu)
	if g.screen != screenSettings {
		t.Fatal("ayarlar açılmalı")
	}
	press := func(label string, row int) {
		t.Helper()
		want := g.settingRowRect(row)
		for _, b := range g.buttons() {
			if b.label == label && b.rect.Overlaps(want) && b.enabled {
				b.action()
				return
			}
		}
		t.Fatalf("%d. satırda %q düğmesi yok ya da kapalı", row, label)
	}
	before := g.settings().Master
	press("+", 0)
	if g.settings().Master != before+volumeStep || saves != 1 || saved.Settings.Master != before+volumeStep {
		t.Fatalf("genel ses artmalı ve kaydedilmeli: %d, kayıt %d", g.settings().Master, saves)
	}
	for range 20 {
		g.changeVolume(&g.settings().Music, -volumeStep)
	}
	if g.settings().Music != 0 {
		t.Fatalf("ses 0'ın altına inmemeli: %d", g.settings().Music)
	}
	press("Kapalı", 4) // FPS göster
	if !g.settings().ShowFPS || len(g.statsLines()) != 1 {
		t.Fatal("FPS göstergesi açılmalı")
	}

	g.closeSettings()
	if g.screen != screenMenu {
		t.Fatal("ayarlardan açıldığı ekrana dönülmeli")
	}
	g.screen = screenPaused
	g.openSettings(screenPaused)
	g.closeSettings()
	if g.screen != screenPaused {
		t.Fatal("duraklatma menüsünden açılan ayarlar oraya dönmeli")
	}

	// Ayarlar (ve ses/sarsıntı durumu) harita değişince kaybolmamalı.
	g.loadMap(1)
	if !g.settings().ShowFPS || g.sys == nil {
		t.Fatal("harita değişince ayarlar korunmalı")
	}
}

func TestShakeRespectsSettingAndDecays(t *testing.T) {
	g := playing()
	g.shake(0.5)
	if g.sys.trauma != 0.5 {
		t.Fatalf("sarsıntı = %v", g.sys.trauma)
	}
	g.updateSystem()
	if g.sys.shakeOff == (geom.Vec{}) || g.sys.trauma >= 0.5 {
		t.Fatal("sarsıntı ekranı kaydırmalı ve sönmeli")
	}
	for range TPS {
		g.updateSystem()
	}
	if g.sys.trauma != 0 || g.sys.shakeOff != (geom.Vec{}) {
		t.Fatal("sarsıntı bir saniyede durmalı")
	}

	g.toggleSetting(&g.settings().Shake)
	g.shake(1)
	if g.sys.trauma != 0 {
		t.Fatal("ayardan kapatılınca sarsılmamalı")
	}
}

func TestStatsOverlayOnlyShowsEnabledLines(t *testing.T) {
	g := playing()
	if len(g.statsLines()) != 0 {
		t.Fatal("varsayılan olarak gösterge kapalı olmalı")
	}
	s := g.settings()
	s.ShowCPU, s.ShowRAM = true, true
	g.sampleStats()
	g.sampleStats()
	lines := g.statsLines()
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "CPU") || !strings.HasPrefix(lines[1], "RAM") {
		t.Fatalf("satırlar: %q", lines)
	}
	if g.sys.stats.mem == 0 {
		t.Error("bellek ölçülmeli")
	}
}

func TestEveryFiringTowerHasASound(t *testing.T) {
	seen := map[sound.ID]TowerKind{}
	for k := range towerKindCount {
		if k.Support() {
			continue
		}
		id := towerShotSound[k]
		if other, dup := seen[id]; dup {
			t.Errorf("%s ile %s aynı atış sesini kullanıyor", k.Spec().Name, other.Spec().Name)
		}
		seen[id] = k
	}
	firing := 0
	for k := range towerKindCount {
		if !k.Support() {
			firing++
		}
	}
	if len(seen) != firing {
		t.Errorf("%d ateş eden kulenin sesi var, beklenen %d", len(seen), firing)
	}
}

// Harita kartında bossun resmi ve adı sağ sütuna (kart kenarına 12 piksel
// kalana dek) sığmalı.
func TestChapterBossNamesFitMapCard(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		const column = cardW - cardInfoX - 12
		for _, m := range maps {
			boss, ok := m.FinalBoss()
			if !ok {
				continue
			}
			w, _ := text.Measure(boss.Spec().Name, uiFace, 0)
			if got := 28 + 4 + w*textBody; got > column {
				t.Errorf("%s kartta %.0f piksel, sütun %d", boss.Spec().Name, got, column)
			}
		}
	})
}

// Oyun hızı, bir karede atılan dünya adımı sayısını belirler.
func TestGameSpeedScalesSteps(t *testing.T) {
	for _, tc := range []struct {
		idx    int
		frames int
		steps  int
	}{
		{0, 10, 5},  // 0,5×: iki karede bir adım
		{1, 10, 10}, // 1×
		{2, 10, 20}, // 2×
		{3, 10, 30}, // 3×
	} {
		g := New(nil)
		g.loadMap(0)
		g.sys.speedIdx = tc.idx
		g.startWave()
		for range tc.frames {
			g.runSteps()
		}
		if g.waveTicks != tc.steps {
			t.Errorf("%s hızda %d karede %d adım, beklenen %d", speedLabel(g.speed()), tc.frames, g.waveTicks, tc.steps)
		}
	}
}

func TestGameSpeedClampsAndSurvivesMapChange(t *testing.T) {
	g := New(nil)
	if g.speed() != 1 {
		t.Fatalf("başlangıç hızı %v, beklenen 1", g.speed())
	}
	for range 10 {
		g.changeSpeed(-1)
	}
	if g.speed() != gameSpeeds[0] {
		t.Errorf("en yavaşın altına indi: %v", g.speed())
	}
	for range 10 {
		g.changeSpeed(+1)
	}
	if g.speed() != gameSpeeds[len(gameSpeeds)-1] {
		t.Errorf("en hızlının üstüne çıktı: %v", g.speed())
	}
	g.loadMap(1)
	if g.speed() != gameSpeeds[len(gameSpeeds)-1] {
		t.Errorf("harita değişince hız sıfırlandı: %v", g.speed())
	}
	if got := speedLabel(0.5); got != "0,5×" {
		t.Errorf("speedLabel(0.5) = %q", got)
	}
}

// Hızlı oyunda adımlar çoğalır ama mesajlar gerçek zamanda söner.
func TestMessagesIgnoreGameSpeed(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	g.sys.speedIdx = len(gameSpeeds) - 1
	g.showMessage("deneme")
	before := g.messageTimer
	g.runSteps()
	if g.messageTimer != before {
		t.Errorf("dünya adımları mesaj süresini kısalttı: %d → %d", before, g.messageTimer)
	}
}

// Hız düğmeleri 2. sütunda kalmalı ve dalga düğmesiyle çakışmamalı.
func TestSpeedButtonsFitColumn(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		slower, label, faster := speedRects()
		if slower.Min.X < col2X+waveBtnW || faster.Max.X > col3X-panelPad {
			t.Errorf("hız düğmeleri sütun dışında: %v … %v", slower, faster)
		}
		w, _ := text.Measure(speedLabel(0.5), uiFace, 0)
		if w*textBody > float64(label.Dx()) {
			t.Errorf("hız yazısı %0.f piksel, alan %d", w*textBody, label.Dx())
		}
	})
}

// Haritaya girince geri sayım başlar; süre dolunca dalga kendiliğinden
// başlar, bitince sıradaki sayım kurulur. Test haritasında sayım yoktur.
func TestWaveCountdownStartsWavesAutomatically(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	if g.countdown != firstWaveDelay {
		t.Fatalf("ilk geri sayım %d, beklenen %d", g.countdown, firstWaveDelay)
	}
	for range firstWaveDelay - 1 {
		g.step()
	}
	if g.waveActive {
		t.Fatal("dalga süre dolmadan başladı")
	}
	g.step()
	if !g.waveActive || g.wave != 1 || g.countdown != 0 {
		t.Fatalf("süre dolunca 1. dalga başlamalı: aktif=%v dalga=%d sayım=%d", g.waveActive, g.wave, g.countdown)
	}

	// Dalgayı bitir: düşmanları sil, çıkacak kalmasın.
	g.toSpawn, g.enemies = 0, nil
	g.step()
	if g.waveActive || g.countdown != waveDelay {
		t.Errorf("dalga bitince %d tick sayım kurulmalı: aktif=%v sayım=%d", waveDelay, g.waveActive, g.countdown)
	}
	if label := g.waveButtonLabel(); !strings.Contains(label, "15 sn") {
		t.Errorf("düğme kalan süreyi göstermeli: %q", label)
	}

	// Boşlukla erken başlatınca sayım biter.
	g.startWave()
	if g.countdown != 0 || g.wave != 2 {
		t.Errorf("erken başlatma: sayım=%d dalga=%d", g.countdown, g.wave)
	}

	g.loadMap(testMapIndex)
	for range firstWaveDelay + 1 {
		g.step()
	}
	if g.countdown != 0 || g.waveActive {
		t.Error("test haritasında dalga kendiliğinden başlamamalı")
	}
}

// Durdurulan oyunda dünya ve geri sayım bekler; emir verilebilir.
func TestHaltFreezesWorldAndCountdown(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	g.money = 1000
	before := g.countdown
	g.toggleHalt()
	for range 10 {
		g.runSteps()
	}
	if g.countdown != before {
		t.Errorf("durmuşken geri sayım ilerledi: %d → %d", before, g.countdown)
	}
	if x, y := freeTile(g); !g.tryBuild(TowerArrow, x, y) {
		t.Error("durmuşken kule kurma emri verilebilmeli")
	}
	if b := g.haltButton(); b.label != "Devam [P]" || !b.active {
		t.Errorf("durmuşken düğme %q", b.label)
	}
	g.toggleHalt()
	g.runSteps()
	if g.countdown != before-1 {
		t.Errorf("devam edince sayım ilerlemeli: %d", g.countdown)
	}
	if g.loadMap(1); g.halted {
		t.Error("yeni harita durdurulmuş başlamamalı")
	}
}

// freeTile, haritada kule kurulabilecek ilk karo.
func freeTile(g *Game) (int, int) {
	for x := range GridW {
		for y := range GridH {
			if g.canBuild(x, y) {
				return x, y
			}
		}
	}
	panic("boş karo yok")
}

// Dalgalar arasında kurulan ya da yükseltilen kule bekler; iş dalga
// başlayınca ilerler.
func TestConstructionWaitsForWave(t *testing.T) {
	g := New(nil)
	unlockAllTowers(g)
	g.loadMap(0)
	g.money = 10000
	tx, ty := freeTile(g)
	if !g.tryBuild(TowerArrow, tx, ty) {
		t.Fatal("kule kurulamadı")
	}
	tw := g.towerAt(tx, ty)
	g.countdown = 0 // sayım dalgayı başlatmasın
	for range workTicks[0] * 3 {
		g.step()
	}
	if !tw.Busy() || tw.WorkProgress() != 0 {
		t.Fatalf("dalga yokken inşaat ilerledi: %%%.0f", tw.WorkProgress()*100)
	}
	g.startWave()
	for range workTicks[0] {
		g.step()
	}
	if tw.Busy() {
		t.Fatal("dalga başlayınca inşaat bitmeliydi")
	}

	// Yükseltme de dalga bitince bekler.
	g.toSpawn, g.enemies = 0, nil
	g.step()
	g.countdown = 0
	g.selected = tw
	g.upgradeSelected()
	for range workTicks[1] * 2 {
		g.step()
	}
	if !tw.Upgrading() || tw.Level != 0 {
		t.Fatalf("dalga yokken yükseltme ilerledi (seviye %d)", tw.Level)
	}
}

// pressLabel, ekrandaki label yazılı düğmeye basar.
func pressLabel(t *testing.T, g *Game, label string) {
	t.Helper()
	for _, b := range g.buttons() {
		if b.label == label {
			if !b.enabled {
				t.Fatalf("%q düğmesi kapalı", label)
			}
			b.action()
			return
		}
	}
	t.Fatalf("ekran %d: %q düğmesi yok", g.screen, label)
}

// Seed haritası baştan sona: seç, oyna, kazan, sıradaki seed'e geç.
func TestSeedMapFlow(t *testing.T) {
	g := New(nil)
	g.screen = screenMapSelect
	pressLabel(t, g, "Seed Haritası [S]")
	if g.screen != screenSeedSelect || g.sys.seedPick != 1 {
		t.Fatalf("ekran = %d, seed = %d", g.screen, g.sys.seedPick)
	}
	pressLabel(t, g, ">")
	pressLabel(t, g, ">")
	pressLabel(t, g, "<")
	pressLabel(t, g, "Oyna [Enter]")
	want := seedMap(2)
	if g.screen != screenPlaying || g.mapIndex != seedMapIndex || g.mapDef().ID != want.ID ||
		g.money != want.StartMoney || !slices.Equal(g.level.Waypoints, want.Level().Waypoints) {
		t.Fatalf("seed 2 oynanmalı: ekran %d, harita %q", g.screen, g.mapDef().ID)
	}

	g.lives = 7
	g.wave = want.Waves - 1
	g.startWave()
	g.toSpawn = 0
	g.step()
	if g.screen != screenVictory || g.progress.Best["seed-2"] != 7 {
		t.Fatalf("zafer kaydedilmeli: ekran %d, %v", g.screen, g.progress.Best)
	}
	pressLabel(t, g, "Sonraki Seed")
	if g.screen != screenPlaying || g.mapDef().Seed != 3 || g.sys.seedPick != 3 {
		t.Fatalf("Sonraki Seed 3. tohumu açmalı, açılan %d", g.mapDef().Seed)
	}
	g.lives = 0
	g.step()
	pressLabel(t, g, "Haritalar")
	if g.screen != screenSeedSelect {
		t.Fatal("seed haritasından Haritalar seed seçimine dönmeli")
	}
	pressLabel(t, g, "Geri")
	if g.screen != screenMapSelect {
		t.Fatal("Geri harita seçimine dönmeli")
	}
}

// Seed 1'den aşağı inilmez.
func TestSeedPickStopsAtOne(t *testing.T) {
	g := New(nil)
	g.screen = screenSeedSelect
	for _, b := range g.buttons() {
		if b.label == "<" && b.enabled {
			t.Fatal("seed 1'de önceki düğmesi kapalı olmalı")
		}
	}
	g.changeSeed(-5)
	if g.sys.seedPick != 1 {
		t.Fatalf("seed = %d", g.sys.seedPick)
	}
}

// Yeniden başlamak, seçim ekranında başka seed seçilmiş olsa da oynanan
// haritayı açar.
func TestRestartKeepsPlayedSeed(t *testing.T) {
	g := New(nil)
	g.sys.seedPick = 9
	g.loadMap(seedMapIndex)
	g.sys.seedPick = 10
	g.restart()
	if g.mapDef().Seed != 9 {
		t.Fatalf("yeniden başlayınca seed %d açıldı", g.mapDef().Seed)
	}
}

// Seed haritası tanımı tohumdan şaşmaz biçimde çıkar ve her kademe/tema görülür.
func TestSeedMapsAreStableAndVaried(t *testing.T) {
	a, b := seedMap(77), seedMap(77)
	if a.ID != "seed-77" || a.Name != b.Name || a.HPScale != b.HPScale || a.Boss != b.Boss {
		t.Fatalf("seed 77 iki kez farklı çıktı: %+v / %+v", a, b)
	}
	diffs, bosses := map[string]bool{}, map[EnemyKind]bool{}
	for seed := uint64(1); seed <= 100; seed++ {
		m := seedMap(seed)
		diffs[m.Difficulty()] = true
		bosses[m.Boss] = true
		if _, ok := m.FinalBoss(); !ok {
			t.Fatalf("%s: bölüm sonu bossu yok", m.Name)
		}
	}
	if len(diffs) != len(seedTiers) || len(bosses) != len(biomes)+1 { // +1: zindan
		t.Fatalf("ilk 100 seed'de %d zorluk, %d boss var", len(diffs), len(bosses))
	}
}

// Seed ekranı ekrana sığar, düğmeler üst üste binmez ve önizlemeye taşmaz;
// büyük seed numaralı adlar bilgi sütununa sığar.
func TestSeedSelectLayout(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := New(nil)
		g.screen = screenSeedSelect
		g.sys.seedPick = 2
		screen := image.Rect(0, 0, ScreenWidth, ScreenHeight)
		preview := image.Rect(seedLeft, seedTop, seedLeft+seedPreviewW, seedTop+seedPreviewH)
		bs := g.buttons()
		for i, b := range bs {
			if !b.rect.In(screen) || b.rect.Overlaps(preview) {
				t.Errorf("%q yerinde değil: %v", b.label, b.rect)
			}
			for _, o := range bs[i+1:] {
				if b.rect.Overlaps(o.rect) {
					t.Errorf("%q ile %q üst üste", b.label, o.label)
				}
			}
		}
		for _, s := range []string{seedMap(999_999).Name, "Kazanıldı (en iyi 20 can)", "Yol: 70 karo"} {
			if w, _ := text.Measure(s, uiFace, 0); seedInfoX+w*textBody > ScreenWidth-panelPad {
				t.Errorf("%q ekrandan taşıyor", s)
			}
		}
	})
}

// Giriş/çıkış okları ve yazıları her haritada yolun üstünde, harita
// içinde durur; yönler düşmanın gerçek yürüyüşüyle aynıdır.
func TestPathGatesSitOnPath(t *testing.T) {
	onPath := func(l *Level, p geom.Vec) bool {
		return l.IsPath(int(p.X)/TileSize, int(p.Y)/TileSize)
	}
	defs := append(slices.Clone(maps), testMap)
	for seed := uint64(1); seed <= 300; seed++ {
		defs = append(defs, seedMap(seed))
	}
	for _, m := range defs {
		l := m.Level()
		for ri, r := range l.Routes {
			entry, exit := routeGates(r)
			for _, p := range []geom.Vec{entry.pos, exit.pos,
				entry.pos.Add(entry.dir.Scale(TileSize)), exit.pos.Sub(exit.dir.Scale(TileSize))} {
				if !onPath(l, p) {
					t.Fatalf("%s rota %d: işaret %v yolda değil", m.Name, ri, p)
				}
			}
			e := NewEnemyOn(l, ri, WaveSpec{EnemyHP: 1, EnemySpeed: 1})
			if e.Dir.Sub(entry.dir).Len() > 0.01 {
				t.Fatalf("%s: giriş oku %v, düşman %v yönüne yürüyor", m.Name, entry.dir, e.Dir)
			}
		}
		entries, exits := pathGates(l)
		if ne, nx := m.GateCounts(); len(entries) != ne || len(exits) != nx {
			t.Fatalf("%s: %d/%d işaret, %d/%d giriş/çıkış", m.Name, len(entries), len(exits), ne, nx)
		}
	}
}

// Yeni oyuncuda sadece Okçu açık: diğerleri kurma menüsünde kapalı ve
// kurulamaz.
func TestOnlyArrowIsOpenAtStart(t *testing.T) {
	g := New(nil)
	g.level = NewLevel(fallbackPath)
	g.screen = screenPlaying
	g.money = 1000
	for k := range towerKindCount {
		if g.canUseTower(k) != (k == TowerArrow) {
			t.Errorf("%s: açık = %v", k.Spec().Name, g.canUseTower(k))
		}
	}
	if g.tryBuild(TowerCannon, 1, 0) || g.message != "Bu kule kilitli: gelişim ağacından aç" {
		t.Fatalf("kilitli kule kurulmamalı (mesaj %q)", g.message)
	}
	g.clickTile(1, 0)
	for _, b := range g.buildMenuButtons() {
		if b.enabled != (b.label == TowerArrow.Spec().Name) {
			t.Errorf("kurma menüsünde %s: açık = %v", b.label, b.enabled)
		}
	}
	if !g.tryBuild(TowerArrow, 1, 0) {
		t.Fatal("Okçu kurulabilmeli")
	}
}

// Test modu ve test haritası gelişim ağacını beklemez.
func TestTestModeUsesEveryTower(t *testing.T) {
	g := New(nil)
	g.SetTestMode(true)
	if !g.canUseTower(TowerSniper) {
		t.Fatal("test modunda bütün kuleler kurulabilmeli")
	}
	g.SetTestMode(false)
	g.loadMap(testMapIndex)
	if !g.canUseTower(TowerSniper) {
		t.Fatal("test haritasında bütün kuleler kurulabilmeli")
	}
}

// Gelişim ağacı: düğümler sırayla açılır, elmas düşer, kayıt yazılır;
// açık, kilitli ya da pahalı düğüm alınamaz.
func TestTreeBuysNodesInOrder(t *testing.T) {
	g := New(nil)
	var saved []save.Progress
	g.UseProgress(save.New(), func(p save.Progress) error {
		saved = append(saved, p)
		return nil
	})
	g.progress.Gems = 100
	pressLabel(t, g, "Gelişim Ağacı")
	if g.screen != screenShop {
		t.Fatal("ana menüdeki Gelişim Ağacı ağacı açmalı")
	}
	enabled := func(label string) bool {
		for _, b := range g.buttons() {
			if b.label == label {
				return b.enabled
			}
		}
		t.Fatalf("%q düğümü yok", label)
		return false
	}
	if enabled("Okçu I") || !enabled("Okçu II") || enabled("Okçu III") || enabled("Mancınık II") {
		t.Fatal("başta: Okçu açık, Okçu II alınabilir, sonrakiler kilitli olmalı")
	}
	pressLabel(t, g, "Mancınık I")  // 40
	pressLabel(t, g, "Mancınık II") // 20
	if !g.ownsLevel(TowerCannon, 1) || g.progress.Gems != 40 || len(saved) != 2 {
		t.Fatalf("Mancınık II: açık=%v elmas=%d kayıt=%d", g.ownsLevel(TowerCannon, 1), g.progress.Gems, len(saved))
	}
	if !enabled("Mancınık III") || enabled("Nişancı I") {
		t.Fatal("Mancınık III (40) alınabilmeli, Nişancı I (120) alınamamalı")
	}
	pressLabel(t, g, "Geri")
	if g.screen != screenMenu {
		t.Fatal("Geri ağacı açan ekrana dönmeli")
	}
	g.screen = screenMapSelect
	pressLabel(t, g, "Gelişim Ağacı [G]")
	pressLabel(t, g, "Geri")
	if g.screen != screenMapSelect {
		t.Fatal("harita seçiminden açılan ağaç oraya dönmeli")
	}
}

// Oyunda kule, ağaçta açılmış seviyeden yukarı yükseltilemez.
func TestUpgradeNeedsTreeLevel(t *testing.T) {
	g := New(nil)
	g.level = NewLevel(fallbackPath)
	g.screen = screenPlaying
	g.money = 1000
	tw := builtTower(g, TowerArrow, 1, 0)
	g.selected = tw
	for _, b := range g.hudButtons() {
		if b.rect == func() image.Rectangle { r, _, _ := selectedTowerRects(); return r }() &&
			(b.enabled || b.label != "Kilitli") {
			t.Fatalf("kilitli seviyede yükselt düğmesi: %q açık=%v", b.label, b.enabled)
		}
	}
	g.upgradeSelected()
	if tw.Upgrading() || g.money != 1000 || g.message != "Bu seviye kilitli: gelişim ağacından aç" {
		t.Fatal("kilitli seviyeye yükseltilmemeli")
	}
	g.progress.Towers = []string{levelKey(TowerArrow, 1)}
	g.upgradeSelected()
	if !tw.Upgrading() {
		t.Fatal("açılmış seviyeye yükseltilebilmeli")
	}
	g.SetTestMode(true)
	if !g.canUseLevel(TowerSniper, 2) {
		t.Fatal("test modunda bütün seviyeler açık olmalı")
	}
}

// Fiyatlar: kule bedeli, II yarısı, III tamamı; Okçu'nun seviyeleri de ücretli.
func TestLevelPrices(t *testing.T) {
	if levelPrice(TowerArrow, 0) != 0 || levelPrice(TowerArrow, 1) != 20 || levelPrice(TowerArrow, 2) != 40 {
		t.Fatal("Okçu: bedava, 20, 40 olmalı")
	}
	if levelPrice(TowerSniper, 1) != 60 || levelPrice(TowerSniper, 2) != 120 {
		t.Fatal("Nişancı: II 60, III 120 olmalı")
	}
	seen := map[string]bool{}
	for k := range towerKindCount {
		for lvl := range maxLevel {
			if key := levelKey(k, lvl); seen[key] {
				t.Fatalf("tekrarlı düğüm kimliği %q", key)
			} else {
				seen[key] = true
			}
		}
	}
}

// Zafer elması: ilk zafer tam, tekrarı yarım; test oyunu elmas vermez.
func TestVictoryGems(t *testing.T) {
	m, _ := mapByID("volkan") // 3 × 20 × 2,1 = 126
	if got := victoryGems(m, 20, true); got != 126+20 {
		t.Fatalf("ilk zafer = %d", got)
	}
	if got := victoryGems(m, 20, false); got != (126+20)/2 {
		t.Fatalf("tekrar = %d", got)
	}
	g := New(nil)
	g.SetTestMode(true)
	winMap(g, 0, 20)
	if g.progress.Gems != 0 || g.wonGems != 0 {
		t.Fatal("test modunda elmas kazanılmamalı")
	}
	g = New(nil)
	g.progress = withAllAchievements(g.progress) // başarım elmasları karışmasın
	g.sys.seedPick = 4
	g.loadMap(seedMapIndex)
	g.wave = g.mapDef().Waves - 1
	g.startWave()
	g.toSpawn = 0
	g.step()
	if want := victoryGems(seedMap(4), startLives, true); g.progress.Gems != want || g.wonGems != want {
		t.Fatalf("seed haritası zaferi %d elmas vermeli, %d verdi", want, g.progress.Gems)
	}
}

// Mağazadan önceki bir kayıt: kazanılmış haritaların elması bir kez verilir.
func TestOldSaveGetsGemsForPastWins(t *testing.T) {
	p := save.New()
	p.Best = map[string]int{"cayir": 20, "seed-5": 10, "silinmis-harita": 3}
	var saved []save.Progress
	g := New(nil)
	g.UseProgress(p, func(p save.Progress) error {
		saved = append(saved, p)
		return nil
	})
	want := victoryGems(maps[0], 20, true) + victoryGems(seedMap(5), 10, true)
	if g.progress.Gems != want || g.progress.Towers == nil || len(saved) != 1 {
		t.Fatalf("elmas = %d (beklenen %d), kayıt = %d", g.progress.Gems, want, len(saved))
	}
	if migrateProgress(&g.progress) != 0 {
		t.Fatal("dönüştürme bir kez yapılmalı")
	}
}

// Ağaç ekranı sığar: düğümler üst üste binmez, yazılar düğüme sığar,
// alttaki değer satırı ekranın içinde kalır.
func TestTreeLayout(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := New(nil)
		g.openShop(screenMenu)
		screen := image.Rect(0, 0, ScreenWidth, ScreenHeight)
		bs := g.buttons()
		for i, b := range bs {
			if !b.rect.In(screen) {
				t.Errorf("%q ekrandan taşıyor", b.label)
			}
			for _, o := range bs[i+1:] {
				if b.rect.Overlaps(o.rect) {
					t.Errorf("%q ile %q üst üste", b.label, o.label)
				}
			}
		}
		for k := range towerKindCount {
			for lvl := range maxLevel {
				if w, _ := text.Measure(nodeLabel(k, lvl), uiFace, 0); w*textBody > treeNodeW-8 {
					t.Errorf("%q düğüme sığmıyor", nodeLabel(k, lvl))
				}
				info := fmt.Sprintf("%s %s: %s", k.Spec().Name, roman(lvl+1), statLine(k, k.Spec().Levels[lvl]))
				if w, _ := text.Measure(info, uiFace, 0); w*textBody > ScreenWidth-16 {
					t.Errorf("%q ekrana sığmıyor", info)
				}
			}
		}
	})
}

// Kule kimlikleri kayıtta kalıcıdır: boş ve tekrarlı olamaz; Okçu bedava.
func TestTowerShopKeys(t *testing.T) {
	seen := map[string]bool{}
	for k := range towerKindCount {
		spec := k.Spec()
		if spec.Key == "" || seen[spec.Key] {
			t.Errorf("%s: kimlik boş ya da tekrarlı (%q)", spec.Name, spec.Key)
		}
		seen[spec.Key] = true
		if (spec.Price == 0) != (k == TowerArrow) {
			t.Errorf("%s: bedel %d", spec.Name, spec.Price)
		}
	}
}

// builtTower, playing oyununa inşaatı bitmiş bir kule koyar.
func builtTower(g *Game, k TowerKind, tx, ty int) *Tower {
	t := NewTower(k, tx, ty)
	g.towers = append(g.towers, t)
	g.occupied[tx][ty] = true
	return t
}

// Kule sadece dalga sürerken yıpranır; canı bitince yıkılır, karosu boşalır.
func TestTowersWearOnlyDuringWavesAndCollapse(t *testing.T) {
	g := playing()
	tw := builtTower(g, TowerArrow, 1, 0)
	g.selected = tw
	for range 100 {
		g.step()
	}
	if tw.Life() != 1 {
		t.Fatalf("dalga yokken yıpranmamalı: can %v", tw.Life())
	}
	g.waveActive, g.toSpawn = true, 1_000_000 // dalga bitmesin
	g.spawnTimer = 1 << 30                    // düşman da çıkmasın
	for range towerLifeTicks / 2 {
		g.step()
	}
	if l := tw.Life(); l < 0.49 || l > 0.51 {
		t.Fatalf("dalganın yarı ömrü sonra can %%50 olmalı: %v", l)
	}
	for range towerLifeTicks/2 + 1 {
		g.step()
	}
	if len(g.towers) != 0 || g.occupied[1][0] || g.selected != nil {
		t.Fatal("canı biten kule yıkılmalı, karo boşalmalı, seçim kalkmalı")
	}
	if g.message != "Okçu yıkıldı!" || len(g.effects) == 0 {
		t.Fatalf("yıkılış bildirilmeli: %q", g.message)
	}
}

// Kurulan kule iskeledeyken yıpranmaz; test haritası kuleleri hiç yıpranmaz.
func TestBusyAndTestMapTowersDoNotWear(t *testing.T) {
	g := playing()
	tw := NewTower(TowerArrow, 1, 0)
	tw.StartConstruction()
	if tw.Wear() || tw.Life() != 1 {
		t.Fatal("inşaattaki kule yıpranmamalı")
	}
	g = New(nil)
	g.loadMap(testMapIndex)
	g.waveActive = true
	g.wearTowers()
	for _, tw := range g.towers {
		if tw.Life() != 1 {
			t.Fatal("test haritasında kule yıpranmamalı")
		}
	}
}

// Onarım eksik can oranında altın ister; yükseltme de kuleyi yeniler;
// yıpranmış kule daha az eder.
func TestRepairUpgradeAndSellWithWear(t *testing.T) {
	g := playing()
	g.money = 1000
	tw := builtTower(g, TowerCannon, 1, 0) // 100 altın
	tw.life = 0.4
	if c := tw.RepairCost(); c != 30 { // 100 × 0,6 × 0,5
		t.Fatalf("onarım bedeli = %d", c)
	}
	if v := tw.SellValue(); v != 28 { // 100 × 0,7 × 0,4
		t.Fatalf("yıpranmış satış değeri = %d", v)
	}
	g.selected = tw
	pressLabel(t, g, "Onar [R]")
	if tw.Life() != 1 || g.money != 970 || tw.RepairCost() != 0 {
		t.Fatalf("onarım: can %v altın %d", tw.Life(), g.money)
	}
	for _, b := range g.buttons() {
		if b.label == "Onar [R]" && b.enabled {
			t.Fatal("canı tam kulede onarım kapalı olmalı")
		}
	}
	tw.life = 0.3
	g.upgradeSelected()
	for range workTicks[1] {
		tw.Update(nil)
	}
	if tw.Level != 1 || tw.Life() != 1 {
		t.Fatalf("yükseltme kuleyi yenilemeli: seviye %d can %v", tw.Level, tw.Life())
	}
	g.money = 0
	tw.life = 0.1
	g.repairSelected()
	if tw.Life() != 0.1 || g.message != "Yetersiz altın!" {
		t.Fatal("parası yetmeyen onarım yapılmamalı")
	}
}

// Seçili kule düğmelerinin yazıları her durumda düğmeye sığar.
func TestSelectedTowerButtonsFit(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := playing()
		g.money = 0
		for k := range towerKindCount {
			for _, setup := range []func(*Tower){
				func(t *Tower) {},
				func(t *Tower) { t.StartConstruction() },
				func(t *Tower) { // en pahalı hâli: bütün seviyeler, neredeyse yıkık
					t.Level, t.Invested, t.life = maxLevel-1, 0, 0.01
					for _, l := range t.Kind.Spec().Levels {
						t.Invested += l.Cost
					}
				},
				func(t *Tower) { t.Upgrade() },
			} {
				tw := NewTower(k, 1, 0)
				setup(tw)
				g.selected = tw
				for _, b := range g.hudButtons() {
					for _, s := range []string{b.label, b.sub} {
						if w, _ := text.Measure(s, uiFace, 0); b.content == nil && w*textBody > float64(b.rect.Dx()-8) {
							t.Errorf("%s: %q düğmeye sığmıyor (%v px > %d)", k.Spec().Name, s, w*textBody, b.rect.Dx()-8)
						}
					}
				}
			}
		}
		up, rep, sell := selectedTowerRects()
		if up.Overlaps(rep) || rep.Overlaps(sell) || sell.Max.X > col3X+colW {
			t.Fatal("düğmeler üst üste ya da sütundan taşıyor")
		}
	})
}

// Kollu haritalar: her rota kurallara uyar ve yeterince uzundur, ana yol
// kolsuz hâliyle aynıdır, kollar ana yola sadece kavşakta değer.
func TestRoutesWithBranchesAreValid(t *testing.T) {
	both := 0
	for seed := uint64(1); seed <= 1000; seed++ {
		rs := GenerateRoutes(seed, true, true)
		if !slices.Equal(rs[0], GeneratePath(seed)) {
			t.Fatalf("seed %d: ana yol kollarla değişti", seed)
		}
		for i, r := range rs {
			checkPath(t, fmt.Sprintf("seed %d rota %d", seed, i), r)
			if i > 0 && pathTiles(r) < routeMinTiles {
				t.Errorf("seed %d rota %d: %d karo, çok kısa", seed, i, pathTiles(r))
			}
			if i > 0 && r[0][1] == GridH {
				t.Errorf("seed %d rota %d: alttan giriyor", seed, i)
			}
		}
		if len(rs) == 4 {
			both++
		}
		if t.Failed() {
			return
		}
	}
	if both < 400 {
		t.Fatalf("1000 tohumun sadece %d'inde iki kol birden çıktı", both)
	}
}

// Bölümlerin giriş/çıkış sayıları tanımlarıyla aynı (kol için yer var).
func TestChapterGateCounts(t *testing.T) {
	for _, m := range maps {
		ne, nx := m.GateCounts()
		if ne != max(m.Entries, 1) || nx != max(m.Exits, 1) {
			t.Errorf("%s: %d giriş, %d çıkış (istenen %d/%d)", m.Name, ne, nx, m.Entries, m.Exits)
		}
	}
}

// Düşmanlar rotalara sırayla dağılır; her biri kendi rotasından çıkar ve
// bölünen düşmanın parçaları aynı rotada kalır.
func TestEnemiesSpreadOverRoutes(t *testing.T) {
	g := New(nil)
	g.loadMap(4) // Buzul Tepeleri: 2 giriş, 2 çıkış
	n := len(g.level.Routes)
	if n != 4 {
		t.Fatalf("Buzul Tepeleri'nde %d rota var", n)
	}
	g.startWave()
	g.toSpawn = n
	seen := map[int]bool{}
	for g.toSpawn > 0 {
		g.step()
	}
	for _, e := range g.enemies {
		seen[e.route] = true
	}
	if len(seen) != n {
		t.Fatalf("%d rotadan %d'ine düşman çıktı", n, len(seen))
	}
	for ri := range g.level.Routes {
		e := NewEnemyOn(g.level, ri, WaveSpec{Kind: EnemySplitter, EnemyHP: 1, EnemySpeed: 4})
		for range 100_000 {
			if e.Escaped {
				break
			}
			e.Update(g.level)
		}
		wps := g.level.Routes[ri].Waypoints
		if !e.Escaped || e.Pos.Dist(wps[len(wps)-1]) > 1 {
			t.Fatalf("rota %d: düşman rotanın çıkışından çıkmadı (%v)", ri, e.Pos)
		}
		e.Escaped = false
		for _, p := range e.Split() {
			if p.route != ri {
				t.Fatalf("parça rota %d yerine %d'de", ri, p.route)
			}
		}
	}
}

// --- Kışla ve karakter düşmanları -------------------------------------------

// Kışlanın askeri yere gelen düşmanı yolda durdurur ve öldürür; uçana
// ve bossa dokunmaz.
func TestBarracksSoldiersBlockGroundEnemies(t *testing.T) {
	g := playing()
	bar := builtTower(g, TowerBarracks, 5, 3) // (4,3) yol karosunun yanı
	g.step()
	if len(g.units) != bar.Stats().Units {
		t.Fatalf("%d asker çıktı, beklenen %d", len(g.units), bar.Stats().Units)
	}
	if !g.level.IsPath(4, 3) || bar.Rally.Dist(tileCenter(4, 3)) > TileSize {
		t.Fatalf("toplanma noktası yolda değil: %v", bar.Rally)
	}

	ground := NewEnemy(g.level, waveSpecOf(1, EnemyLeafbug))
	ground.Pos = bar.Rally
	air := NewEnemy(g.level, waveSpecOf(1, EnemyFirewasp))
	air.Pos = bar.Rally
	g.enemies = []*Enemy{ground, air}
	airStart := air.Pos
	for range TPS / 2 {
		g.step()
	}
	if !ground.Blocked() {
		t.Error("yer düşmanı askerin önünde durmalı")
	}
	if air.Blocked() || air.Pos == airStart {
		t.Error("uçan düşman askere takılmamalı")
	}
	for range 10 * TPS {
		g.step()
	}
	if ground.Active() {
		t.Errorf("asker düşmanı öldürmeliydi (can %.0f)", ground.HP)
	}
}

// Ölen asker bir süre sonra kışladan yeniden çıkar; yükseltilen kışlanın
// askerleri güçlenir ve III. seviyede bir asker daha gelir.
func TestBarracksRespawnAndUpgrade(t *testing.T) {
	g := playing()
	bar := builtTower(g, TowerBarracks, 5, 3)
	g.step()
	u := g.units[0]
	u.HP = 0
	for range unitRespawn {
		g.step()
	}
	if u.Dead() || u.HP != u.MaxHP {
		t.Errorf("asker yeniden çıkmalıydı (can %.0f/%.0f)", u.HP, u.MaxHP)
	}

	bar.Level = 2
	g.step()
	if len(g.units) != 3 {
		t.Errorf("III. seviye kışlada %d asker var, beklenen 3", len(g.units))
	}
	for _, u := range g.units {
		if u.MaxHP != bar.Stats().UnitHP {
			t.Errorf("asker canı %.0f, beklenen %.0f", u.MaxHP, bar.Stats().UnitHP)
		}
	}

	// Kışla satılınca askerler de gider ve tuttukları düşman serbest kalır.
	e := NewEnemy(g.level, waveSpecOf(1, EnemyOrc))
	e.Pos = bar.Rally
	g.enemies = []*Enemy{e}
	for range TPS / 2 {
		g.step()
	}
	g.removeTower(bar)
	g.step()
	if len(g.units) != 0 || e.Blocked() {
		t.Errorf("satılan kışlanın askerleri kalmamalı (%d asker, tutuluyor=%v)", len(g.units), e.Blocked())
	}
}

// Kışla yoldan uzağa kurulamaz.
func TestBarracksNeedsNearbyPath(t *testing.T) {
	g := playing()
	g.money = 1000
	if g.tryBuild(TowerBarracks, 19, 0) {
		t.Error("yola uzak kışla kurulmamalı")
	}
	if !g.tryBuild(TowerBarracks, 5, 3) {
		t.Error("yol kenarına kışla kurulabilmeli")
	}
}

// Kan canavarı yenilenir; zehir yenilenmeyi durdurur.
func TestBloodMonsterRegenerates(t *testing.T) {
	g := playing()
	e := NewEnemy(g.level, waveSpecOf(3, EnemyBloodMonster))
	e.HP = e.MaxHP / 2
	e.Update(g.level)
	if e.HP <= e.MaxHP/2 {
		t.Error("kan canavarı iyileşmeli")
	}
	e.Poison(1, TPS)
	hp := e.HP
	e.Update(g.level)
	if e.HP >= hp {
		t.Error("zehirli kan canavarı iyileşmemeli")
	}
}

// Balçık ölünce iki küçük balçığa bölünür ve yerinde bir efekt bırakır.
func TestSlimeSplits(t *testing.T) {
	g := playing()
	e := NewEnemy(g.level, waveSpecOf(4, EnemySlime))
	g.enemies = []*Enemy{e}
	e.Hit(e.MaxHP * 10)
	g.removeFinished()
	if len(g.enemies) != 2 || g.enemies[0].Kind != EnemySlimelet {
		t.Fatalf("balçık iki küçük balçığa bölünmeli, %d düşman var", len(g.enemies))
	}
	found := false
	for _, fx := range g.effects {
		found = found || (fx.Style == effectSprite && fx.Sprite == fxSlime)
	}
	if !found {
		t.Error("balçık ölünce sıçrama efekti çıkmalı")
	}
}

// Hazır efektlerin süreleri paketteki sürelerle aynı tabloda; her efektin
// ömrü olmalı ki listeden silinsin.
func TestSpriteEffectsExpire(t *testing.T) {
	for id := range fxCount {
		fx := &Effect{Style: effectSprite, Sprite: id}
		for range fxTicks(id) {
			fx.Update()
		}
		if fxTicks(id) <= 0 || !fx.Done() {
			t.Errorf("efekt %d bitmiyor", id)
		}
	}
}

// Yardım kutusu (en uzun menü) ekrana sığmalı ve her satırı kutunun
// içinde kalmalı.
func TestHelpMenuFits(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		n := len(menuButtons(len(helpLines), []menuItem{{label: "Geri"}}))
		top, h := menuTop(n, len(helpLines)), menuHeight(n, len(helpLines))
		if top < 0 || top+h > ScreenHeight {
			t.Errorf("yardım kutusu ekrandan taşıyor: y %d..%d", top, top+h)
		}
		for _, l := range helpLines {
			w, _ := text.Measure(l, uiFace, 0)
			if int(w*textBody)+6*panelPad > 720 {
				t.Errorf("satır kutuya sığmıyor: %q", l)
			}
		}
	})
}
