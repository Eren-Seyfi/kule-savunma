package game

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// gameSpeeds, seçilebilen oyun hızları (1 = normal). Hız, her karede
// kaç dünya adımı (step) atılacağını belirler; 1'den küçük hızlarda
// bazı karelerde hiç adım atılmaz.
var gameSpeeds = []float64{0.5, 1, 2, 3}

// normalSpeed, gameSpeeds içinde 1× hızın sırası (oyun bununla başlar).
const normalSpeed = 1

// Hız düğmeleri: "Dalgayı Başlat"ın sağında, 2. sütunun sonuna dek.
const (
	speedBtnW   = 30
	speedLabelW = 56 // "0,5×" sığsın
)

// speedRects: yavaşlat düğmesi, hız yazısının alanı, hızlandır düğmesi.
func speedRects() (slower, label, faster image.Rectangle) {
	const h = 32
	y := ScreenHeight - h - panelPad
	x := col2X + waveBtnW + panelPad
	slower = image.Rect(x, y, x+speedBtnW, y+h)
	label = image.Rect(slower.Max.X, y, slower.Max.X+speedLabelW, y+h)
	faster = image.Rect(label.Max.X, y, label.Max.X+speedBtnW, y+h)
	return slower, label, faster
}

// speed, şu anki oyun hızı çarpanı.
func (g *Game) speed() float64 { return gameSpeeds[g.sys.speedIdx] }

// changeSpeed, hızı bir kademe değiştirir (delta -1 ya da +1); uçlarda durur.
func (g *Game) changeSpeed(delta int) {
	g.sys.speedIdx = min(max(g.sys.speedIdx+delta, 0), len(gameSpeeds)-1)
	g.sys.stepAcc = 0
}

// speedLabel, hızın ekrandaki yazısı: "0,5×", "2×".
func speedLabel(s float64) string {
	return strings.Replace(fmt.Sprintf("%g×", s), ".", ",", 1)
}

// runSteps, bu karede hızın gerektirdiği kadar dünya adımı atar. Kesirli
// kısım biriktirilir: 0,5× hızda iki karede bir adım atılır. Oyun bir
// adımda biterse (yenilgi, zafer) kalan adımlar atılmaz.
func (g *Game) runSteps() {
	if g.halted {
		g.sys.stepAcc = 0
		return
	}
	g.sys.stepAcc += g.speed()
	for g.sys.stepAcc >= 1 && g.screen == screenPlaying {
		g.sys.stepAcc--
		g.step()
	}
	if g.screen != screenPlaying {
		g.sys.stepAcc = 0
	}
}

func (g *Game) speedButtons() []button {
	slower, _, faster := speedRects()
	return []button{
		{rect: slower, label: "-", keys: []ebiten.Key{ebiten.KeyZ},
			enabled: g.sys.speedIdx > 0, action: func() { g.changeSpeed(-1) }},
		{rect: faster, label: "+", keys: []ebiten.Key{ebiten.KeyX},
			enabled: g.sys.speedIdx < len(gameSpeeds)-1, action: func() { g.changeSpeed(+1) }},
	}
}

// drawSpeed, iki düğmenin arasına hızı yazar; normalden farklıysa altın rengiyle.
// Düğmeler yalnızca oyun sırasında var; yazı da onlarla birlikte görünür.
func (g *Game) drawSpeed(dst *ebiten.Image) {
	if g.screen != screenPlaying {
		return
	}
	_, r, _ := speedRects()
	clr := colText
	if g.speed() != 1 {
		clr = colGold
	}
	drawText(dst, speedLabel(g.speed()), float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+(r.Dy()-lineH)/2),
		textBody, clr, text.AlignCenter)
}
