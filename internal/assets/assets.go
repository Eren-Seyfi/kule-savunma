// Package assets, oyunun görsellerini derlenmiş programa gömer (go:embed)
// ve sprite sayfalarını kullanıma hazır hâle getirir.
//
// Bu paket oyun kurallarını bilmez: sadece "hangi resim, kaç kare,
// hangi satır neyi gösterir" bilgisini taşır.
package assets

import (
	"embed"
	"fmt"
	"image"
	_ "image/png" // PNG çözücüsünü kaydeder
	"path"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed images
var files embed.FS

// TitleFont, başlıklarda kullanılan piksel yazı tipi (BoldPixels, OTF).
// Tasarım ızgarası 16 px'tir: 16'nın katı boyutlarda keskin görünür.
//
//go:embed fonts/BoldPixels.otf
var TitleFont []byte

// Sheet, eşit boyutlu karelerden oluşan bir sprite sayfası.
type Sheet struct {
	Image          *ebiten.Image
	FrameW, FrameH int
	rowFrames      []int // her satırdaki dolu kare sayısı (yüklemede sayılır)
}

// Frame, (satır, sütun) karesini alt-görüntü olarak döndürür.
// Alt-görüntüler kopyalanmaz; aynı dokuyu paylaşır, bu yüzden ucuzdur.
// Rows, sayfadaki satır sayısı.
func (s *Sheet) Rows() int { return len(s.rowFrames) }

func (s *Sheet) Frame(row, col int) *ebiten.Image {
	x, y := col*s.FrameW, row*s.FrameH
	return s.Image.SubImage(image.Rect(x, y, x+s.FrameW, y+s.FrameH)).(*ebiten.Image)
}

// Frames, satırdaki kare sayısı (en az 1).
func (s *Sheet) Frames(row int) int {
	if row < 0 || row >= len(s.rowFrames) || s.rowFrames[row] == 0 {
		return 1
	}
	return s.rowFrames[row]
}

// Düşman sayfalarının düzeni: 3 animasyon grubu × 3 yön = 9 satır.
// Yerdekilerde 0 = bekleme, 1 = yürüme; uçanlarda 0 = uçuş, 1 = saldırı.
// Bu yüzden her tür hareket ederken hangi grubu oynatacağını MoveAnim
// ile söyler.
const (
	AnimIdle  = 0
	AnimWalk  = 1
	AnimDeath = 2

	FaceDown = 0
	FaceUp   = 1
	FaceSide = 2
)

// EnemyRow, animasyon ve yöne karşılık gelen satır.
func EnemyRow(anim, face int) int { return anim*3 + face }

// Enemy, bir düşman türünün görselleri.
type Enemy struct {
	Sheet    *Sheet
	MoveAnim int // hareket ederken oynatılan grup (AnimIdle ya da AnimWalk)
	// Yan görünüm sola mı bakıyor? Paketteki çizimler tutarsız:
	// akrep/yengeç/kıskaç böceği sola, diğerleri sağa bakıyor.
	SideFacesLeft bool
}

// TowerLevels: paketteki her kulenin seviye sayısı (I, II, III).
const TowerLevels = 3

// Tower, bir kule türünün görselleri. Dizilerin indeksi seviyedir (0 = I).
type Tower struct {
	Base *Sheet // sütun = seviye; 64×128 ya da 64×192 (uzun kuleler)
	// Silah, yukarı bakar. Tek satırsa ateş animasyonudur; iki satırsa
	// 0. satır bekleme döngüsü, 1. satır ateş animasyonudur.
	Weapons     [TowerLevels]*Sheet
	Projectiles [TowerLevels]*Sheet // tek satır; olmayabilir (nil)
	Impacts     [TowerLevels]*Sheet // tek satır çarpma animasyonu; olmayabilir (nil)
}

// TowerLayout, bir kulenin dosyalarının kare ölçüleri. Paketteki kuleler
// farklı boyutlarda çizilmiş; yükleyici hepsini bu tabloyla okur.
type TowerLayout struct {
	BaseH      int                 // kaide karesinin yüksekliği (genişlik hep 64)
	Weapon     [TowerLevels]int    // silah karesinin kenarı (kare)
	Projectile [TowerLevels][2]int // mermi karesi (genişlik, yükseklik); 0 = mermi yok
	Impact     [TowerLevels]int    // çarpma karesinin kenarı; 0 = çarpma yok
}

// Asker sayfalarının satırları (Kışla kulesinin askerleri; yandan çizim,
// sağa bakar).
const (
	UnitIdle   = 0
	UnitWalk   = 1
	UnitAttack = 2
	UnitDeath  = 3
)

// FX, tek satırlık bir efekt animasyonu. Pivot, karede efektin dünyadaki
// noktaya oturan pikseli (ör. yükselme ışığının tabanı); Ms, animasyonun
// paketteki toplam süresi (milisaniye).
type FX struct {
	Sheet *Sheet
	Pivot image.Point
	Ms    int
}

// Art, oyunun tüm görselleri.
type Art struct {
	Tiles *Sheet // 64×64 karolu çim/yol karo seti

	Arrow, Cannon, Tesla, Mage, Missile, Shock, Poison, Ballista Tower

	// İnşaat (Builder Pack): iskele aşamaları, yıkılış tozu ve inşaatçı.
	Construction *Sheet // 192×256; satır 0/2/4 = I/II/III. seviye iskelesi (döngü),
	// 1/3 = aşama geçiş tozu, 5 = bitiş tozu. İskele karede x 64-128, tabanı y=192.
	Collapse *Sheet // 256×192; yıkılış tozu, yatay ortalı, yere y≈156'da oturur
	Wisp     *Sheet // 64×64; satır 0-2 bekleme (ön/yan/arka), 3-5 büyü yapma

	// Yerdekiler
	Leafbug, Scorpion, Firebug, MagmaCrab Enemy
	// Uçanlar
	VoidButterfly, Firewasp, Locust, Clampbeetle Enemy
	// Karakter paketlerinden gelen düşmanlar (yandan çizim)
	Orc, Slime, Demon, BloodMonster Enemy

	// Kışla askerleri: I-II. seviye piyade, III. seviye şövalye.
	Soldier, Knight *Sheet

	// Efektler (PVFX Foundry)
	LevelUp, Coin, Roar, Heal, SlimeSplat, HitSpark, Respawn, BloodSplat, Boom, DeathPoof FX
	// Mağaza ve ganimet efektleri (Effect and FX Pixel): 64×64, pivot ortada.
	Bomb, Freeze, Potion, Horn, Sparkle, Perk, GemBurst FX

	// Ganimet: sandıklar 48×32 (satır = ChestRow), paralar 16×16 (satır = CoinRow).
	Chests, ChestsSnow, Coins *Sheet

	// Zindan teması: döşenen zemin ve yol dokusu, süsler ve canlı süsler.
	DungeonGround, DungeonPath  *ebiten.Image
	DungeonDecor, DungeonLitter *Sheet // tek satır, 64×64: kasa/fıçı/küp... ve altın yığınları
	Brazier, Torch              *Sheet // tek satır, 96×96 alev animasyonu
	Trap                        *Sheet // tek satır, 64×64 diken tuzağı
}

// Sandık sayfasının satırları: her sandık türünün kapalı (parlama) ve
// açılış satırı alt alta. ChestRow(tür, açılıyor mu).
const (
	ChestWood = iota
	ChestBlack
	ChestGold
	ChestIce
)

func ChestRow(kind int, opening bool) int {
	if opening {
		return kind*2 + 1
	}
	return kind * 2
}

// Para sayfasının satırları: üç para (dönerek), sonra beş renk elmas.
const (
	CoinGold = iota
	CoinSilver
	CoinRed
	GemYellow
	GemBlue
	GemGray
	GemRed
	GemGreen
)

// Load, gömülü görselleri çözüp GPU dokularına yükler.
func Load() (*Art, error) {
	l := loader{}
	art := &Art{
		Tiles: l.sheet("tiles/grass.png", 64, 64),
		Arrow: l.tower("arrow", TowerLayout{
			BaseH: 128, Weapon: [3]int{96, 96, 96},
			Projectile: [3][2]int{{8, 40}, {15, 40}, {22, 40}}, Impact: [3]int{64, 64, 64},
		}),
		Cannon: l.tower("cannon", TowerLayout{
			BaseH: 128, Weapon: [3]int{96, 96, 96},
			Projectile: [3][2]int{{10, 10}, {10, 10}, {10, 10}}, Impact: [3]int{64, 64, 64},
		}),
		// Şimşek: mermisi yok, yıldırım kodla çizilir.
		Tesla: l.tower("tesla", TowerLayout{
			BaseH: 192, Weapon: [3]int{48, 64, 64}, Impact: [3]int{64, 64, 64},
		}),
		Mage: l.tower("mage", TowerLayout{
			BaseH: 128, Weapon: [3]int{96, 96, 96},
			Projectile: [3][2]int{{32, 32}, {64, 64}, {96, 96}}, Impact: [3]int{64, 64, 96},
		}),
		Missile: l.tower("missile", TowerLayout{
			BaseH: 128, Weapon: [3]int{64, 64, 64},
			Projectile: [3][2]int{{32, 32}, {32, 32}, {32, 32}}, Impact: [3]int{64, 64, 64},
		}),
		// Şok: "mermi" kuleden yayılan halkadır; çarpması yok.
		Shock: l.tower("shock", TowerLayout{
			BaseH: 192, Weapon: [3]int{48, 48, 64},
			Projectile: [3][2]int{{256, 256}, {320, 320}, {320, 320}},
		}),
		Poison: l.tower("poison", TowerLayout{
			BaseH: 128, Weapon: [3]int{128, 128, 128},
			Projectile: [3][2]int{{8, 8}, {15, 12}, {10, 10}}, Impact: [3]int{64, 64, 64},
		}),
		Ballista: l.tower("ballista", TowerLayout{
			BaseH: 128, Weapon: [3]int{64, 96, 96},
			Projectile: [3][2]int{{6, 26}, {8, 34}, {10, 37}}, Impact: [3]int{64, 64, 64},
		}),
		Construction: l.sheet("builder/construction.png", 192, 256),
		Collapse:     l.sheet("builder/collapse.png", 256, 192),
		Wisp:         l.sheet("builder/wisp.png", 64, 64),

		Leafbug:   l.enemy("enemies/leafbug.png", 64, 64, AnimWalk, false),
		Scorpion:  l.enemy("enemies/scorpion.png", 64, 64, AnimWalk, true),
		Firebug:   l.enemy("enemies/firebug.png", 128, 64, AnimWalk, false),
		MagmaCrab: l.enemy("enemies/magma_crab.png", 64, 64, AnimWalk, true),

		VoidButterfly: l.enemy("enemies/voidbutterfly.png", 64, 64, AnimIdle, false),
		Firewasp:      l.enemy("enemies/firewasp.png", 96, 96, AnimIdle, false),
		Locust:        l.enemy("enemies/locust.png", 64, 64, AnimIdle, false),
		Clampbeetle:   l.enemy("enemies/clampbeetle.png", 64, 64, AnimIdle, true),

		Orc:          l.enemy("enemies/orc.png", 96, 64, AnimWalk, false),
		Slime:        l.enemy("enemies/slime.png", 96, 64, AnimWalk, false),
		Demon:        l.enemy("enemies/demon.png", 96, 64, AnimWalk, false),
		BloodMonster: l.enemy("enemies/blood_monster.png", 96, 64, AnimWalk, false),

		Soldier: l.sheet("units/soldier.png", 96, 64),
		Knight:  l.sheet("units/knight.png", 96, 64),

		LevelUp:    l.fx("levelup", 64, 96, 32, 88, 1400),
		Coin:       l.fx("coin", 32, 32, 16, 16, 600),
		Roar:       l.fx("roar", 128, 104, 64, 58, 1050),
		Heal:       l.fx("heal", 64, 96, 32, 86, 1680),
		SlimeSplat: l.fx("slime", 64, 44, 32, 36, 1120),
		HitSpark:   l.fx("hit", 64, 64, 32, 32, 640),
		Respawn:    l.fx("respawn", 64, 64, 32, 54, 975),
		BloodSplat: l.fx("blood", 128, 120, 28, 62, 1120),
		Boom:       l.fx("boom", 128, 128, 64, 113, 1260),
		DeathPoof:  l.fx("poof", 48, 48, 24, 28, 910),

		Bomb:     l.fx2("bomb", 900),
		Freeze:   l.fx2("freeze", 1050),
		Potion:   l.fx2("potion", 1120),
		Horn:     l.fx2("horn", 900),
		Sparkle:  l.fx2("sparkle", 420),
		Perk:     l.fx2("perk", 900),
		GemBurst: l.fx2("gem", 640),

		Chests:     l.sheet("loot/chests.png", 48, 32),
		ChestsSnow: l.sheet("loot/chests_snow.png", 48, 32),
		Coins:      l.sheet("loot/coins.png", 16, 16),

		DungeonGround: l.image("dungeon/ground.png"),
		DungeonPath:   l.image("dungeon/path.png"),
		DungeonDecor:  l.sheet("dungeon/decor.png", 64, 64),
		DungeonLitter: l.sheet("dungeon/litter.png", 64, 64),
		Brazier:       l.sheet("dungeon/brazier.png", 96, 96),
		Torch:         l.sheet("dungeon/torch.png", 96, 96),
		Trap:          l.sheet("dungeon/trap.png", 64, 64),
	}
	if l.err != nil {
		return nil, l.err
	}
	return art, nil
}

// loader, ilk hatayı saklayıp sonraki yüklemeleri atlar; böylece
// Load içinde her satıra "if err != nil" yazmak gerekmez.
type loader struct{ err error }

func (l *loader) sheet(name string, fw, fh int) *Sheet {
	if l.err != nil {
		return nil
	}
	img, err := decode(name)
	if err != nil {
		l.err = err
		return nil
	}
	return &Sheet{
		Image:     ebiten.NewImageFromImage(img),
		FrameW:    fw,
		FrameH:    fh,
		rowFrames: countFrames(img, fw, fh),
	}
}

// tower, "<ad>_base.png", "<ad>_weapon_<n>.png", "<ad>_projectile_<n>.png"
// ve "<ad>_impact[_<n>].png" dosyalarını yükler. Okçunun tüm seviyeleri
// aynı çarpma animasyonunu paylaşır (tek dosya).
// tower, "<name>_base.png" ve seviye dosyalarını okur. Mermi ve çarpma
// görselleri ya tüm seviyelerde ortak ("<name>_impact.png") ya da seviye
// başına ("<name>_impact_1.png" ...) olabilir.
func (l *loader) tower(name string, lay TowerLayout) Tower {
	t := Tower{Base: l.sheet("towers/"+name+"_base.png", 64, lay.BaseH)}
	for i := range TowerLevels {
		n := fmt.Sprint(i + 1)
		t.Weapons[i] = l.sheet("towers/"+name+"_weapon_"+n+".png", lay.Weapon[i], lay.Weapon[i])
		if p := lay.Projectile[i]; p[0] > 0 {
			t.Projectiles[i] = l.levelSheet(name+"_projectile", n, p[0], p[1])
		}
		if s := lay.Impact[i]; s > 0 {
			t.Impacts[i] = l.levelSheet(name+"_impact", n, s, s)
		}
	}
	return t
}

// levelSheet, seviyeye özel dosya varsa onu, yoksa ortak dosyayı okur.
func (l *loader) levelSheet(base, level string, fw, fh int) *Sheet {
	name := "towers/" + base + "_" + level + ".png"
	if _, err := files.Open("images/" + name); err != nil {
		name = "towers/" + base + ".png"
	}
	return l.sheet(name, fw, fh)
}

func (l *loader) fx(name string, fw, fh, px, py, ms int) FX {
	return FX{Sheet: l.sheet("effects/"+name+".png", fw, fh), Pivot: image.Pt(px, py), Ms: ms}
}

// fx2, ikinci efekt paketinin 64×64 karelik, pivotu ortada şeritleri.
func (l *loader) fx2(name string, ms int) FX {
	return FX{Sheet: l.sheet("fx2/"+name+".png", 64, 64), Pivot: image.Pt(32, 32), Ms: ms}
}

// image, tek parça (kare kare bölünmeyen) bir görsel: döşenen dokular.
func (l *loader) image(name string) *ebiten.Image {
	if l.err != nil {
		return nil
	}
	img, err := decode(name)
	if err != nil {
		l.err = err
		return nil
	}
	return ebiten.NewImageFromImage(img)
}

func (l *loader) enemy(name string, fw, fh, moveAnim int, sideFacesLeft bool) Enemy {
	return Enemy{Sheet: l.sheet(name, fw, fh), MoveAnim: moveAnim, SideFacesLeft: sideFacesLeft}
}

func decode(name string) (image.Image, error) {
	f, err := files.Open(path.Join("images", name))
	if err != nil {
		return nil, fmt.Errorf("asset açılamadı: %w", err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("asset çözülemedi %s: %w", name, err)
	}
	return img, nil
}

// countFrames, her satırın animasyon uzunluğunu bulur: son dolu (tamamen
// saydam olmayan) kareye kadarki kare sayısı. Satır sonundaki boşluk
// sayılmaz.
func countFrames(img image.Image, fw, fh int) []int {
	b := img.Bounds()
	rows := make([]int, b.Dy()/fh)
	for r := range rows {
		// Satırın son dolu karesine kadar say: bazı animasyonlar bilerek
		// boş karelerle başlar (ör. çarpma parlamasından önceki an), o
		// boşluklar da animasyonun zamanlamasına dahildir.
		for c := 0; c < b.Dx()/fw; c++ {
			cell := image.Rect(c*fw, r*fh, (c+1)*fw, (r+1)*fh).Add(b.Min)
			if hasPixels(img, cell) {
				rows[r] = c + 1
			}
		}
	}
	return rows
}

func hasPixels(img image.Image, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return true
			}
		}
	}
	return false
}
