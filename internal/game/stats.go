package game

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Kule istatistikleri: her kule bu oyunda verdiği hasarı ve öldürdüğü
// düşman sayısını tutar. Seçili kulenin üstünde küçük bir etiket olarak,
// duraklatma ve oyun sonu ekranlarında da en çok hasar veren kulelerin
// tablosu olarak görünür.
//
// Hasar, düşmanın gerçekten kaybettiği candır: kalkanın yuttuğu vuruş ve
// ölümden sonra artan hasar sayılmaz. Zehrin hasarı zehri bırakan kuleye,
// kışla askerlerinin vuruşu kışlaya yazılır. Mağaza eşyaları, takviye,
// paralı asker ve kahramanın vuruşları hiçbir kuleye yazılmaz.

// credit, e'nin before'dan bu yana kaybettiği canı by kulesine yazar;
// e bu sırada öldüyse öldürme de by'ındır.
func credit(by *Tower, e *Enemy, before float64) {
	if by == nil || before <= 0 {
		return
	}
	by.Dealt += before - e.HP // ölünce HP 0'a sabitlenir: artan sayılmaz
	if e.Dead {
		by.Kills++
	}
}

// fmtAmount, büyük sayıları kısaltır: 950, "12,3 bin", "1,2 milyon".
func fmtAmount(v float64) string {
	var s string
	switch {
	case v < 1000:
		return fmt.Sprintf("%.0f", v)
	case v < 1e6:
		s = fmt.Sprintf(T("%.1f bin"), v/1e3)
	default:
		s = fmt.Sprintf(T("%.1f milyon"), v/1e6)
	}
	return decimal(s)
}

// towerTitle, tabloda kulenin adı: dalı seçildiyse dalın adı, değilse
// "Okçu II".
func towerTitle(t *Tower) string {
	if b := t.BranchName(); b != "" {
		return b
	}
	return t.Kind.Spec().Name + " " + roman(t.Level+1)
}

// statsEntry, istatistik tablosunun bir satırı.
type statsEntry struct {
	tower *Tower
	gone  bool // satıldı ya da yıkıldı
}

// towerStats, bu oyunda hasar veren bütün kuleler (yıkılan ve satılanlar
// dahil), en çok hasar verenden başlayarak.
func (g *Game) towerStats() []statsEntry {
	var es []statsEntry
	for _, t := range g.towers {
		if t.Dealt > 0 {
			es = append(es, statsEntry{tower: t})
		}
	}
	for _, t := range g.retired {
		if t.Dealt > 0 {
			es = append(es, statsEntry{tower: t, gone: true})
		}
	}
	slices.SortStableFunc(es, func(a, b statsEntry) int {
		return cmp.Compare(b.tower.Dealt, a.tower.Dealt)
	})
	return es
}

// statsTotals, bütün kulelerin toplam hasarı ve öldürmesi.
func statsTotals(es []statsEntry) (dealt float64, kills int) {
	for _, e := range es {
		dealt += e.tower.Dealt
		kills += e.tower.Kills
	}
	return dealt, kills
}

// statsRows: tabloda gösterilen en çok kule sayısı.
const statsRows = 5

// Tablonun ölçüleri ve sütunları (sağa hizalı sayılar).
const (
	statsW      = 600
	statsPad    = 14
	statsRowH   = lineH + 6
	statsDealtX = statsW - statsPad - 150 // hasar sütununun sağ kenarı
	statsKillsX = statsW - statsPad       // öldürme sütununun sağ kenarı
)

// drawTowerStats, menü kutusunun altına en çok hasar veren kulelerin
// tablosunu çizer. Hasar veren kule yoksa hiçbir şey çizmez.
func (g *Game) drawTowerStats(dst *ebiten.Image, top int) {
	es := g.towerStats()
	if len(es) == 0 {
		return
	}
	dealt, kills := statsTotals(es)
	shown := es[:min(len(es), statsRows)]
	h := statsPad*2 + statsRowH*(len(shown)+2) // başlık + satırlar + toplam
	x := ScreenWidth/2 - statsW/2
	vector.FillRect(dst, float32(x), float32(top), statsW, float32(h), colPanel, false)
	vector.StrokeRect(dst, float32(x)+1, float32(top)+1, statsW-2, float32(h)-2, 2, colBorder, false)

	y := float64(top + statsPad)
	row := func(name, d, k string, clr color.Color) {
		drawText(dst, name, float64(x+statsPad), y, textBody, clr, text.AlignStart)
		drawText(dst, d, float64(x+statsDealtX), y, textBody, clr, text.AlignEnd)
		drawText(dst, k, float64(x+statsKillsX), y, textBody, clr, text.AlignEnd)
		y += statsRowH
	}
	row(T("En iyi kuleler"), T("Hasar"), T("Öldürme"), colGold)
	for _, e := range shown {
		name, clr := towerTitle(e.tower), color.Color(colText)
		if e.gone {
			name, clr = name+T(" (yok)"), colDim
		}
		row(name, fmtAmount(e.tower.Dealt), fmt.Sprint(e.tower.Kills), clr)
	}
	row(fmt.Sprintf(T("Toplam (%d kule)"), len(es)), fmtAmount(dealt), fmt.Sprint(kills), colGood)
}

// statsTableTop, n düğmeli, rows satırlı menü kutusunun hemen altı:
// tablo oraya çizilir.
func statsTableTop(buttons, rows int) int {
	return menuTop(buttons, rows) + menuHeight(buttons, rows) + 12
}

// drawSelectedStats, seçili kulenin üstünde küçük bir etiket: bu oyunda
// verdiği hasar ve öldürdüğü düşman. Dal kartları açıkken çizilmez
// (aynı yerdeler); hiç hasar vermeyen totem için de çizilmez.
func (g *Game) drawSelectedStats(dst *ebiten.Image) {
	t := g.selected
	if t == nil || g.branchPick || g.screen != screenPlaying || (t.Kind.Spec().Attack == attackNone && t.Dealt == 0) {
		return
	}
	s := fmt.Sprintf(T("%s hasar  %d öldürme"), fmtAmount(t.Dealt), t.Kills)
	w, _ := text.Measure(s, uiFace, 0)
	w *= textBody
	const pad = 5
	bw, bh := float32(w+2*pad), float32(lineH+2*pad)
	cx := min(max(float32(t.Pos.X), bw/2+2), ScreenWidth-bw/2-2)
	y := float32(t.Pos.Y) - TileSize - bh - 6 // kule görseli yukarı uzanır
	if tr := targetButtonRect(t); t.Kind.CanRetarget() && tr.Max.Y < int(t.Pos.Y) {
		y = float32(tr.Min.Y) - bh - 4 // hedef düğmesi kulenin üstündeyse onun da üstü
	}
	y = max(y, 2)
	vector.FillRect(dst, cx-bw/2, y, bw, bh, color.NRGBA{20, 16, 24, 210}, false)
	vector.StrokeRect(dst, cx-bw/2+1, y+1, bw-2, bh-2, 1, colBorder, false)
	drawText(dst, s, float64(cx), float64(y+pad), textBody, colText, text.AlignCenter)
}
