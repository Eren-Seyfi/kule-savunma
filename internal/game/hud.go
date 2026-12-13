package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// drawUI, haritanın üstündeki her şeyi çizer: alt panel, bildirim ve
// ekrana göre menü kutusu.
func (g *Game) drawUI(dst *ebiten.Image) {
	g.drawPanel(dst)
	g.drawHalted(dst)
	if g.messageTimer > 0 && (g.screen == screenPlaying || g.screen == screenVictory) {
		g.drawToast(dst, g.message)
	}

	switch g.screen {
	case screenMenu:
		g.drawMenu(dst, T("Kule Savunma"), T("Yolu koru, dalgaları durdur!"), nil)
	case screenHelp:
		g.drawMenu(dst, T("Nasıl Oynanır?"), "", helpLines)
	case screenSettings:
		g.drawSettings(dst)
	case screenMapSelect:
		vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)
		drawText(dst, T("Harita Seç"), ScreenWidth/2, 40, textTitle, colGold, text.AlignCenter)
		g.drawGemCount(dst, ScreenWidth-24, 52, text.AlignEnd)
		got, all := g.totalStars()
		drawStar(dst, 24+11, 52+lineH/2, 11, true)
		drawText(dst, fmt.Sprintf("%d / %d", got, all), 24+28, 52, textBody, colStar, text.AlignStart)
		g.drawModeSelect(dst)
	case screenSeedSelect:
		g.drawSeedSelect(dst)
	case screenShop:
		g.drawShop(dst)
	case screenPerks:
		g.drawPerks(dst)
	case screenAchievements:
		g.drawAchievements(dst)
	case screenPaused:
		sub := fmt.Sprintf(T("%s - Dalga %d/%d"), g.mapDef().Name, g.wave, g.mapDef().Waves)
		if g.endless {
			sub = fmt.Sprintf(T("%s - Sonsuz mod, dalga %d"), g.mapDef().Name, g.wave)
		}
		sub += "  (" + g.diff.Spec().Name + ")"
		if g.waveActive && g.countsProgress() {
			sub += T("  Kayıt: dalga başından") // dalga ortası kaydedilmez (bkz. runsave.go)
		}
		g.drawMenu(dst, T("Duraklatıldı"), sub, nil)
		g.drawTowerStats(dst, statsTableTop(len(g.buttons()), 0))
	case screenGameOver:
		g.drawMenu(dst, T("Oyun Bitti"), g.gameOverText(), nil)
		g.drawTowerStats(dst, statsTableTop(len(g.buttons()), 0))
	case screenVictory:
		sub := fmt.Sprintf(T("%s kazanıldı, %d can kaldı"), g.mapDef().Name, g.lives)
		if g.wonGems > 0 {
			sub += fmt.Sprintf(T("  +%d elmas"), g.wonGems)
		}
		g.drawMenuBox(dst, T("Zafer!"), sub, nil, victoryRows)
		// Yıldızlar alt yazının altında, kutuda onlara ayrılan satırda.
		y := victoryStarsY(len(g.buttons()))
		drawStarRow(dst, ScreenWidth/2-starRowW(victoryStarR)/2, float32(y), victoryStarR, g.wonStars)
		g.drawTowerStats(dst, statsTableTop(len(g.buttons()), victoryRows))
	}
	if g.screen == screenPlaying {
		g.drawBossBar(dst)
	}
	if g.screen == screenPlaying && g.mapIndex == testMapIndex {
		g.drawTestBar(dst)
	}
	if g.screen == screenPlaying && g.menuOpen {
		g.drawBuildMenu(dst)
	}
	if g.screen == screenPlaying {
		g.drawTutorial(dst)
	}
	if g.screen == screenPlaying && g.itemShopOpen {
		g.drawItemShop(dst)
	}
	g.drawSelectedStats(dst)
	g.drawAim(dst)
	for _, b := range g.buttons() {
		g.drawButton(dst, b)
	}
	g.drawStats(dst)
	g.drawAchievementToast(dst)
}

// drawTestBar, test haritasının üst şeridinin zemini ve güç yazısı;
// düğmeler testBarButtons'tan gelir.
func (g *Game) drawTestBar(dst *ebiten.Image) {
	vector.FillRect(dst, 0, 0, ScreenWidth, testBarH, color.NRGBA{20, 22, 34, 200}, false)
	_, label, _ := testWaveRects()
	drawText(dst, fmt.Sprintf(T("Güç: Dalga %d"), g.testWave), float64(label.Min.X+label.Dx()/2),
		float64(label.Min.Y+label.Dy()/2-lineH/2), textBody, colGold, text.AlignCenter)
}

// drawBuildMenu, kurma menüsünün kutusu ve başlığı; kule düğmeleri
// buildMenuButtons'tan gelir.
func (g *Game) drawBuildMenu(dst *ebiten.Image) {
	r := g.buildMenuRect()
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	vector.FillRect(dst, x+4, y+4, w, h, color.NRGBA{0, 0, 0, 90}, false) // gölge
	vector.FillRect(dst, x, y, w, h, colPanel, false)
	vector.StrokeRect(dst, x+1, y+1, w-2, h-2, 2, colBorder, false)
	drawText(dst, T("Kule kur"), float64(r.Min.X+buildMenuPad+2), float64(r.Min.Y+buildMenuPad), textBody, colGold, text.AlignStart)
	drawText(dst, T("Esc: kapat"), float64(r.Max.X-buildMenuPad-2), float64(r.Min.Y+buildMenuPad+6), 1, colDim, text.AlignEnd)
}

// drawEnemyIcon, düşman düğmesinin içine türün aşağı bakan karesini
// çizer (türün rengi ve boyuyla; büyükler düğmeye kırpılır).
func (g *Game) drawEnemyIcon(dst *ebiten.Image, k EnemyKind, r image.Rectangle) {
	if g.art == nil {
		return
	}
	art := g.enemyArt(k)
	face, flip := facing(geom.Vec{Y: 1}, art.SideFacesLeft)
	frame := art.Sheet.Frame(assets.EnemyRow(art.MoveAnim, face), 0)
	// 48 piksellik düğmede kare 64 piksel sayılır; küçük kutularda orantılı küçülür.
	box := 64 * float64(r.Dx()) / 48
	scale := 0.8 * min(enemyScale(k), 1.3) * box / float64(min(art.Sheet.FrameW, art.Sheet.FrameH))
	center := geom.Vec{X: float64(r.Min.X + r.Dx()/2), Y: float64(r.Min.Y + r.Dy()/2)}
	drawSpriteCS(dst.SubImage(r.Inset(2)).(*ebiten.Image), frame, center, 0, scale, flip, enemyTint(k))
}

var helpLines = []string{
	"Boş karoya tıkla: kurma menüsü ([1]-[0], [-], [=], [B])",
	"Sol tık kuleye: seç  -  [U] yükselt, [S] sat, [F] hedef",
	"[H] kahraman: yola tıkla, oraya gider  -  [E] yetenek",
	"Sağ tık/Esc: iptal  Boşluk: dalga  P: dur  Z/X: hız",
	"Mancınık sadece yeri, füze sadece havayı vurur.",
	"Şimşek zincirleme seker, şok düşmanı yavaşlatır.",
	"Zehir zırhı deler; balista sıradakileri deler.",
	"Buz dondurur; nişancı en güçlüyü vurur.",
	"Totem yakın kuleleri güçlendirir; bombacı uzağa atar.",
	"Kurulan/yükseltilen kule bitene kadar ateş etmez.",
	"Şifacıyı önce vur. Bölünen ve balçık ölünce bölünür.",
	"Her 5. dalgada boss, son dalgada dev boss gelir.",
	"Kalkanlı ilk vuruşları savar: hızlı kuleler iyi gelir.",
	"Hayalet ara ara görünmez; alev ruhu yavaşlamaz, donmaz.",
	"Ağaç ve kayalara kule kurulamaz. Kışla askeri yolu keser.",
	"Kuleler dalgada yıpranır: [R] onar ya da yükselt.",
	"Zaferde elmas: gelişim ağacında kule ve seviye açılır.",
	"Kırmızı oklar: düşmanın girişi. Sarı oklar: çıkışı.",
	"[T] takviye: yola 2 asker iner. Kan canavarını zehirle.",
	"Düşen paraya tıkla: topla. [M] mağaza. F11: tam ekran",
}

// drawMenu, ekranın ortasına başlıklı bir kutu çizer; düğmeler
// buttons()'tan gelir. lines verilirse başlığın altına yazılır.
func (g *Game) drawMenu(dst *ebiten.Image, title, subtitle string, lines []string) {
	g.drawMenuBox(dst, title, subtitle, lines, len(lines))
}

// Zafer kutusunda yıldızlara bir satır yer ayrılır; yoksa alt kenarları
// ilk düğmenin altında kalır.
const (
	victoryRows  = 1
	victoryStarR = 13
)

// victoryStarsY, n düğmeli zafer kutusunda yıldız sırasının ortası.
func victoryStarsY(n int) int {
	return menuTop(n, victoryRows) + panelPad*2 + 12*textTitle + 12 + lineH + 18
}

// drawMenuBox, drawMenu gibi; ama kutuda rows satır yer açar (lines
// daha kısaysa kalan satırları çağıran kendisi doldurur).
func (g *Game) drawMenuBox(dst *ebiten.Image, title, subtitle string, lines []string, rows int) {
	vector.FillRect(dst, 0, 0, ScreenWidth, ScreenHeight, colOverlay, false)

	n := len(g.buttons())
	w, h := menuW, menuHeight(n, rows)
	if lines != nil {
		w = 720
	}
	// Uzun alt yazı kutudan taşmasın.
	sw, _ := text.Measure(subtitle, uiFace, 0)
	w = max(w, int(sw*textBody)+4*panelPad)
	x, y := ScreenWidth/2-w/2, menuTop(n, rows)
	vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), colPanel, false)
	vector.StrokeRect(dst, float32(x)+1, float32(y)+1, float32(w)-2, float32(h)-2, 3, colBorder, false)

	cx := float64(ScreenWidth / 2)
	drawText(dst, title, cx, float64(y+panelPad*2), textTitle, colGold, text.AlignCenter)
	if subtitle != "" {
		drawText(dst, subtitle, cx, float64(y+panelPad*2+12*textTitle+12), textBody, colDim, text.AlignCenter)
	}
	ly := float64(y + panelPad*2 + 12*textTitle + 12)
	for _, l := range lines {
		drawText(dst, l, float64(x+panelPad*3), ly, textBody, colText, text.AlignStart)
		ly += menuLineH
	}
}

// drawToast, ekranın üst ortasında kısa bir bildirim.
func (g *Game) drawToast(dst *ebiten.Image, msg string) {
	w, _ := text.Measure(msg, uiFace, 0)
	w = w*textBody + 32
	x := float32(ScreenWidth)/2 - float32(w)/2
	vector.FillRect(dst, x, 12, float32(w), lineH+16, color.RGBA{0, 0, 0, 170}, false)
	drawText(dst, msg, ScreenWidth/2, 20, textBody, colText, text.AlignCenter)
}

// Panelin ilk satırı: altın, can (livesX'te) ve dalga (waveX'te). Test
// modunda altınla can yerine tek yazı durur; dalgaya kadar sığmalı.
const (
	livesX             = 176
	waveX              = 284
	testResourcesLabel = "Altın, can sınırsız"
)

// drawPanel, alt bilgi panelinin arka planını ve yazılarını çizer.
func (g *Game) drawPanel(dst *ebiten.Image) {
	vector.FillRect(dst, 0, hudTop, ScreenWidth, hudHeight, colPanel, false)
	vector.StrokeLine(dst, 0, hudTop+1, ScreenWidth, hudTop+1, 2, colBorder, false)
	for _, x := range []float32{col2X - panelPad, col3X - panelPad} {
		vector.StrokeLine(dst, x, hudTop+panelPad, x, ScreenHeight-panelPad, 1, colBorder, false)
	}

	// 1. sütun: kaynaklar (kule düğmeleri buttons()'ta).
	y := float64(hudTop + panelPad)
	if g.testMode {
		drawText(dst, T(testResourcesLabel), col1X, y, textBody, colGood, text.AlignStart)
	} else {
		drawText(dst, fmt.Sprintf(T("Altın %d"), g.money), col1X, y, textBody, colGold, text.AlignStart)
		livesClr := color.Color(colText)
		if g.lives <= 5 {
			livesClr = colWarn
		}
		drawText(dst, fmt.Sprintf(T("Can %d"), g.lives), col1X+livesX, y, textBody, livesClr, text.AlignStart)
	}
	drawText(dst, g.waveLabel(), col1X+waveX, y, textBody, colText, text.AlignStart)
	drawText(dst, T("Boş karoya tıkla: kule kur"), col1X, y+lineH+8, textBody, colDim, text.AlignStart)
	// 3. satır: o anki duruma göre ipucu (nişan, savaş borusu, ganimet).
	note, noteClr := T("Kuleye tıkla: seç, yükselt, sat"), color.Color(colDim)
	switch {
	case g.aiming:
		_, _, c, _ := g.aimInfo()
		note, noteClr = T("Tıkla: yerleştir. Sağ tık: iptal"), c
	case g.hornLeft > 0:
		note, noteClr = fmt.Sprintf(T("Savaş borusu %d sn"), (g.hornLeft+TPS-1)/TPS), colGood
	case len(g.loot) > 0:
		note = T("Düşen ganimete tıkla: topla")
	}
	drawText(dst, note, col1X, y+2*lineH+8, textBody, noteClr, text.AlignStart)

	g.drawWaveInfo(dst)
	g.drawSelectionInfo(dst)
}

// drawWaveInfo, 2. sütun: sürmekte olan ya da sıradaki dalganın bilgisi.
func (g *Game) drawWaveInfo(dst *ebiten.Image) {
	g.drawSpeed(dst)
	g.drawWeatherBadge(dst)
	x, y := float64(col2X), float64(hudTop+panelPad)
	if g.waveActive {
		w := g.waveSpec
		elapsed := g.waveTicks / TPS
		drawText(dst, fmt.Sprintf(T("Dalga %d sürüyor"), g.wave), x, y, textBody, colGold, text.AlignStart)
		g.drawEnemyLine(dst, w, fmt.Sprintf(T("Kalan %d / %d"), g.enemiesLeft(), w.Count), x, y+lineH)
		drawText(dst, fmt.Sprintf(T("Süre %d sn  (en çok ~%.0f sn)"), elapsed, w.Duration(g.level.PathLength)),
			x, y+2*lineH, textBody, colDim, text.AlignStart)
		return
	}
	if !g.wavesLeft() {
		drawText(dst, T("Bütün dalgalar atlatıldı!"), x, y, textBody, colGood, text.AlignStart)
		return
	}
	next := g.waveFor(g.wave + 1)
	title := fmt.Sprintf(T("Sıradaki: Dalga %d"), g.wave+1)
	if g.wave+1 == g.lastWave() {
		title += T(" (son!)")
	}
	drawText(dst, title, x, y, textBody, colGold, text.AlignStart)
	g.drawEnemyLine(dst, next, fmt.Sprintf("%d ×", next.Count), x, y+lineH)
	drawText(dst, fmt.Sprintf(T("Can %.0f  ~%.0f sn  +%d altın"), next.EnemyHP, next.Duration(g.level.PathLength), next.ClearBonus),
		x, y+2*lineH, textBody, colDim, text.AlignStart)
}

// drawEnemyLine: "<önek> <düşman adı> (etiket)" satırı. Adın rengi
// türün tehlikesini anlatır: uçanlar mavi, boss kırmızı, özel
// yetenekliler altın.
func (g *Game) drawEnemyLine(dst *ebiten.Image, w WaveSpec, prefix string, x, y float64) {
	spec := w.Kind.Spec()
	drawText(dst, prefix, x, y, textBody, colText, text.AlignStart)
	pw, _ := text.Measure(prefix+" ", uiFace, 0)
	name := spec.Name
	if spec.Tag != "" {
		name += " (" + spec.Tag + ")"
	}
	drawText(dst, name, x+pw*textBody, y, textBody, enemyNameColor(w.Kind), text.AlignStart)
}

// enemyNameColor, düşman adının rengi: türün tehlikesini anlatır.
func enemyNameColor(k EnemyKind) color.Color {
	spec := k.Spec()
	switch {
	case spec.Boss:
		return colWarn
	case spec.Flying:
		return colAir
	case spec.Tag != "":
		return colGold
	}
	return colText
}

// drawSelectionInfo, 3. sütun: seçili kule, kurma modu ya da ipucu.
func (g *Game) drawSelectionInfo(dst *ebiten.Image) {
	x, y := float64(col3X), float64(hudTop+panelPad)
	row := func(n int) float64 { return y + float64(n*(lineH+4)) }
	hover, hovering := g.hoveredBuildKind()
	spawn, spawning := g.hoveredSpawnKind()
	switch {
	case spawning:
		w := waveSpecOf(g.testWave, spawn)
		w.EnemyHP *= g.mapDef().HPScale
		// İlk satırda sadece ad: sağında "Menü" düğmesi var; etiket alta.
		spec := spawn.Spec()
		drawText(dst, spec.Name, x, row(0), textBody, enemyNameColor(spawn), text.AlignStart)
		stats := fmt.Sprintf(T("Can %.0f  Hız %.1f"), w.EnemyHP, w.EnemySpeed/tilesPerSec)
		if spec.Tag != "" {
			stats += "  " + spec.Tag
		}
		drawText(dst, stats, x, row(1), textBody, colText, text.AlignStart)
		drawText(dst, fmt.Sprintf(T("Tık: gönder   Shift+tık: %d tane"), testSpawnMany), x, row(2), textBody, colDim, text.AlignStart)
	case g.heroSelected && g.hero != nil:
		head, stats := g.heroInfoLines()
		drawText(dst, head, x, row(0), textBody, colHero, text.AlignStart)
		drawText(dst, stats, x, row(1), textBody, colText, text.AlignStart)
	case g.selected != nil:
		// Alt kısımda Yükselt/Sat düğmeleri var: iki satır.
		t := g.selected
		head := fmt.Sprintf(T("%s  Seviye %s  "), t.Kind.Spec().Name, roman(t.Level+1))
		if b := t.BranchName(); b != "" {
			head = b + "  " // dalın adı hem kuleyi hem seviyeyi anlatır
		}
		drawText(dst, head, x, row(0), textBody, colGold, text.AlignStart)
		hw, _ := text.Measure(head, uiFace, 0)
		drawText(dst, fmt.Sprintf("%%%.0f", t.Life()*100), x+hw*textBody, row(0), textBody, lifeColor(t.Life()), text.AlignStart)
		branch, hoverBranch := g.hoveredBranch()
		switch {
		case hoverBranch: // dal kartının üstünde: o dalın III. seviye değerleri
			drawText(dst, statLine(t.Kind, branchStats(t.Kind, branch)), x, row(1), textBody, colGold, text.AlignStart)
		case t.Busy() && !g.buildingWorks():
			what := T("kurulacak")
			if t.Upgrading() {
				what = T("yükseltilecek")
			}
			drawText(dst, T("Dalga başlayınca ")+what, x, row(1), textBody, colGold, text.AlignStart)
		case t.Upgrading():
			drawText(dst, fmt.Sprintf(T("Yükseltiliyor (%s)  %%%.0f"), roman(t.Level+2), t.WorkProgress()*100),
				x, row(1), textBody, colGold, text.AlignStart)
		case t.Busy():
			drawText(dst, fmt.Sprintf(T("Kuruluyor  %%%.0f"), t.WorkProgress()*100), x, row(1), textBody, colGold, text.AlignStart)
		case t.Buff() > 0:
			// Totem güçlendiriyor: hasar artmış hâliyle, yeşil yazılır.
			drawText(dst, buffedStatLine(t), x, row(1), textBody, colGood, text.AlignStart)
		default:
			drawText(dst, statLine(t.Kind, t.Stats()), x, row(1), textBody, colText, text.AlignStart)
		}
	case hovering && !g.canUseTower(hover):
		spec := hover.Spec()
		drawText(dst, spec.Name+T("  (kilitli)"), x, row(0), textBody, colDim, text.AlignStart)
		drawText(dst, spec.Desc, x, row(1), textBody, colText, text.AlignStart)
		drawText(dst, fmt.Sprintf(T("Gelişim ağacında: %d elmas"), spec.Price), x, row(2), textBody, colGem, text.AlignStart)
	case hovering:
		spec := hover.Spec()
		drawText(dst, fmt.Sprintf(T("%s  %d altın"), spec.Name, hover.BuildCost()), x, row(0), textBody, colGold, text.AlignStart)
		drawText(dst, spec.Desc, x, row(1), textBody, colText, text.AlignStart)
		drawText(dst, statLine(hover, hover.Spec().Levels[0]), x, row(2), textBody, colDim, text.AlignStart)
	case g.menuOpen:
		drawText(dst, T("Kurulacak kuleyi seç"), x, row(1), textBody, colGold, text.AlignStart)
		drawText(dst, T("Sağ tık / Esc: kapat"), x, row(2), textBody, colDim, text.AlignStart)
	default:
		drawText(dst, T("Esc: menü"), x, row(2), textBody, colDim, text.AlignStart)
	}
}

// statLine, kulenin bir seviyedeki değerlerini tek satırda özetler; her
// saldırı türü kendi önemli değerini gösterir.
func statLine(k TowerKind, s TowerLevel) string {
	rng := s.Range / TileSize
	switch {
	case s.Buff > 0:
		return fmt.Sprintf(T("Kule hasarı +%%%.0f  Menzil %.2g"), s.Buff*100, rng)
	case s.Units > 0:
		return fmt.Sprintf(T("%d asker  Can %.0f  Hasar %.0f"), s.Units, s.UnitHP, s.Damage)
	case s.FreezeTicks > 0:
		return fmt.Sprintf(T("Hasar %.0f  Dondur %.1fsn  Menzil %.1f"), s.Damage, float64(s.FreezeTicks)/TPS, rng)
	}
	perSec := float64(TPS) / float64(s.Cooldown)
	switch k.Spec().Attack {
	case attackChain:
		return fmt.Sprintf(T("Hasar %.0f ×%d  Menzil %.1f"), s.Damage, s.Chain, rng)
	case attackPulse:
		return fmt.Sprintf(T("Hasar %.0f  Yavaş %%%.0f  Menzil %.1f"), s.Damage, (1-s.Slow)*100, rng)
	}
	return fmt.Sprintf(T("Hasar %.0f  Menzil %.1f  %.1f/sn"), s.Damage, rng, perSec)
}

// buffedStatLine, totemle güçlenmiş kulenin artmış hasarı ve güç oranı
// (satır kısa tutulur: sağında boşluk yok).
func buffedStatLine(t *Tower) string {
	s := t.Stats()
	return fmt.Sprintf(T("Hasar %.0f (+%%%.0f)  Menzil %.1f"), s.Damage*t.damageScale(), t.Buff()*100, s.Range/TileSize)
}

func roman(n int) string {
	return [...]string{"", "I", "II", "III", "IV", "V"}[n]
}

// drawTowerIcon, kule düğmesinin solundaki küçük kule resmi.
// drawBuildButton, kurma düğmesinin içi: üstte kulenin küçük resmi,
// sol üstte tuşu, altta bedeli.
func (g *Game) drawBuildButton(dst *ebiten.Image, kind TowerKind, r image.Rectangle, enabled, locked bool) {
	alpha := float32(1)
	switch {
	case locked:
		alpha = 0.2
	case !enabled:
		alpha = 0.4
	}
	g.drawTowerIcon(dst, kind, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+4), alpha)

	fg, cost := color.Color(colText), color.Color(colGold)
	if !enabled {
		fg, cost = colDim, colDim
	}
	drawText(dst, towerHotkeys[kind].label, float64(r.Min.X+5), float64(r.Min.Y+3), 1, fg, text.AlignStart)
	if locked {
		// Kilitli kule: altın yerine gelişim ağacındaki elmas bedeli.
		cx, y := float32(r.Min.X+r.Dx()/2), float32(r.Max.Y-lineH-3)
		drawGem(dst, cx-22, y+lineH/2, 6)
		drawText(dst, fmt.Sprint(kind.Spec().Price), float64(cx+6), float64(y), textBody, colGem, text.AlignCenter)
		return
	}
	drawText(dst, fmt.Sprint(kind.BuildCost()), float64(r.Min.X+r.Dx()/2), float64(r.Max.Y-lineH-3),
		textBody, cost, text.AlignCenter)
}

// drawTowerIcon, kulenin silah çevresindeki kısmını yarı boyutta çizer
// (top: simgenin üst orta noktası). Kaideler farklı boylarda olduğundan
// hepsi silahın oturduğu noktaya göre hizalanır.
func (g *Game) drawTowerIcon(dst *ebiten.Image, kind TowerKind, top image.Point, alpha float32) {
	if g.art == nil {
		return
	}
	art := g.towerArt(kind)
	// Silahın kaide karesindeki yüksekliği: karo merkezi kaidenin altından
	// yarım karo yukarıda, silah da ondan weaponOffsetY kadar yukarıda.
	anchor := art.Base.FrameH - TileSize/2 + weaponOffsetY
	const above, below = 40, 56 // silahın üstünde/altında gösterilen kısım
	base := art.Base.Frame(0, 0)
	b := base.Bounds()
	crop := base.SubImage(image.Rect(b.Min.X, b.Min.Y+anchor-above, b.Max.X, b.Min.Y+anchor+below)).(*ebiten.Image)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(0.5, 0.5)
	op.GeoM.Translate(float64(top.X-TileSize/4), float64(top.Y))
	op.ColorScale = towerTint(kind, alpha)
	dst.DrawImage(crop, op)

	weapon := art.Weapons[0].Frame(0, 0)
	cs := towerTint(kind, alpha)
	if kind.Spec().Attack == attackUnits {
		weapon = g.art.Soldier.Frame(assets.UnitIdle, 0) // kışlanın nöbetçisi
		cs = towerAlpha(alpha)
	}
	pos := geom.Vec{X: float64(top.X), Y: float64(top.Y + above/2)}
	drawSpriteCS(dst, weapon, pos, 0, 0.5, false, cs)
}

// drawCardBoss, kartın bölüm sonu bossu satırı: küçük resmi ve adı.
// Kilitli haritanın bossu sürpriz kalır. ("Boss: " öneki sütuna sığmadığı
// için resim onun yerini tutar.)
func (g *Game) drawCardBoss(dst *ebiten.Image, m MapDef, locked bool, x, y float64) {
	boss, ok := m.FinalBoss()
	if !ok {
		return
	}
	if locked {
		drawText(dst, T("Boss: ???"), x, y, textBody, colDim, text.AlignStart)
		return
	}
	const icon = 28
	iy := int(y) + lineH/2 - icon/2
	g.drawEnemyIcon(dst, boss, image.Rect(int(x), iy, int(x)+icon, iy+icon))
	drawText(dst, boss.Spec().Name, x+icon+4, y, textBody, colWarn, text.AlignStart)
}

// drawMapCard, harita seçim kartının içeriği: solda küçük harita, sağda
// zorluk ve bilgiler, altta açıklama. Kilitli harita soluk çizilir ve
// açıklama yerine nasıl açılacağı yazar.
func (g *Game) drawMapCard(dst *ebiten.Image, i int, r image.Rectangle) {
	m := maps[i]
	locked := !g.unlocked(i)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(r.Min.X+12), float64(r.Min.Y+12))
	if locked {
		op.ColorScale.Scale(0.3, 0.3, 0.35, 1)
	}
	preview := g.mapPreview(i)
	dst.DrawImage(preview, op)
	if locked {
		pb := preview.Bounds()
		drawText(dst, T("KİLİTLİ"), float64(r.Min.X+12+pb.Dx()/2), float64(r.Min.Y+12+pb.Dy()/2-lineH/2),
			textBody, colText, text.AlignCenter)
	}

	nameClr, infoClr := color.Color(colGold), color.Color(colText)
	diffClr := difficultyColor(m)
	if locked {
		nameClr, infoClr, diffClr = colDim, colDim, colDim
	}
	// Ad, kısayol tuşunun numarasıyla: "3. Sonbahar Ormanı".
	x, y := float64(r.Min.X+cardInfoX), float64(r.Min.Y+8)
	drawText(dst, fmt.Sprintf("%d. %s", i+1, m.Name), x, y, textBody, nameClr, text.AlignStart)
	drawText(dst, m.Difficulty(), x, y+24, textBody, diffClr, text.AlignStart)
	if n := g.mapStars(m); n > 0 {
		const sr = 10
		drawStarRow(dst, float32(r.Max.X-12)-starRowW(sr), float32(y+24+lineH/2), sr, n)
	}
	info := fmt.Sprintf(T("%d dalga, %d altın"), m.Waves, m.StartMoney)
	if g.sys.endless {
		info = T("Sonsuz rekor: -")
		if best := g.progress.Endless[m.ID]; best > 0 {
			info = fmt.Sprintf(T("Sonsuz rekor: %d"), best)
		}
	}
	drawText(dst, info, x, y+48, textBody, infoClr, text.AlignStart)
	g.drawCardBoss(dst, m, locked, x, y+72)

	x = float64(r.Min.X + 12)
	desc := float64(r.Min.Y + 12 + GridH*previewTile + 6)
	if locked {
		drawText(dst, T("Açmak için: ")+maps[i-1].Name, x, desc, textBody, colWarn, text.AlignStart)
		return
	}
	drawText(dst, m.Desc, x, desc, textBody, colDim, text.AlignStart)
}
