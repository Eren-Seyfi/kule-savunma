// Package save, oyuncunun ilerlemesini (kazanılan haritalar) ve
// ayarlarını diske yazar ve okur. Oyun mantığından ayrıdır: game paketi diske hiç dokunmaz,
// kaydetme işini main'den aldığı bir fonksiyonla yaptırır.
package save

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// version, dosya biçiminin sürümü. Biçim değişirse artırılır ve Load
// eski sürümü yenisine çevirir.
const version = 1

// Progress, kalıcı ilerleme. Haritalar sıra numarasıyla değil sabit
// kimlikleriyle (MapDef.ID) tutulur: yeni harita eklemek ya da sırayı
// değiştirmek eski kayıtları bozmaz.
type Progress struct {
	Version int `json:"version"`
	// Best: kazanılan harita kimliği -> o haritayı bitirirken kalan en çok can.
	Best map[string]int `json:"best"`

	// Gems: zaferlerde kazanılan, mağazada harcanan oyun dışı para.
	Gems int `json:"gems"`
	// Towers: mağazadan açılan kulelerin kalıcı kimlikleri. nil, mağazadan
	// önceki bir sürümün kaydı demektir (oyun bunu bir kez dönüştürür);
	// boş liste ise "henüz bir şey alınmadı".
	Towers []string `json:"towers"`
	// Perks: hazine odasından alınan kalıcı güçlendirmeler: kimlik ->
	// seviye. Eski kayıtlarda yoktur (hiçbiri alınmamış demektir).
	Perks map[string]int `json:"perks,omitempty"`
	// Stars: harita kimliği -> o haritada alınan en çok yıldız (1..3).
	// Yıldızlardan önceki kayıtlarda yoktur; oyun eski zaferlerin
	// yıldızını Best'ten tahmin eder.
	Stars map[string]int `json:"stars,omitempty"`
	// Endless: harita kimliği -> sonsuz modda atlatılan en çok dalga.
	Endless map[string]int `json:"endless,omitempty"`
	// Difficulty: harita seçme ekranında seçili zorluğun kimliği
	// ("kolay", "normal", "kabus"). Boşsa normal.
	Difficulty string `json:"difficulty,omitempty"`

	// Achievements: açılan başarımların kalıcı kimlikleri.
	Achievements []string `json:"achievements,omitempty"`
	// Bütün oyunlar boyunca öldürülen düşman ve boss sayısı (başarımlar için).
	TotalKills int `json:"totalKills,omitempty"`
	BossKills  int `json:"bossKills,omitempty"`

	// Tutorial: eğitim haritası bir kez kazanıldı mı? Kazanılmadıysa ana
	// menü yeni oyuncuya eğitimi önerir.
	Tutorial bool `json:"tutorial,omitempty"`

	// Run: yarım kalan oyun (bkz. Run). Oyun bitince ya da yeni bir oyun
	// başlayınca silinir.
	Run *Run `json:"run,omitempty"`

	Settings Settings `json:"settings"`
}

// Run, yarım kalan bir oyunun dalga arasındaki hâli. Oyun dalga
// ortasında bırakılırsa o dalga başlamadan önceki hâli kayıtlıdır:
// devam edilince dalga baştan gelir. Düşmanlar, mermiler ve efektler bu
// yüzden hiç kaydedilmez.
type Run struct {
	MapID string `json:"map"`
	// Seed, seed haritasının tohumu (bölüm haritalarında 0).
	Seed       uint64 `json:"seed,omitempty"`
	Difficulty string `json:"difficulty,omitempty"`
	Endless    bool   `json:"endless,omitempty"`

	Wave         int `json:"wave"`
	Money        int `json:"money"`
	Lives        int `json:"lives"`
	LivesAtStart int `json:"livesAtStart"`
	Spawned      int `json:"spawned"`
	// Gems: yerde toplanmamış kalan ganimetin elması; devam edilince verilir.
	Gems int `json:"gems,omitempty"`

	EarlyGold   int    `json:"earlyGold,omitempty"`
	BuiltKinds  uint32 `json:"builtKinds,omitempty"`
	ItemsBought []int  `json:"itemsBought,omitempty"`
	ReinforceIn int    `json:"reinforceIn,omitempty"`
	// RNG: ganimet zarının hâli; devam eden oyun aynı ganimeti versin.
	RNG []byte `json:"rng,omitempty"`

	Hero    RunHero    `json:"hero"`
	Towers  []RunTower `json:"towers"`
	Retired []RunTower `json:"retired,omitempty"` // satılan/yıkılan (istatistik için)
}

// RunHero, kahramanın kaydı.
type RunHero struct {
	XP   float64 `json:"xp"`
	X, Y float64
}

// RunTower, bir kulenin kaydı. Kind, kulenin kalıcı kimliğidir.
type RunTower struct {
	Kind     string `json:"kind"`
	X, Y     int
	Level    int     `json:"level"`
	Branch   int     `json:"branch,omitempty"`
	Target   int     `json:"target,omitempty"`
	Life     float64 `json:"life"`
	Invested int     `json:"invested"`
	Dealt    float64 `json:"dealt,omitempty"`
	Kills    int     `json:"kills,omitempty"`
	// İnşaat ya da yükseltme sürüyorsa kalan ve toplam süre (tick).
	Work      int  `json:"work,omitempty"`
	WorkTotal int  `json:"workTotal,omitempty"`
	Upgrading bool `json:"upgrading,omitempty"`
}

// Settings, oyuncunun ayarları. Ses düzeyleri yüzde (0..100).
//
// Eski kayıtlarda bu alan yoktur: Load, dosyayı varsayılan ayarlarla
// dolu bir değerin üstüne okur, böylece eksik alanlar varsayılanda kalır.
type Settings struct {
	Master int `json:"master"`
	Music  int `json:"music"`
	SFX    int `json:"sfx"`

	Shake bool `json:"shake"` // ekran sarsıntısı ve gamepad titreşimi

	ShowFPS bool `json:"showFPS"`
	ShowCPU bool `json:"showCPU"`
	ShowRAM bool `json:"showRAM"`
	ShowGPU bool `json:"showGPU"`

	// Language: oyunun dili ("tr", "en"). Boşsa Türkçe.
	Language string `json:"language,omitempty"`
}

// DefaultSettings, ilk açılıştaki ayarlar.
func DefaultSettings() Settings {
	return Settings{Master: 80, Music: 60, SFX: 80, Shake: true}
}

// clamp, ses düzeylerini 0..100 aralığına çeker (elle bozulmuş dosya).
func (s *Settings) clamp() {
	for _, v := range []*int{&s.Master, &s.Music, &s.SFX} {
		*v = min(max(*v, 0), 100)
	}
}

// New, boş bir ilerleme döndürür.
func New() Progress {
	return Progress{Version: version, Best: map[string]int{}, Settings: DefaultSettings()}
}

// Cleared, harita en az bir kez kazanıldı mı?
func (p Progress) Cleared(mapID string) bool {
	_, ok := p.Best[mapID]
	return ok
}

// Owns, kimliği verilen kule mağazadan açılmış mı?
func (p Progress) Owns(tower string) bool { return slices.Contains(p.Towers, tower) }

// Buy, kuleyi price elmasa açar. Elmas yetmiyorsa ya da kule zaten
// açıksa false döner ve hiçbir şey değişmez.
func (p *Progress) Buy(tower string, price int) bool {
	if p.Owns(tower) || p.Gems < price {
		return false
	}
	p.Gems -= price
	p.Towers = append(p.Towers, tower)
	return true
}

// Perk, kimliği verilen güçlendirmenin seviyesi (alınmadıysa 0).
func (p Progress) Perk(id string) int { return p.Perks[id] }

// BuyPerk, güçlendirmeyi bir seviye yükseltir ve price elması düşer.
// Elmas yetmiyorsa ya da güçlendirme zaten maxLevel'daysa false döner ve
// hiçbir şey değişmez.
func (p *Progress) BuyPerk(id string, price, maxLevel int) bool {
	if p.Perk(id) >= maxLevel || p.Gems < price {
		return false
	}
	if p.Perks == nil {
		p.Perks = map[string]int{}
	}
	p.Gems -= price
	p.Perks[id]++
	return true
}

// Record, kazanılan bir oyunu işler. İlk zafer ya da daha çok canla
// kazanılan bir rekorsa true döner (yani kaydetmeye değer).
func (p *Progress) Record(mapID string, lives int) bool {
	if p.Best == nil {
		p.Best = map[string]int{}
	}
	if best, ok := p.Best[mapID]; ok && best >= lives {
		return false
	}
	p.Best[mapID] = lives
	return true
}

// RecordStars, haritada alınan yıldızı işler; sadece rekoru tutar.
// Yeni rekorsa true döner.
func (p *Progress) RecordStars(mapID string, stars int) bool {
	if stars <= p.Stars[mapID] {
		return false
	}
	if p.Stars == nil {
		p.Stars = map[string]int{}
	}
	p.Stars[mapID] = stars
	return true
}

// RecordEndless, sonsuz modda atlatılan dalga sayısını işler ve eski
// rekoru döndürür (yoksa 0). Rekor sadece aşılınca değişir.
func (p *Progress) RecordEndless(mapID string, waves int) (old int) {
	old = p.Endless[mapID]
	if waves > old {
		if p.Endless == nil {
			p.Endless = map[string]int{}
		}
		p.Endless[mapID] = waves
	}
	return old
}

// HasAchievement, başarım açılmış mı?
func (p Progress) HasAchievement(id string) bool { return slices.Contains(p.Achievements, id) }

// Unlock, başarımı açar. Zaten açıksa false döner ve hiçbir şey değişmez.
func (p *Progress) Unlock(id string) bool {
	if p.HasAchievement(id) {
		return false
	}
	p.Achievements = append(p.Achievements, id)
	return true
}

// DefaultPath, işletim sisteminin ayar klasöründeki kayıt dosyası
// (Linux: ~/.config/kule-savunma/save.json).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kule-savunma", "save.json"), nil
}

// Load, kaydı okur. Dosya yoksa (ilk açılış) hata değildir, boş ilerleme
// döner. Dosya bozuksa yine boş ilerleme ve bir hata döner; çağıran
// uyarı verip oyuna devam edebilir.
func Load(path string) (Progress, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return New(), nil
	}
	if err != nil {
		return New(), err
	}
	p := New()
	if err := json.Unmarshal(data, &p); err != nil {
		return New(), fmt.Errorf("kayıt dosyası bozuk (%s): %w", path, err)
	}
	if p.Version > version {
		return New(), fmt.Errorf("kayıt dosyası daha yeni bir sürümden (%d)", p.Version)
	}
	if p.Best == nil {
		p.Best = map[string]int{}
	}
	p.Settings.clamp()
	p.Gems = max(p.Gems, 0)
	p.TotalKills, p.BossKills = max(p.TotalKills, 0), max(p.BossKills, 0)
	for id, lvl := range p.Perks {
		if lvl <= 0 {
			delete(p.Perks, id) // elle bozulmuş dosya
		}
	}
	for id, n := range p.Endless {
		if n <= 0 {
			delete(p.Endless, id) // elle bozulmuş dosya
		}
	}
	for id, n := range p.Stars {
		if n <= 0 {
			delete(p.Stars, id) // elle bozulmuş dosya
		} else {
			p.Stars[id] = min(n, 3)
		}
	}
	p.Version = version
	return p, nil
}

// Save, kaydı yazar. Önce geçici dosyaya yazıp sonra yerine taşır: yazma
// yarıda kesilse (çökme, elektrik) bile eski kayıt sağlam kalır.
func Save(path string, p Progress) error {
	p.Version = version
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".save-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // Rename başarılıysa dosya zaten yok
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
