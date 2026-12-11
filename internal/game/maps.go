package game

// Theme, bir haritanın görünüşü: hangi süslemeden ne kadar olacağı ve
// çimenin rengi. Olasılıklar karo başınadır ve yola komşu olmayan
// karolar için geçerlidir (Tuft hariç: ot her yerde çıkabilir).
type Theme struct {
	Tree, Autumn, Rock, Tuft float64
	Ground                   [3]float32 // çim dokusunun R, G, B çarpanı (1 = olduğu gibi)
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
	HPScale    float64 // düşman canı çarpanı (zorluk)
}

var (
	themeMeadow = Theme{Tree: 0.14, Autumn: 0.06, Rock: 0.05, Tuft: 0.15, Ground: [3]float32{1, 1, 1}}
	themeValley = Theme{Tree: 0.22, Autumn: 0.02, Rock: 0.04, Tuft: 0.20, Ground: [3]float32{0.86, 1, 0.88}}
	themeAutumn = Theme{Tree: 0.04, Autumn: 0.20, Rock: 0.04, Tuft: 0.10, Ground: [3]float32{1.3, 0.95, 0.5}}
	themeRocky  = Theme{Tree: 0.02, Autumn: 0.03, Rock: 0.22, Tuft: 0.08, Ground: [3]float32{1.2, 1.02, 0.72}}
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
		Waves: 10, StartMoney: 150, HPScale: 1,
	},
	{
		ID:   "vadi",
		Name: "Yılan Vadisi",
		Desc: "Uzun, kıvrımlı yol; bol vakit.",
		Path: [][2]int{
			{-1, 1}, {17, 1}, {17, 4}, {2, 4}, {2, 7}, {17, 7}, {17, 9}, {20, 9},
		},
		Seed: 21, Theme: themeValley,
		Waves: 12, StartMoney: 140, HPScale: 1.35,
	},
	{
		ID:   "sonbahar",
		Name: "Sonbahar Ormanı",
		Desc: "Kuzeyden gelir, çabuk kaçar.",
		Path: [][2]int{
			{3, -1}, {3, 5}, {8, 5}, {8, 2}, {13, 2}, {13, 8}, {17, 8}, {17, 11},
		},
		Seed: 3, Theme: themeAutumn,
		Waves: 12, StartMoney: 180, HPScale: 1.25,
	},
	{
		ID:   "gecit",
		Name: "Kayalık Geçit",
		Desc: "Az kule yeri, sert düşmanlar.",
		Path: [][2]int{
			{-1, 8}, {5, 8}, {5, 2}, {10, 2}, {10, 8}, {15, 8}, {15, 3}, {20, 3},
		},
		Seed: 11, Theme: themeRocky,
		Waves: 15, StartMoney: 200, HPScale: 1.5,
	},
}

// Difficulty, haritanın zorluk etiketi (seçim ekranı için).
func (m MapDef) Difficulty() string {
	switch {
	case m.HPScale < 1.2:
		return "Kolay"
	case m.HPScale < 1.4:
		return "Orta"
	default:
		return "Zor"
	}
}

// Level, haritanın yolunu kurar ve temaya göre süsler.
func (m MapDef) Level() *Level {
	l := NewLevel(m.Path)
	l.Decorate(m.Seed, m.Theme)
	return l
}
