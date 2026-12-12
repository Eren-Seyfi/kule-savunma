package game

// Theme, bir haritanın görünüşü: hangi süslemeden ne kadar olacağı ve
// çimenin rengi. Olasılıklar karo başınadır ve yola komşu olmayan
// karolar için geçerlidir (Tuft hariç: ot her yerde çıkabilir).
type Theme struct {
	Tree, Autumn, Rock, Tuft float64
	Ground                   [3]float32 // çim dokusunun R, G, B çarpanı (1 = olduğu gibi)
	// Saturation, çimin doygunluk çarpanı (0 = değiştirme). Çarpan tek
	// başına yeşili beyaza ya da kızıla çeviremez; önce rengi soldurmak gerekir.
	Saturation float64
}

// MapDef, oynanabilir bir harita (bölüm). Yeni bir harita eklemek için
// maps listesine bir öğe eklemen yeterli; geri kalan her şey (seçim
// ekranı, önizleme, zafer koşulu) bu tanımdan üretilir.
type MapDef struct {
	ID    string // kayıt dosyasındaki kalıcı kimlik: sonradan DEĞİŞTİRME
	Name  string
	Desc  string   // seçim ekranında görünen tek satır
	Path  [][2]int // köşe noktaları; ilki ve sonuncusu harita dışında olmalı
	Seed  uint64   // süslemelerin yerleşimi
	Theme Theme

	Waves      int     // bu kadar dalga atlatılınca bölüm kazanılır
	StartMoney int     // başlangıç altını
	StartLives int     // başlangıç canı (0 = startLives)
	HPScale    float64 // düşman canı çarpanı (zorluk)

	// Boss, son dalgada tek başına gelen bölüm sonu bossu. Bölüm sonu
	// bossu olmayan bir tür (sıfır değer gibi) "boss yok" demektir.
	Boss EnemyKind
}

// FinalBoss, haritanın bölüm sonu bossu (yoksa false).
func (m MapDef) FinalBoss() (EnemyKind, bool) {
	return m.Boss, m.Boss.Spec().Chapter
}

// testMapIndex, test haritasının mapIndex değeri. Test haritası maps
// listesinde değildir: seçim kartlarında, kilit sırasında ve kayıtta
// yer almaz; sadece test modunda açılır.
const testMapIndex = -1

// Test haritasında kuleler sıralar hâlinde durur: her seviye bir sıra,
// her tür bir sütun. Her sıranın hemen altından yol geçer, böylece en
// kısa menzilli kule de yola yetişir; kaidelerin yukarı taşan kısmı da
// yola değil çimene denk gelir.
var (
	testTowerRows = [maxLevel]int{2, 5, 8} // I, II, III
	testMap       = MapDef{
		ID:   "test",
		Name: "Test Haritası",
		Desc: "Bütün kuleler, bütün seviyeler.",
		Path: [][2]int{
			{-1, 3}, {18, 3}, {18, 6}, {1, 6}, {1, 9}, {20, 9},
		},
		Seed:  1,
		Theme: Theme{Tuft: 0.12, Ground: [3]float32{1, 1, 1}}, // ağaç/kaya yok: her yer boş
		Waves: 30, StartMoney: 1000, StartLives: 999, HPScale: 1,
	}
)

// testTowerTile, test haritasında k türünün level seviyesindeki kulesinin karosu.
func testTowerTile(k TowerKind, level int) (tx, ty int) {
	// 12 tür 4'erli gruplar hâlinde: gruplar arasında bir boş karo.
	return 2 + int(k) + int(k)/4, testTowerRows[level]
}

// mapAt, i. haritanın tanımı (testMapIndex ise test haritası).
func mapAt(i int) MapDef {
	if i == testMapIndex {
		return testMap
	}
	return maps[i]
}

var (
	themeMeadow = Theme{Tree: 0.14, Autumn: 0.06, Rock: 0.05, Tuft: 0.15, Ground: [3]float32{1, 1, 1}}
	themeValley = Theme{Tree: 0.22, Autumn: 0.02, Rock: 0.04, Tuft: 0.20, Ground: [3]float32{0.86, 1, 0.88}}
	themeAutumn = Theme{Tree: 0.04, Autumn: 0.20, Rock: 0.04, Tuft: 0.10, Ground: [3]float32{1.3, 0.95, 0.5}}
	themeRocky  = Theme{Tree: 0.02, Autumn: 0.03, Rock: 0.22, Tuft: 0.08, Ground: [3]float32{1.2, 1.02, 0.72}}
	themeFrost  = Theme{Tree: 0.12, Autumn: 0, Rock: 0.08, Tuft: 0.04, Ground: [3]float32{1.45, 1.5, 1.65}, Saturation: 0.12}
	themeLava   = Theme{Tree: 0, Autumn: 0.03, Rock: 0.26, Tuft: 0.03, Ground: [3]float32{1.05, 0.55, 0.42}, Saturation: 0.55}
)

// maps, oyundaki haritalar; seçim ekranında bu sırayla görünür
// (kolaydan zora). Bir harita, kendinden öncekini kazanınca açılır.
//
// Yol kuralları (TestMapPathsAreValid denetler):
//   - Her parça yatay ya da dikey olmalı.
//   - Ardışık köşeler en az 2 karo uzakta olmalı (köşe yayı sığsın).
//   - Yolun paralel kolları arasında en az bir karo çim kalmalı.
//   - Yol harita dışından girip harita dışına çıkmalı.
var maps = []MapDef{
	{
		ID:   "cayir",
		Name: "Yeşil Çayır",
		Desc: "Açık arazi, rahat bir başlangıç.",
		Path: [][2]int{
			{-1, 2}, {4, 2}, {4, 7}, {9, 7}, {9, 2}, {14, 2}, {14, 8}, {20, 8},
		},
		Seed: 7, Theme: themeMeadow,
		Waves: 10, StartMoney: 150, HPScale: 1, Boss: EnemyBossLeaf,
	},
	{
		ID:   "vadi",
		Name: "Yılan Vadisi",
		Desc: "Uzun, kıvrımlı yol; bol vakit.",
		Path: [][2]int{
			{-1, 1}, {17, 1}, {17, 4}, {2, 4}, {2, 7}, {17, 7}, {17, 9}, {20, 9},
		},
		Seed: 21, Theme: themeValley,
		Waves: 12, StartMoney: 140, HPScale: 1.35, Boss: EnemyBossSting,
	},
	{
		ID:   "sonbahar",
		Name: "Sonbahar Ormanı",
		Desc: "Kuzeyden gelir, çabuk kaçar.",
		Path: [][2]int{
			{3, -1}, {3, 5}, {8, 5}, {8, 2}, {13, 2}, {13, 8}, {17, 8}, {17, 11},
		},
		Seed: 3, Theme: themeAutumn,
		Waves: 12, StartMoney: 180, HPScale: 1.25, Boss: EnemyBossWasp,
	},
	{
		ID:   "gecit",
		Name: "Kayalık Geçit",
		Desc: "Az kule yeri, sert düşmanlar.",
		Path: [][2]int{
			{-1, 8}, {5, 8}, {5, 2}, {10, 2}, {10, 8}, {15, 8}, {15, 3}, {20, 3},
		},
		Seed: 11, Theme: themeRocky,
		Waves: 15, StartMoney: 200, HPScale: 1.5, Boss: EnemyBossGranite,
	},
	{
		ID:   "buzul",
		Name: "Buzul Tepeleri",
		Desc: "Uzun iniş, dayanıklı düşmanlar.",
		Path: [][2]int{
			{2, -1}, {2, 8}, {6, 8}, {6, 2}, {10, 2}, {10, 8}, {14, 8}, {14, 2}, {17, 2}, {17, 11},
		},
		Seed: 5, Theme: themeFrost,
		Waves: 18, StartMoney: 220, HPScale: 1.75, Boss: EnemyBossFrost,
	},
	{
		ID:   "volkan",
		Name: "Volkan Ağzı",
		Desc: "Kısa yol, dar alan, güçlü düşman.",
		Path: [][2]int{
			{-1, 5}, {4, 5}, {4, 1}, {9, 1}, {9, 9}, {14, 9}, {14, 5}, {20, 5},
		},
		Seed: 13, Theme: themeLava,
		Waves: 20, StartMoney: 260, HPScale: 2.1, Boss: EnemyBossMagma,
	},
}

// Difficulty, haritanın zorluk etiketi (seçim ekranı için).
func (m MapDef) Difficulty() string {
	switch {
	case m.HPScale < 1.2:
		return "Kolay"
	case m.HPScale < 1.4:
		return "Orta"
	case m.HPScale < 2:
		return "Zor"
	default:
		return "Çok Zor"
	}
}

// Level, haritanın yolunu kurar ve temaya göre süsler.
func (m MapDef) Level() *Level {
	l := NewLevel(m.Path)
	l.Decorate(m.Seed, m.Theme)
	return l
}
