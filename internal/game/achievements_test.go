package game

import (
	"testing"

	"github.com/Eren-Seyfi/kule-savunma/internal/save"
)

// withAllAchievements, bütün başarımları açılmış sayar: zafer elmasını ya
// da kayıt sayısını ölçen testlere başarımların elması karışmasın.
func withAllAchievements(p save.Progress) save.Progress {
	for _, a := range achievements {
		p.Unlock(a.ID)
	}
	return p
}

func TestAchievementDefinitions(t *testing.T) {
	inLanguages(t, func(t *testing.T) {
		seen := map[string]bool{}
		for _, a := range achievements {
			if a.ID == "" || seen[a.ID] || a.Name == "" || a.Desc == "" || a.Gems <= 0 || a.Done == nil {
				t.Errorf("%q: eksik ya da tekrarlanan tanım", a.ID)
			}
			seen[a.ID] = true
			// Kartın 2. satırında açıklama ve (varsa) sağda ilerleme yan yana durur.
			room := float64(achCardW - 62 - 12 - 16)
			progress := 0.0
			if a.Progress != nil {
				progress = textW("1000 / 1000")
			}
			if w := textW(a.Desc) + progress; w > room {
				t.Errorf("%s: açıklama ilerlemeyle çakışıyor (%.0f > %.0f)", a.Name, w, room)
			}
			if w := textW(a.Name) + textW("+30") + 30; w > room {
				t.Errorf("%s: ad taşıyor", a.Name)
			}
			if w := textW("Başarım: " + a.Name); w > achToastW-58-8 {
				t.Errorf("%s: bildirim taşıyor", a.Name)
			}
		}
		g := New(nil)
		g.screen = screenAchievements
		last := achCardRect(len(achievements) - 1)
		back := g.buttons()[0].rect
		if back.Min.Y < last.Max.Y || back.Max.Y > ScreenHeight || achCardRect(0).Min.X < 0 || achCardRect(1).Max.X > ScreenWidth {
			t.Fatalf("başarımlar ekranı sığmıyor: son kart %v, Geri %v", last, back)
		}
		g.screen = screenMenu
		bs := g.buttons()
		if bs[0].rect.Min.Y < 0 || bs[len(bs)-1].rect.Max.Y > ScreenHeight {
			t.Fatal("ana menü ekrana sığmalı")
		}
	})
}

func TestFirstWinUnlocksAchievementWithGemsAndToast(t *testing.T) {
	g := New(nil)
	winMap(g, 0, 12)
	if !g.progress.HasAchievement("ilk-zafer") {
		t.Fatal("ilk zafer başarımı açılmalı")
	}
	want := g.wonGems + 5 // ilk zaferin elması + başarımın elması
	if g.progress.Gems != want {
		t.Fatalf("elmas %d, beklenen %d", g.progress.Gems, want)
	}
	if len(g.sys.achQueue) == 0 || g.sys.achQueue[0].ID != "ilk-zafer" {
		t.Fatal("bildirim sıraya girmeli")
	}
	for range achToastTicks * len(g.sys.achQueue) {
		g.sys.updateAchievementToast()
	}
	if len(g.sys.achQueue) != 0 {
		t.Fatal("bildirimler sırayla sönmeli")
	}
	gems := g.progress.Gems
	winMap(g, 0, 12)
	if g.progress.Gems != gems+g.wonGems {
		t.Fatal("açılmış başarım ikinci kez elmas vermemeli")
	}
}

func TestNoAchievementsInTestMode(t *testing.T) {
	g := New(nil)
	g.SetTestMode(true)
	winMap(g, 0, 20)
	if len(g.progress.Achievements) != 0 || len(g.sys.achQueue) != 0 {
		t.Fatal("test modunda başarım açılmamalı")
	}
}

func TestArcherOnlyAndFlawless(t *testing.T) {
	for _, c := range []struct {
		kinds    []TowerKind
		diff     difficulty
		archer   bool
		flawless bool
	}{
		{[]TowerKind{TowerArrow}, diffNormal, true, true},
		{[]TowerKind{TowerArrow, TowerCannon}, diffNormal, false, true},
		{[]TowerKind{TowerArrow}, diffEasy, true, false},
	} {
		g := New(nil)
		g.progress.Difficulty = c.diff.Spec().Key
		unlockAllTowers(g)
		g.loadMap(0)
		g.money = 10_000
		built := 0
		for x := range GridW {
			for y := range GridH {
				if built < len(c.kinds) && g.canBuild(x, y) && c.kinds[built] != TowerBarracks {
					if !g.tryBuild(c.kinds[built], x, y) {
						t.Fatal("kule kurulamadı")
					}
					built++
				}
			}
		}
		g.wave = maps[0].Waves - 1
		g.startWave()
		g.toSpawn = 0
		g.step()
		if g.screen != screenVictory {
			t.Fatal("harita kazanılmalı")
		}
		if got := g.progress.HasAchievement("sadece-okcu"); got != c.archer {
			t.Errorf("%v: Sadece Okçu = %v, beklenen %v", c.kinds, got, c.archer)
		}
		if got := g.progress.HasAchievement("kusursuz"); got != c.flawless {
			t.Errorf("%s: Kusursuz = %v, beklenen %v", c.diff.Spec().Name, got, c.flawless)
		}
	}
}

func TestKillsAreCountedAcrossGames(t *testing.T) {
	g := New(nil)
	g.loadMap(0)
	g.enemies = []*Enemy{
		{Kind: EnemyLeafbug, Dead: true},
		{Kind: EnemyBoss, Dead: true},
		{Kind: EnemyLeafbug, Escaped: true}, // kaçan sayılmaz
	}
	g.removeFinished()
	if g.progress.TotalKills != 2 || g.progress.BossKills != 1 {
		t.Fatalf("öldürme %d, boss %d; beklenen 2 ve 1", g.progress.TotalKills, g.progress.BossKills)
	}
	g.progress.TotalKills = achKills
	if !g.checkAchievements() || !g.progress.HasAchievement("bin-dusman") {
		t.Fatal("bin düşman başarımı açılmalı")
	}
}
