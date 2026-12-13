package save

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMissingFileIsEmptyProgress(t *testing.T) {
	p, err := Load(filepath.Join(t.TempDir(), "yok.json"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Cleared("cayir") || p.Best == nil {
		t.Fatal("ilk açılışta ilerleme boş olmalı")
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alt", "klasor", "save.json") // klasörler yok
	p := New()
	p.Record("cayir", 17)
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Cleared("cayir") || got.Best["cayir"] != 17 || got.Cleared("vadi") {
		t.Fatalf("okunan kayıt farklı: %+v", got)
	}
	// Geride geçici dosya kalmamalı.
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("klasörde %d dosya var, 1 olmalı", len(entries))
	}
}

func TestRecordKeepsBestLives(t *testing.T) {
	p := New()
	if !p.Record("vadi", 10) {
		t.Fatal("ilk zafer kaydedilmeli")
	}
	if p.Record("vadi", 8) {
		t.Fatal("daha kötü sonuç rekoru değiştirmemeli")
	}
	if !p.Record("vadi", 15) || p.Best["vadi"] != 15 {
		t.Fatal("daha iyi sonuç rekor olmalı")
	}
}

func TestCorruptFileReturnsErrorAndEmptyProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	if err := os.WriteFile(path, []byte("{bozuk"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Load(path)
	if err == nil {
		t.Fatal("bozuk dosya hata vermeli")
	}
	if p.Best == nil || len(p.Best) != 0 {
		t.Fatal("bozuk dosyada boş ilerleme dönmeli")
	}
}

func TestNewerVersionIsRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	if err := os.WriteFile(path, []byte(`{"version": 99, "best": {"cayir": 5}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("bilinmeyen yeni sürüm reddedilmeli")
	}
}

func TestOldSaveGetsDefaultSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	// Ayarlar eklenmeden önceki biçim.
	if err := os.WriteFile(path, []byte(`{"version":1,"best":{"cayir":12}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Cleared("cayir") || p.Settings != DefaultSettings() {
		t.Fatalf("eski kayıt: ilerleme korunmalı, ayarlar varsayılan olmalı: %+v", p)
	}
}

func TestSettingsRoundTripAndClamp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	p := New()
	p.Settings.Music, p.Settings.ShowFPS, p.Settings.Shake = 30, true, false
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got.Settings != p.Settings {
		t.Fatalf("ayarlar korunmalı: %+v, hata %v", got.Settings, err)
	}
	// Elle bozulmuş değerler ve eksik alanlar.
	if err := os.WriteFile(path, []byte(`{"version":1,"best":{},"settings":{"master":250,"sfx":-5}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _ = Load(path)
	if got.Settings.Master != 100 || got.Settings.SFX != 0 || got.Settings.Music != DefaultSettings().Music {
		t.Fatalf("düzeyler 0..100'e çekilmeli, eksikler varsayılan kalmalı: %+v", got.Settings)
	}
}

func TestBuyTowers(t *testing.T) {
	p := New()
	p.Gems = 50
	if !p.Buy("cannon", 40) || !p.Owns("cannon") || p.Gems != 10 {
		t.Fatalf("satın alınmalı: %+v", p)
	}
	if p.Buy("cannon", 0) || p.Buy("sniper", 120) || p.Owns("sniper") || p.Gems != 10 {
		t.Fatalf("açık ya da pahalı kule alınmamalı: %+v", p)
	}
}

// Mağazadan önceki kayıtta towers alanı yoktur: nil okunmalı ki oyun
// bunu tanıyıp dönüştürebilsin. Satın alınanlar ve elmas kaydedilip okunur.
func TestShopFieldsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"best":{"cayir":20},"gems":-5}`), 0o644); err != nil {
		t.Fatal(err)
	}
	old, err := Load(path)
	if err != nil || old.Towers != nil || old.Gems != 0 {
		t.Fatalf("eski kayıt: %+v, %v", old, err)
	}
	p := New()
	p.Towers, p.Gems = []string{"ice"}, 33
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || !got.Owns("ice") || got.Gems != 33 || got.Towers == nil {
		t.Fatalf("okunan: %+v, %v", got, err)
	}
}

func TestBuyPerkLevelsAndRoundTrip(t *testing.T) {
	p := New()
	p.Gems = 25
	if !p.BuyPerk("hazine", 10, 2) || !p.BuyPerk("hazine", 10, 2) {
		t.Fatal("elmas yeterken güçlendirme alınamadı")
	}
	if p.BuyPerk("hazine", 1, 2) {
		t.Fatal("son seviyedeki güçlendirme yeniden alındı")
	}
	if p.BuyPerk("surlar", 10, 3) {
		t.Fatal("elmas yetmezken güçlendirme alındı")
	}
	if p.Perk("hazine") != 2 || p.Perk("surlar") != 0 || p.Gems != 5 {
		t.Fatalf("beklenmeyen durum: %+v", p)
	}
	path := filepath.Join(t.TempDir(), "save.json")
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Perk("hazine") != 2 {
		t.Fatalf("güçlendirme kayıttan okunamadı: %+v", got.Perks)
	}
}

func TestBrokenPerkLevelsAreDropped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"perks":{"hazine":-3,"surlar":1}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Perks["hazine"]; ok || p.Perk("surlar") != 1 {
		t.Fatalf("bozuk seviye temizlenmedi: %+v", p.Perks)
	}
}

func TestRecordStarsKeepsBestAndRoundTrips(t *testing.T) {
	p := New()
	if !p.RecordStars("vadi", 2) {
		t.Fatal("ilk yıldız kaydedilmeli")
	}
	if p.RecordStars("vadi", 1) || p.Stars["vadi"] != 2 {
		t.Fatal("daha az yıldız rekoru değiştirmemeli")
	}
	if !p.RecordStars("vadi", 3) {
		t.Fatal("daha çok yıldız rekor olmalı")
	}
	path := filepath.Join(t.TempDir(), "save.json")
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Stars["vadi"] != 3 {
		t.Fatalf("okunan yıldız %d, 3 olmalı", got.Stars["vadi"])
	}
}

func TestLoadClampsBrokenStars(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	data := `{"version":1,"best":{"a":5,"b":5},"stars":{"a":9,"b":-1}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if p.Stars["a"] != 3 {
		t.Fatalf("9 yıldız 3'e inmeli, %d", p.Stars["a"])
	}
	if _, ok := p.Stars["b"]; ok {
		t.Fatal("eksi yıldız silinmeli")
	}
}

func TestRecordEndlessKeepsBestAndRoundTrips(t *testing.T) {
	p := New()
	if old := p.RecordEndless("vadi", 12); old != 0 {
		t.Fatalf("ilk rekordan önce eski rekor 0 olmalı, %d", old)
	}
	if old := p.RecordEndless("vadi", 8); old != 12 || p.Endless["vadi"] != 12 {
		t.Fatal("daha kötü sonuç rekoru değiştirmemeli")
	}
	p.RecordEndless("vadi", 20)
	p.Difficulty = "kabus"
	path := filepath.Join(t.TempDir(), "save.json")
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Endless["vadi"] != 20 || got.Difficulty != "kabus" {
		t.Fatalf("okunan kayıt farklı: %+v", got)
	}
}

func TestAchievementsRoundTrip(t *testing.T) {
	p := New()
	if !p.Unlock("ilk-zafer") || p.Unlock("ilk-zafer") {
		t.Fatal("başarım bir kez açılmalı")
	}
	p.TotalKills, p.BossKills = 1234, 7
	path := filepath.Join(t.TempDir(), "save.json")
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.HasAchievement("ilk-zafer") || got.HasAchievement("yok") || got.TotalKills != 1234 || got.BossKills != 7 {
		t.Fatalf("okunan kayıt farklı: %+v", got)
	}
}
