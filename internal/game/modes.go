package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// --- Zorluk ---------------------------------------------------------------

// difficulty, harita seçme ekranında seçilen zorluk. Seçim kayda yazılır
// ve oyun başlarken Game'e kopyalanır: oyun sürerken değişmez.
type difficulty int

const (
	diffEasy difficulty = iota
	diffNormal
	diffNightmare
	difficultyCount
)

// difficultySpec, bir zorluğun çarpanları.
type difficultySpec struct {
	Key   string // kayıttaki kalıcı kimlik: sonradan DEĞİŞTİRME
	Name  string
	Desc  string     // seçim ekranında düğmenin altındaki kısa açıklama
	Color color.RGBA // adın rengi

	HP    float64 // düşman canı çarpanı
	Speed float64 // düşman hızı çarpanı
	Gems  float64 // kazanılan elmas çarpanı

	// MaxStars, bu zorlukta alınabilecek en çok yıldız: Kolay'da
	// kusursuz oyun da 3 yıldız vermez, yoksa yıldızların anlamı kalmaz.
	MaxStars int
}

var difficultySpecs = [difficultyCount]difficultySpec{
	diffEasy: {
		Key: "kolay", Name: "Kolay", Desc: "Can -%25, elmas yarı", Color: colGood,
		HP: 0.75, Speed: 1, Gems: 0.5, MaxStars: 2,
	},
	diffNormal: {
		Key: "normal", Name: "Normal", Desc: "Olduğu gibi", Color: colGold,
		HP: 1, Speed: 1, Gems: 1, MaxStars: maxStars,
	},
	diffNightmare: {
		Key: "kabus", Name: "Kabus", Desc: "Can +%50, hız +%10, elmas +%50", Color: colElite,
		HP: 1.5, Speed: 1.1, Gems: 1.5, MaxStars: maxStars,
	},
}

func (d difficulty) Spec() difficultySpec { return difficultySpecs[d] }

// scaleGems, elmas ödülünü zorluğun çarpanıyla ölçekler.
func (d difficulty) scaleGems(gems int) int {
	return int(math.Round(float64(gems) * d.Spec().Gems))
}

// difficultyByKey, kayıttaki kimliğin zorluğu (bilinmiyorsa Normal).
func difficultyByKey(key string) difficulty {
	for d := range difficultyCount {
		if d.Spec().Key == key {
			return d
		}
	}
	return diffNormal
}

// chosenDifficulty, harita seçme ekranında seçili zorluk.
func (g *Game) chosenDifficulty() difficulty { return difficultyByKey(g.progress.Difficulty) }

// setDifficulty, zorluğu seçer ve tercihi kayda yazar.
func (g *Game) setDifficulty(d difficulty) {
	if g.chosenDifficulty() == d {
		return
	}
	g.progress.Difficulty = d.Spec().Key
	g.persist(T("Zorluk kaydedilemedi!"))
}

// --- Sonsuz mod -----------------------------------------------------------

// Sonsuz modda haritanın son dalgasından sonra da dalgalar gelir. Dalga
// eğrisi (waveSpec) doğrusal büyür; kuleler de yükseldikçe bu yetmez,
// bu yüzden son dalgadan sonra canlar her dalgada endlessGrowth kat artar.
// Bölüm sonu bossu her "haritanın dalga sayısı" kadar dalgada bir döner.
const endlessGrowth = 1.08

// endlessScale, sonsuz modda n. dalganın can çarpanı (1 = normal).
func endlessScale(n, waves int) float64 {
	if n <= waves {
		return 1
	}
	return math.Pow(endlessGrowth, float64(n-waves))
}

// lastWave, haritanın bitiş dalgası; sonsuz modda yoktur (0).
func (g *Game) lastWave() int {
	if g.endless {
		return 0
	}
	return g.mapDef().Waves
}

// wavesLeft, sıradaki dalgalar var mı? Sonsuz modda her zaman.
func (g *Game) wavesLeft() bool { return g.endless || g.wave < g.mapDef().Waves }

// wavesCleared, atlatılan dalga sayısı: süren dalga sayılmaz.
func (g *Game) wavesCleared() int {
	if g.waveActive {
		return g.wave - 1
	}
	return g.wave
}

// waveLabel, HUD'daki "Dalga 4/15" (sonsuz modda "Sonsuz 23") yazısı.
// HUD'da yer dar: sonsuz modun yazısı da aynı genişlikte kalır.
func (g *Game) waveLabel() string {
	if g.endless {
		return fmt.Sprintf(T("Sonsuz %d"), g.wave)
	}
	return fmt.Sprintf(T("Dalga %d/%d"), g.wave, g.mapDef().Waves)
}

// endEndless, sonsuz oyun bitince (can bitti) rekoru işler. Elmas sadece
// rekoru aşan her dalga için verilir: aynı haritayı tekrar tekrar oynayıp
// elmas biriktirmek işe yaramaz.
func (g *Game) endEndless() {
	if !g.endless || g.testMode || g.mapIndex == testMapIndex {
		return
	}
	reached := g.wavesCleared()
	g.endlessBest = g.progress.RecordEndless(g.def.ID, reached)
	g.wonGems = 0
	if reached > g.endlessBest {
		g.wonGems = g.diff.scaleGems(reached - g.endlessBest)
		g.progress.Gems += g.wonGems
		g.persist(T("İlerleme kaydedilemedi!"))
	}
}

// gameOverText, oyun bitti ekranının alt yazısı.
func (g *Game) gameOverText() string {
	if !g.endless {
		return fmt.Sprintf(T("%d. dalgaya kadar dayandın"), g.wave)
	}
	s := fmt.Sprintf(T("Sonsuz: %d dalga atlatıldı"), g.wavesCleared())
	switch {
	case g.wavesCleared() > g.endlessBest:
		s += T("  (yeni rekor!)")
	default:
		s += fmt.Sprintf(T("  (rekor %d)"), g.endlessBest)
	}
	if g.wonGems > 0 {
		s += fmt.Sprintf(T("  +%d elmas"), g.wonGems)
	}
	return s
}

// --- Harita seçme ekranındaki seçiciler -----------------------------------

// Zorluk seçici kartların solunda, mod seçici sağında: ikisi de dikine
// dizilmiş düğmeler. Kartların iki yanında 190 piksellik boşluk var.
const (
	sidePickW   = 170
	sidePickTop = cardsTop + 30 // üstte başlık satırı
)

func sidePickX(right bool) int {
	if right {
		return ScreenWidth - panelPad*2 - sidePickW
	}
	return panelPad * 2
}

func sidePickRect(right bool, i int) image.Rectangle {
	x, y := sidePickX(right), sidePickTop+i*(menuBtnH+cardGap)
	return image.Rect(x, y, x+sidePickW, y+menuBtnH)
}

// modeSelectButtons, zorluk ve mod düğmeleri.
func (g *Game) modeSelectButtons() []button {
	var bs []button
	cur := g.chosenDifficulty()
	for d := range difficultyCount {
		bs = append(bs, button{
			rect:    sidePickRect(false, int(d)),
			label:   d.Spec().Name,
			enabled: true,
			active:  d == cur,
			action:  func() { g.setDifficulty(d) },
		})
	}
	for i, endless := range []bool{false, true} {
		label := T("Bölüm")
		if endless {
			label = T("Sonsuz")
		}
		bs = append(bs, button{
			rect:    sidePickRect(true, i),
			label:   label,
			enabled: true,
			active:  g.sys.endless == endless,
			action:  func() { g.sys.endless = endless },
		})
	}
	return bs
}

// drawModeSelect, seçicilerin başlıkları ve seçili olanın açıklaması.
func (g *Game) drawModeSelect(dst *ebiten.Image) {
	for _, right := range []bool{false, true} {
		cx := float64(sidePickX(right) + sidePickW/2)
		title := T("Zorluk")
		if right {
			title = T("Mod")
		}
		drawText(dst, title, cx, cardsTop, textBody, colGold, text.AlignCenter)
	}
	d := g.chosenDifficulty().Spec()
	g.drawSideDesc(dst, false, 3, d.Desc, d.Color)
	if d.MaxStars < maxStars {
		g.drawSideDesc(dst, false, 4, fmt.Sprintf(T("En çok %d yıldız"), d.MaxStars), colDim)
	}
	if g.sys.endless {
		g.drawSideDesc(dst, true, 2, T("Dalgalar bitmez"), colText)
		g.drawSideDesc(dst, true, 3, T("Rekor kırınca elmas"), colGem)
	} else {
		g.drawSideDesc(dst, true, 2, T("Son dalgaya kadar"), colText)
	}
}

// drawSideDesc, seçicinin row. düğmesinin yerine (altına) açıklama yazar.
// Uzun yazı iki satıra bölünür.
func (g *Game) drawSideDesc(dst *ebiten.Image, right bool, row int, s string, clr color.Color) {
	r := sidePickRect(right, row)
	cx := float64(r.Min.X + r.Dx()/2)
	lines := wrapText(s, float64(sidePickW))
	for i, l := range lines {
		drawText(dst, l, cx, float64(r.Min.Y+i*lineH), textBody, clr, text.AlignCenter)
	}
}

// wrapText, s'yi en çok w piksel genişliğinde satırlara böler.
func wrapText(s string, w float64) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		try := word
		if line != "" {
			try = line + " " + word
		}
		if tw, _ := text.Measure(try, uiFace, 0); tw*textBody > w && line != "" {
			lines = append(lines, line)
			line = word
			continue
		}
		line = try
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// modeSummary, seed ekranında seçili zorluk ve mod: seed ekranının kendi
// seçicisi yok, harita seçme ekranındakini kullanır.
func (g *Game) modeSummary() string {
	s := g.chosenDifficulty().Spec().Name + T(" zorluk, ")
	if g.sys.endless {
		return s + T("sonsuz mod")
	}
	return s + T("bölüm modu")
}
