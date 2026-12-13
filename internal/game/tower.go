package game

import (
	"math"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// TowerKind, kule türü. Yeni bir kule eklemek için: buraya sabit,
// towerSpecs'e özellik (Look ile görünüşü) ve ui.go'daki towerHotkeys'e
// tuş ekle. Yeni bir görsel setiyse render.go'daki towerArt'a da ekle.
type TowerKind int

const (
	TowerArrow    TowerKind = iota // hızlı, tek hedef, havayı da vurur
	TowerCannon                    // yavaş, alan hasarı, sadece yer
	TowerTesla                     // anında vurur, yakındakilere zincirleme seker
	TowerMage                      // çok uzun menzil, çok yüksek hasar, yavaş
	TowerMissile                   // sadece hava; alan hasarlı füze
	TowerShock                     // çevresine dalga yayar: az hasar + yavaşlatma
	TowerPoison                    // zehir küresi: alanı zehirler, zırhı deler
	TowerBallista                  // dev ok: yolundaki düşmanları delip geçer
	TowerIce                       // vurduğunu dondurur (kısa süre durdurur)
	TowerSniper                    // çok uzun menzil; canı en çok olanı vurur
	TowerTotem                     // saldırmaz: yakındaki kulelerin hasarını artırır
	TowerBomber                    // uzağa yavaş bomba fırlatır: geniş alan hasarı
	TowerBarracks                  // asker çıkarır: askerler yer düşmanını yolda durdurur

	towerKindCount // her zaman en sonda kalmalı
)

// maxLevel: kulelerin seviye sayısı (I, II, III). Görsel paketiyle aynı.
const maxLevel = 3

// attackKind, kulenin nasıl saldırdığı.
type attackKind int

const (
	attackBullet attackKind = iota // hedefe uçan mermi (alan hasarlı olabilir)
	attackChain                    // anında vuran, düşmandan düşmana seken yıldırım
	attackPulse                    // kulenin çevresindeki herkesi etkileyen dalga
	attackPierce                   // düz giden, yolundakileri delip geçen mermi
	attackNone                     // saldırmaz (totem)
	attackUnits                    // kendisi saldırmaz; askerleri dövüşür (kışla)
)

// targetMode, kulenin menzildekiler arasından kimi seçtiği.
type targetMode int

const (
	targetFirst     targetMode = iota // yolda en önde gideni (kaçmak üzere olanı)
	targetStrongest                   // canı en çok olanı (boss avcısı)
	targetLast                        // yolda en geride kalanı (yeni gelenleri karşılar)
	targetClosest                     // kuleye en yakın olanı
	targetModeCount
)

// targetModeNames, seçili kulenin hedef düğmesinde görünen adlar.
var targetModeNames = [targetModeCount]string{
	targetFirst:     "En önde",
	targetStrongest: "En güçlü",
	targetLast:      "En arkada",
	targetClosest:   "En yakın",
}

func (m targetMode) String() string { return targetModeNames[m] }

// next, düğmeye her basışta geçilen sıradaki mod.
func (m targetMode) next() targetMode { return (m + 1) % targetModeCount }

// hitMask, kulenin hangi düşmanlara hasar verebildiği (bit maskesi).
type hitMask uint8

const (
	hitGround hitMask = 1 << iota
	hitAir
	hitBoth = hitGround | hitAir
)

// Zincir yıldırımın sekme kuralları.
const (
	chainRange   = 1.6 * TileSize // bir sonraki hedef en çok bu kadar uzakta olabilir
	chainFalloff = 0.75           // her sekmede hasar bu oranla azalır
)

// TowerLevel, bir kulenin tek bir seviyedeki değerleri.
type TowerLevel struct {
	Cost     int     // bu seviyeye çıkmanın bedeli (I için kurulum bedeli)
	Range    float64 // piksel
	Cooldown int     // atışlar arası tick (TPS = 1 saniye)
	Damage   float64
	Splash   float64 // alan hasarı yarıçapı (piksel); 0 ise tek hedef

	Chain     int     // zincir: en çok kaç düşmana seker (ilk hedef dahil)
	Slow      float64 // yavaşlatma: düşman hızı bu oranla çarpılır (0 = yok)
	SlowTicks int     // yavaşlatmanın süresi

	Poison      float64 // zehrin saniyelik hasarı (0 = yok); zırhı deler
	PoisonTicks int     // zehrin süresi
	Pierce      int     // delip geçen mermi en çok kaç düşmanı vurur
	FreezeTicks int     // vurduğunu bu kadar süre dondurur (0 = yok)

	Buff float64 // totem: Range içindeki kulelerin hasarına eklenen oran

	Units  int     // kışla: asker sayısı (Damage = askerin darbe hasarı)
	UnitHP float64 // kışla: askerin canı
}

// TowerSpec, bir kule türünün sabit özellikleri.
type TowerSpec struct {
	Name        string
	Desc        string // panelde görünen kısa açıklama
	Attack      attackKind
	Hits        hitMask
	BulletSpeed float64 // piksel / tick (sadece attackBullet)

	AimsWeapon     bool       // silah hedefe döner (kristal/piramit dönmez)
	AimsProjectile bool       // mermi uçuş yönüne döner (ok, füze)
	Lob            bool       // mermi yay çizerek havadan düşer (bombacı)
	Target         targetMode // varsayılan hedefleme (oyuncu kulede değiştirebilir)

	// Key, kulenin kayıt dosyasındaki kalıcı kimliği: sonradan DEĞİŞTİRME.
	Key string
	// Price, kulenin gelişim ağacında açılma bedeli (elmas). 0 = baştan
	// açık. Seviyelerin bedeli bundan türetilir (bkz. levelPrice).
	Price int

	// Görünüş: hangi kulenin görsel seti, hangi renkle. Paketteki sekiz
	// set de kullanıldığı için yeni kuleler bir seti boyayarak kullanır.
	Look       TowerKind
	Tint       [3]float32 // bütün parçaların renk çarpanı (R, G, B); sıfırsa boyanmaz
	ImpactTint [3]float32 // sadece çarpma görselinin rengi (varsa Tint'in yerine)

	Levels [maxLevel]TowerLevel
}

// Dizi (map değil): indeksler sabit, sıralı gezilir ve derleyici
// eksik/fazla eleman sayısını yakalar. Mesafeler karo cinsinden yazılır.
var towerSpecs = [towerKindCount]TowerSpec{
	TowerArrow: {
		Key: "arrow", Price: 0,
		Look: TowerArrow,
		Name: "Okçu", Desc: "Hızlı atış, yer + hava",
		Hits: hitBoth, BulletSpeed: 11 * tilesPerSec, AimsWeapon: true, AimsProjectile: true,
		Levels: [maxLevel]TowerLevel{
			{Cost: 50, Range: 3 * TileSize, Cooldown: 24, Damage: 10},
			{Cost: 60, Range: 3.5 * TileSize, Cooldown: 20, Damage: 16},
			{Cost: 100, Range: 4 * TileSize, Cooldown: 16, Damage: 26},
		},
	},
	TowerCannon: {
		Key: "cannon", Price: 40,
		Look: TowerCannon,
		Name: "Mancınık", Desc: "Alan hasarı, sadece yer",
		Hits: hitGround, BulletSpeed: 6.5 * tilesPerSec, AimsWeapon: true,
		Levels: [maxLevel]TowerLevel{
			{Cost: 100, Range: 2.5 * TileSize, Cooldown: 70, Damage: 22, Splash: 1.125 * TileSize},
			{Cost: 110, Range: 2.75 * TileSize, Cooldown: 62, Damage: 36, Splash: 1.25 * TileSize},
			{Cost: 170, Range: 3 * TileSize, Cooldown: 54, Damage: 55, Splash: 1.4 * TileSize},
		},
	},
	TowerTesla: {
		Key: "tesla", Price: 70,
		Look: TowerTesla,
		Name: "Şimşek", Desc: "Zincirleme seker, yer + hava",
		Attack: attackChain, Hits: hitBoth,
		Levels: [maxLevel]TowerLevel{
			{Cost: 125, Range: 2.75 * TileSize, Cooldown: 54, Damage: 16, Chain: 3},
			{Cost: 120, Range: 3 * TileSize, Cooldown: 48, Damage: 24, Chain: 4},
			{Cost: 190, Range: 3.25 * TileSize, Cooldown: 42, Damage: 36, Chain: 5},
		},
	},
	TowerMage: {
		Key: "mage", Price: 90,
		Look: TowerMage,
		Name: "Büyücü", Desc: "Çok uzun menzil, ağır vuruş",
		Hits: hitBoth, BulletSpeed: 10 * tilesPerSec,
		Levels: [maxLevel]TowerLevel{
			{Cost: 150, Range: 4.5 * TileSize, Cooldown: 100, Damage: 65},
			{Cost: 160, Range: 5 * TileSize, Cooldown: 90, Damage: 110},
			{Cost: 260, Range: 5.5 * TileSize, Cooldown: 80, Damage: 180},
		},
	},
	TowerMissile: {
		Key: "missile", Price: 40,
		Look: TowerMissile,
		Name: "Füze", Desc: "Sadece hava, alan hasarı",
		Hits: hitAir, BulletSpeed: 8 * tilesPerSec, AimsWeapon: true, AimsProjectile: true,
		Levels: [maxLevel]TowerLevel{
			{Cost: 90, Range: 3.5 * TileSize, Cooldown: 36, Damage: 18, Splash: 0.9 * TileSize},
			{Cost: 100, Range: 4 * TileSize, Cooldown: 30, Damage: 28, Splash: 1 * TileSize},
			{Cost: 160, Range: 4.5 * TileSize, Cooldown: 26, Damage: 44, Splash: 1.15 * TileSize},
		},
	},
	TowerShock: {
		Key: "shock", Price: 50,
		Look: TowerShock,
		Name: "Şok", Desc: "Çevresini yavaşlatır",
		Attack: attackPulse, Hits: hitBoth,
		Levels: [maxLevel]TowerLevel{
			{Cost: 80, Range: 1.75 * TileSize, Cooldown: 80, Damage: 5, Slow: 0.6, SlowTicks: TPS * 3 / 2},
			{Cost: 90, Range: 2 * TileSize, Cooldown: 72, Damage: 9, Slow: 0.5, SlowTicks: TPS * 2},
			{Cost: 150, Range: 2.25 * TileSize, Cooldown: 64, Damage: 15, Slow: 0.4, SlowTicks: TPS * 5 / 2},
		},
	},
	TowerPoison: {
		Key: "poison", Price: 70,
		Look: TowerPoison,
		Name: "Zehir", Desc: "Alanı zehirler, zırhı deler",
		Hits: hitBoth, BulletSpeed: 6 * tilesPerSec, AimsWeapon: true,
		ImpactTint: [3]float32{0.55, 1, 0.35}, // paketteki beyaz patlama zehir yeşili olsun
		Levels: [maxLevel]TowerLevel{
			{Cost: 110, Range: 2.75 * TileSize, Cooldown: 80, Damage: 6, Splash: 1 * TileSize, Poison: 8, PoisonTicks: TPS * 3},
			{Cost: 120, Range: 3 * TileSize, Cooldown: 72, Damage: 10, Splash: 1.15 * TileSize, Poison: 14, PoisonTicks: TPS * 3},
			{Cost: 190, Range: 3.25 * TileSize, Cooldown: 64, Damage: 16, Splash: 1.3 * TileSize, Poison: 22, PoisonTicks: TPS * 4},
		},
	},
	TowerBallista: {
		Key: "ballista", Price: 90,
		Look: TowerBallista,
		Name: "Balista", Desc: "Sıradaki düşmanları deler",
		Attack: attackPierce, Hits: hitBoth, BulletSpeed: 14 * tilesPerSec,
		AimsWeapon: true, AimsProjectile: true,
		Levels: [maxLevel]TowerLevel{
			{Cost: 140, Range: 4 * TileSize, Cooldown: 90, Damage: 40, Pierce: 3},
			{Cost: 140, Range: 4.5 * TileSize, Cooldown: 80, Damage: 65, Pierce: 4},
			{Cost: 230, Range: 5 * TileSize, Cooldown: 70, Damage: 100, Pierce: 6},
		},
	},
	TowerIce: {
		Key: "ice", Price: 80,
		Look: TowerMage, Tint: [3]float32{0.9, 1.2, 1.5},
		Name: "Buz", Desc: "Vurduğunu dondurur",
		Hits: hitBoth, BulletSpeed: 9 * tilesPerSec,
		Levels: [maxLevel]TowerLevel{
			{Cost: 120, Range: 3 * TileSize, Cooldown: 90, Damage: 12, FreezeTicks: TPS * 4 / 5},
			{Cost: 130, Range: 3.25 * TileSize, Cooldown: 80, Damage: 20, FreezeTicks: TPS * 11 / 10},
			{Cost: 210, Range: 3.5 * TileSize, Cooldown: 70, Damage: 32, FreezeTicks: TPS * 3 / 2},
		},
	},
	TowerSniper: {
		Key: "sniper", Price: 120,
		Look: TowerArrow, Tint: [3]float32{0.55, 0.6, 0.8},
		Name: "Nişancı", Desc: "En güçlüyü vurur, çok uzak",
		Hits: hitBoth, BulletSpeed: 20 * tilesPerSec, AimsWeapon: true, AimsProjectile: true,
		Target: targetStrongest,
		Levels: [maxLevel]TowerLevel{
			{Cost: 160, Range: 7 * TileSize, Cooldown: 150, Damage: 120},
			{Cost: 170, Range: 8 * TileSize, Cooldown: 135, Damage: 200},
			{Cost: 270, Range: 9 * TileSize, Cooldown: 120, Damage: 320},
		},
	},
	TowerTotem: {
		Key: "totem", Price: 100,
		Look: TowerTesla, Tint: [3]float32{1.35, 1.1, 0.45},
		Name: "Totem", Desc: "Yakın kulelerin hasarı artar",
		Attack: attackNone,
		Levels: [maxLevel]TowerLevel{
			{Cost: 130, Range: 1.5 * TileSize, Buff: 0.2},
			{Cost: 140, Range: 1.75 * TileSize, Buff: 0.35},
			{Cost: 220, Range: 2 * TileSize, Buff: 0.5},
		},
	},
	// Bombacı: eskiden "Maden"di. Key "mine" olarak kaldı ki kayıt
	// dosyalarındaki eski satın alma ve kilitler yeni kuleye geçsin.
	TowerBomber: {
		Key: "mine", Price: 60,
		Look: TowerPoison, Tint: [3]float32{1.4, 1.15, 0.45},
		Name: "Bombacı", Desc: "Uzağa bomba fırlatır, geniş alan",
		Hits: hitGround, BulletSpeed: 4.5 * tilesPerSec, AimsWeapon: true, Lob: true,
		ImpactTint: [3]float32{1.5, 0.75, 0.3}, // turuncu patlama
		Levels: [maxLevel]TowerLevel{
			{Cost: 90, Range: 3.5 * TileSize, Cooldown: 110, Damage: 30, Splash: 1.3 * TileSize},
			{Cost: 100, Range: 3.9 * TileSize, Cooldown: 100, Damage: 50, Splash: 1.5 * TileSize},
			{Cost: 150, Range: 4.3 * TileSize, Cooldown: 90, Damage: 80, Splash: 1.7 * TileSize},
		},
	},
	// Kışla: askerleri en yakın yol karosunda toplanır. Range, askerlerin
	// düşmana atıldığı alanı göstermek içindir (unitEngageRange).
	TowerBarracks: {
		Key: "barracks", Price: 80,
		Look: TowerArrow, Tint: [3]float32{1.15, 0.85, 0.7},
		Name: "Kışla", Desc: "Askerleri yer düşmanını durdurur",
		Attack: attackUnits, Hits: hitGround,
		Levels: [maxLevel]TowerLevel{
			{Cost: 70, Range: unitEngageRange, Cooldown: unitCooldown, Damage: 11, Units: 2, UnitHP: 100},
			{Cost: 90, Range: unitEngageRange, Cooldown: unitCooldown, Damage: 18, Units: 2, UnitHP: 170},
			{Cost: 160, Range: unitEngageRange, Cooldown: unitCooldown, Damage: 26, Units: 3, UnitHP: 280},
		},
	},
}

// Spec, türün özelliklerini döndürür.
func (k TowerKind) Spec() TowerSpec { return towerSpecs[k] }

// BuildCost, türün kurulum bedeli (I. seviye).
func (k TowerKind) BuildCost() int { return towerSpecs[k].Levels[0].Cost }

// CanHit, bu türün saldırısı düşmana hasar verebilir mi? Hem hedef
// seçiminde hem alan/zincir/dalga hasarında kullanılır; kural tek yerde durur.
func (k TowerKind) CanHit(e *Enemy) bool {
	if e.Phased() {
		return false // görünmez hayalet hedef alınamaz
	}
	if e.Flying() {
		return k.Spec().Hits&hitAir != 0
	}
	return k.Spec().Hits&hitGround != 0
}

// Tower, haritaya yerleştirilmiş bir kule.
type Tower struct {
	Kind     TowerKind
	Level    int // 0 = I, 1 = II, 2 = III
	TX, TY   int
	Pos      geom.Vec // karonun merkezi; menzil buradan ölçülür
	Angle    float64  // silahın baktığı yön (radyan)
	FireAge  int      // son atıştan beri geçen tick (animasyon için)
	Age      int      // kurulduğundan beri geçen tick (bekleme animasyonu için)
	Invested int      // kuruluş + yükseltmelere harcanan toplam altın

	// Target, kulenin menzildekiler arasından kimi seçtiği. Türün
	// varsayılanıyla başlar; oyuncu seçili kulede değiştirebilir.
	Target targetMode

	// Dealt ve Kills, kulenin bu oyunda verdiği hasar ve öldürdüğü düşman
	// sayısı (bkz. stats.go). Zehir ve kışla askerleri de kuleye sayılır.
	Dealt float64
	Kills int

	// Branch, III. seviyede seçilen dal (0 ya da 1; bkz. branches.go).
	// II. seviyeden III'e yükseltme başlarken seçilir.
	Branch int

	cooldown int
	buff     float64 // totemlerden gelen hasar artışı; Game her tick yeniden hesaplar

	// İnşaat: work > 0 iken kule kuruluyor ya da yükseltiliyor ve ateş
	// etmez. upgrading ise iş bitince Level bir artar.
	work, workTotal int
	upgrading       bool

	life float64 // kulenin canı: 1 = sapasağlam, 0 = yıkılır

	envRange   float64 // havanın menzil çarpanı (0 = 1); Game her tick kurar
	stunTicks  int     // lanetçinin susturması: kalan tick (susmuş kule ateş etmez)
	stunImmune int     // susturma bitince yeniden susturulamayacağı kalan tick

	// Kışla: askerlerin toplandığı yer (en yakın yol karosu) ve
	// askerlerin en son güçlendirildiği seviye.
	Rally     geom.Vec
	rallySet  bool
	unitLevel int
}

// NewTower, (tx, ty) karesine yukarı bakan, hazır I. seviye bir kule
// koyar. Oyunda kule önce inşa edilir: bkz. StartConstruction.
func NewTower(kind TowerKind, tx, ty int) *Tower {
	return &Tower{
		Kind: kind, TX: tx, TY: ty, Pos: tileCenter(tx, ty),
		Angle:    -math.Pi / 2,
		FireAge:  fireAnimTicks, // animasyon "bitmiş" başlasın
		Invested: kind.BuildCost(),
		Target:   kind.Spec().Target,
		life:     1,
	}
}

// CanRetarget, oyuncu bu kulenin hedeflemesini değiştirebilir mi? Totem
// ve kışla kimseyi hedef almaz; şok dalgası menzildeki herkesi vurur.
func (k TowerKind) CanRetarget() bool {
	return !k.Support() && k.Spec().Attack != attackPulse
}

// CycleTarget, kuleyi sıradaki hedefleme moduna geçirir.
func (t *Tower) CycleTarget() { t.Target = t.Target.next() }

// Life, kulenin canı (0..1).
func (t *Tower) Life() float64 { return t.life }

// Wear, kuleyi bir tick yıpratır. Kurulan ya da yükseltilen kule
// yıpranmaz (iskelede bekler). Kule yıkılacaksa true döner.
func (t *Tower) Wear() bool { return t.wear(1) }

// wear, Wear gibi; kule rate kat hızlı yıpranır (kavurucu sıcakta 2).
func (t *Tower) wear(rate float64) bool {
	if t.Busy() {
		return false
	}
	t.life = max(0, t.life-rate/towerLifeTicks)
	return t.life == 0
}

// RepairCost, canı doldurmanın bedeli (can tamsa 0). Yukarı yuvarlanır:
// en ufak çizik de en az 1 altın.
func (t *Tower) RepairCost() int {
	return int(math.Ceil(float64(t.Invested) * (1 - t.life) * repairRate))
}

// Repair, kulenin canını doldurur. Parayı çağıran düşer.
func (t *Tower) Repair() { t.life = 1 }

// Batter, kuleye dışarıdan (kuşatmacının taşı) d kadar can kaybettirir.
// Kule yıkılacaksa true döner.
func (t *Tower) Batter(d float64) bool {
	t.life = max(0, t.life-d)
	return t.life == 0
}

// Stun, kuleyi ticks boyunca susturur. Zaten susmuş ya da yeni çözülmüş
// (bağışık) kule susturulamaz; böylece birkaç lanetçi bir kuleyi sonsuza
// dek kilitleyemez. Susturma tuttuysa true döner.
func (t *Tower) Stun(ticks int) bool {
	if ticks <= 0 || t.stunTicks > 0 || t.stunImmune > 0 {
		return false
	}
	t.stunTicks = ticks
	return true
}

// Stunned, kule şu an susturulmuş mu?
func (t *Tower) Stunned() bool { return t.stunTicks > 0 }

// StartConstruction, kuleyi inşaat hâline sokar: workTicks[0] sonra hazır olur.
func (t *Tower) StartConstruction() { t.startWork(workTicks[0], false) }

func (t *Tower) startWork(ticks int, upgrading bool) {
	t.work, t.workTotal, t.upgrading = ticks, ticks, upgrading
}

// Busy, kule kuruluyor ya da yükseltiliyor mu? (o sırada ateş etmez)
func (t *Tower) Busy() bool { return t.work > 0 }

// Upgrading, kule şu an yükseltiliyor mu? (ilk kurulum değil)
func (t *Tower) Upgrading() bool { return t.Busy() && t.upgrading }

// WorkProgress, süren işin ne kadarının bittiği (0..1).
func (t *Tower) WorkProgress() float64 {
	if !t.Busy() {
		return 1
	}
	return 1 - float64(t.work)/float64(t.workTotal)
}

// WorkLeft, süren işin bitmesine kalan süre (tick).
func (t *Tower) WorkLeft() int { return t.work }

// Stats, kulenin şu anki seviyesindeki değerleri.
func (t *Tower) Stats() TowerLevel {
	s := levelStats(t.Kind, t.Level, t.Branch)
	s.Range *= or1(t.envRange) // sis menzili kısaltır
	return s
}

// Buff, totemlerden gelen hasar artışı (0.35 = %35).
func (t *Tower) Buff() float64 { return t.buff }

// damageScale, totem etkisiyle kulenin hasar çarpanı.
func (t *Tower) damageScale() float64 { return 1 + t.buff }

// Support, tür kendisi saldırmayan bir kule mi (totem, kışla)?
func (k TowerKind) Support() bool {
	a := k.Spec().Attack
	return a == attackNone || a == attackUnits
}

// Active, kule etkisini gösteriyor mu (kurulmuş ya da yükseltiliyor)?
// İlk kurulumu bitmemiş totem güç vermez.
func (t *Tower) Active() bool { return !t.Busy() || t.upgrading }

// CanUpgrade, bir üst seviye var mı ve kule şu an boşta mı?
func (t *Tower) CanUpgrade() bool { return t.Level+1 < maxLevel && !t.Busy() }

// MaxLevel, kule en üst seviyede mi?
func (t *Tower) MaxLevel() bool { return t.Level+1 >= maxLevel }

// UpgradeCost, bir üst seviyenin bedeli (son seviyede 0).
func (t *Tower) UpgradeCost() int {
	if t.MaxLevel() {
		return 0
	}
	return t.Kind.Spec().Levels[t.Level+1].Cost
}

// UpgradeBranch, III. seviyeye b. dalla yükseltmeyi başlatır.
func (t *Tower) UpgradeBranch(b int) {
	if !t.needsBranch() {
		return
	}
	t.Branch = b
	t.Upgrade()
}

// Upgrade, yükseltmeyi başlatır: bedel hemen yatırılır, Level ise
// workTicks süre sonra artar. Parayı çağıran düşer.
func (t *Tower) Upgrade() {
	if !t.CanUpgrade() {
		return
	}
	t.Invested += t.UpgradeCost()
	t.startWork(workTicks[t.Level+1], true)
}

// SellValue, kule satılınca geri verilecek altın. Kurulumu bitmemiş
// kule satılırsa bu bir iptaldir: bedelin tamamı geri verilir.
func (t *Tower) SellValue() int {
	if t.Busy() && !t.upgrading {
		return t.Invested
	}
	// Yıpranmış kule daha az eder: yoksa onarmak yerine satıp yeniden
	// kurmak hep daha kârlı olurdu.
	return int(math.Round(float64(t.Invested) * sellRefund * t.life))
}

// WeaponPos, silahın (ve merminin çıktığı noktanın) dünya konumu.
// Kaide seviyeyle uzadığı için silah da seviyeyle yukarı çıkar.
func (t *Tower) WeaponPos() geom.Vec {
	return t.Pos.Add(geom.Vec{Y: weaponOffsetY - float64(t.Level*weaponLiftPerLevel)})
}

// Update, hedefe döner ve hazırsa saldırır. Mermi atan kuleler yeni
// mermiyi, anında etki eden kuleler (zincir, dalga) çizilecek efektleri
// döndürür; hasarı da kendileri uygular.
func (t *Tower) Update(enemies []*Enemy) (*Projectile, []*Effect) {
	t.Age++
	if t.Busy() {
		return nil, t.updateWork()
	}
	if t.Kind.Support() {
		return nil, nil // totem saldırmaz; etkileri Game'de
	}
	if t.stunImmune > 0 {
		t.stunImmune--
	}
	if t.stunTicks > 0 { // susmuş: dolum da durur
		if t.stunTicks--; t.stunTicks == 0 {
			t.stunImmune = stunImmuneTicks
		}
		return nil, nil
	}
	if t.cooldown > 0 {
		t.cooldown--
	}
	if t.FireAge < fireAnimTicks {
		t.FireAge++
	}
	spec, stats := t.Kind.Spec(), t.Stats()

	target := t.findTarget(enemies, stats.Range, t.Target)
	if target == nil {
		return nil, nil
	}
	if spec.AimsWeapon {
		t.Angle = target.HitPos().Sub(t.WeaponPos()).Angle()
	}

	if t.cooldown > 0 {
		return nil, nil
	}
	t.cooldown = stats.Cooldown
	t.FireAge = 0
	switch spec.Attack {
	case attackChain:
		return nil, t.chain(target, enemies)
	case attackPulse:
		return nil, t.pulse(enemies)
	default:
		return newProjectile(t.WeaponPos(), target, t), nil
	}
}

// updateWork, inşaatı bir tick ilerletir. Bitince (yükseltmeyse seviye
// artar) iskeleyi örten bitiş tozunu döndürür.
func (t *Tower) updateWork() []*Effect {
	t.work--
	if t.work > 0 {
		return nil
	}
	if t.upgrading {
		t.Level++
		t.upgrading = false
		t.life = 1 // yükseltme kuleyi yeniler
	}
	t.cooldown, t.FireAge = 0, fireAnimTicks
	fx := []*Effect{{Style: effectPoof, Pos: t.Pos, Kind: t.Kind, Level: t.Level, Life: poofTicks}}
	if t.Level > 0 { // yükseltme bitti: kulenin dibinden yükselen ışık
		fx = append(fx, &Effect{Style: effectSprite, Sprite: fxLevelUp, Pos: t.Pos.Add(geom.Vec{Y: TileSize / 2})})
	}
	return fx
}

// findTarget, menzildeki ve vurulabilen düşmanlar arasından kulenin
// hedefleme biçimine göre birini seçer.
func (t *Tower) findTarget(enemies []*Enemy, rng float64, mode targetMode) *Enemy {
	var target *Enemy
	for _, e := range enemies {
		if !e.Active() || !t.Kind.CanHit(e) || t.Pos.Dist(e.Pos) > rng {
			continue
		}
		if target == nil || t.betterTarget(e, target, mode) {
			target = e
		}
	}
	return target
}

// betterTarget, a hedef olarak b'den daha mı uygun? Modun ölçütü eşit
// çıkarsa yolda daha ilerideki seçilir: kaçmak üzere olan hep önceliklidir.
func (t *Tower) betterTarget(a, b *Enemy, mode targetMode) bool {
	switch mode {
	case targetStrongest:
		if a.HP != b.HP {
			return a.HP > b.HP
		}
	case targetLast:
		if a.Progress() != b.Progress() {
			return a.Progress() < b.Progress()
		}
	case targetClosest:
		if da, db := t.Pos.Dist(a.Pos), t.Pos.Dist(b.Pos); da != db {
			return da < db
		}
	}
	return a.Progress() > b.Progress()
}

// chain, yıldırımı ilk hedeften başlatıp en yakın vurulmamış düşmana
// sektirir. Her düşman en çok bir kez vurulur; her sekmede hasar azalır.
func (t *Tower) chain(first *Enemy, enemies []*Enemy) []*Effect {
	stats := t.Stats()
	var fx []*Effect
	hit := make(map[*Enemy]bool, stats.Chain)
	from, h := t.WeaponPos(), t.hitFx()
	for e := first; e != nil && len(hit) < stats.Chain; e = t.nextInChain(e, enemies, hit) {
		hit[e] = true
		to := e.HitPos()
		h.apply(e)
		fx = append(fx,
			&Effect{Style: effectBolt, From: from, Pos: to, Kind: t.Kind, Level: t.Level, Life: boltTicks},
			&Effect{Style: effectImpact, Pos: to, Kind: t.Kind, Level: t.Level},
		)
		from, h.damage = to, h.damage*chainFalloff
	}
	return fx
}

// nextInChain, from'a chainRange içinde en yakın, vurulabilen ve henüz
// vurulmamış düşman (yoksa nil).
func (t *Tower) nextInChain(from *Enemy, enemies []*Enemy, hit map[*Enemy]bool) *Enemy {
	var next *Enemy
	best := chainRange
	for _, e := range enemies {
		if hit[e] || !e.Active() || !t.Kind.CanHit(e) {
			continue
		}
		if d := e.HitPos().Dist(from.HitPos()); d <= best {
			best, next = d, e
		}
	}
	return next
}

// pulse, menzildeki bütün düşmanlara hasar verir ve onları yavaşlatır.
func (t *Tower) pulse(enemies []*Enemy) []*Effect {
	stats, h := t.Stats(), t.hitFx()
	for _, e := range enemies {
		if e.Active() && t.Kind.CanHit(e) && t.Pos.Dist(e.Pos) <= stats.Range {
			h.apply(e)
		}
	}
	return []*Effect{{Style: effectPulse, Pos: t.Pos, Radius: stats.Range, Kind: t.Kind, Level: t.Level, Life: pulseTicks}}
}
