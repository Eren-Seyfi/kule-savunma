package game

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Başarımlar: bir kez açılır, elmas verir ve kayda yazılır. Koşullar
// oyunun o anki durumuna bakan fonksiyonlardır; checkAchievements oyun
// sırasında saniyede bir, ayrıca zaferde ve yenilgide çağrılır. Test
// modunda ve test haritasında başarım açılmaz.

// achievement, bir başarımın tanımı.
type achievement struct {
	ID   string // kayıttaki kalıcı kimlik: sonradan DEĞİŞTİRME
	Name string
	Desc string
	Gems int // açılınca verilen elmas

	Done func(g *Game) bool
	// Progress, oyunlar boyunca biriken başarımın ilerlemesi (şimdiki,
	// hedef). Başarımlar ekranında gösterilir; nil ise gösterilmez.
	Progress func(g *Game) (int, int)
}

// Başarımların eşikleri.
const (
	achKills       = 1000
	achBosses      = 25
	achEndless     = 30
	achEarlyGold   = 300
	achRich        = 3000
	achTowerDamage = 50_000
	achTowers      = 20
)

var achievements = []achievement{
	{ID: "ilk-zafer", Name: "İlk Zafer", Desc: "Bir haritayı kazan", Gems: 5,
		Done: func(g *Game) bool { return len(g.progress.Best) > 0 }},
	{ID: "kusursuz", Name: "Kusursuz", Desc: "Hiç can kaybetmeden kazan (Kolay sayılmaz)", Gems: 15,
		Done: func(g *Game) bool {
			return g.screen == screenVictory && g.lives >= g.livesAtStart && g.diff != diffEasy
		}},
	{ID: "kabus", Name: "Kâbus Avcısı", Desc: "Kabus zorluğunda bir harita kazan", Gems: 20,
		Done: func(g *Game) bool { return g.screen == screenVictory && g.diff == diffNightmare }},
	{ID: "fatih", Name: "Fatih", Desc: "Bütün bölümleri kazan", Gems: 25,
		Done: func(g *Game) bool {
			got, all := g.chaptersCleared()
			return got == all
		},
		Progress: (*Game).chaptersCleared},
	{ID: "yildizlar", Name: "Yıldız Koleksiyoncusu", Desc: "Bütün bölümlerde 3 yıldız al", Gems: 30,
		Done: func(g *Game) bool {
			got, all := g.totalStars()
			return got == all
		},
		Progress: (*Game).totalStars},
	{ID: "sadece-okcu", Name: "Sadece Okçu", Desc: "Yalnızca Okçu kurarak bir harita kazan", Gems: 15,
		Done: func(g *Game) bool { return g.screen == screenVictory && g.builtKinds == 1<<TowerArrow }},
	{ID: "bin-dusman", Name: "Bin Düşman", Desc: fmt.Sprintf("Toplam %d düşman öldür", achKills), Gems: 10,
		Done:     func(g *Game) bool { return g.progress.TotalKills >= achKills },
		Progress: func(g *Game) (int, int) { return min(g.progress.TotalKills, achKills), achKills }},
	{ID: "boss-avcisi", Name: "Boss Avcısı", Desc: fmt.Sprintf("Toplam %d boss öldür", achBosses), Gems: 15,
		Done:     func(g *Game) bool { return g.progress.BossKills >= achBosses },
		Progress: func(g *Game) (int, int) { return min(g.progress.BossKills, achBosses), achBosses }},
	{ID: "sonsuz-30", Name: "Sonsuzluğa Doğru", Desc: fmt.Sprintf("Sonsuz modda %d dalga atlat", achEndless), Gems: 20,
		Done: func(g *Game) bool {
			return g.bestEndless() >= achEndless || (g.endless && g.wavesCleared() >= achEndless)
		},
		Progress: func(g *Game) (int, int) { return min(g.bestEndless(), achEndless), achEndless }},
	{ID: "efsane", Name: "Efsane", Desc: "Kahramanı 5. seviyeye çıkar", Gems: 10,
		Done: func(g *Game) bool { return g.hero != nil && g.hero.Level == heroMaxLevel-1 }},
	{ID: "uzman", Name: "Uzman", Desc: "Bir kuleyi III. seviyede uzmanlaştır", Gems: 5,
		Done: func(g *Game) bool {
			return slices.ContainsFunc(g.towers, func(t *Tower) bool { return t.Level == maxLevel-1 && !t.Busy() })
		}},
	{ID: "aceleci", Name: "Aceleci", Desc: fmt.Sprintf("Bir oyunda erken çağırarak %d altın kazan", achEarlyGold), Gems: 10,
		Done: func(g *Game) bool { return g.earlyGold >= achEarlyGold }},
	{ID: "hazine", Name: "Hazine Avcısı", Desc: fmt.Sprintf("Elinde %d altın biriktir", achRich), Gems: 10,
		Done: func(g *Game) bool { return g.screen == screenPlaying && g.money >= achRich }},
	{ID: "kule-ustasi", Name: "Kule Ustası", Desc: "Tek bir kule bir oyunda 50 bin hasar versin", Gems: 15,
		Done: func(g *Game) bool {
			return slices.ContainsFunc(g.towers, func(t *Tower) bool { return t.Dealt >= achTowerDamage })
		}},
	{ID: "kale", Name: "Kale", Desc: fmt.Sprintf("Aynı anda %d kule kur", achTowers), Gems: 10,
		Done: func(g *Game) bool { return len(g.towers) >= achTowers }},
}

// chaptersCleared, kazanılmış bölüm sayısı ve bölüm sayısı.
func (g *Game) chaptersCleared() (got, all int) {
	for _, m := range maps {
		if g.progress.Cleared(m.ID) {
			got++
		}
	}
	return got, len(maps)
}

// bestEndless, bütün haritalarda sonsuz modda atlatılan en çok dalga.
func (g *Game) bestEndless() int {
	best := 0
	for _, n := range g.progress.Endless {
		best = max(best, n)
	}
	return best
}

// countsProgress, bu oyun ilerlemeye (başarımlar, sayaçlar) sayılır mı?
func (g *Game) countsProgress() bool {
	return !g.testMode && g.mapIndex != testMapIndex && g.mapIndex != tutorialMapIndex
}

// recordKill, ölen düşmanı oyunlar arası sayaçlara yazar. Kayıt dalga
// sonunda ve oyun bitince yapılır: her ölümde diske yazılmaz.
func (g *Game) recordKill(e *Enemy) {
	if !g.countsProgress() {
		return
	}
	g.progress.TotalKills++
	if e.Kind.Spec().Boss {
		g.progress.BossKills++
	}
}

// checkAchievements, koşulu sağlanan başarımları açar, elmasını verir ve
// bildirimini sıraya koyar. Açılan olduysa true döner; kaydetmek çağıranın
// işidir (zafer ve yenilgi zaten kaydeder, iki kez yazılmasın).
func (g *Game) checkAchievements() bool {
	if !g.countsProgress() {
		return false
	}
	opened := false
	for _, a := range achievements {
		if g.progress.HasAchievement(a.ID) || !a.Done(g) {
			continue
		}
		g.progress.Unlock(a.ID)
		g.progress.Gems += a.Gems
		g.sys.achQueue = append(g.sys.achQueue, a)
		opened = true
	}
	if opened {
		g.play(sound.Victory)
	}
	return opened
}

// achCheckEvery: oyun sırasında başarımlara kaç tickte bir bakılır.
const achCheckEvery = TPS

// --- Bildirim ---------------------------------------------------------------

// Açılan başarım sağ üstte bir kart olarak achToastTicks görünür; birden
// çok açıldıysa sırayla. Gerçek zamanda sayar (oyun hızından bağımsız) ve
// ekran değişse de (ör. zafer ekranı) sürer.
const (
	achToastTicks = TPS * 7 / 2
	achToastW     = 440
	achToastH     = 64
)

// updateAchievementToast, sıradaki bildirimin süresini ilerletir.
func (s *session) updateAchievementToast() {
	if len(s.achQueue) == 0 {
		return
	}
	if s.achAge++; s.achAge >= achToastTicks {
		s.achQueue, s.achAge = s.achQueue[1:], 0
	}
}

// drawAchievementToast, sıradaki bildirimi çizer.
func (g *Game) drawAchievementToast(dst *ebiten.Image) {
	if len(g.sys.achQueue) == 0 {
		return
	}
	a := g.sys.achQueue[0]
	// Kart sağdan kayarak gelir, sonunda kayarak gider.
	slide := float32(1)
	const in = TPS / 4
	switch age := g.sys.achAge; {
	case age < in:
		slide = float32(age) / in
	case age > achToastTicks-in:
		slide = float32(achToastTicks-age) / in
	}
	x := float32(ScreenWidth) - (achToastW+panelPad*2)*slide + panelPad
	y := float32(panelPad * 6)
	vector.FillRect(dst, x, y, achToastW, achToastH, colPanel, false)
	vector.StrokeRect(dst, x+1, y+1, achToastW-2, achToastH-2, 3, colStar, false)
	drawStar(dst, x+30, y+achToastH/2, 16, true)
	tx := float64(x + 58)
	drawText(dst, T("Başarım: ")+a.Name, tx, float64(y+10), textBody, colStar, text.AlignStart)
	drawGem(dst, float32(tx)+7, y+10+lineH+4+lineH/2, 8)
	drawText(dst, fmt.Sprintf(T("+%d elmas"), a.Gems), tx+20, float64(y+10+lineH+4), textBody, colGem, text.AlignStart)
}

// --- Başarımlar ekranı ------------------------------------------------------

// Kartlar iki sütunda dizilir.
const (
	achCardW   = 580
	achCardH   = 70
	achCardGap = 10
	achTop     = 100
)

func achCardRect(i int) image.Rectangle {
	x0 := ScreenWidth/2 - achCardW - achCardGap/2
	x := x0 + (i%2)*(achCardW+achCardGap)
	y := achTop + (i/2)*(achCardH+achCardGap)
	return image.Rect(x, y, x+achCardW, y+achCardH)
}

// achievementButtons, başarımlar ekranının düğmesi: Geri.
func (g *Game) achievementButtons() []button {
	rows := (len(achievements) + 1) / 2
	y := achTop + rows*(achCardH+achCardGap) + 6
	return buttonRow(y, []menuItem{
		{T("Geri"), []ebiten.Key{ebiten.KeyEnter, ebiten.KeyBackspace}, func() { g.screen = screenMenu }},
	})
}

// drawAchievements, başarımlar ekranı: başlık, açılan sayısı ve kartlar.
func (g *Game) drawAchievements(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)
	drawText(dst, T("Başarımlar"), ScreenWidth/2, 30, textTitle, colGold, text.AlignCenter)
	got := 0
	for _, a := range achievements {
		if g.progress.HasAchievement(a.ID) {
			got++
		}
	}
	drawText(dst, fmt.Sprintf(T("%d / %d açıldı"), got, len(achievements)), 24, 52, textBody, colStar, text.AlignStart)
	g.drawGemCount(dst, ScreenWidth-24, 52, text.AlignEnd)

	for i, a := range achievements {
		r := achCardRect(i)
		open := g.progress.HasAchievement(a.ID)
		bg, border, nameClr := colPanel, colBorder, color.Color(colDim)
		if open {
			bg, border, nameClr = colPanelHi, colStar, colStar
		}
		x, y := float32(r.Min.X), float32(r.Min.Y)
		vector.FillRect(dst, x, y, achCardW, achCardH, bg, false)
		vector.StrokeRect(dst, x+1, y+1, achCardW-2, achCardH-2, 2, border, false)
		drawStar(dst, x+32, y+achCardH/2, 18, open)

		tx := float64(r.Min.X + 62)
		drawText(dst, a.Name, tx, float64(r.Min.Y+10), textBody, nameClr, text.AlignStart)
		drawText(dst, a.Desc, tx, float64(r.Min.Y+10+lineH+6), textBody, colText, text.AlignStart)

		// Sağ üstte ödül; açılmadıysa ve ilerlemesi varsa onun altında.
		right := float64(r.Max.X - 12)
		gems := fmt.Sprintf("+%d", a.Gems)
		gw, _ := text.Measure(gems, uiFace, 0)
		drawText(dst, gems, right, float64(r.Min.Y+10), textBody, colGem, text.AlignEnd)
		drawGem(dst, float32(right-gw*textBody)-12, float32(r.Min.Y+10)+lineH/2, 8)
		if !open && a.Progress != nil {
			cur, goal := a.Progress(g)
			drawText(dst, fmt.Sprintf("%d / %d", cur, goal), right, float64(r.Min.Y+10+lineH+6), textBody, colDim, text.AlignEnd)
		}
	}
}
