package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

func TestLevelPathTiles(t *testing.T) {
	l := NewLevel(defaultPath)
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
	l := NewLevel(defaultPath)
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

	p := tw.Update([]*Enemy{near, ahead, outOfRange})
	if p == nil {
		t.Fatal("kule ateş etmedi")
	}
	if p.target != ahead {
		t.Fatal("kule menzildeki en öndeki düşmanı hedeflemeli")
	}
	if tw.Update([]*Enemy{ahead}) != nil {
		t.Fatal("bekleme süresi dolmadan ikinci atış yapılmamalı")
	}
}

func TestCannonSplashDamage(t *testing.T) {
	center := geom.Vec{X: 100, Y: 100}
	target := &Enemy{Pos: center, HP: 100, MaxHP: 100}
	nearby := &Enemy{Pos: center.Add(geom.Vec{X: 20}), HP: 100, MaxHP: 100}
	far := &Enemy{Pos: center.Add(geom.Vec{X: 200}), HP: 100, MaxHP: 100}
	enemies := []*Enemy{target, nearby, far}

	p := newProjectile(center, target, TowerCannon) // hedefin üstünde doğar
	fx := p.Update(enemies)

	if fx == nil || !p.Done {
		t.Fatal("top mermisi patlamalıydı")
	}
	dmg := TowerCannon.Spec().Damage
	if target.HP != 100-dmg || nearby.HP != 100-dmg {
		t.Fatalf("alan içindekiler hasar almalı: hedef=%v yakın=%v", target.HP, nearby.HP)
	}
	if far.HP != 100 {
		t.Fatalf("alan dışındaki hasar almamalı: %v", far.HP)
	}
}

func TestBuildRules(t *testing.T) {
	g := New(nil)
	g.money = 60

	if g.canBuild(0, 2) {
		t.Error("yola kule kurulamamalı")
	}
	if g.canBuild(-1, 0) || g.canBuild(GridW, 0) {
		t.Error("harita dışına kule kurulamamalı")
	}

	g.tryBuild(0, 0)
	if len(g.towers) != 1 || g.money != 10 {
		t.Fatalf("kurulum sonrası kule=%d altın=%d", len(g.towers), g.money)
	}
	if g.canBuild(0, 0) {
		t.Error("dolu kareye kule kurulamamalı")
	}

	g.tryBuild(1, 0) // yetersiz altın
	if len(g.towers) != 1 {
		t.Error("altın yetmezken kule kurulmamalı")
	}
}

func TestWaveLifecycle(t *testing.T) {
	g := New(nil)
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

func TestTowerMenuListsAllTowers(t *testing.T) {
	menu := New(nil).towerMenu()
	for _, spec := range towerSpecs {
		if !strings.Contains(menu, spec.Name) {
			t.Errorf("menüde %q yok: %q", spec.Name, menu)
		}
	}
	for _, hk := range towerHotkeys {
		if !strings.Contains(menu, "["+hk.label+"]") {
			t.Errorf("menüde [%s] tuşu yok: %q", hk.label, menu)
		}
	}
}

func TestFloorDiv(t *testing.T) {
	for _, tc := range [][3]int{{31, 32, 0}, {32, 32, 1}, {-1, 32, -1}, {-32, 32, -1}, {-33, 32, -2}} {
		if got := floorDiv(tc[0], tc[1]); got != tc[2] {
			t.Errorf("floorDiv(%d,%d)=%d, beklenen %d", tc[0], tc[1], got, tc[2])
		}
	}
}

func TestPathLinksPickCorrectTiles(t *testing.T) {
	l := NewLevel(defaultPath)
	tests := []struct {
		x, y int
		want [2]int
	}{
		{0, 2, tilePathH},     // kenardan giren yol: soldan bağlı, yatay
		{2, 2, tilePathH},     // düz yatay
		{4, 2, tileDownLeft},  // soldan gelip aşağı döner
		{4, 5, tilePathV},     // düz dikey
		{4, 7, tileUpRight},   // yukarıdan gelip sağa döner
		{9, 7, tileUpLeft},    // soldan gelip yukarı döner
		{9, 2, tileDownRight}, // aşağıdan gelip sağa döner
		{19, 8, tilePathH},    // sağ kenardan çıkış
	}
	for _, tt := range tests {
		if got := pathTile(l.Links(tt.x, tt.y)); got != tt.want {
			t.Errorf("(%d,%d) karosu = %v, beklenen %v", tt.x, tt.y, got, tt.want)
		}
	}
	if l.Links(0, 0) != 0 {
		t.Error("çim karosunun bağlantısı olmamalı")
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
	for n := 1; n <= len(waveOrder)*2; n++ {
		want := waveOrder[(n-1)%len(waveOrder)]
		if got := waveSpec(n).Kind; got != want {
			t.Errorf("dalga %d türü = %d, beklenen %d", n, got, want)
		}
	}
}

func TestEveryEnemyKindAppearsInWaves(t *testing.T) {
	for k := range enemyKindCount {
		if !slices.Contains(waveOrder, k) {
			t.Errorf("%s hiçbir dalgada çıkmıyor", k.Spec().Name)
		}
	}
}

func TestFlyingWavesHaveLessHP(t *testing.T) {
	for n := 1; n <= len(waveOrder); n++ {
		w := waveSpec(n)
		base := 30 + float64(n-1)*12
		want := base
		if w.Kind.Spec().Flying {
			want = base * flyingHPScale
		}
		if w.EnemyHP != want {
			t.Errorf("dalga %d canı = %v, beklenen %v", n, w.EnemyHP, want)
		}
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
	if tw.Update([]*Enemy{air}) != nil {
		t.Error("top uçana ateş etmemeli")
	}
}

func TestSplashSkipsFlyers(t *testing.T) {
	center := geom.Vec{X: 100, Y: 100}
	target := &Enemy{Kind: EnemyLeafbug, Pos: center, HP: 100, MaxHP: 100}
	flyer := &Enemy{Kind: EnemyLocust, Pos: center.Add(geom.Vec{Y: flyHeight}), HP: 100, MaxHP: 100}

	p := newProjectile(center, target, TowerCannon)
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
	p := newProjectile(geom.Vec{X: 200, Y: 100}, air, TowerArrow)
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
	l := NewLevel(defaultPath)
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
