package game

import "math"

// WaveSpec, bir dalganın zorluğunu tarif eder. Oyunun tüm zorluk
// eğrisi tek bir fonksiyonda (waveSpec) toplanır, böylece dengeyi
// ayarlamak için başka dosyalara dokunmak gerekmez.
type WaveSpec struct {
	Kind       EnemyKind // dalgadaki düşmanların türü
	Count      int       // dalgada çıkacak düşman sayısı
	EnemyHP    float64   // her düşmanın canı
	EnemySpeed float64   // piksel / tick (tilesPerSec ile yaz)
	Reward     int       // düşman başına altın
	ClearBonus int       // dalga bitince verilen altın
}

// waveOrder, dalgaların hangi türle geleceği; liste bitince başa döner.
// Yer ve hava karışık: oyuncu iki kule türüne de ihtiyaç duysun.
// Her bossEvery. dalga, sıradaki tür yerine boss dalgasıdır.
var waveOrder = []EnemyKind{
	EnemyLeafbug, EnemyScorpion, EnemyVoidButterfly, EnemySlime, EnemyFirebug,
	EnemyRunner, EnemyFirewasp, EnemyOrc, EnemyLeaper, EnemyArmored, EnemyLocust,
	EnemyDemon, EnemyEnraged, EnemyHealer, EnemyHexer, EnemyClampbeetle, EnemyBloodMonster,
	EnemyShielded, EnemySplitter, EnemySiege, EnemyPhantom, EnemySwarm, EnemyBlazing, EnemyMagmaCrab,
}

// flyingHPScale: uçanlara sadece okçu hasar verebildiği için canları
// daha düşük tutulur.
const flyingHPScale = 0.6

// waveSpec, n. dalganın (1'den başlar) değerlerini döndürür.
// Önce dalganın temel değerleri hesaplanır, sonra türün çarpanları uygulanır.
func waveSpec(n int) WaveSpec {
	// Boss dalgaları sırayı tüketmez: n'den önceki boss dalgaları sayılıp
	// çıkarılır, böylece sıradaki tür bir sonraki dalgaya kalır.
	kind := waveOrder[(n-1-(n-1)/bossEvery)%len(waveOrder)]
	if n%bossEvery == 0 {
		kind = EnemyBoss
	}
	w := waveSpecOf(n, kind)
	if kind == EnemyBoss {
		w.Count = n / bossEvery // 5. dalgada 1, 10.'da 2 boss...
	}
	return w
}

// bossWaveSpec, bölüm sonu dalgası: n. dalganın gücünde tek bir boss.
// Canı türün çarpanından gelir (dalga canının 30-38 katı).
func bossWaveSpec(n int, boss EnemyKind) WaveSpec {
	w := waveSpecOf(n, boss)
	w.Count = 1
	return w
}

// waveSpecOf, n. dalganın değerlerini verilen tür için hesaplar (test
// haritasında istenen düşmanı istenen dalga gücünde göndermek için de).
func waveSpecOf(n int, kind EnemyKind) WaveSpec {
	s := kind.Spec()
	w := WaveSpec{
		Kind:       kind,
		Count:      max(1, int(math.Round(float64(6+n*2)*or1(s.Count)))),
		EnemyHP:    (30 + float64(n-1)*12) * or1(s.HP),
		EnemySpeed: (1.3 + 0.075*float64(n)) * tilesPerSec * or1(s.Speed),
		Reward:     max(1, int(math.Round(float64(5+n)*or1(s.Reward)))),
		ClearBonus: 20 + n*5,
	}
	if s.Flying {
		w.EnemyHP *= flyingHPScale
	}
	return w
}

// Duration, hiç düşman ölmezse dalganın süreceği süre (saniye):
// son düşmanın çıkış anı + yolun tamamını yürüme süresi. Kuleler
// düşmanları öldürdükçe dalga daha erken biter; bu bir üst sınırdır.
func (w WaveSpec) Duration(pathLength float64) float64 {
	spawn := float64((w.Count-1)*spawnInterval) / TPS
	walk := pathLength / w.EnemySpeed / TPS
	return math.Ceil(spawn + walk)
}
