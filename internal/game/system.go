package game

import (
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
	"github.com/Eren-Seyfi/kule-savunma/internal/save"
	"github.com/Eren-Seyfi/kule-savunma/internal/sound"
	"github.com/Eren-Seyfi/kule-savunma/internal/sysstat"
)

// session, harita değişse de yaşayan oyun dışı durum: ses, ekran
// sarsıntısı, kaynak ölçümü. loadMap Game'i sıfırdan kurar ama bu
// işaretçiyi olduğu gibi taşır; yeni alan eklemek loadMap'e dokunmayı
// gerektirmez.
type session struct {
	sound *sound.Bank // nil olabilir (testler, ses kartı yok): o zaman sessiz

	// Ekran sarsıntısı: trauma 0..1, zamanla söner. Kayma, karesiyle
	// orantılıdır: küçük darbeler hafif, büyükler sert sarsar.
	trauma   float64
	shakeOff geom.Vec
	world    *ebiten.Image // sarsılan dünyanın çizildiği ara katman
	light    *ebiten.Image // zindan ışıklarının dokusu (bir kez oluşturulur)

	settingsBack Screen // ayarlardan dönülecek ekran
	shopBack     Screen // gelişim ağacından dönülecek ekran
	perksBack    Screen // hazine odasından dönülecek ekran

	clock  int       // gerçek zamanlı tick sayacı (menü ve süs animasyonları)
	perkFx perkFlash // az önce alınan güçlendirmenin parıltısı

	// Oyun hızı: gameSpeeds içindeki sıra ve biriken kesirli adım.
	// Haritalar arasında korunur.
	speedIdx int
	stepAcc  float64

	// Açılan başarımların bildirim sırası ve öndekinin yaşı (bkz. achievements.go).
	achQueue []achievement
	achAge   int

	// endless: harita seçme ekranında "Sonsuz" mod seçili mi? Oyun
	// başlarken Game.endless'a kopyalanır.
	endless bool

	// Seed seçim ekranında seçili tohum ve onun önizlemesi.
	seedPick      uint64
	seedPreview   *ebiten.Image
	seedPreviewOf uint64

	stats statsSnapshot
}

// statsSnapshot, ekrandaki kaynak göstergesinin son ölçümü. Ölçüm
// statsEvery tickte bir yapılır; her karede ölçmek göstergenin kendisini
// pahalı yapardı.
type statsSnapshot struct {
	last     sysstat.Sample
	cpu      float64
	mem      uint64
	memExact bool
	gpuLib   string
	gpuMem   int64
	wait     int // sıradaki ölçüme kalan tick
}

const (
	statsEvery   = TPS / 2 // gösterge saniyede iki kez güncellenir
	shakeDecay   = 1.6     // trauma saniyede bu kadar azalır
	shakeMaxPx   = 7       // en sert sarsıntıda kayma (piksel)
	rumbleLength = 120 * time.Millisecond
)

// Ses düzeyi ayarı adımı (yüzde).
const volumeStep = 10

func (g *Game) settings() *save.Settings { return &g.progress.Settings }

// UseSound, ses bankasını bağlar, ayarlardaki ses düzeylerini uygular ve
// müziği başlatır.
func (g *Game) UseSound(b *sound.Bank) {
	g.sys.sound = b
	g.applyVolumes()
	b.PlayMusic()
}

func (g *Game) applyVolumes() {
	s := g.settings()
	g.sys.sound.SetVolumes(float64(s.Master)/100, float64(s.Music)/100, float64(s.SFX)/100)
}

// play, efekti çalar (ses yoksa bir şey yapmaz).
func (g *Game) play(id sound.ID) { g.sys.sound.Play(id) }

// shake, ekranı amount (0..1) kadar sarsar; bağlı gamepad varsa onu da
// titretir. Ayarlardan kapatılabilir.
func (g *Game) shake(amount float64) {
	if !g.settings().Shake {
		return
	}
	g.sys.trauma = min(1, g.sys.trauma+amount)
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		ebiten.VibrateGamepad(id, &ebiten.VibrateGamepadOptions{
			Duration:        rumbleLength,
			StrongMagnitude: min(1, amount*1.5),
			WeakMagnitude:   min(1, amount),
		})
	}
}

// updateSystem, oyun dışı durumu bir tick ilerletir. Oyun duraklatılmış
// olsa da çalışır (sesler biter, gösterge güncellenir).
func (g *Game) updateSystem() {
	s := g.sys
	s.sound.Update()
	s.clock++
	g.updatePerkFx()
	s.updateAchievementToast()

	s.trauma = max(0, s.trauma-shakeDecay/TPS)
	s.shakeOff = geom.Vec{}
	if s.trauma > 0 {
		k := s.trauma * s.trauma * shakeMaxPx
		s.shakeOff = geom.Vec{X: (rand.Float64()*2 - 1) * k, Y: (rand.Float64()*2 - 1) * k}
	}

	if s.stats.wait--; s.stats.wait <= 0 {
		s.stats.wait = statsEvery
		g.sampleStats()
	}
}

// sampleStats, gösterge açıksa kaynak kullanımını ölçer.
func (g *Game) sampleStats() {
	set, st := g.settings(), &g.sys.stats
	if !(set.ShowCPU || set.ShowRAM || set.ShowGPU) {
		st.last = sysstat.Sample{} // kapalıyken ölçme; açılınca sıfırdan başla
		return
	}
	now := sysstat.Now()
	if !st.last.At.IsZero() {
		st.cpu = sysstat.CPUPercent(st.last, now)
	}
	st.last = now
	if set.ShowRAM {
		st.mem, st.memExact = sysstat.Memory()
	}
	if set.ShowGPU {
		var d ebiten.DebugInfo
		ebiten.ReadDebugInfo(&d)
		st.gpuLib, st.gpuMem = d.GraphicsLibrary.String(), d.TotalGPUImageMemoryUsageInBytes
	}
}

// --- Ayarlar ---------------------------------------------------------------

// openSettings, ayarlar ekranını açar; Geri dönünce from'a dönülür.
func (g *Game) openSettings(from Screen) {
	g.sys.settingsBack = from
	g.screen = screenSettings
}

func (g *Game) closeSettings() { g.screen = g.sys.settingsBack }

// changeVolume, bir ses düzeyini delta kadar değiştirir (0..100).
func (g *Game) changeVolume(v *int, delta int) {
	*v = min(max(*v+delta, 0), 100)
	g.applyVolumes()
	g.saveSettings()
}

func (g *Game) toggleSetting(b *bool) {
	*b = !*b
	if b == &g.settings().Shake && !*b {
		g.sys.trauma = 0
	}
	g.saveSettings()
}

// saveSettings, ayarları ilerlemeyle aynı dosyaya yazar.
func (g *Game) saveSettings() {
	if g.saveProgress == nil {
		return
	}
	if err := g.saveProgress(g.progress); err != nil {
		g.showMessage(T("Ayarlar kaydedilemedi!"))
	}
}

// towerShotSound, her kule türünün atış sesi. Totem ve kışla ateş etmez;
// dizide yer alırlar ama çalınmazlar.
var towerShotSound = [towerKindCount]sound.ID{
	TowerArrow:    sound.ShotArrow,
	TowerCannon:   sound.ShotCannon,
	TowerTesla:    sound.ShotTesla,
	TowerMage:     sound.ShotMage,
	TowerMissile:  sound.ShotMissile,
	TowerShock:    sound.ShotShock,
	TowerPoison:   sound.ShotPoison,
	TowerBallista: sound.ShotBallista,
	TowerIce:      sound.ShotIce,
	TowerSniper:   sound.ShotSniper,
	TowerBomber:   sound.ShotBomber,
}

// effectFeedback, yeni doğan bir efektin sesi ve sarsıntısı. Efektler
// zaten "bir şey oldu" anlarını işaretlediği için sesleri buradan çalmak,
// olayların ortaya çıktığı her yere ses kodu serpiştirmekten daha derli
// toplu.
func (g *Game) effectFeedback(fx *Effect) {
	switch fx.Style {
	case effectImpact:
		// Sadece patlayıcı mermiler gümler; ok ve büyü isabetinin sesi
		// atış sesinin içinde.
		if fx.Radius > 0 && (fx.Kind == TowerCannon || fx.Kind == TowerMissile || fx.Kind == TowerBomber) {
			g.play(sound.Explosion)
			g.shake(0.12)
		}
	case effectHeal:
		g.play(sound.Heal)
	case effectPoof:
		g.play(sound.BuildDone)
	case effectCollapse:
		g.play(sound.Sell)
	case effectFloatText:
		g.play(sound.Coins)
	}
}
