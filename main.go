// Kule Savunma: Ebitengine ile yazılmış küçük bir kule savunma oyunu.
package main

import (
	"flag"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/Eren-Seyfi/kule-savunma/internal/assets"
	"github.com/Eren-Seyfi/kule-savunma/internal/game"
	"github.com/Eren-Seyfi/kule-savunma/internal/save"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
)

func main() {
	testMode := flag.Bool("test", false, "test modu: sınırsız altın, bütün haritalar açık, ilerleme kaydedilmez")
	shotDir := flag.String("screenshot", "", "ekran görüntüsü modu: her ekranı her dilde KLASÖR/<dil>/<sahne>.png olarak çekip kapanır")
	flag.Parse()

	art, err := assets.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Pencere monitöre göre boyutlanır; oyun içeriği pencereye ölçeklenir.
	var monitorW, monitorH int
	if m := ebiten.Monitor(); m != nil {
		monitorW, monitorH = m.Size()
	}
	ebiten.SetWindowSize(game.WindowSize(monitorW, monitorH))
	minW, minH := game.MinWindowSize()
	ebiten.SetWindowSizeLimits(minW, minH, -1, -1)
	ebiten.SetWindowTitle("Kule Savunma")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	// Pencere kapatılınca oyun önce kaydedilsin (bkz. Game.Update).
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetTPS(game.TPS)

	if *shotDir != "" {
		// Kayda ve sese dokunmaz; pencere odakta olmasa da çalışsın.
		ebiten.SetRunnableOnUnfocused(true)
		if err := ebiten.RunGame(game.NewScreenshots(art, *shotDir)); err != nil {
			log.Fatal(err)
		}
		return
	}

	g := game.New(art)
	g.SetTestMode(*testMode)
	if progress, persist, ok := loadProgress(); ok {
		g.UseProgress(progress, persist)
	}
	// Bütün sesler ve müzik kodla üretilir (internal/sound); ses dosyası yok.
	g.UseSound(sound.NewBank(audio.NewContext(sound.SampleRate)))
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

// loadProgress, kayıtlı ilerlemeyi okur ve onu kaydedecek fonksiyonu
// döndürür. Kayıt klasörü bulunamazsa ok=false: oyun yine açılır ama
// ilerleme sadece oyun açıkken hatırlanır.
func loadProgress() (save.Progress, func(save.Progress) error, bool) {
	path, err := save.DefaultPath()
	if err != nil {
		log.Printf("uyarı: kayıt klasörü bulunamadı, ilerleme kaydedilmeyecek: %v", err)
		return save.Progress{}, nil, false
	}
	progress, err := save.Load(path)
	if err != nil {
		// Bozuk dosyanın üstüne yazmadan önce yedeğini al: elle kurtarılabilir.
		backup := path + ".bak"
		log.Printf("uyarı: %v; dosya %s olarak yedeklendi, ilerleme sıfırdan başlıyor", err, backup)
		if rerr := os.Rename(path, backup); rerr != nil {
			log.Printf("uyarı: yedeklenemedi, bozuk dosya korunsun diye ilerleme kaydedilmeyecek: %v", rerr)
			return progress, nil, false
		}
	}
	persist := func(p save.Progress) error { return save.Save(path, p) }
	return progress, persist, true
}
