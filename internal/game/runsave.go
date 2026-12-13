package game

import (
	"fmt"
	"math/rand/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

// Oyun ortasında kaydetme. Oyun her dalga başlarken ve bitince, dalga
// arasında ana menüye dönülünce ya da oyundan çıkılınca kaydedilir
// (save.Run). Dalga ortasında çıkılırsa o dalga başlamadan önceki kayıt
// kalır: devam edince dalga baştan gelir. Böylece düşmanlar, mermiler ve
// askerler gibi anlık şeyler hiç kaydedilmez; kayıt küçük ve sağlam kalır.

// checkpoint, oyunu kaydeder. Dalga sürüyorsa yeni bir kayıt alınmaz
// (dalga başındaki kayıt geçerli kalır), sadece ilerleme diske yazılır.
func (g *Game) checkpoint() {
	if !g.countsProgress() || !g.running() {
		return
	}
	if !g.waveActive {
		g.progress.Run = g.snapshot()
	}
	g.persist(T("Oyun kaydedilemedi!"))
}

// running, bir oyun sürüyor mu? Oynanırken, duraklatılmışken ve
// duraklatma menüsünden açılan ayarlarda evet; menülerde, zafer ve oyun
// bitti ekranlarında (oradaki oyun bitmiştir) hayır.
func (g *Game) running() bool {
	switch g.screen {
	case screenPlaying, screenPaused:
		return true
	case screenSettings:
		return g.sys.settingsBack == screenPaused
	}
	return false
}

// snapshot, oyunun dalga arasındaki hâli. Yerde toplanmamış ganimet
// toplanmış sayılır: altını kasaya, elması kayda geçer.
func (g *Game) snapshot() *save.Run {
	r := &save.Run{
		MapID:        g.def.ID,
		Difficulty:   g.diff.Spec().Key,
		Endless:      g.endless,
		Wave:         g.wave,
		Money:        g.money,
		Lives:        g.lives,
		LivesAtStart: g.livesAtStart,
		Spawned:      g.spawned,
		EarlyGold:    g.earlyGold,
		BuiltKinds:   g.builtKinds,
		ReinforceIn:  g.reinforceIn,
		Towers:       []save.RunTower{},
	}
	if g.mapIndex == seedMapIndex {
		r.Seed = g.def.Seed
	}
	for _, l := range g.loot {
		if !l.taken {
			r.Money += l.Gold
			r.Gems += l.Gems
		}
	}
	if g.rngSrc != nil {
		r.RNG, _ = g.rngSrc.MarshalBinary() // PCG'nin hata dönmesi mümkün değil
	}
	if h := g.hero; h != nil {
		r.Hero = save.RunHero{XP: h.dealt, X: h.rally.X, Y: h.rally.Y}
	}
	for _, t := range g.towers {
		r.Towers = append(r.Towers, runTower(t))
	}
	for _, t := range g.retired {
		r.Retired = append(r.Retired, runTower(t))
	}
	r.ItemsBought = append([]int(nil), g.itemsBought[:]...)
	return r
}

func runTower(t *Tower) save.RunTower {
	return save.RunTower{
		Kind: t.Kind.Spec().Key, X: t.TX, Y: t.TY,
		Level: t.Level, Branch: t.Branch, Target: int(t.Target),
		Life: t.life, Invested: t.Invested, Dealt: t.Dealt, Kills: t.Kills,
		Work: t.work, WorkTotal: t.workTotal, Upgrading: t.upgrading,
	}
}

// towerKindByKey, kalıcı kimliği verilen kule türü.
func towerKindByKey(key string) (TowerKind, bool) {
	for k := range towerKindCount {
		if k.Spec().Key == key {
			return k, true
		}
	}
	return 0, false
}

// restoreTower, kaydı bir kuleye çevirir. Kayıt elle bozulmuşsa
// (bilinmeyen tür, harita dışı) false döner.
func restoreTower(rt save.RunTower) (*Tower, bool) {
	k, ok := towerKindByKey(rt.Kind)
	if !ok || !inBounds(rt.X, rt.Y) {
		return nil, false
	}
	t := NewTower(k, rt.X, rt.Y)
	t.Level = min(max(rt.Level, 0), maxLevel-1)
	t.Branch = min(max(rt.Branch, 0), branchCount-1)
	if rt.Target >= 0 && rt.Target < int(targetModeCount) {
		t.Target = targetMode(rt.Target)
	}
	t.life = min(max(rt.Life, 0.01), 1)
	t.Invested = max(rt.Invested, 0)
	t.Dealt, t.Kills = max(rt.Dealt, 0), max(rt.Kills, 0)
	if rt.Work > 0 {
		t.work, t.workTotal = rt.Work, max(rt.WorkTotal, rt.Work)
		t.upgrading = rt.Upgrading && t.Level < maxLevel-1
	}
	t.unitLevel = t.Level
	return t, true
}

// runMap, kayıtlı oyunun haritası: index'i ve tanımı.
func (g *Game) runMap(r *save.Run) (int, MapDef, bool) {
	if r.Seed > 0 {
		def := seedMap(r.Seed)
		return seedMapIndex, def, def.ID == r.MapID
	}
	for i, m := range maps {
		if m.ID == r.MapID {
			return i, m, true
		}
	}
	return 0, MapDef{}, false
}

// resumeRun, kayıtlı oyunu kaldığı dalga arasından sürdürür. Kayıt yoksa
// ya da açılamıyorsa (harita artık yok) false döner.
func (g *Game) resumeRun() bool {
	r := g.progress.Run
	if r == nil {
		return false
	}
	i, def, ok := g.runMap(r)
	if !ok {
		g.progress.Run = nil
		g.persist(T("İlerleme kaydedilemedi!"))
		g.showMessage(T("Kayıtlı oyunun haritası bulunamadı"))
		return false
	}
	if i == seedMapIndex {
		g.sys.seedPick = r.Seed
	}
	g.load(i, def)
	g.progress.Run = r // load yeni oyun sanıp kaydı sildi
	g.diff, g.endless = difficultyByKey(r.Difficulty), r.Endless

	g.wave = max(r.Wave, 0)
	g.money = max(r.Money, 0)
	g.lives = max(r.Lives, 1)
	g.livesAtStart = max(r.LivesAtStart, g.lives)
	g.spawned = max(r.Spawned, 0)
	g.earlyGold, g.builtKinds = max(r.EarlyGold, 0), r.BuiltKinds
	g.reinforceIn = max(r.ReinforceIn, 0)
	for k := range min(len(r.ItemsBought), len(g.itemsBought)) {
		g.itemsBought[k] = max(r.ItemsBought[k], 0)
	}
	if r.Gems > 0 { // kayıt alınırken yerde kalan elmas
		g.progress.Gems += r.Gems
		r.Gems = 0
	}
	if len(r.RNG) > 0 {
		src := &rand.PCG{}
		if src.UnmarshalBinary(r.RNG) == nil {
			g.rngSrc, g.rng = src, rand.New(src)
		}
	}

	h := g.hero
	h.dealt = max(r.Hero.XP, 0)
	h.levelUp()
	h.HP = h.MaxHP
	if at, ok := g.deployPoint(geom.Vec{X: r.Hero.X, Y: r.Hero.Y}); ok {
		h.Pos, h.rally = at, at // kaydedilen yer yoldan kaymışsa en yakın yola
	}

	for _, rt := range r.Towers {
		t, ok := restoreTower(rt)
		if !ok || !g.canBuild(t.TX, t.TY) {
			continue // bozuk kayıt: o kule atlanır
		}
		g.towers = append(g.towers, t)
		g.occupied[t.TX][t.TY] = true
	}
	for _, rt := range r.Retired {
		if t, ok := restoreTower(rt); ok {
			g.retired = append(g.retired, t)
		}
	}
	g.showMessage(fmt.Sprintf(T("Kaldığın yerden: dalga %d seni bekliyor"), g.wave+1))
	return true
}
