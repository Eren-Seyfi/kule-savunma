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

// --- Birden fazla giriş ve çıkış ----------------------------------------
//
// Ek giriş ve çıkışlar ana yola bağlanan kollardır. Ek giriş, haritanın
// kenarından gelip ana yola bir T kavşağında katılır; ek çıkış ana yoldan
// bir kavşakta ayrılıp başka bir kenardan çıkar. Kollar ana yoldan ayrı
// bir sayı akışıyla üretilir: ana yol, kollu haritada da kolsuz hâliyle
// birebir aynıdır.
//
// Düşmanların izleyebileceği her yol bir rotadır (köşe listesi). Rotalar:
// ana yol, ek girişten ana yolun sonuna, ana yolun başından ek çıkışa ve
// ikisi de varsa ek girişten ek çıkışa.

const (
	spurMinTiles  = 5  // kolun harita içindeki en az karo sayısı
	spurMaxTiles  = 26 // kol ana yol kadar uzun olmasın
	spurMaxTurns  = 4
	spurTries     = 400
	routeMinTiles = 30 // hiçbir rota bundan kısa olmasın (kolay kaçış)
)

// GenerateRoutes, tohumdan ana yolu ve istenen kolları üretir; ilk rota
// her zaman ana yoldur. Kol için yer bulunamazsa o kol olmadan döner
// (sonuç yine tohumdan şaşmaz).
func GenerateRoutes(seed uint64, extraEntry, extraExit bool) [][][2]int {
	main := GeneratePath(seed)
	routes := [][][2]int{main}
	if !extraEntry && !extraExit {
		return routes
	}
	rng := rand.New(rand.NewPCG(seed^0x51ed270b27a5d1c3, seed))
	tiles := expandPath(main)

	var in, out *spur
	if extraEntry {
		in = makeSpur(rng, main, tiles, nil, true)
	}
	if extraExit {
		var avoid [][2]int
		if in != nil {
			avoid = in.tiles
		}
		out = makeSpur(rng, main, tiles, avoid, false)
	}
	if in != nil {
		routes = append(routes, joinRoute(in, main, tiles, nil))
	}
	if out != nil {
		routes = append(routes, joinRoute(nil, main, tiles, out))
	}
	// Ek girişten ek çıkışa: giriş kavşağı çıkışınkinden önceyse ve rota
	// yeterince uzunsa.
	if in != nil && out != nil && in.at+3 <= out.at {
		if r := joinRoute(in, main, tiles, out); pathTiles(r) >= routeMinTiles {
			routes = append(routes, r)
		}
	}
	return routes
}

// spur, ana yola bağlı bir kol. corners kavşaktan (ana yolun at. karosu)
// başlayıp harita dışında biter; giriş kolunda düşmanlar tersine yürür.
type spur struct {
	at      int // kavşağın ana yoldaki karo sırası
	corners [][2]int
	tiles   [][2]int // kavşak hariç kolun karoları
}

// makeSpur, ana yolun düz bir yerinden dik bir kol çıkarmayı dener.
// entry ise kol alttan (panelin altından) girmez. Kol, ana yola (kavşak
// dışında) ve avoid'e en az bir karo çim bırakır.
func makeSpur(rng *rand.Rand, main, mainTiles, avoid [][2]int, entry bool) *spur {
	for range spurTries {
		// Kavşak: harita içinde, iki yanında ikişer karo düz giden bir karo.
		i := 2 + rng.IntN(len(mainTiles)-4)
		j := mainTiles[i]
		if !interior(j) {
			continue
		}
		along := [2]int{mainTiles[i+1][0] - j[0], mainTiles[i+1][1] - j[1]}
		straight := true
		for k := -2; k <= 2; k++ {
			if mainTiles[i+k] != [2]int{j[0] + k*along[0], j[1] + k*along[1]} {
				straight = false
			}
		}
		if !straight {
			continue
		}
		dir := [2]int{along[1], along[0]}
		if rng.IntN(2) == 0 {
			dir = neg(dir)
		}
		var keepOut [][2]int
		for k, t := range mainTiles {
			if k != i {
				keepOut = append(keepOut, t)
			}
		}
		keepOut = append(keepOut, avoid...)
		forbid := [2]int{9, 9} // çıkış kolu her kenardan çıkabilir
		if entry {
			forbid = [2]int{0, 1} // giriş kolu alttan gelmesin
		}
		if c := trySpur(rng, j, dir, keepOut, forbid); c != nil {
			s := &spur{at: i, corners: c, tiles: expandPath(c)[1:]}
			// Rotalar kısa kalmasın: girişten sona, baştan çıkışa.
			if entry && pathTiles(joinRoute(s, main, mainTiles, nil)) < routeMinTiles ||
				!entry && pathTiles(joinRoute(nil, main, mainTiles, s)) < routeMinTiles {
				continue
			}
			return s
		}
	}
	return nil
}

// trySpur, start karosundan dir yönünde harita dışına giden bir kol
// dener (tryPath'in kol hâli). Kolun karoları keepOut'a yan yana gelmez.
func trySpur(rng *rand.Rand, start, dir [2]int, keepOut [][2]int, forbid [2]int) [][2]int {
	corners := [][2]int{start}
	tiles := [][2]int{start}
	target := spurMinTiles + rng.IntN(spurMaxTiles-spurMinTiles+1)
	clear := func(c [2]int) bool {
		for _, o := range keepOut {
			if abs(c[0]-o[0])+abs(c[1]-o[1]) < 2 {
				return false
			}
		}
		return true
	}
	for cur := start; len(corners) <= spurMaxTurns+1; {
		var run [][2]int
		ok := 0
		for c := add(cur, dir); ; c = add(c, dir) {
			run = append(run, c)
			if ok == len(run)-1 && fits(tiles, c, len(tiles)+len(run)-1) && clear(c) {
				ok++
			}
			if !inBounds(c[0], c[1]) {
				break
			}
		}
		inside := len(tiles) - 1
		total := inside + len(run) - 1
		canExit := ok == len(run) && dir != forbid && total >= spurMinTiles && total <= spurMaxTiles

		var stops []int
		for l := 2; l <= ok; l++ {
			if interior(run[l-1]) {
				stops = append(stops, l)
			}
		}
		if canExit && (inside >= target || len(stops) == 0) {
			return append(corners, run[len(run)-1])
		}
		if len(stops) == 0 || inside > spurMaxTiles {
			return nil
		}
		l := stops[rng.IntN(len(stops))]
		tiles = append(tiles, run[:l]...)
		cur = run[l-1]
		corners = append(corners, cur)
		dir = [2]int{dir[1], dir[0]}
		if rng.IntN(2) == 0 {
			dir = neg(dir)
		}
	}
	return nil
}

// joinRoute, bir rotayı birleştirir: in verilmişse onun girişinden
// (yoksa ana yolun başından), out verilmişse onun çıkışına (yoksa ana
// yolun sonuna).
func joinRoute(in *spur, main, mainTiles [][2]int, out *spur) [][2]int {
	startAt, endAt := 0, len(mainTiles)-1
	var route [][2]int
	if in != nil {
		startAt = in.at
		route = append(route, reversed(in.corners)...) // dıştan kavşağa
	} else {
		route = append(route, main[0])
	}
	if out != nil {
		endAt = out.at
	}
	// Ana yolun iki kavşak arasındaki köşeleri.
	idx := 0
	for k := 1; k+1 < len(main); k++ {
		idx += abs(main[k][0]-main[k-1][0]) + abs(main[k][1]-main[k-1][1])
		if idx > startAt && idx < endAt {
			route = append(route, main[k])
		}
	}
	if out != nil {
		route = append(route, out.corners...) // kavşaktan dışarı
	} else {
		route = append(route, main[len(main)-1])
	}
	return route
}

// expandPath, köşe listesini karo karo açar (uçlar dahil).
func expandPath(corners [][2]int) [][2]int {
	tiles := [][2]int{corners[0]}
	for i := 0; i+1 < len(corners); i++ {
		a, b := corners[i], corners[i+1]
		d := [2]int{sign(b[0] - a[0]), sign(b[1] - a[1])}
		for c := a; c != b; {
			c = add(c, d)
			tiles = append(tiles, c)
		}
	}
	return tiles
}

func reversed(s [][2]int) [][2]int {
	r := make([][2]int, len(s))
	for i, v := range s {
		r[len(s)-1-i] = v
	}
	return r
}

// interior, karo kenara değmiyor mu (dönüş ve kavşak noktaları için)?
func interior(c [2]int) bool {
	return c[0] >= 1 && c[0] <= GridW-2 && c[1] >= 1 && c[1] <= GridH-2
}
