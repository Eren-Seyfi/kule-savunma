package game

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// III. seviyede iki dallı uzmanlaşma. II. seviyedeki kule yükseltilirken
// oyuncu iki daldan birini seçer; seçim kalıcıdır (kule satılana dek).
//
// Dal, kulenin III. seviye değerlerini (Levels[2]) değiştiren küçük bir
// fonksiyondur. Böylece:
//   - bedel, inşaat süresi ve gelişim ağacındaki III. düğüm aynı kalır
//     (düğüm iki dalı birden açar),
//   - dallar yeni bir mekanik gerektirmez: hitFx sayesinde her saldırı
//     zehir, yavaşlatma ve donmayı taşıyabilir.
//
// Dallar "aynı kulenin biraz güçlüsü" değil, farklı bir iş olsun diye
// seçildi: biri genelde tek hedefe/ağır vuruşa, öteki kalabalığa ya da
// kontrole (yavaşlatma, donma) yönelir.

// branchCount: her kulenin dal sayısı.
const branchCount = 2

// towerBranch, bir dalın adı, kısa açıklaması ve III. seviyeye etkisi.
type towerBranch struct {
	Name string
	Desc string // seçim kartında ve panelde görünür; kısa tutulmalı
	Mod  func(s *TowerLevel)
}

var towerBranches = [towerKindCount][branchCount]towerBranch{
	TowerArrow: {
		{"Keskin Okçu", "Ağır ok, uzun menzil", func(s *TowerLevel) {
			s.Damage *= 2.2
			s.Cooldown = s.Cooldown * 9 / 5
			s.Range += TileSize
		}},
		{"Ok Yağmuru", "Oklar alana yağar", func(s *TowerLevel) {
			s.Damage *= 0.8
			s.Splash = 0.8 * TileSize
		}},
	},
	TowerCannon: {
		{"Ağır Taş", "Çok sert, yavaş atış", func(s *TowerLevel) {
			s.Damage *= 1.8
			s.Cooldown = s.Cooldown * 13 / 10
			s.Splash *= 0.85
		}},
		{"Katran", "Alanı yavaşlatır", func(s *TowerLevel) {
			s.Damage *= 0.8
			s.Slow, s.SlowTicks = 0.5, TPS*2
		}},
	},
	TowerTesla: {
		{"Fırtına", "9 düşmana seker", func(s *TowerLevel) {
			s.Chain = 9
			s.Damage *= 0.8
		}},
		{"Yıldırım", "Ağır vuruş, sersemletir", func(s *TowerLevel) {
			s.Chain = 2
			s.Damage *= 2.5
			s.FreezeTicks = TPS / 2
		}},
	},
	TowerMage: {
		{"Başbüyücü", "Daha da ağır vuruş", func(s *TowerLevel) {
			s.Damage *= 1.6
			s.Cooldown = s.Cooldown * 5 / 4
		}},
		{"Alev Topu", "Alanı yakar", func(s *TowerLevel) {
			s.Damage *= 0.7
			s.Splash = TileSize
			s.Poison, s.PoisonTicks = 25, TPS*2
		}},
	},
	TowerMissile: {
		{"Güdümlü Füze", "Tek uçana ağır vuruş", func(s *TowerLevel) {
			s.Damage *= 2
			s.Splash = 0
			s.Range += TileSize
		}},
		{"Salvo", "Seri atış", func(s *TowerLevel) {
			s.Damage *= 0.75
			s.Cooldown = s.Cooldown * 3 / 5
		}},
	},
	TowerShock: {
		{"Buz Dalgası", "Dalga dondurur", func(s *TowerLevel) {
			s.FreezeTicks = TPS
			s.Cooldown = s.Cooldown * 5 / 4
		}},
		{"Yüksek Gerilim", "Çok daha sert dalga", func(s *TowerLevel) {
			s.Damage *= 3
			s.Cooldown = s.Cooldown * 4 / 5
		}},
	},
	TowerPoison: {
		{"Veba", "Güçlü ve uzun zehir", func(s *TowerLevel) {
			s.Poison *= 1.8
			s.PoisonTicks = TPS * 6
		}},
		{"Asit", "Geniş alan, yavaşlatır", func(s *TowerLevel) {
			s.Splash *= 1.3
			s.Slow, s.SlowTicks = 0.6, TPS*2
		}},
	},
	TowerBallista: {
		{"Kazık", "12 düşmanı deler", func(s *TowerLevel) {
			s.Pierce = 12
			s.Damage *= 0.85
		}},
		{"Zehirli Kazık", "Deldiğini zehirler", func(s *TowerLevel) {
			s.Poison, s.PoisonTicks = 30, TPS*3
		}},
	},
	TowerIce: {
		{"Buz Mızrağı", "Ağır vuruş, uzun donma", func(s *TowerLevel) {
			s.Damage *= 3
			s.FreezeTicks = TPS * 2
			s.Cooldown = s.Cooldown * 13 / 10
		}},
		{"Kar Fırtınası", "Alanı dondurur", func(s *TowerLevel) {
			s.Splash = TileSize
			s.FreezeTicks = s.FreezeTicks * 4 / 5
		}},
	},
	TowerSniper: {
		{"Suikastçı", "Tek atışta dev hasar", func(s *TowerLevel) {
			s.Damage *= 1.8
			s.Cooldown = s.Cooldown * 7 / 5
		}},
		{"Seri Nişancı", "İki kat hızlı atış", func(s *TowerLevel) {
			s.Damage *= 0.6
			s.Cooldown /= 2
		}},
	},
	TowerTotem: {
		{"Savaş Totemi", "Kule hasarı +%70", func(s *TowerLevel) {
			s.Buff = 0.7
			s.Range *= 0.9
		}},
		{"Sis Totemi", "Düşmanı yavaşlatır", func(s *TowerLevel) {
			s.Buff = 0.35
			s.Range *= 1.25
			s.Slow = 0.7 // süresi totemAuraTicks: totem her tick tazeler
		}},
	},
	TowerBomber: {
		{"Ağır Bomba", "Dev patlama", func(s *TowerLevel) {
			s.Damage *= 1.7
			s.Splash *= 1.2
			s.Cooldown = s.Cooldown * 7 / 5
		}},
		{"Yangın Bombası", "Alanı yakar", func(s *TowerLevel) {
			s.Poison, s.PoisonTicks = 25, TPS*3
		}},
	},
	TowerBarracks: {
		{"Şövalyeler", "Çok dayanıklı askerler", func(s *TowerLevel) {
			s.UnitHP *= 1.6
		}},
		{"Akıncılar", "4 asker, sert vuruş", func(s *TowerLevel) {
			s.Units = 4
			s.UnitHP *= 0.8
			s.Damage *= 1.3
		}},
	},
}

// Branch, kulenin b. dalı.
func (k TowerKind) Branch(b int) towerBranch { return towerBranches[k][b] }

// branchStats, k kulesinin b. dalındaki III. seviye değerleri.
func branchStats(k TowerKind, b int) TowerLevel {
	s := k.Spec().Levels[maxLevel-1]
	towerBranches[k][b].Mod(&s)
	return s
}

// levelStats, kulenin lvl. seviyedeki değerleri; III. seviyede dalı da
// uygulanır.
func levelStats(k TowerKind, lvl, branch int) TowerLevel {
	if lvl == maxLevel-1 {
		return branchStats(k, branch)
	}
	return k.Spec().Levels[lvl]
}

// BranchName, kulenin seçilmiş dalının adı ("" = henüz III. seviye değil).
func (t *Tower) BranchName() string {
	if t.Level < maxLevel-1 {
		return ""
	}
	return t.Kind.Branch(t.Branch).Name
}

// needsBranch, kulenin sıradaki yükseltmesi dal seçimi mi?
func (t *Tower) needsBranch() bool { return t.CanUpgrade() && t.Level+1 == maxLevel-1 }

// --- Dal seçim kartları -----------------------------------------------------

// II. seviyedeki kule yükseltilirken (Yükselt [U]) kulenin üstünde iki kart
// açılır: dalın adı ve ne yaptığı. [1] / [2] ya da tıklama seçer, sağ tık
// ya da Esc vazgeçer. Kart açıkken para düşülmez.
const (
	branchCardW   = 250
	branchCardH   = 52
	branchCardGap = 8
)

// branchCardRects, iki kartın yeri: kulenin üstünde yan yana; yukarıda
// yer yoksa kulenin altında. Ekranın kenarlarından taşmaz.
func branchCardRects(t *Tower) [branchCount]image.Rectangle {
	w := branchCount*branchCardW + (branchCount-1)*branchCardGap
	x := int(t.Pos.X) - w/2
	x = min(max(x, panelPad), ScreenWidth-w-panelPad)
	y := int(t.Pos.Y) - TileSize - branchCardH - 8 // kule görseli yukarı uzanır
	if tr := targetButtonRect(t); tr.Max.Y < int(t.Pos.Y) {
		y = tr.Min.Y - branchCardH - 8 // hedef düğmesi de kulenin üstünde: onun da üstü
	}
	if y < panelPad {
		y = int(t.Pos.Y) + TileSize/2 + targetBtnH + 12 // hedef düğmesinin altı
	}
	var rs [branchCount]image.Rectangle
	for i := range rs {
		cx := x + i*(branchCardW+branchCardGap)
		rs[i] = image.Rect(cx, y, cx+branchCardW, y+branchCardH)
	}
	return rs
}

// branchButtons, dal kartları (açıksa).
func (g *Game) branchButtons() []button {
	t := g.selected
	if !g.branchPick || t == nil || !t.needsBranch() {
		return nil
	}
	keys := [branchCount]ebiten.Key{ebiten.Key1, ebiten.Key2}
	rs := branchCardRects(t)
	var bs []button
	for b := range branchCount {
		br := t.Kind.Branch(b)
		bs = append(bs, button{
			rect:    rs[b],
			label:   fmt.Sprintf("%d: %s", b+1, br.Name),
			sub:     br.Desc,
			keys:    []ebiten.Key{keys[b]},
			enabled: true,
			action:  func() { g.upgradeSelectedBranch(b) },
		})
	}
	return bs
}

// hoveredBranch, fare bir dal kartının üstündeyse o dal.
func (g *Game) hoveredBranch() (int, bool) {
	for i, b := range g.branchButtons() {
		if b.contains(g.mouseX, g.mouseY) {
			return i, true
		}
	}
	return 0, false
}
