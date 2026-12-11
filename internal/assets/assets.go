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

// Sheet, eşit boyutlu karelerden oluşan bir sprite sayfası.
type Sheet struct {
	Image          *ebiten.Image
	FrameW, FrameH int
	rowFrames      []int // her satırdaki dolu kare sayısı (yüklemede sayılır)
}

// Frame, (satır, sütun) karesini alt-görüntü olarak döndürür.
// Alt-görüntüler kopyalanmaz; aynı dokuyu paylaşır, bu yüzden ucuzdur.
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
	Base        *Sheet              // sütun = seviye
	Weapons     [TowerLevels]*Sheet // tek satır ateş animasyonu, yukarı bakar
	Projectiles [TowerLevels]*Sheet // tek satır, yukarı bakar
	Impacts     [TowerLevels]*Sheet // tek satır çarpma animasyonu
}

// Art, oyunun tüm görselleri.
type Art struct {
	Tiles *Sheet // 64×64 karolu çim/yol karo seti

	Arrow, Cannon Tower

	// Yerdekiler
	Leafbug, Scorpion, Firebug, MagmaCrab Enemy
	// Uçanlar
	VoidButterfly, Firewasp, Locust, Clampbeetle Enemy
}

// Load, gömülü görselleri çözüp GPU dokularına yükler.
func Load() (*Art, error) {
	l := loader{}
	art := &Art{
		Tiles:     l.sheet("tiles/grass.png", 64, 64),
		Arrow:     l.tower("arrow", [TowerLevels]int{8, 15, 22}, 40, 96),
		Cannon:    l.tower("cannon", [TowerLevels]int{10, 10, 10}, 10, 96),
		Leafbug:   l.enemy("enemies/leafbug.png", 64, 64, AnimWalk, false),
		Scorpion:  l.enemy("enemies/scorpion.png", 64, 64, AnimWalk, true),
		Firebug:   l.enemy("enemies/firebug.png", 128, 64, AnimWalk, false),
		MagmaCrab: l.enemy("enemies/magma_crab.png", 64, 64, AnimWalk, true),

		VoidButterfly: l.enemy("enemies/voidbutterfly.png", 64, 64, AnimIdle, false),
		Firewasp:      l.enemy("enemies/firewasp.png", 96, 96, AnimIdle, false),
		Locust:        l.enemy("enemies/locust.png", 64, 64, AnimIdle, false),
		Clampbeetle:   l.enemy("enemies/clampbeetle.png", 64, 64, AnimIdle, true),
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
func (l *loader) tower(name string, projW [TowerLevels]int, projH, weaponSize int) Tower {
	t := Tower{Base: l.sheet("towers/"+name+"_base.png", 64, 128)}
	var shared *Sheet
	if _, err := files.Open("images/towers/" + name + "_impact.png"); err == nil {
		shared = l.sheet("towers/"+name+"_impact.png", 64, 64)
	}
	for i := range TowerLevels {
		n := fmt.Sprint(i + 1)
		t.Weapons[i] = l.sheet("towers/"+name+"_weapon_"+n+".png", weaponSize, weaponSize)
		t.Projectiles[i] = l.sheet("towers/"+name+"_projectile_"+n+".png", projW[i], projH)
		t.Impacts[i] = shared
		if shared == nil {
			t.Impacts[i] = l.sheet("towers/"+name+"_impact_"+n+".png", 64, 64)
		}
	}
	return t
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

// countFrames, her satırda soldan itibaren kaç dolu (tamamen saydam
// olmayan) kare olduğunu sayar. İlk boş karede satır biter.
func countFrames(img image.Image, fw, fh int) []int {
	b := img.Bounds()
	rows := make([]int, b.Dy()/fh)
	for r := range rows {
		for c := 0; c < b.Dx()/fw; c++ {
			cell := image.Rect(c*fw, r*fh, (c+1)*fw, (r+1)*fh).Add(b.Min)
			if !hasPixels(img, cell) {
				break
			}
			rows[r]++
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
