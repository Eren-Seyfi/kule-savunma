package game

import "fmt"

// Theme, bir haritanın görünüşü: hangi süslemeden ne kadar olacağı ve
// çimenin rengi. Olasılıklar karo başınadır ve yola komşu olmayan
// karolar için geçerlidir (Tuft hariç: ot her yerde çıkabilir).
type Theme struct {
	Tree, Autumn, Rock, Tuft float64
	Ground                   [3]float32 // çim dokusunun R, G, B çarpanı (1 = olduğu gibi)
	// Saturation, çimin doygunluk çarpanı (0 = değiştirme). Çarpan tek
	// başına yeşili beyaza ya da kızıla çeviremez; önce rengi soldurmak gerekir.
	Saturation float64

	Snow    bool // karlı tema: sandıklar karlı çizilir
	Dungeon bool // zindan: duvar örgüsü zemin ve döşeme yol; ağaç ve kaya
	// yerine kasa ve fıçı, sonbahar ağacı yerine mangal, ot yerine altın
	// yığını ya da meşale (bkz. dungeon.go)

	Climate climate // dalgaların gelebileceği havalar (bkz. weather.go)
}

// MapDef, oynanabilir bir harita (bölüm). Yeni bir harita eklemek için
// maps listesine bir öğe eklemen yeterli; geri kalan her şey (seçim
// ekranı, önizleme, zafer koşulu) bu tanımdan üretilir.
//
// Haritanın yolu ve süsleri tohumdan (Seed) üretilir: aynı tohum her
// zaman aynı haritayı verir. Bu yüzden bir haritanın Seed'i de ID'si
// gibi sonradan DEĞİŞTİRİLMEMELİ (oyuncunun kazandığı harita değişir).
type MapDef struct {
	ID    string // kayıt dosyasındaki kalıcı kimlik: sonradan DEĞİŞTİRME
	Name  string
	Desc  string   // seçim ekranında görünen tek satır
	Seed  uint64   // yolun ve süslerin tohumu
	Path  [][2]int // elle verilen yol (test haritası); boşsa Seed'den üretilir
	Theme Theme

	// Entries ve Exits, giriş ve çıkış sayısı (0 ya da 1 = bir tane, 2 =
	// ana yola bağlı bir kol daha). Kol için yer bulunamayan haritada kol
	// olmaz; gerçek sayıları GateCounts verir.
	Entries, Exits int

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

// seedMapIndex, seed haritalarının mapIndex değeri. Hangi seed'in
// oynandığı Game.def'te (ve seçim ekranında session.seedPick'te) durur.
const seedMapIndex = -2

// Corners, haritanın ana yolunun köşe noktaları; ilki ve sonuncusu harita dışında.
func (m MapDef) Corners() [][2]int { return m.Routes()[0] }

// Routes, haritanın bütün rotaları (köşe listeleri); ilki ana yoldur.
func (m MapDef) Routes() [][][2]int {
	if m.Path != nil {
		return [][][2]int{m.Path}
	}
	return GenerateRoutes(m.Seed, m.Entries > 1, m.Exits > 1)
}

// GateCounts, haritanın gerçek giriş ve çıkış sayısı.
func (m MapDef) GateCounts() (entries, exits int) {
	in, out := map[[2]int]bool{}, map[[2]int]bool{}
	for _, r := range m.Routes() {
		in[r[0]], out[r[len(r)-1]] = true, true
	}
	return len(in), len(out)
}

var (
	themeMeadow = Theme{Tree: 0.14, Autumn: 0.06, Rock: 0.05, Tuft: 0.15, Ground: [3]float32{1, 1, 1},
		Climate: climate{weatherClear, weatherClear, weatherRain, weatherWind}}
	themeValley = Theme{Tree: 0.22, Autumn: 0.02, Rock: 0.04, Tuft: 0.20, Ground: [3]float32{0.86, 1, 0.88},
		Climate: climate{weatherClear, weatherRain, weatherWind, weatherFog}}
	themeAutumn = Theme{Tree: 0.04, Autumn: 0.20, Rock: 0.04, Tuft: 0.10, Ground: [3]float32{1.3, 0.95, 0.5},
		Climate: climate{weatherClear, weatherRain, weatherFog, weatherWind}}
	themeRocky = Theme{Tree: 0.02, Autumn: 0.03, Rock: 0.22, Tuft: 0.08, Ground: [3]float32{1.2, 1.02, 0.72},
		Climate: climate{weatherClear, weatherWind, weatherFog, weatherHeat}}
	themeFrost = Theme{Tree: 0.12, Autumn: 0, Rock: 0.08, Tuft: 0.04, Ground: [3]float32{1.45, 1.5, 1.65}, Saturation: 0.12, Snow: true,
		Climate: climate{weatherClear, weatherSnow, weatherSnow, weatherFog}}
	themeLava = Theme{Tree: 0, Autumn: 0.03, Rock: 0.26, Tuft: 0.03, Ground: [3]float32{1.05, 0.55, 0.42}, Saturation: 0.55,
		Climate: climate{weatherClear, weatherHeat, weatherHeat, weatherWind}}
	themeDungeon = Theme{Tree: 0.10, Autumn: 0.05, Rock: 0.06, Tuft: 0.08, Ground: [3]float32{1, 1, 1}, Dungeon: true,
		Climate: climate{weatherClear, weatherFog, weatherFog, weatherClear}}
)

// maps, oyundaki bölümler; seçim ekranında bu sırayla görünür
// (kolaydan zora). Bir bölüm, kendinden öncekini kazanınca açılır.
// Tohumlar, yolu açıklamaya uyanlar arasından seçildi (Yılan Vadisi'nin
// yolu en uzun ve en kıvrımlısı, Volkan Ağzı'nınki kısa...).
//
// Yol kuralları (TestMapPathsAreValid denetler, GeneratePath uyar):
//   - Her parça yatay ya da dikey olmalı.
//   - Ardışık köşeler en az 2 karo uzakta olmalı (köşe yayı sığsın).
//   - Yolun paralel kolları arasında en az bir karo çim kalmalı.
//   - Yol harita dışından girip harita dışına çıkmalı.
var maps = []MapDef{
	{
		ID:   "cayir",
		Name: "Yeşil Çayır",
		Desc: "Açık arazi, rahat bir başlangıç.",
		Seed: 20, Theme: themeMeadow,
		Waves: 10, StartMoney: 150, HPScale: 1, Boss: EnemyBossLeaf,
	},
	{
		ID:   "vadi",
		Name: "Yılan Vadisi",
		Desc: "Uzun, kıvrımlı yol; bol vakit.",
		Seed: 19, Theme: themeValley,
		Waves: 12, StartMoney: 140, HPScale: 1.35, Boss: EnemyBossSting,
	},
	{
		ID:   "sonbahar",
		Name: "Sonbahar Ormanı",
		Desc: "Kuzeyden gelir, çabuk kaçar.",
		Seed: 13, Theme: themeAutumn,
		Waves: 12, StartMoney: 180, HPScale: 1.25, Boss: EnemyBossWasp,
	},
	{
		ID:   "gecit",
		Name: "Kayalık Geçit",
		Desc: "Az kule yeri, sert düşmanlar.",
		Seed: 25, Theme: themeRocky,
		Waves: 15, StartMoney: 200, HPScale: 1.5, Boss: EnemyBossGranite,
		Exits: 2,
	},
	{
		ID:   "buzul",
		Name: "Buzul Tepeleri",
		Desc: "Uzun iniş, dayanıklı düşmanlar.",
		Seed: 3, Theme: themeFrost,
		Waves: 18, StartMoney: 220, HPScale: 1.75, Boss: EnemyBossFrost,
		Entries: 2, Exits: 2,
	},
	{
		ID:   "volkan",
		Name: "Volkan Ağzı",
		Desc: "Kısa yol, dar alan, güçlü düşman.",
		Seed: 16, Theme: themeLava,
		Waves: 20, StartMoney: 260, HPScale: 2.1, Boss: EnemyBossMagma,
		Entries: 2, // kısa yolda ek çıkış koluna yer yok
	},
	{
		ID:   "zindan",
		Name: "Karanlık Zindan",
		Desc: "Dar koridorlar, ölümsüz efendi.",
		Seed: 7, Theme: themeDungeon,
		Waves: 22, StartMoney: 280, HPScale: 2.4, Boss: EnemyBossDungeon,
		Entries: 2, Exits: 2,
	},
}

// Difficulty, haritanın zorluk etiketi (seçim ekranı için).
func (m MapDef) Difficulty() string {
	switch {
	case m.HPScale < 1.2:
		return T("Kolay")
	case m.HPScale < 1.4:
		return T("Orta")
	case m.HPScale < 2:
		return T("Zor")
	default:
		return T("Çok Zor")
	}
}

// Level, haritanın yolunu kurar ve temaya göre süsler.
func (m MapDef) Level() *Level {
	l := NewLevel(m.Routes()...)
	l.Decorate(m.Seed, m.Theme)
	return l
}

// biome, seed haritalarının görünüş ailesi: tema, bölüm sonu bossu ve ad.
// Bölümlerdeki eşleşmenin aynısı (çayırın bossu Yaprak Ana...).
type biome struct {
	name  string
	theme Theme
	boss  EnemyKind
}

var biomes = []biome{
	{"Çayır", themeMeadow, EnemyBossLeaf},
	{"Vadi", themeValley, EnemyBossSting},
	{"Orman", themeAutumn, EnemyBossWasp},
	{"Geçit", themeRocky, EnemyBossGranite},
	{"Buzul", themeFrost, EnemyBossFrost},
	{"Volkan", themeLava, EnemyBossMagma},
}

// dungeonBiome, seed haritalarının yedide birinde çıkan zindan. Ayrı
// tutulur: biomes'a eklenseydi eski seed'lerin teması değişirdi.
var dungeonBiome = biome{"Zindan", themeDungeon, EnemyBossDungeon}

// seedTier, seed haritalarının zorluk kademeleri (bölümlerdekine yakın).
type seedTier struct {
	waves, money int
	hp           float64
}

var seedTiers = []seedTier{
	{10, 150, 1},    // Kolay
	{12, 170, 1.3},  // Orta
	{15, 200, 1.6},  // Zor
	{20, 260, 2.05}, // Çok Zor
}

// seedMap, tohumdan bir harita tanımı üretir: yol ve süsler tohumun
// kendisinden, tema ve zorluk tohumun karışmış hâlinden gelir. Ardışık
// tohumlar (5, 6, 7...) böylece birbirine benzemez.
func seedMap(seed uint64) MapDef {
	h := mix(seed)
	b := biomes[h%uint64(len(biomes))]
	if mix(seed^0xd1b54a32d192ed03)%7 == 0 {
		b = dungeonBiome
	}
	t := seedTiers[h/uint64(len(biomes))%uint64(len(seedTiers))]
	// Giriş/çıkış sayısı için ayrı bir karışım: tema ve zorlukla ilişkisiz.
	g := mix(seed ^ 0x6a09e667f3bcc909)
	entries, exits := 1, 1
	if g%10 < 4 {
		entries = 2
	}
	if g/10%10 < 3 {
		exits = 2
	}
	return MapDef{
		Entries:    entries,
		Exits:      exits,
		ID:         fmt.Sprintf("seed-%d", seed),
		Name:       fmt.Sprintf("%s #%d", b.name, seed),
		Desc:       fmt.Sprintf(T("Seed %d"), seed),
		Seed:       seed,
		Theme:      b.theme,
		Waves:      t.waves,
		StartMoney: t.money,
		HPScale:    t.hp,
		Boss:       b.boss,
	}
}

// mix, SplitMix64'ün karıştırma adımı: yakın sayıları birbirinden çok
// farklı sayılara çevirir.
func mix(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}
