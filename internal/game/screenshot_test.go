package game

import "testing"

// Her sahne her dilde görselsiz kurulabilmeli ve adının söylediği anı
// göstermeli: sahne sessizce boş bir haritaya düşerse görüntü yanıltır.
func TestShotScenes(t *testing.T) {
	t.Cleanup(func() { setLanguage(langTR) })
	names := map[string]bool{}
	for _, s := range shotScenes {
		if names[s.name] {
			t.Fatalf("iki sahne aynı adda: %s (dosyalar birbirini ezer)", s.name)
		}
		names[s.name] = true
	}
	weathers := map[string]weatherKind{
		"hava-yagmur": weatherRain, "hava-kar": weatherSnow,
		"hava-sis": weatherFog, "hava-sicak": weatherHeat,
	}
	for l := range languageCount {
		for _, s := range shotScenes {
			g := shotGame(nil, l, s)
			if lang != l {
				t.Fatalf("%s: dil %v, beklenen %v", s.name, lang, l)
			}
			if g.saveProgress != nil {
				t.Fatalf("%s: sahne diske yazabilir", s.name)
			}
			if g.mouseX >= 0 || g.hoverTX >= 0 {
				t.Errorf("%s: fare ekranda, bir şey vurgulanır", s.name)
			}
			switch s.name {
			case "zafer":
				if g.screen != screenVictory {
					t.Errorf("zafer sahnesi ekranı %v", g.screen)
				}
			case "oyun-bitti":
				if g.screen != screenGameOver {
					t.Errorf("oyun-bitti sahnesi ekranı %v", g.screen)
				}
			case "savas", "bolum-sonu", "zindan", "kule-secili", "hava-yagmur", "hava-kar", "hava-sis", "hava-sicak":
				if g.screen != screenPlaying || !g.waveActive || len(g.enemies) == 0 {
					t.Errorf("%s: savaş yok (ekran %v, dalga %v, %d düşman)", s.name, g.screen, g.waveActive, len(g.enemies))
				}
			}
			if w, ok := weathers[s.name]; ok && g.weather() != w {
				t.Errorf("%s: hava %v, beklenen %v", s.name, g.weather(), w)
			}
			if s.name == "bolum-sonu" && !g.waveSpec.Kind.Spec().Chapter {
				t.Errorf("bölüm sonu sahnesinde boss yok: %v", g.waveSpec.Kind)
			}
			if s.name == "dal-secimi" && (g.selected == nil || !g.selected.needsBranch() ||
				!g.canUseLevel(g.selected.Kind, maxLevel-1)) {
				t.Error("dal seçimi sahnesinde dal kartları açılamaz")
			}
		}
	}
}

// Sahneler oyunun gerçek durumuyla kurulur: savaş sahnelerinde kuleler
// yolun yanında, kurulabilir karolarda olmalı.
func TestShotTowersBesidePath(t *testing.T) {
	g := New(nil)
	for i := range maps {
		g.loadMap(i)
		tiles := g.shotTiles(10)
		if len(tiles) < 8 {
			t.Errorf("%s: yol boyunca sadece %d kule yeri", maps[i].ID, len(tiles))
		}
		seen := map[[2]int]bool{}
		for _, tl := range tiles {
			if !g.canBuild(tl[0], tl[1]) || !g.level.nearPath(tl[0], tl[1]) || seen[tl] {
				t.Errorf("%s: %v kule yeri değil", maps[i].ID, tl)
			}
			seen[tl] = true
		}
	}
}

// Zafer kutusundaki yıldızlar alt yazıyla ilk düğmenin arasına sığmalı
// (ekran görüntüsü modunun bulduğu hata: yıldızlar düğmenin altında kalıyordu).
func TestVictoryStarsFit(t *testing.T) {
	g := playing()
	g.win()
	bs := g.buttons()
	n := len(bs)
	y := victoryStarsY(n)
	sub := menuTop(n, victoryRows) + panelPad*2 + 12*textTitle + 12 + lineH
	if top := y - victoryStarR; top < sub {
		t.Errorf("yıldızlar alt yazıya biniyor: %d < %d", top, sub)
	}
	if bottom := y + victoryStarR; bottom > bs[0].rect.Min.Y {
		t.Errorf("yıldızlar düğmenin altında kalıyor: %d > %d", bottom, bs[0].rect.Min.Y)
	}
	if top := statsTableTop(n, victoryRows); top < bs[n-1].rect.Max.Y {
		t.Errorf("tablo düğmelere biniyor: %d < %d", top, bs[n-1].rect.Max.Y)
	}
}
