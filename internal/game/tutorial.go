package game

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

// Eğitim haritası: kısa, kolay bir harita ve üstünde adım adım bir
// rehber. Her adım bir ipucu yazar, gerekiyorsa tıklanacak yeri parlayan
// bir çerçeveyle gösterir ve oyuncu o hamleyi yapınca kendiliğinden
// geçer. Sadece bilgi veren adımlar "Devam" ile geçilir.
//
// Eğitim ilerlemeye sayılmaz (elmas, başarım, yarım oyun kaydı yok);
// kazanılınca sadece "eğitim bitti" işaretlenir ve ana menü onu artık
// önermez.

// tutorialMapIndex, eğitim haritasının mapIndex değeri (maps dışında).
const tutorialMapIndex = -3

// tutorialTile, ilk kulenin kurulması önerilen karo: yolun iki kolunu
// da menzilinde tutar.
var tutorialTile = [2]int{8, 3}

var tutorialMap = MapDef{
	ID:   "egitim",
	Name: "Eğitim",
	Desc: "Oyunu adım adım öğren.",
	// Yol haritanın üst yarısında kalır: ipucu kutusu alttaki çimenin
	// üstüne açılır, yolu ve düşmanları örtmez.
	Path:  [][2]int{{-1, 2}, {10, 2}, {10, 6}, {20, 6}},
	Seed:  3,
	Theme: Theme{Tree: 0.10, Autumn: 0.04, Rock: 0.04, Tuft: 0.15, Ground: [3]float32{1, 1, 1}}, // iklim yok: hava hep açık
	Waves: 5, StartMoney: 250, StartLives: 20, HPScale: 0.5,
}

// tutorialStep, eğitimin bir adımı.
type tutorialStep struct {
	Text string
	// done, adımın hamlesi yapıldı mı? nil ise adım "Devam" ile geçilir.
	done func(g *Game) bool
	// target, gösterilecek yer (yoksa false).
	target func(g *Game) (image.Rectangle, bool)
}

// tutorialAutoStep: bu adımdan sonra dalgalar yine kendiliğinden gelir
// (geri sayım ve erken çağırma ödülü bu adımda anlatılır).
const tutorialAutoStep = 9

var tutorialSteps = []tutorialStep{
	{Text: "Eğitime hoş geldin! Düşmanlar soldaki girişten gelir ve yolu izler. Çıkışa varan her düşman bir can götürür; canın biterse oyun biter."},
	{
		Text:   "Yolun yanındaki parlayan karoya tıkla: kurma menüsü açılır.",
		done:   func(g *Game) bool { return g.menuOpen || len(g.towers) > 0 },
		target: func(g *Game) (image.Rectangle, bool) { return tileRect(tutorialTile[0], tutorialTile[1]), true },
	},
	{
		Text: "Okçu'yu seç. Okçu ucuzdur; hem yer hem de uçan düşmanları vurur.",
		done: func(g *Game) bool { return len(g.towers) > 0 },
		target: func(g *Game) (image.Rectangle, bool) {
			if !g.menuOpen {
				return tileRect(tutorialTile[0], tutorialTile[1]), true
			}
			return g.buildCellRect(TowerArrow), true
		},
	},
	{
		Text:   "Kuleler sadece dalga sürerken inşa edilir. Dalgayı Başlat'a bas (ya da Boşluk).",
		done:   func(g *Game) bool { return g.wave > 0 },
		target: func(g *Game) (image.Rectangle, bool) { return waveButtonRect(), true },
	},
	{
		Text: "Kule kurulunca kendisi ateş eder. Ölen düşmanlar bazen altın düşürür: üstüne tıkla ya da bekle, kendiliğinden toplanır. Dalganın bitmesini bekle.",
		done: func(g *Game) bool { return g.wave > 0 && !g.waveActive },
	},
	{
		Text: "Kulene tıkla: seçilir, değerleri alt panelin sağında görünür.",
		done: func(g *Game) bool { return g.selected != nil },
		target: func(g *Game) (image.Rectangle, bool) {
			if len(g.towers) == 0 {
				return image.Rectangle{}, false
			}
			return tileRect(g.towers[0].TX, g.towers[0].TY), true
		},
	},
	{
		Text: "Yükselt (ya da U) kuleyi güçlendirir. Kuleni bir seviye yükselt; yükseltme de sıradaki dalgada yapılır.",
		done: func(g *Game) bool {
			for _, t := range g.towers {
				if t.Level > 0 || t.Upgrading() {
					return true
				}
			}
			return false
		},
		target: func(g *Game) (image.Rectangle, bool) {
			if g.selected != nil {
				up, _, _ := selectedTowerRects()
				return up, true
			}
			if len(g.towers) == 0 {
				return image.Rectangle{}, false
			}
			return tileRect(g.towers[0].TX, g.towers[0].TY), true
		},
	},
	{
		Text: "Altın zırhlı şövalye senin kahramanın. Kahraman'a bas (H), sonra yolda bir yere tıkla: oraya yürür ve yer düşmanlarını durdurur.",
		done: func(g *Game) bool { return g.hero != nil && g.hero.rally != heroStart(g.level) },
		target: func(g *Game) (image.Rectangle, bool) {
			if g.heroSelected {
				return image.Rectangle{}, false
			}
			return heroButtonRect(), true
		},
	},
	{
		Text: "Mancınık yavaş ateş eder ama taşı bir alandaki herkesi vurur; uçanlara yetişemez. Yolun yanına bir Mancınık kur.",
		done: func(g *Game) bool {
			for _, t := range g.towers {
				if t.Kind == TowerCannon {
					return true
				}
			}
			return false
		},
		target: func(g *Game) (image.Rectangle, bool) {
			if !g.menuOpen {
				return image.Rectangle{}, false
			}
			return g.buildCellRect(TowerCannon), true
		},
	},
	{
		Text:   "Artık dalgalar geri sayımla kendiliğinden gelir. Sayım bitmeden çağırırsan bonus altın kazanırsın: hazır olunca dalgayı başlat.",
		done:   func(g *Game) bool { return g.wave > 1 },
		target: func(g *Game) (image.Rectangle, bool) { return waveButtonRect(), true },
	},
	{Text: "Kalan dalgaları sen savun! Zor anda Mağaza (M) ve Takviye (T) işine yarar. Bol şans!"},
}

// tutorialTower, eğitimde gelişim ağacına bakmadan kullanılabilen kule:
// adımların öğrettiği Okçu ve Mancınık, bütün seviyeleriyle.
func (g *Game) tutorialTower(k TowerKind) bool {
	return g.mapIndex == tutorialMapIndex && (k == TowerArrow || k == TowerCannon)
}

// startTutorial, eğitim haritasını baştan açar.
func (g *Game) startTutorial() { g.loadMap(tutorialMapIndex) }

// tutorialActive, eğitimin ipucu gösterdiği an mı?
func (g *Game) tutorialActive() bool {
	return g.mapIndex == tutorialMapIndex && g.screen == screenPlaying && g.tutStep < len(tutorialSteps)
}

// updateTutorial, hamlesi yapılan adımları geçer. Bir hamle birkaç adımı
// birden bitirebilir (menüyü açmadan kule kurulmaz ama tersi olabilir).
func (g *Game) updateTutorial() {
	for g.tutorialActive() {
		done := tutorialSteps[g.tutStep].done
		if done == nil || !done(g) {
			return
		}
		g.nextTutorialStep()
	}
}

// nextTutorialStep, sıradaki adıma geçer. Geri sayımın anlatıldığı
// adımda dalga arasındaysak sayım hemen başlar.
func (g *Game) nextTutorialStep() {
	g.tutStep++
	g.play(sound.Coins)
	if g.tutStep == tutorialAutoStep && !g.waveActive && g.wavesLeft() {
		g.startCountdown(waveDelay)
	}
}

// finishTutorial, eğitim kazanılınca: bir kez işaretlenir ve kaydedilir.
func (g *Game) finishTutorial() {
	g.tutStep = len(tutorialSteps)
	if g.testMode || g.progress.Tutorial {
		return
	}
	g.progress.Tutorial = true
	g.persist(T("İlerleme kaydedilemedi!"))
}

// İpucu kutusu: haritanın altında, panelin hemen üstünde.
const (
	tutBoxW  = 660
	tutBtnW  = 180
	tutBtnH  = 34
	tutLines = 4 // ipucu en çok bu kadar satır olabilir (testler denetler)
)

// tutorialLines, adımın ipucunun kutuya göre satırları.
func tutorialLines(i int) []string {
	return wrapText(tutorialSteps[i].Text, tutBoxW-4*panelPad)
}

// tutorialBox, i. adımın kutusu.
func tutorialBox(i int) image.Rectangle {
	h := panelPad*2 + lineH + 6 + len(tutorialLines(i))*lineH + panelPad
	if tutorialSteps[i].done == nil {
		h += tutBtnH + panelPad
	}
	x, y := ScreenWidth/2-tutBoxW/2, hudTop-h-12
	return image.Rect(x, y, x+tutBoxW, y+h)
}

// tutorialButtons, bilgi adımının "Devam" düğmesi.
func (g *Game) tutorialButtons() []button {
	if !g.tutorialActive() || tutorialSteps[g.tutStep].done != nil {
		return nil
	}
	r := tutorialBox(g.tutStep)
	label := T("Devam [Enter]")
	if g.tutStep == len(tutorialSteps)-1 {
		label = T("Tamam [Enter]")
	}
	x, y := r.Max.X-panelPad*2-tutBtnW, r.Max.Y-panelPad-tutBtnH
	return []button{{
		rect: image.Rect(x, y, x+tutBtnW, y+tutBtnH), label: label,
		keys: []ebiten.Key{ebiten.KeyEnter}, enabled: true, action: g.nextTutorialStep,
	}}
}

// drawTutorial, ipucu kutusunu ve gösterilen yerin çerçevesini çizer.
func (g *Game) drawTutorial(dst *ebiten.Image) {
	if !g.tutorialActive() {
		return
	}
	step := tutorialSteps[g.tutStep]
	r := tutorialBox(g.tutStep)
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	vector.FillRect(dst, x+4, y+4, w, h, colShadow, false)
	vector.FillRect(dst, x, y, w, h, colPanel, false)
	vector.StrokeRect(dst, x+1, y+1, w-2, h-2, 3, colGold, false)

	tx := float64(r.Min.X + panelPad*2)
	ty := float64(r.Min.Y + panelPad*2)
	drawText(dst, T("Eğitim"), tx, ty, textBody, colGold, text.AlignStart)
	drawText(dst, fmt.Sprintf("%d / %d", g.tutStep+1, len(tutorialSteps)),
		float64(r.Max.X-panelPad*2), ty, textBody, colDim, text.AlignEnd)
	ty += lineH + 6
	for _, l := range tutorialLines(g.tutStep) {
		drawText(dst, l, tx, ty, textBody, colText, text.AlignStart)
		ty += lineH
	}

	if step.target == nil {
		return
	}
	if t, ok := step.target(g); ok {
		// Nabız gibi atan çerçeve: göz hemen oraya gitsin.
		pulse := 0.5 + 0.5*math.Sin(float64(g.sys.clock)*0.15)
		c := colGold
		c.A = uint8(120 + 135*pulse)
		grow := float32(3 + 3*pulse)
		vector.StrokeRect(dst, float32(t.Min.X)-grow, float32(t.Min.Y)-grow,
			float32(t.Dx())+2*grow, float32(t.Dy())+2*grow, 3, c, false)
	}
}

// tileRect, (tx, ty) karosunun ekrandaki dikdörtgeni.
func tileRect(tx, ty int) image.Rectangle {
	return image.Rect(tx*TileSize, ty*TileSize, (tx+1)*TileSize, (ty+1)*TileSize)
}
