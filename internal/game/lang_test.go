package game

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

// sourceTexts, kaynak koddaki T("...") çağrılarının yazıları ve
// tablolardaki çevrilecek yazılar: sözlükte olması gereken her şey.
func sourceTexts(t *testing.T) []string {
	t.Helper()
	files, _ := filepath.Glob("*.go")
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	fset := token.NewFileSet()
	consts := map[string]string{} // T(sabit) çağrıları için
	var calls []*ast.CallExpr
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				for i, v := range n.Values {
					if lit, ok := v.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						consts[n.Names[i].Name], _ = strconv.Unquote(lit.Value)
					}
				}
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "T" && len(n.Args) == 1 {
					calls = append(calls, n)
				}
			}
			return true
		})
	}
	for _, c := range calls {
		switch a := c.Args[0].(type) {
		case *ast.BasicLit:
			s, _ := strconv.Unquote(a.Value)
			add(s)
		case *ast.Ident:
			if s, ok := consts[a.Name]; ok {
				add(s)
			}
		}
	}
	for _, s := range textSlots {
		add(s.tr)
	}
	return out
}

// verbs, biçim dizesindeki yer tutucular, sırasıyla. "%%" yer tutucu
// değil, yazılan bir yüzde işaretidir: Türkçede sayının önünde (%50),
// İngilizcede arkasında (50%) durduğu için sayılmaz.
func verbs(s string) []string {
	return slices.DeleteFunc(formatVerb.FindAllString(s, -1), func(v string) bool { return v == "%%" })
}

func TestEveryTextHasEnglish(t *testing.T) {
	var missing []string
	for _, s := range sourceTexts(t) {
		en, ok := english[s]
		if !ok {
			missing = append(missing, strconv.Quote(s))
			continue
		}
		// Yer tutucusu olmayan yazı biçim dizesi olarak kullanılmaz:
		// İngilizcesindeki "50% HP" gibi yüzdeler serbest.
		if len(verbs(s)) > 0 && !slices.Equal(verbs(s), verbs(en)) {
			t.Errorf("%q: yer tutucular farklı: %v / %v", s, verbs(s), verbs(en))
		}
		if strings.TrimSpace(en) == "" {
			t.Errorf("%q: İngilizcesi boş", s)
		}
	}
	if len(missing) > 0 {
		if os.Getenv("LANG_DUMP") != "" {
			os.WriteFile(os.Getenv("LANG_DUMP"), []byte(strings.Join(missing, "\n")), 0o644)
		}
		t.Errorf("%d yazının İngilizcesi yok, ilki: %s", len(missing), missing[0])
	}
}

// inLanguages, f'yi her dilde ayrı bir alt test olarak çalıştırır. Yazının
// bir kutuya sığıp sığmadığı dile bağlıdır: sığma testleri bununla sarılır.
func inLanguages(t *testing.T, f func(t *testing.T)) {
	for l := range languageCount {
		t.Run(languageSpecs[l].Key, func(t *testing.T) {
			setLanguage(l)
			defer setLanguage(langTR)
			f(t)
		})
	}
}

// Sözlükte kodda artık geçmeyen (eskimiş) yazı kalmaz.
func TestNoStaleEnglish(t *testing.T) {
	used := map[string]bool{}
	for _, s := range sourceTexts(t) {
		used[s] = true
	}
	for tr := range english {
		if !used[tr] {
			t.Errorf("%q kodda geçmiyor: sözlükten sil", tr)
		}
	}
}

func TestLanguageSwitchTranslatesTables(t *testing.T) {
	defer setLanguage(langTR)
	setLanguage(langEN)
	switch {
	case TowerArrow.Spec().Name != "Archer", maps[0].Name != "Green Meadow",
		EnemyHexer.Spec().Tag != "hexes towers", weatherFog.Spec().Name != "Fog",
		targetStrongest.String() != "Strongest", T("Oyna") != "Play":
		t.Fatal("İngilizcede tablolar ve yazılar çevrilmeli")
	case TowerArrow.Spec().Key != "arrow", maps[0].ID != "cayir":
		t.Fatal("kimlikler çevrilmemeli: kayıtlar bozulur")
	case fmtAmount(12345) != "12.3k", speedLabel(0.5) != "0.5×":
		t.Fatalf("İngilizcede ondalık nokta: %q %q", fmtAmount(12345), speedLabel(0.5))
	}
	setLanguage(langTR)
	if TowerArrow.Spec().Name != "Okçu" || maps[0].Name != "Yeşil Çayır" || fmtAmount(12345) != "12,3 bin" {
		t.Fatal("Türkçeye dönünce asıllar geri gelmeli")
	}
}

func TestLanguageSettingPersists(t *testing.T) {
	defer setLanguage(langTR)
	g, path := diskGame(t)
	g.openSettings(screenMenu)
	pressLabel(t, g, "Türkçe") // dil düğmesi o anki dilin adını gösterir
	if lang != langEN || g.settings().Language != "en" {
		t.Fatal("dil düğmesi İngilizceye geçmeli ve ayara yazmalı")
	}
	pressLabel(t, g, "Back [Esc]")

	setLanguage(langTR) // oyunu kapatıp açmış gibi
	g2 := reopen(t, path)
	if lang != langEN {
		t.Fatal("kayıttaki dil açılışta seçilmeli")
	}
	g2.screen = screenMenu
	pressLabel(t, g2, "Play")

	// Eski kayıtta dil yok: oyun Türkçe açılır.
	setLanguage(langTR)
	New(nil).UseProgress(save.New(), nil)
	if lang != langTR {
		t.Error("dil ayarı olmayan kayıt Türkçe açılmalı")
	}
}

// Oyun ortasında dil değişince oynanan haritanın adı da değişir (g.def,
// harita yüklenirken tablodan kopyalanır).
func TestLanguageSwitchMidGameRenamesMap(t *testing.T) {
	defer setLanguage(langTR)
	for _, i := range []int{0, seedMapIndex} {
		g := New(nil)
		g.sys.seedPick = 7
		g.loadMap(i)
		g.cycleLanguage()
		if want := g.mapAt(i).Name; g.def.Name != want || lang != langEN {
			t.Errorf("harita adı %q, beklenen %q", g.def.Name, want)
		}
		g.cycleLanguage()
		if lang != langTR || g.def.Name != g.mapAt(i).Name {
			t.Error("dil düğmesi sırayla dönmeli")
		}
	}
}

func TestSettingsWithLanguageFit(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		g := New(nil)
		g.openSettings(screenMenu)
		if b := g.settingsBox(); b.Min.Y < 0 || b.Max.Y > ScreenHeight {
			t.Errorf("ayarlar kutusu ekrandan taşıyor: %v", b)
		}
		for i, row := range g.settingRows() {
			r := g.settingRowRect(i)
			if w := textW(row.label); w > float64(r.Dx()-setCtrlW-8) {
				t.Errorf("%q satıra sığmıyor", row.label)
			}
		}
		for _, b := range g.settingsButtons() {
			if w := textW(b.label); w > float64(b.rect.Dx()-8) {
				t.Errorf("%q düğmeye sığmıyor", b.label)
			}
		}
	})
}

// Harita seçimindeki zorluk/mod seçicileri ve alt panelin üç sütunundaki
// satırlar, en uzun sayılarla bile yerlerine sığar.
func TestPanelLinesFit(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		fits := func(where string, limit float64, lines ...string) {
			t.Helper()
			for _, s := range lines {
				if w := textW(s); w > limit {
					t.Errorf("%s: %q taşıyor (%.0f > %.0f)", where, s, w, limit)
				}
			}
		}

		// Seçiciler: düğme yazısı düğmeye, açıklama en çok iki satıra.
		g := New(nil)
		g.screen = screenMapSelect
		for _, b := range g.modeSelectButtons() {
			fits("seçici düğmesi", sidePickW-8, b.label)
		}
		// Açıklama kendi sırasına (iki satır) yazılır; alttaki sıra boşsa
		// (yıldız sınırı olmayan zorluk) oraya da taşabilir.
		descs := map[string]int{T("Dalgalar bitmez"): 2, T("Rekor kırınca elmas"): 2,
			T("Son dalgaya kadar"): 2, fmt.Sprintf(T("En çok %d yıldız"), maxStars): 2}
		for d := range difficultyCount {
			descs[d.Spec().Desc] = 3
			if d.Spec().MaxStars < maxStars {
				descs[d.Spec().Desc] = 2
			}
		}
		for s, most := range descs {
			lines := wrapText(s, sidePickW)
			if len(lines) > most {
				t.Errorf("seçici açıklaması %q %d satıra taşıyor", s, len(lines))
			}
			fits("seçici açıklaması", sidePickW, lines...)
		}

		// 1. sütun: altın/can ve alt not satırı.
		col1 := float64(col2X - col1X - panelPad)
		fits("1. sütun", col1, T("Boş karoya tıkla: kule kur"), T("Kuleye tıkla: seç, yükselt, sat"),
			T("Tıkla: yerleştir. Sağ tık: iptal"), fmt.Sprintf(T("Savaş borusu %d sn"), 15),
			T("Düşen ganimete tıkla: topla"))

		// 2. sütun: dalga bilgisi.
		col2 := float64(col3X - col2X - panelPad)
		fits("2. sütun", col2, fmt.Sprintf(T("Süre %d sn  (en çok ~%.0f sn)"), 999, 999.0),
			fmt.Sprintf(T("Can %.0f  ~%.0f sn  +%d altın"), 99999.0, 999.0, 999),
			T("Bütün dalgalar atlatıldı!"))

		// 3. sütun: seçili kule, kurma menüsü, kahraman, test şeridi.
		col3 := float64(ScreenWidth - col3X - panelPad)
		var lines []string
		for k := range towerKindCount {
			for lvl := range maxLevel {
				for b := range branchCount {
					lines = append(lines, statLine(k, levelStats(k, lvl, b)))
				}
			}
			lines = append(lines, fmt.Sprintf(T("%s  %d altın"), k.Spec().Name, 9999),
				fmt.Sprintf(T("%s  Seviye %s  "), k.Spec().Name, "III")+"100%")
		}
		lines = append(lines,
			T("Dalga başlayınca ")+T("yükseltilecek"), T("Dalga başlayınca ")+T("kurulacak"),
			fmt.Sprintf(T("Yükseltiliyor (%s)  %%%.0f"), "III", 100.0),
			fmt.Sprintf(T("Gelişim ağacında: %d elmas"), 999),
			T("Kurulacak kuleyi seç"), T("Sağ tık / Esc: kapat"),
			fmt.Sprintf(T("Kahraman  Seviye %d"), heroMaxLevel),
			fmt.Sprintf(T("Can %.0f/%.0f  Hasar %.0f  %%%.0f"), 9999.0, 9999.0, 999.0, 100.0),
			fmt.Sprintf(T("Can %.0f  Hız %.1f"), 99999.0, 9.9)+"  "+EnemyHexer.Spec().Tag,
			fmt.Sprintf(T("Tık: gönder   Shift+tık: %d tane"), testSpawnMany))
		fits("3. sütun", col3, lines...)
	})
}
