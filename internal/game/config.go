package game

// Ekran ve ızgara. Oyun her zaman bu iç çözünürlükte çizilip
// pencere boyutuna ölçeklenir.
const (
	ScreenWidth  = 640
	ScreenHeight = 384

	TileSize = 32
	GridW    = 20
	GridH    = 11

	hudTop = GridH * TileSize // altta kalan şerit bilgi çubuğu (HUD)
)

// TPS: saniyedeki güncelleme sayısı. Tüm süreler "tick" cinsindendir,
// bu yüzden saniyeleri her zaman TPS üzerinden yazıyoruz.
const TPS = 60

// Zamanlamalar (tick).
const (
	spawnInterval     = TPS * 3 / 4 // dalgada iki düşman arası: 0.75 sn
	messageDuration   = TPS * 2     // ekrandaki bildirim: 2 sn
	explosionDuration = TPS / 4     // patlama halkası: 0.25 sn
)

// Başlangıç ekonomisi.
const (
	startMoney = 150
	startLives = 20
)

// Görsel ölçüler.
const (
	muzzleOffset = 12 // merminin kule merkezinden çıktığı mesafe
	debugCharW   = 6  // ebitenutil.DebugPrint karakter genişliği
)
