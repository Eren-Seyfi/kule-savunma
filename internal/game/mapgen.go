package game

import "math/rand/v2"

// Yol üretimi: bir tohumdan (seed) her seferinde aynı yolu çıkaran
// rastgele yürüyüş. Yol parça parça kurulur: her parça düz gider, sonra
// sağa ya da sola döner. Kurallara uymayan bir deneme çöpe atılır ve
// aynı sayı üretecinden yenisi denenir; üreteç tohumdan başladığı için
// kaçıncı denemede başarılı olunduğu da her seferinde aynıdır.
//
// Kurallar maps.go'dakilerle aynıdır (TestMapPathsAreValid denetler):
// parçalar yatay/dikey ve en az 2 karo, paralel kollar arasında en az bir
// karo çim, yol harita dışından girip harita dışına çıkar.
const (
	pathMinTiles = 42 // harita içindeki yol karosu sayısı: kısa yol çok zor
	pathMaxTiles = 70 // uzun yol çok kolay ve kuleye yer bırakmaz
	pathMinTurns = 4
	pathMaxTurns = 11
	pathTries    = 5000
)

// fallbackPath, bütün denemeler boşa çıkarsa kullanılan yol. Pratikte hiç
// gerekmez (TestGeneratedPathsAreValid binlerce tohumu dener), ama
// üreticinin her koşulda geçerli bir yol döndürdüğünü garanti eder.
var fallbackPath = [][2]int{
	{-1, 2}, {4, 2}, {4, 7}, {9, 7}, {9, 2}, {14, 2}, {14, 8}, {20, 8},
}

// GeneratePath, tohumdan bir yol (köşe listesi) üretir.
func GeneratePath(seed uint64) [][2]int {
	rng := rand.New(rand.NewPCG(seed, seed^0x2545f4914f6cdd1d))
	for range pathTries {
		if p := tryPath(rng); p != nil {
			return p
		}
	}
	return fallbackPath
}

// tryPath, tek bir yol denemesi; kurallara uymazsa nil.
func tryPath(rng *rand.Rand) [][2]int {
	// Giriş: çoğunlukla soldan, bazen üstten. Alttan girilmez: düşmanlar
	// alt panelin altından çıkıyormuş gibi görünürdü.
	var start, dir [2]int
	if rng.IntN(5) < 3 {
		start, dir = [2]int{-1, 1 + rng.IntN(GridH-2)}, [2]int{1, 0}
	} else {
		start, dir = [2]int{1 + rng.IntN(GridW-2), -1}, [2]int{0, 1}
	}
	entry := dir

	corners := [][2]int{start}
	tiles := [][2]int{start} // yolun karoları sırayla (dışarıdaki giriş dahil)
	target := pathMinTiles + rng.IntN(pathMaxTiles-pathMinTiles+1)

	for cur := start; len(corners) <= pathMaxTurns+1; {
		// Bu yönde harita dışına kadar düz git; kurallara uyan kısmı bul.
		var run [][2]int
		ok := 0 // run'ın baştan kaç karosu kurallara uyuyor
		for c := add(cur, dir); ; c = add(c, dir) {
			run = append(run, c)
			if ok == len(run)-1 && fits(tiles, c, len(tiles)+len(run)-1) {
				ok++
			}
			if !inBounds(c[0], c[1]) {
				break
			}
		}
		inside := len(tiles) - 1 // giriş karosu dışarıda

		// Çıkış: yol sonuna kadar uygunsa, girişle aynı kenardan
		// çıkmıyorsa ve uzunluk/dönüş sayısı yerindeyse.
		total := inside + len(run) - 1
		canExit := ok == len(run) && dir != neg(entry) &&
			total >= pathMinTiles && total <= pathMaxTiles && len(corners)-1 >= pathMinTurns

		// Dönüş noktaları: en az 2 karo ileride, kenara değmeyen karolar.
		var stops []int
		for l := 2; l <= ok; l++ {
			c := run[l-1]
			if c[0] >= 1 && c[0] <= GridW-2 && c[1] >= 1 && c[1] <= GridH-2 {
				stops = append(stops, l)
			}
		}

		if canExit && (inside >= target || len(stops) == 0) {
			return append(corners, run[len(run)-1])
		}
		if len(stops) == 0 || inside > pathMaxTiles {
			return nil
		}
		l := stops[rng.IntN(len(stops))]
		tiles = append(tiles, run[:l]...)
		cur = run[l-1]
		corners = append(corners, cur)
		// Sağa ya da sola dön.
		dir = [2]int{dir[1], dir[0]}
		if rng.IntN(2) == 0 {
			dir = neg(dir)
		}
	}
	return nil
}

// fits, yolun idx. karosu c olabilir mi? Yolda kendinden en az 3 adım
// gerideki bir karoya yan yana (ya da üst üste) gelen karo, iki kolu
// birleştirir ya da yolu kendisiyle kestirir.
func fits(tiles [][2]int, c [2]int, idx int) bool {
	for j := 0; j <= idx-3 && j < len(tiles); j++ {
		if abs(c[0]-tiles[j][0])+abs(c[1]-tiles[j][1]) < 2 {
			return false
		}
	}
	return true
}

func add(a, b [2]int) [2]int { return [2]int{a[0] + b[0], a[1] + b[1]} }
func neg(a [2]int) [2]int    { return [2]int{-a[0], -a[1]} }
func abs(v int) int          { return max(v, -v) }

// pathTiles, yolun harita içindeki karo sayısı.
func pathTiles(corners [][2]int) int {
	n := 0
	for i := 0; i+1 < len(corners); i++ {
		a, b := corners[i], corners[i+1]
		n += abs(b[0]-a[0]) + abs(b[1]-a[1])
	}
	return n - 1 // giriş ve çıkış karoları dışarıda; aradaki adımlar karo sayısından bir fazla
}
