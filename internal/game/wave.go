package game

// WaveSpec, bir dalganın zorluğunu tarif eder. Oyunun tüm zorluk
// eğrisi tek bir fonksiyonda (waveSpec) toplanır, böylece dengeyi
// ayarlamak için başka dosyalara dokunmak gerekmez.
type WaveSpec struct {
	Count      int     // dalgada çıkacak düşman sayısı
	EnemyHP    float64 // her düşmanın canı
	EnemySpeed float64 // piksel / tick
	Reward     int     // düşman başına altın
	ClearBonus int     // dalga bitince verilen altın
}

// waveSpec, n. dalganın (1'den başlar) değerlerini döndürür.
func waveSpec(n int) WaveSpec {
	return WaveSpec{
		Count:      6 + n*2,
		EnemyHP:    30 + float64(n-1)*12,
		EnemySpeed: 0.7 + float64(n)*0.04,
		Reward:     5 + n,
		ClearBonus: 20 + n*5,
	}
}
