package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Dalga akışı: dalgalar arasında geri sayım, oyunu durdurma ve
// inşaatın yalnızca dalga sırasında ilerlemesi.

// Geri sayım süreleri (dünya tick'i: oyun hızıyla kısalır, durdurunca bekler).
const (
	firstWaveDelay = 30 * TPS // haritaya girince: ilk kuleleri kurmaya vakit
	waveDelay      = 15 * TPS // iki dalga arası
)

// startCountdown, sıradaki dalga için ticks'lik geri sayımı başlatır.
func (g *Game) startCountdown(ticks int) { g.countdown, g.countFrom = ticks, ticks }

// earlyBonus, dalga şimdi (geri sayım bitmeden) çağrılırsa verilecek
// altın: sıradaki dalganın bitiş ödülünün, sayımda kalan süre kadarı.
// Hiç beklemeden çağırmak bitiş ödülünün tamamını verir, sayımın yarısında
// yarısını. Bitiş ödülü dalgayla büyüdüğü için ödül geç dalgada da anlamlı
// kalır. Sayım yoksa (test haritası, dalga sürüyor) 0.
func (g *Game) earlyBonus() int {
	if g.countdown <= 0 || g.countFrom <= 0 || g.waveActive || !g.autoWaves() || !g.wavesLeft() {
		return 0
	}
	next := g.waveFor(g.wave + 1)
	return next.ClearBonus * g.countdown / g.countFrom
}

// autoWaves, bu haritada dalgalar kendiliğinden başlar mı? Test
// haritasında düşmanlar elle gönderildiği için geri sayım yoktur.
func (g *Game) autoWaves() bool {
	if g.mapIndex == tutorialMapIndex { // eğitim, dalgaları oyuncuya kendisi başlattırır
		return g.tutStep >= tutorialAutoStep
	}
	return g.mapIndex != testMapIndex
}

// updateCountdown, dalga yokken geri sayar; süre bitince dalgayı başlatır.
func (g *Game) updateCountdown() {
	if g.waveActive || g.countdown <= 0 || !g.autoWaves() {
		return
	}
	if g.countdown--; g.countdown == 0 {
		g.startWave()
	}
}

// buildingWorks, kurulan/yükseltilen kuleler şu an ilerler mi? İnşaat
// yalnızca dalga sırasında ilerler: dalgalar arasında emir verilir, iş
// dalga başlayınca başlar. Test haritasında dalga olmadığından hep ilerler.
func (g *Game) buildingWorks() bool { return g.waveActive || g.mapIndex == testMapIndex }

// toggleHalt, oyunu durdurur ya da sürdürür. Durunca dünya (düşmanlar,
// inşaat, geri sayım) bekler; kule kurma ve yükseltme emri verilebilir.
func (g *Game) toggleHalt() { g.halted = !g.halted }

// haltButtonRect, "Durdur" düğmesi: 2. sütunun sağ üst köşesi.
func haltButtonRect() image.Rectangle {
	const w, h = 132, 30
	x := col3X - 2*panelPad - w
	return image.Rect(x, hudTop+panelPad, x+w, hudTop+panelPad+h)
}

func (g *Game) haltButton() button {
	label := T("Durdur [P]")
	if g.halted {
		label = T("Devam [P]")
	}
	return button{
		rect: haltButtonRect(), label: label, keys: []ebiten.Key{ebiten.KeyP},
		enabled: true, active: g.halted, action: g.toggleHalt,
	}
}

// waveButtonLabel, dalga düğmesinin yazısı: geri sayım sürüyorsa kalan süre.
func (g *Game) waveButtonLabel() string {
	if g.countdown > 0 && !g.waveActive && g.autoWaves() {
		secs := (g.countdown + TPS - 1) / TPS
		if b := g.earlyBonus(); b > 0 {
			return fmt.Sprintf(T("Başlat +%d altın (%d sn)"), b, secs)
		}
		return fmt.Sprintf(T("Başlat [Boşluk] - %d sn"), secs)
	}
	return T("Dalgayı Başlat [Boşluk]")
}

// drawHalted, durdurulmuş oyunun üstüne yarı saydam bir perde ve yazı.
func (g *Game) drawHalted(dst *ebiten.Image) {
	if !g.halted || g.screen != screenPlaying {
		return
	}
	vector.FillRect(dst, 0, 0, ScreenWidth, hudTop, color.NRGBA{0, 0, 0, 90}, false)
	drawText(dst, T("DURDURULDU"), ScreenWidth/2, hudTop/2-60, textTitle, colGold, text.AlignCenter)
	drawText(dst, T("Devam etmek için P"), ScreenWidth/2, hudTop/2+10, textBody, colText, text.AlignCenter)
}
