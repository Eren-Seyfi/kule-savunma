package game

// Izgara. Görsel paketi 64 piksellik karolarla çizildiği için TileSize 64.
// Oyun her zaman bu iç çözünürlükte çizilip pencere boyutuna ölçeklenir.
const (
	TileSize = 64
	GridW    = 20
	GridH    = 11

	hudTop       = GridH * TileSize // haritanın bittiği yer; altı bilgi paneli
	hudHeight    = 2 * TileSize
	ScreenWidth  = GridW * TileSize
	ScreenHeight = hudTop + hudHeight
)

// TPS: saniyedeki güncelleme sayısı. Tüm süreler "tick" cinsindendir,
// bu yüzden saniyeleri her zaman TPS üzerinden yazıyoruz.
const TPS = 60

// tilesPerSec, "saniyede X karo" hızını piksel/tick'e çevirir:
// hız = 2 * tilesPerSec → saniyede 2 karo. Böylece TileSize değişse
// de oyunun dengesi değişmez.
const tilesPerSec = float64(TileSize) / TPS

// Zamanlamalar (tick).
const (
	spawnInterval   = TPS * 3 / 4         // dalgada iki düşman arası: 0.75 sn
	messageDuration = TPS * 2             // ekrandaki bildirim: 2 sn
	impactDuration  = TPS / 3             // çarpma/patlama animasyonu: 0.33 sn
	poofTicks       = 5 * animFrameTicks  // inşaat bitince kalkan toz (5 kare)
	collapseTicks   = 13 * animFrameTicks // satılan kulenin yıkılışı (13 kare)
	boltTicks       = TPS / 5             // yıldırımın ekranda kalma süresi
	pulseTicks      = TPS * 2 / 3         // şok dalgasının yayılma süresi
	healFxTicks     = TPS / 2             // iyileştirme halkasının süresi
	floatTextTicks  = TPS * 3 / 2         // yükselen "+N" yazısının süresi
	deathDuration   = TPS * 2 / 3         // ölen düşmanın yerde kalma süresi
	fireAnimTicks   = TPS / 2             // kulenin atış animasyonu: 0.5 sn
)

// Ekonomi.
const (
	startMoney = 150
	startLives = 20

	// sellRefund: kule satılınca, ona harcanan toplam altının geri dönen payı.
	sellRefund = 0.7

	// towerLifeTicks: kulenin canı, dalga süresi cinsinden. Kule sadece
	// dalga sürerken yıpranır; yaklaşık 6 dalga dayanır. Yükseltme kuleyi
	// yeniler, onarım da altınla canı doldurur.
	towerLifeTicks = 300 * TPS
	// repairRate: canı sıfırdan doldurmak, kuleye harcanan altının bu
	// kadarına mal olur (yarı can yarı bedel...).
	repairRate = 0.5
)

// weaponOffsetY: kule kaidesi karonun bir üstüne taşan uzun bir çizim;
// silah, kaidenin tepesindeki yuvarlak platformda durur. Bu değer
// silahın karo merkezine göre dikey kaymasıdır (piksel), I. seviye için.
const weaponOffsetY = -40

// weaponLiftPerLevel: paketteki kaideler her seviyede tepeden 9 piksel
// uzar ve silahın oturduğu yuva da onunla yukarı çıkar (ör. şimşeğin
// kristal yuvası). Silah her seviyede bu kadar yukarı kaldırılır.
const weaponLiftPerLevel = 9

// flyHeight: uçan düşmanların yerden yüksekliği (piksel). Mantıkta
// konum yerdeki gölgedir; çizim ve nişan bu kadar yukarı kayar.
const flyHeight = 24

// workTicks[i]: kuleyi i. seviyeye getirmenin süresi (0 = kurulum).
// Bu sürede kule ateş etmez; yükseltmeyi ne zaman yapacağın bir karardır.
var workTicks = [maxLevel]int{TPS * 2, TPS * 3, TPS * 4}
