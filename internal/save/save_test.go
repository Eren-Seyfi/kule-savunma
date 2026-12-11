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
