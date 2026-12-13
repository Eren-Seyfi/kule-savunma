package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// weatherKind, bir dalga boyunca süren hava durumu. Her harita temasının
// bir iklimi vardır (Theme.Climate); her dalganın havası o iklimden,
// haritanın tohumuna ve dalga numarasına göre seçilir. Böylece aynı
// haritanın aynı dalgası hep aynı havada gelir ve sıradaki dalganın
// havası önceden bilinir.
type weatherKind int

const (
	weatherClear weatherKind = iota
	weatherRain              // yer düşmanları yavaşlar, şimşek en öndekine düşer
	weatherSnow              // yer düşmanları çok yavaşlar
	weatherFog               // kulelerin menzili kısalır
	weatherWind              // uçanlar hızlanır
	weatherHeat              // kuleler iki kat hızlı yıpranır
	weatherKindCount
)

// climate, bir temanın havaları: her dalga bunlardan biriyle gelir.
// Aynı hava birden çok kez yazılırsa daha sık gelir. Sıfır değer
// (hep açık) test haritası gibi iklimsiz yerler içindir.
type climate [4]weatherKind

// weatherSpec, bir havanın oyuna etkileri. Çarpanlarda 0 "1" demektir.
type weatherSpec struct {
	Name, Desc string
	Color      color.RGBA // HUD'daki adının rengi

	GroundSpeed, AirSpeed float64 // düşman hız çarpanları
	Range                 float64 // saldıran kulelerin menzil çarpanı
	Wear                  float64 // kulelerin yıpranma çarpanı
	Lightning             bool    // şimşek düşer (bkz. strikeLightning)
}

var weatherSpecs = [weatherKindCount]weatherSpec{
	weatherClear: {Name: "Açık", Desc: "Havanın bir etkisi yok.", Color: colText},
	weatherRain: {
		Name: "Yağmur", Desc: "Yer düşmanları %10 yavaş; şimşek çakar.",
		Color: color.RGBA{140, 180, 255, 255}, GroundSpeed: 0.9, Lightning: true,
	},
	weatherSnow: {
		Name: "Kar", Desc: "Yer düşmanları %20 yavaş.",
		Color: color.RGBA{215, 235, 255, 255}, GroundSpeed: 0.8,
	},
	weatherFog: {
		Name: "Sis", Desc: "Kulelerin menzili %15 kısa.",
		Color: color.RGBA{185, 190, 200, 255}, Range: 0.85,
	},
	weatherWind: {
		Name: "Rüzgâr", Desc: "Uçan düşmanlar %25 hızlı.",
		Color: color.RGBA{170, 230, 200, 255}, AirSpeed: 1.25,
	},
	weatherHeat: {
		Name: "Kavurucu Sıcak", Desc: "Kuleler iki kat hızlı yıpranır.",
		Color: color.RGBA{255, 150, 80, 255}, Wear: 2,
	},
}

// Spec, havanın etkileri.
func (w weatherKind) Spec() weatherSpec { return weatherSpecs[w] }

// speedFor, havanın e'nin hızına çarpanı. Durdurulamaz düşmanı hava
// yavaşlatamaz (hızlandırabilir).
func (w weatherKind) speedFor(e *Enemy) float64 {
	s := w.Spec()
	f := or1(s.GroundSpeed)
	if e.Flying() {
		f = or1(s.AirSpeed)
	}
	if f < 1 && e.Kind.Spec().Unstoppable {
		return 1
	}
	return f
}

// Şimşek: yağmurda her lightningEvery'de en öndeki düşmana düşer.
const (
	lightningEvery  = 7 * TPS
	lightningDamage = 0.2  // düşmanın azami canının oranı
	lightningBoss   = 0.04 // bosslara (çok daha dayanıklılar)
)

// weatherFor, n. dalganın havası. İlk dalga hep açık gelir: oyuncu
// haritayı tanırken bir de havayla uğraşmasın.
func (g *Game) weatherFor(n int) weatherKind {
	c := g.def.Theme.Climate
	if n <= 1 || g.mapIndex == testMapIndex || c == (climate{}) {
		return weatherClear
	}
	// mix, ganimetin rastgeleliğini (g.rng) tüketmez: hava ganimeti değiştirmesin.
	return c[mix(g.def.Seed*1000003+uint64(n))%uint64(len(c))]
}

// weather, şu anki hava: dalga sürüyorsa o dalganın, aradaysa sıradaki
// dalganın havası (kurarken menzilin sisle ne kadar kısalacağı görünsün).
func (g *Game) weather() weatherKind {
	if g.waveActive {
		return g.weatherFor(g.wave)
	}
	return g.weatherFor(g.wave + 1)
}

// applyWeather, havanın düşmanlara ve kulelere etkisini bu tick için
// kurar; yağmurda şimşeği düşürür. Düşmanlar yürümeden önce çağrılır.
func (g *Game) applyWeather() {
	w := g.weather()
	for _, e := range g.enemies {
		e.envSpeed = w.speedFor(e)
	}
	for _, t := range g.towers {
		t.envRange = 0
		if !t.Kind.Support() {
			t.envRange = w.Spec().Range
		}
	}
	g.weatherAge++
	if w.Spec().Lightning && g.waveActive && g.weatherAge%lightningEvery == 0 {
		g.strikeLightning()
	}
}

// strikeLightning, şimşeği yoldaki en öndeki (vurulabilen) düşmana düşürür.
func (g *Game) strikeLightning() {
	var target *Enemy
	for _, e := range g.enemies {
		if e.Active() && !e.Phased() && (target == nil || e.Progress() > target.Progress()) {
			target = e
		}
	}
	if target == nil {
		return
	}
	frac := lightningDamage
	if target.Kind.Spec().Boss {
		frac = lightningBoss
	}
	target.Hit(target.MaxHP * frac)
	to := target.HitPos()
	g.effects = append(g.effects, &Effect{Style: effectBolt, From: geom.Vec{X: to.X + 40, Y: 0}, Pos: to, Level: maxLevel - 1, Life: boltTicks})
	g.play(sound.ShotTesla)
	g.shake(0.1)
}

// --- Çizim ------------------------------------------------------------

// drawWeather, havayı haritanın üstüne çizer (yağmur çizgileri, kar
// taneleri, sis, rüzgâr izleri, kızıl hava). Parçacıklar tutulmaz: her
// birinin yeri sırasından ve havanın yaşından hesaplanır.
func (g *Game) drawWeather(dst *ebiten.Image) {
	if g.screen != screenPlaying && g.screen != screenPaused {
		return
	}
	age := float64(g.weatherAge)
	const h = float64(hudTop)
	pos := func(i int, vx, vy float64) (float64, float64) {
		r := mix(uint64(i))
		x := math.Mod(float64(r%ScreenWidth)+age*vx, ScreenWidth)
		y := math.Mod(float64((r>>20)%hudTop)+age*vy, h)
		if x < 0 {
			x += ScreenWidth
		}
		return x, y
	}
	switch g.weather() {
	case weatherRain:
		for i := range 140 {
			x, y := pos(i, -2, 11+float64(i%4))
			vector.StrokeLine(dst, float32(x), float32(y), float32(x-3), float32(y+14), 1.2, color.NRGBA{170, 195, 255, 120}, true)
		}
	case weatherSnow:
		for i := range 160 {
			x, y := pos(i, 0, 0.8+float64(i%3)*0.3)
			x += 6 * math.Sin(age*0.03+float64(i))
			vector.FillCircle(dst, float32(x), float32(y), 1.5+float32(i%3)*0.5, color.NRGBA{255, 255, 255, 200}, true)
		}
	case weatherFog:
		vector.FillRect(dst, 0, 0, ScreenWidth, hudTop, color.NRGBA{200, 205, 215, 40}, false)
		for i := range 14 {
			x, y := pos(i, 0.25, 0)
			vector.FillCircle(dst, float32(x), float32(y), 90, color.NRGBA{220, 225, 235, 28}, true)
		}
	case weatherWind:
		for i := range 40 {
			x, y := pos(i, 14+float64(i%5), 0)
			vector.StrokeLine(dst, float32(x), float32(y), float32(x-40), float32(y), 1.5, color.NRGBA{235, 245, 255, 70}, true)
		}
	case weatherHeat:
		vector.FillRect(dst, 0, 0, ScreenWidth, hudTop, color.NRGBA{255, 110, 40, 22}, false)
		for i := range 50 {
			x, y := pos(i, 0, -(0.6 + float64(i%3)*0.3))
			if y < 0 {
				y += h
			}
			vector.FillCircle(dst, float32(x), float32(y), 2, color.NRGBA{255, 170, 60, 170}, true)
		}
	}
}

// weatherBadgeRect, HUD'un 2. sütununun ilk satırının sağındaki hava
// adının alanı (üstüne gelince etkisi görünür).
func (g *Game) weatherBadgeRect() image.Rectangle {
	w := int(math.Ceil(textW(g.weather().Spec().Name)))
	right := col3X - panelPad*2
	y := hudTop + panelPad
	return image.Rect(right-w, y, right, y+lineH)
}

// drawWeatherBadge, hava adını HUD'a, fare üstündeyse etkisini de
// hemen üstündeki bir kutuya yazar.
func (g *Game) drawWeatherBadge(dst *ebiten.Image) {
	w := g.weather()
	r := g.weatherBadgeRect()
	drawText(dst, w.Spec().Name, float64(r.Max.X), float64(r.Min.Y), textBody, w.Spec().Color, text.AlignEnd)
	if !image.Pt(g.mouseX, g.mouseY).In(r) {
		return
	}
	desc := w.Spec().Desc
	bw := float32(textW(desc) + 16)
	bx := float32(r.Max.X) - bw
	by := float32(hudTop) - lineH - 16
	vector.FillRect(dst, bx, by, bw, lineH+12, color.RGBA{0, 0, 0, 200}, false)
	drawText(dst, desc, float64(bx+8), float64(by+6), textBody, colText, text.AlignStart)
}

// textW, s'nin HUD yazısıyla genişliği (piksel).
func textW(s string) float64 {
	w, _ := text.Measure(s, uiFace, 0)
	return w * textBody
}
