package game

import (
	"reflect"
	"regexp"
	"strings"
	"unsafe"

	"github.com/hajimehoshi/ebiten/v2"
)

// Dil desteği. Oyunun yazıları Türkçe yazılır; İngilizcesi english
// sözlüğünde (lang_en.go), Türkçe asıllarına göre durur. İki tür yazı var:
//
//   - Çizilirken üretilen yazılar (düğmeler, mesajlar, panel satırları)
//     T ile sarılır: T("Oyna") seçili dilde "Oyna" ya da "Play" döner.
//     Biçim dizeleri de öyle: fmt.Sprintf(T("Dalga %d"), n).
//   - Tablolardaki yazılar (kule, düşman, harita adları...) oyun açılırken
//     bir kez kurulur ve her tick okunur. Bunlar dil seçilince tablonun
//     içinde yerinde çevrilir (bkz. setLanguage); okuyan kod hiçbir şey
//     bilmez ve sıcak yollara sözlük araması binmez.
//
// Sözlükte karşılığı olmayan yazı Türkçe kalır; TestEveryTextHasEnglish
// bunun olmamasını denetler.

// language, oyunun dili.
type language int

const (
	langTR language = iota
	langEN
	languageCount
)

// languageSpec, bir dilin kayıttaki kimliği ve ayarlarda görünen adı
// (adı her dilde kendi dilinde yazılır).
var languageSpecs = [languageCount]struct {
	Key, Name string
	Decimal   string // ondalık ayırıcı: 2,5 / 2.5
}{
	langTR: {"tr", "Türkçe", ","},
	langEN: {"en", "English", "."},
}

// decimal, sayıdaki ondalık noktayı seçili dilin ayırıcısına çevirir.
func decimal(s string) string { return strings.Replace(s, ".", languageSpecs[lang].Decimal, 1) }

// languageByKey, kayıttaki kimliğin dili (bilinmiyorsa Türkçe).
func languageByKey(key string) language {
	for l := range languageCount {
		if languageSpecs[l].Key == key {
			return l
		}
	}
	return langTR
}

// lang, seçili dil. Tablolar paket düzeyinde olduğu için dil de öyle:
// aynı anda tek bir dil geçerlidir.
var lang = langTR

// T, Türkçe yazının seçili dildeki karşılığı.
func T(s string) string {
	if lang == langTR {
		return s
	}
	if e, ok := english[s]; ok {
		return e
	}
	return s
}

// textSlot, bir tablodaki çevrilebilir yazı: yeri ve Türkçe aslı.
type textSlot struct {
	p  *string
	tr string
}

// textSlots, dil değişince yeniden yazılan tablo yazıları.
var textSlots []textSlot

// Kimlik gibi duran yazılar (küçük harf, boşluksuz: "arrow", "seed-3")
// ekranda görünmez, çevrilmez.
var (
	idLikeText = regexp.MustCompile(`^[a-z0-9:_./-]*$`)
	formatVerb = regexp.MustCompile(`%[-+# 0]?[0-9]*(?:\.[0-9]+)?[a-zA-Z%]`)
	hasLetters = regexp.MustCompile(`\pL`)
)

// translatable, s ekranda görünen, çevrilecek bir yazı mı?
func translatable(s string) bool {
	bare := formatVerb.ReplaceAllString(s, "")
	return hasLetters.MatchString(bare) && !idLikeText.MatchString(bare)
}

func init() {
	for _, table := range []any{
		&towerSpecs, &enemySpecs, &maps, &testMap, &biomes, &dungeonBiome,
		&towerBranches, &achievements, &itemSpecs, &perkSpecs,
		&difficultySpecs, &weatherSpecs, &targetModeNames, &helpLines,
		&tutorialMap, &tutorialSteps,
	} {
		collectTexts(reflect.ValueOf(table).Elem(), "")
	}
}

// collectTexts, v'nin içindeki (dizi, dilim, yapı) çevrilebilir yazıları
// textSlots'a ekler. Kimlik alanları (ID, Key) atlanır. Dışa açık olmayan
// alanlar da (biome.name) unsafe ile yazılabilir yapılır.
func collectTexts(v reflect.Value, field string) {
	switch v.Kind() {
	case reflect.String:
		// Tablolarda kimlikler alan adından (ID, Key) bilinir; geri kalan
		// her harfli yazı ekranda görünür ("hayalet" gibi tek kelimeler de).
		bare := formatVerb.ReplaceAllString(v.String(), "")
		if field == "ID" || field == "Key" || !v.CanAddr() || !hasLetters.MatchString(bare) {
			return
		}
		p := (*string)(unsafe.Pointer(v.UnsafeAddr()))
		textSlots = append(textSlots, textSlot{p: p, tr: *p})
	case reflect.Array, reflect.Slice:
		for i := range v.Len() {
			collectTexts(v.Index(i), field)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			collectTexts(v.Field(i), v.Type().Field(i).Name)
		}
	}
}

// setLanguage, dili seçer ve tablolardaki yazıları o dile çevirir.
func setLanguage(l language) {
	if l < 0 || l >= languageCount {
		l = langTR
	}
	lang = l
	for _, s := range textSlots {
		*s.p = T(s.tr)
	}
}

// applyLanguage, kayıttaki dili seçer. Kayıtta dil yoksa (eski kayıt,
// ilk açılış) seçili dil değişmez: oyun Türkçe açılır.
func (g *Game) applyLanguage() {
	if key := g.settings().Language; key != "" {
		setLanguage(languageByKey(key))
	}
	g.refreshTexts()
}

// cycleLanguage, ayarlardaki dil düğmesi: sıradaki dile geçer ve kaydeder.
func (g *Game) cycleLanguage() {
	next := (lang + 1) % languageCount
	g.settings().Language = languageSpecs[next].Key
	g.applyLanguage()
	g.saveSettings()
}

// refreshTexts, tablolardan kopyalanıp saklanmış yazıları seçili dile
// getirir: oynanan haritanın adı (g.def, yüklenirken kopyalanır) ve
// pencerenin başlığı.
func (g *Game) refreshTexts() {
	fresh := g.mapAt(g.mapIndex)
	if g.mapIndex == seedMapIndex {
		fresh = seedMap(g.def.Seed)
	}
	if fresh.ID == g.def.ID {
		g.def.Name, g.def.Desc = fresh.Name, fresh.Desc
	}
	if g.art != nil { // testlerde pencere yok
		ebiten.SetWindowTitle(T("Kule Savunma"))
	}
}
