package game

import (
	"cmp"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// EnemyKind, düşman türü. Can ve hız dalgadan (WaveSpec) gelir; tür
// bunları çarpanlarla değiştirir ve görünüşü, uçup uçmadığını ve özel
// yeteneğini (zırh, iyileştirme, bölünme...) belirler.
type EnemyKind int

const (
	// Yerdekiler
	EnemyLeafbug EnemyKind = iota
	EnemyScorpion
	EnemyFirebug
	EnemyMagmaCrab
	// Uçanlar
	EnemyVoidButterfly
	EnemyFirewasp
	EnemyLocust
	EnemyClampbeetle
	// Varyantlar: paketteki görselleri renk ve boyla yeniden kullanırlar.
	EnemyArmored  // zırhlı: her vuruştan hasar düşer
	EnemyRunner   // koşucu: çok hızlı, canı az
	EnemyHealer   // şifacı: çevresindekileri iyileştirir
	EnemySplitter // bölünen: ölünce kıvılcımlara ayrılır
	EnemySpark    // kıvılcım: bölünenden çıkar (dalgada tek başına gelmez)
	EnemySwarm    // çekirge sürüsü: uçan, çok sayıda ve zayıf
	EnemyBoss     // dev yengeç: her bossEvery. dalgada gelir
	EnemyShielded // kalkanlı: ilk birkaç vuruşu tamamen savar
	EnemyPhantom  // hayalet: uçan, ara ara görünmez olur (vurulamaz)
	EnemyEnraged  // öfkeli: canı yarının altına inince hızlanır
	EnemyBlazing  // alev ruhu: yavaşlatılamaz, dondurulamaz

	// Karakter paketlerinden gelen düşmanlar: kendi görselleri var.
	EnemyOrc          // ork savaşçı: iri, yavaş, zırhlı
	EnemySlime        // balçık: ölünce iki küçük balçığa bölünür
	EnemySlimelet     // küçük balçık: balçıktan çıkar (dalgada tek başına gelmez)
	EnemyDemon        // iblis: çok hızlı, ilk iki vuruşu kalkanla savar
	EnemyBloodMonster // kan canavarı: zehirlenmedikçe canı yenilenir

	// Kulelere ve askerlere karşı yetenekli düşmanlar (bkz. enemyskills.go).
	EnemyHexer  // lanetçi: yakındaki bir kuleyi bir süre susturur
	EnemyLeaper // sıçrayan balçık: yolunu kesen askerin üstünden atlar
	EnemySiege  // kuşatma orku: yakındaki kulelere taş fırlatıp yıpratır

	// Bölüm sonu bossları: her haritanın son dalgasında tek başına gelir
	// (MapDef.Boss). Hepsi dev, parlayan ve kendine özgü yetenekli.
	EnemyBossLeaf    // Yaprak Ana: Yeşil Çayır
	EnemyBossSting   // Akrep Şah: Yılan Vadisi
	EnemyBossWasp    // Kızıl Arı: Sonbahar Ormanı
	EnemyBossGranite // Granit Dev: Kayalık Geçit
	EnemyBossFrost   // Ayaz Kanat: Buzul Tepeleri
	EnemyBossMagma   // Magma Lordu: Volkan Ağzı
	EnemyBossDungeon // Zindan Efendisi: Karanlık Zindan

	enemyKindCount // her zaman en sonda kalmalı
)

// EnemySpec, bir düşman türünün sabit özellikleri. Çarpanlarda 0 "1"
// demektir; böylece sade türler sadece Name/Look yazar.
type EnemySpec struct {
	Name   string
	Tag    string // panelde adın yanında: "uçan", "zırhlı"...
	Flying bool   // uçanları sadece havayı vurabilen kuleler hedefler

	// Görünüş: hangi türün görseli, hangi renk ve boyda çizileceği.
	Look  EnemyKind
	Tint  [3]float32 // R, G, B çarpanı; sıfırsa boyanmaz
	Scale float64

	// Dalga değerlerinin çarpanları.
	HP, Speed, Count, Reward float64

	Armor      float64   // her vuruştan düşülen hasar (en az minArmorDamage oranı geçer)
	Heal       float64   // her healTicks'te çevresindekilere azami canın bu oranı kadar can
	SplitInto  EnemyKind // ölünce bu türe bölünür (SplitCount > 0 ise)
	SplitCount int
	Lives      int     // kaçarsa götürdüğü can (0 = 1)
	Freeze     float64 // dondurma süresinin çarpanı (boss daha kısa donar)

	Shield      int     // ilk bu kadar vuruşu tamamen savar (zehir kalkanı aşar)
	Phase       bool    // ara ara görünmez olur: o sırada hedef alınamaz, vurulamaz
	Enrage      float64 // canı enrageAt'in altına inince hızı bu kadarla çarpılır
	Unstoppable bool    // yavaşlatma ve dondurma işlemez
	Regen       float64 // saniyede azami canın bu oranı kadar iyileşir (zehirliyken durur)

	Hex   bool // lanetçi: ara ara menzildeki bir kuleyi susturur
	Leap  bool // sıçrayan: asker yolunu kesince üstünden atlar
	Siege bool // kuşatmacı: ara ara menzildeki bir kuleye taş fırlatır

	Boss    bool     // boss: adı kırmızı yazılır, ölümü yer sarsar
	Chapter bool     // bölüm sonu bossu: parlar, ekranın altında can çubuğu çıkar
	Aura    [3]uint8 // bölüm sonu bossunun parıltı rengi
}

// Özel yeteneklerin ortak ayarları.
const (
	minArmorDamage = 0.25           // zırh, hasarın en çok %75'ini tutar
	healRadius     = 1.5 * TileSize // şifacının etki alanı
	healTicks      = TPS            // şifacı saniyede bir iyileştirir
	splitHPShare   = 0.3            // her parçanın canı, bölünenin azami canına oranla
	bossEvery      = 5              // her 5. dalga boss dalgasıdır

	// Çözülen düşman bu kadar süre yeniden donmaz; yoksa birkaç buz
	// kulesi bir düşmanı sonsuza dek yerinde tutabilirdi.
	freezeImmuneTicks = TPS / 2

	phaseCycle = TPS * 3 // hayaletin döngüsü: 2 sn görünür, 1 sn görünmez
	phaseTicks = TPS
	enrageAt   = 0.5 // öfkeli, canı bu oranın altına inince hızlanır

	// Sıçrayan: leapTicks boyunca leapDist yol alır, havadayken tutulamaz;
	// iki sıçrama arasında leapEvery bekler (askerler onu biraz oyalar).
	leapDist   = 1.75 * TileSize
	leapTicks  = TPS / 2
	leapHeight = 28.0 // sıçramanın tepe yüksekliği (piksel)
	leapEvery  = 3 * TPS
)

var enemySpecs = [enemyKindCount]EnemySpec{
	EnemyLeafbug:       {Name: "Yaprak Böceği", Look: EnemyLeafbug},
	EnemyScorpion:      {Name: "Akrep", Look: EnemyScorpion},
	EnemyFirebug:       {Name: "Ateş Böceği", Look: EnemyFirebug},
	EnemyMagmaCrab:     {Name: "Magma Yengeci", Look: EnemyMagmaCrab},
	EnemyVoidButterfly: {Name: "Boşluk Kelebeği", Tag: "uçan", Flying: true, Look: EnemyVoidButterfly},
	EnemyFirewasp:      {Name: "Ateş Eşekarısı", Tag: "uçan", Flying: true, Look: EnemyFirewasp},
	EnemyLocust:        {Name: "Çekirge", Tag: "uçan", Flying: true, Look: EnemyLocust},
	EnemyClampbeetle:   {Name: "Kıskaç Böceği", Tag: "uçan", Flying: true, Look: EnemyClampbeetle},

	EnemyArmored: {
		Name: "Zırhlı Yengeç", Tag: "zırhlı", Look: EnemyMagmaCrab,
		Tint: [3]float32{0.75, 0.85, 1.05}, Scale: 1.15,
		HP: 1.1, Speed: 0.8, Count: 0.8, Reward: 1.5, Armor: 6,
	},
	EnemyRunner: {
		Name: "Koşucu Akrep", Tag: "hızlı", Look: EnemyScorpion,
		Tint: [3]float32{1.25, 1.1, 0.5}, Scale: 0.8,
		HP: 0.45, Speed: 1.8, Count: 1.3,
	},
	EnemyHealer: {
		Name: "Şifacı Böcek", Tag: "şifacı", Look: EnemyLeafbug,
		Tint: [3]float32{0.7, 1.3, 0.8}, Scale: 1.1,
		HP: 0.9, Count: 0.6, Reward: 2, Heal: 0.05,
	},
	EnemySplitter: {
		Name: "Bölünen Böcek", Tag: "bölünür", Look: EnemyFirebug,
		Tint: [3]float32{1.1, 0.7, 1.2}, Scale: 1.2,
		HP: 1.2, Speed: 0.85, Count: 0.6, Reward: 1.5,
		SplitInto: EnemySpark, SplitCount: 3,
	},
	EnemySpark: {
		Name: "Kıvılcım", Look: EnemyFirebug,
		Tint: [3]float32{1.3, 0.9, 0.6}, Scale: 0.6,
		Speed: 1.3, Reward: 0.3,
	},
	EnemySwarm: {
		Name: "Çekirge Sürüsü", Tag: "uçan", Flying: true, Look: EnemyLocust,
		Tint: [3]float32{0.9, 1.1, 0.7}, Scale: 0.75,
		HP: 0.35, Speed: 1.2, Count: 2.2, Reward: 0.4,
	},
	EnemyBoss: {
		Name: "Dev Yengeç", Tag: "BOSS", Look: EnemyMagmaCrab,
		Tint: [3]float32{1.2, 0.6, 0.55}, Scale: 1.8,
		HP: 12, Speed: 0.55, Reward: 10, Lives: 5, Freeze: 0.4, Boss: true,
	},
	EnemyShielded: {
		Name: "Kalkanlı Akrep", Tag: "kalkanlı", Look: EnemyScorpion,
		Tint: [3]float32{0.7, 0.9, 1.35}, Scale: 1.1,
		HP: 0.9, Speed: 0.9, Count: 0.8, Reward: 1.5, Shield: 3,
	},
	EnemyPhantom: {
		Name: "Hayalet Kelebek", Tag: "hayalet", Flying: true, Look: EnemyVoidButterfly,
		Tint: [3]float32{0.8, 0.9, 1.2}, Scale: 0.9,
		HP: 0.9, Speed: 1.1, Count: 0.8, Reward: 1.5, Phase: true,
	},
	EnemyEnraged: {
		Name: "Öfkeli Böcek", Tag: "öfkeli", Look: EnemyLeafbug,
		Tint: [3]float32{1.35, 0.75, 0.6}, Scale: 1.05,
		HP: 1.2, Speed: 0.85, Count: 0.8, Reward: 1.3, Enrage: 2,
	},
	EnemyBlazing: {
		Name: "Alev Ruhu", Tag: "durdurulamaz", Look: EnemyFirebug,
		Tint: [3]float32{1.5, 1.05, 0.45}, Scale: 0.95,
		HP: 0.9, Speed: 1.15, Reward: 1.3, Unstoppable: true,
	},

	EnemyOrc: {
		Name: "Ork Savaşçı", Tag: "zırhlı", Look: EnemyOrc,
		HP: 1.6, Speed: 0.75, Count: 0.7, Reward: 1.6, Armor: 4,
	},
	EnemySlime: {
		Name: "Balçık", Tag: "bölünür", Look: EnemySlime, Scale: 1.3,
		Speed: 0.8, Count: 0.7, Reward: 1.2,
		SplitInto: EnemySlimelet, SplitCount: 2,
	},
	EnemySlimelet: {
		Name: "Küçük Balçık", Look: EnemySlime,
		Tint: [3]float32{0.8, 1.2, 0.8}, Scale: 0.85,
		Speed: 1.15, Reward: 0.4,
	},
	EnemyDemon: {
		Name: "İblis", Tag: "kalkanlı", Look: EnemyDemon,
		HP: 0.75, Speed: 1.45, Reward: 1.4, Shield: 2,
	},
	EnemyBloodMonster: {
		Name: "Kan Canavarı", Tag: "yenilenir", Look: EnemyBloodMonster, Scale: 1.1,
		HP: 1.3, Speed: 0.85, Count: 0.7, Reward: 1.5, Regen: 0.04,
	},

	EnemyHexer: {
		Name: "Lanetçi", Tag: "kule susturur", Look: EnemyDemon,
		Tint: [3]float32{0.75, 0.55, 1.45}, Scale: 1.05,
		HP: 1.0, Speed: 0.85, Count: 0.6, Reward: 1.8, Hex: true,
	},
	EnemyLeaper: {
		Name: "Sıçrayan Balçık", Tag: "sıçrar", Look: EnemySlime,
		Tint: [3]float32{1.35, 1.2, 0.55},
		HP:   0.8, Speed: 1.1, Count: 0.9, Reward: 1.3, Leap: true,
	},
	EnemySiege: {
		Name: "Kuşatma Orku", Tag: "taş atar", Look: EnemyOrc,
		Tint: [3]float32{0.95, 0.8, 0.6}, Scale: 1.2,
		HP: 1.5, Speed: 0.7, Count: 0.6, Reward: 1.8, Armor: 2, Siege: true,
	},

	// Bölüm sonu bossları: dev yengeçten (12 kat can, 1.8 boy) çok daha
	// iri ve dayanıklı. Kaçarlarsa chapterBossLives can götürürler.
	EnemyBossLeaf: chapterBoss(EnemySpec{
		Name: "Yaprak Ana", Tag: "öfkeli", Look: EnemyLeafbug,
		Tint: [3]float32{0.8, 1.4, 0.55}, Aura: [3]uint8{120, 255, 110},
		HP: 30, Enrage: 1.6,
	}),
	EnemyBossSting: chapterBoss(EnemySpec{
		Name: "Akrep Şah", Tag: "kalkanlı", Look: EnemyScorpion,
		Tint: [3]float32{1.4, 1.1, 0.45}, Aura: [3]uint8{255, 215, 80},
		HP: 32, Shield: 10,
	}),
	EnemyBossWasp: chapterBoss(EnemySpec{
		Name: "Kızıl Arı", Tag: "uçan", Flying: true, Look: EnemyFirewasp,
		Tint: [3]float32{1.45, 0.55, 0.5}, Aura: [3]uint8{255, 90, 70},
		HP: 34, Speed: 0.55, Enrage: 1.5,
	}),
	EnemyBossGranite: chapterBoss(EnemySpec{
		Name: "Granit Dev", Tag: "zırhlı", Look: EnemyMagmaCrab,
		Tint: [3]float32{0.75, 0.8, 0.9}, Aura: [3]uint8{190, 200, 230},
		HP: 32, Speed: 0.38, Armor: 14,
	}),
	EnemyBossFrost: chapterBoss(EnemySpec{
		Name: "Ayaz Kanat", Tag: "hayalet", Flying: true, Look: EnemyVoidButterfly,
		Tint: [3]float32{0.7, 1.05, 1.5}, Aura: [3]uint8{120, 210, 255},
		HP: 36, Speed: 0.5, Phase: true, Unstoppable: true,
	}),
	EnemyBossMagma: chapterBoss(EnemySpec{
		Name: "Magma Lordu", Tag: "durdurulamaz", Look: EnemyFirebug,
		Tint: [3]float32{1.6, 0.85, 0.35}, Aura: [3]uint8{255, 140, 40},
		HP: 38, Armor: 8, Enrage: 1.5, Unstoppable: true,
	}),
	EnemyBossDungeon: chapterBoss(EnemySpec{
		Name: "Zindan Efendisi", Tag: "yenilenir", Look: EnemyDemon,
		Tint: [3]float32{0.8, 0.55, 1.35}, Aura: [3]uint8{170, 90, 255},
		HP: 40, Speed: 0.5, Shield: 8, Regen: 0.015,
	}),
}

// nextChapterBoss, k'dan sonraki bölüm sonu bossu (sonuncudan sonra ilki).
func nextChapterBoss(k EnemyKind) EnemyKind {
	if k++; k >= enemyKindCount || k < EnemyBossLeaf {
		return EnemyBossLeaf
	}
	return k
}

// chapterBossLives, bölüm sonu bossu kaçarsa götürdüğü can.
const chapterBossLives = 10

// chapterBoss, bölüm sonu bosslarının ortak özelliklerini doldurur:
// dev boy, yavaş yürüyüş, büyük ödül, kısa donma. Türe özgü alanlar
// (ad, görünüş, can, yetenek) s'den gelir; s'de verilen hız korunur.
func chapterBoss(s EnemySpec) EnemySpec {
	s.Boss, s.Chapter = true, true
	s.Scale = 2.6
	s.Speed = cmp.Or(s.Speed, 0.45)
	s.Reward = 25
	s.Lives = chapterBossLives
	s.Freeze = 0.25
	return s
}

// or1, sıfır çarpanı 1 sayar.
func or1(v float64) float64 {
	if v == 0 {
		return 1
	}
	return v
}

// LivesCost, düşman kaçarsa oyuncunun kaybettiği can.
func (k EnemyKind) LivesCost() int { return max(1, k.Spec().Lives) }

// Spec, türün özelliklerini döndürür.
func (k EnemyKind) Spec() EnemySpec { return enemySpecs[k] }

// Enemy, yol boyunca yürüyen düşman.
type Enemy struct {
	Kind   EnemyKind
	Pos    geom.Vec
	Dir    geom.Vec // son hareket yönü (birim vektör); sprite yönü için
	HP     float64
	MaxHP  float64
	Speed  float64 // piksel / tick
	Reward int

	Dead    bool // kule tarafından öldürüldü
	Escaped bool // yolun sonuna ulaştı

	Age      int     // doğduğundan beri geçen tick (animasyon için)
	next     int     // sıradaki yol noktasının indeksi
	traveled float64 // yolda katedilen toplam mesafe (piksel)
	route    int     // izlediği rota (Level.Routes içinde)
	routeLen float64 // rotanın uzunluğu: ilerleme çıkışa kalan yolla ölçülür

	slowFactor float64 // yavaşken hız çarpanı (0..1)
	slowTicks  int     // yavaşlığın kalan süresi
	healTimer  int     // şifacı: bir sonraki iyileştirmeye kalan tick

	poisonDPS   float64 // zehrin saniyelik hasarı
	poisonTicks int     // zehrin kalan süresi
	poisonBy    *Tower  // geçerli zehri bırakan kule (istatistik için; nil olabilir)

	freezeTicks int // donukluğun kalan süresi (donukken yürümez)
	immuneTicks int // çözüldükten sonra yeniden donmayacağı süre

	shield int // kalan kalkan (savuşturulacak vuruş sayısı)

	envSpeed   float64 // havanın hız çarpanı (0 = 1); Game her tick kurar
	skillTimer int     // lanetçi/kuşatmacı: yeteneğin dolmasına geçen tick
	leapLeft   int     // sıçrayan: havada kalan tick (0 = yerde)
	leapWait   int     // sıçrayan: bir sonraki sıçramaya kalan tick

	blocker *Unit // yolu kesen kışla askeri (yoksa nil)
}

// Blocked, bir asker düşmanı yolda tutuyor mu?
func (e *Enemy) Blocked() bool { return e.blocker != nil && e.blocker.blocks(e) }

// NewEnemy, düşmanı yolun başına koyar.
func NewEnemy(l *Level, w WaveSpec) *Enemy { return NewEnemyOn(l, 0, w) }

// NewEnemyOn, düşmanı haritanın route. rotasının başına koyar.
func NewEnemyOn(l *Level, route int, w WaveSpec) *Enemy {
	r := l.Routes[route]
	start := r.Waypoints[0]
	return &Enemy{
		route:    route,
		routeLen: r.Length,
		Kind:     w.Kind,
		Pos:      start,
		Dir:      r.Waypoints[1].Sub(start).Normalize(),
		HP:       w.EnemyHP,
		MaxHP:    w.EnemyHP,
		Speed:    w.EnemySpeed,
		Reward:   w.Reward,
		shield:   w.Kind.Spec().Shield,
		next:     1,
	}
}

// Shield, kalan kalkan sayısı (bu kadar vuruş daha savuşturulur).
func (e *Enemy) Shield() int { return e.shield }

// Phased, hayalet şu an görünmez mi? Döngünün son phaseTicks'i
// görünmezdir; yeni çıkan hayalet önce görünür gelir. (Age donukken
// durduğundan donmuş hayalet de hâlinde kalır.)
func (e *Enemy) Phased() bool {
	return e.Kind.Spec().Phase && e.Age%phaseCycle >= phaseCycle-phaseTicks
}

// Enraged, öfkeli düşman öfkelendi mi (canı enrageAt'in altında)?
func (e *Enemy) Enraged() bool {
	return e.Kind.Spec().Enrage > 0 && e.HP < e.MaxHP*enrageAt
}

// Active, düşman hâlâ oyunda mı (ölmedi ve kaçmadı)?
func (e *Enemy) Active() bool { return !e.Dead && !e.Escaped }

// Flying, düşman uçuyor mu?
func (e *Enemy) Flying() bool { return e.Kind.Spec().Flying }

// HitPos, mermilerin nişan aldığı nokta. Pos yerdeki konumdur (gölge);
// uçanların gövdesi flyHeight kadar yukarıda çizilir.
func (e *Enemy) HitPos() geom.Vec {
	switch {
	case e.Flying():
		return e.Pos.Add(geom.Vec{Y: -flyHeight})
	case e.Leaping():
		return e.Pos.Add(geom.Vec{Y: -e.leapArc()})
	}
	return e.Pos
}

// Leaping, sıçrayan şu an havada mı? Havadayken asker onu tutamaz.
func (e *Enemy) Leaping() bool { return e.leapLeft > 0 }

// leapArc, sıçramanın o anki yüksekliği: kalkışta ve inişte 0, ortada
// leapHeight olan bir parabol.
func (e *Enemy) leapArc() float64 {
	p := 1 - float64(e.leapLeft)/leapTicks
	return 4 * leapHeight * p * (1 - p)
}

// startLeap, yolu kesilen sıçrayanı askerin üstünden atlatır. Sıçrayamıyorsa
// (sıçrayan değil ya da yeni sıçradı) false döner ve düşman yolda bekler.
func (e *Enemy) startLeap() bool {
	if !e.Kind.Spec().Leap || e.leapWait > 0 {
		return false
	}
	e.blocker = nil
	e.leapLeft, e.leapWait = leapTicks, leapEvery
	return true
}

// Update, düşmanı bir tick ilerletir.
func (e *Enemy) Update(l *Level) {
	if !e.Active() {
		return
	}
	if e.immuneTicks > 0 {
		e.immuneTicks--
	}
	if e.freezeTicks == 0 {
		e.Age++ // donukken animasyon da durur
	}
	if e.leapWait > 0 {
		e.leapWait--
	}

	if e.poisonTicks > 0 {
		e.poisonTicks--
		before := e.HP
		e.damage(e.poisonDPS / TPS) // zehir zırhı deler
		credit(e.poisonBy, e, before)
		if !e.Active() {
			return
		}
	}

	if r := e.Kind.Spec().Regen; r > 0 && e.poisonTicks == 0 {
		e.HP = min(e.MaxHP, e.HP+e.MaxHP*r/TPS)
	}

	if e.freezeTicks > 0 {
		if e.freezeTicks--; e.freezeTicks == 0 {
			e.immuneTicks = freezeImmuneTicks
		}
		return
	}
	if e.Blocked() && !e.startLeap() {
		return // bir askerle dövüşüyor: yolda bekler
	}

	speed := e.Speed
	if e.Enraged() {
		speed *= e.Kind.Spec().Enrage
	}
	speed *= or1(e.envSpeed)
	if e.slowTicks > 0 {
		e.slowTicks--
		speed *= e.slowFactor
	}
	if e.leapLeft > 0 { // havada: yavaşlık işlemez, hızla ileri süzülür
		e.leapLeft--
		speed = leapDist / leapTicks
	}

	prev := e.Pos
	var arrived bool
	wps := l.Routes[e.route].Waypoints
	e.Pos, arrived = e.Pos.MoveToward(wps[e.next], speed)
	step := e.Pos.Sub(prev)
	e.traveled += step.Len()
	if step != (geom.Vec{}) {
		e.Dir = step.Normalize()
	}

	if arrived {
		e.next++
		if e.next >= len(wps) {
			e.Escaped = true
		}
	}
}

// Progress, düşmanın çıkışa ne kadar yaklaştığı (çıkışa kalan yolun
// eksi işaretlisi). Rotalar farklı uzunlukta olabileceği için katedilen
// yol değil kalan yol karşılaştırılır. Kuleler en öndeki düşmanı seçer.
func (e *Enemy) Progress() float64 { return e.traveled - e.routeLen }

// Hit, bir vuruşun hasarını uygular; can sıfıra inerse düşman ölür.
// Görünmez hayaleti vuruş ıskalar, kalkan varsa vuruşu bütünüyle yutar.
func (e *Enemy) Hit(dmg float64) {
	if !e.Active() || e.Phased() || dmg <= 0 {
		return
	}
	if e.shield > 0 {
		e.shield--
		return
	}
	if armor := e.Kind.Spec().Armor; armor > 0 {
		dmg = max(dmg-armor, dmg*minArmorDamage)
	}
	e.damage(dmg)
}

// damage, zırhı hesaba katmadan can düşürür.
func (e *Enemy) damage(dmg float64) {
	if !e.Active() {
		return
	}
	e.HP -= dmg
	if e.HP <= 0 {
		e.HP = 0
		e.Dead = true
	}
}

// Poison, düşmanı ticks boyunca saniyede dps hasarla zehirler. Zehirler
// üst üste binmez: güçlüsü geçer, süre en uzununa uzar (Slow gibi).
func (e *Enemy) Poison(dps float64, ticks int) { e.poisonFrom(dps, ticks, nil) }

// poisonFrom, Poison gibi; zehir by kulesinden geliyor. Zehrin hasarı,
// geçerli (en güçlü) zehri bırakan kulenin istatistiğine yazılır.
func (e *Enemy) poisonFrom(dps float64, ticks int, by *Tower) {
	if dps <= 0 || ticks <= 0 {
		return
	}
	if e.poisonTicks == 0 || dps > e.poisonDPS {
		e.poisonDPS, e.poisonBy = dps, by
	}
	e.poisonTicks = max(e.poisonTicks, ticks)
}

// Poisoned, düşman şu an zehirli mi? (çizimde yeşil görünür)
func (e *Enemy) Poisoned() bool { return e.poisonTicks > 0 }

// Split, bölünen düşman ölünce yerine çıkan parçalar. Parçalar yolda
// biraz geride dizilir (üst üste binmesinler) ve kaldığı yerden yürür.
func (e *Enemy) Split() []*Enemy {
	s := e.Kind.Spec()
	if s.SplitCount == 0 {
		return nil
	}
	child := s.SplitInto.Spec()
	baseSpeed := e.Speed / or1(s.Speed) // türün çarpanı olmadan dalga hızı
	var parts []*Enemy
	for i := range s.SplitCount {
		back := float64(i) * 14
		hp := e.MaxHP * splitHPShare
		parts = append(parts, &Enemy{
			Kind:     s.SplitInto,
			Pos:      e.Pos.Sub(e.Dir.Scale(back)),
			Dir:      e.Dir,
			HP:       hp,
			MaxHP:    hp,
			Speed:    baseSpeed * or1(child.Speed),
			Reward:   max(1, int(float64(e.Reward)*or1(child.Reward))),
			next:     e.next,
			traveled: e.traveled - back,
			route:    e.route,
			routeLen: e.routeLen,
		})
	}
	return parts
}

// HealPulse, şifacının zamanlayıcısını ilerletir; iyileştirme anı geldiyse
// çevresindeki (kendisi hariç) yaralı düşmanları iyileştirir ve true döner.
func (e *Enemy) HealPulse(enemies []*Enemy) bool {
	heal := e.Kind.Spec().Heal
	if heal == 0 || !e.Active() {
		return false
	}
	if e.healTimer > 0 {
		e.healTimer--
		return false
	}
	e.healTimer = healTicks
	for _, o := range enemies {
		if o != e && o.Active() && o.Pos.Dist(e.Pos) <= healRadius {
			o.HP = min(o.MaxHP, o.HP+o.MaxHP*heal)
		}
	}
	return true
}

// Slow, düşmanı ticks boyunca factor hızına düşürür (0.5 = yarı hız).
// Birden çok şok kulesi aynı düşmanı vurursa etkiler çarpılmaz: en güçlü
// yavaşlatma geçerli olur, süresi en uzun olana uzar. Böylece düşman
// asla tamamen durdurulamaz.
func (e *Enemy) Slow(factor float64, ticks int) {
	if factor <= 0 || factor >= 1 || ticks <= 0 || e.Kind.Spec().Unstoppable {
		return
	}
	if e.slowTicks == 0 || factor < e.slowFactor {
		e.slowFactor = factor
	}
	e.slowTicks = max(e.slowTicks, ticks)
}

// Slowed, düşman şu an yavaşlatılmış mı? (çizimde mavi görünür)
func (e *Enemy) Slowed() bool { return e.slowTicks > 0 }

// Freeze, düşmanı ticks boyunca yerinde dondurur. Donmuş düşman yeniden
// dondurulamaz (süre uzamaz), çözüldükten sonra da kısa bir süre bağışıktır.
func (e *Enemy) Freeze(ticks int) {
	if ticks <= 0 || !e.Active() || e.freezeTicks > 0 || e.immuneTicks > 0 || e.Kind.Spec().Unstoppable {
		return
	}
	e.freezeTicks = max(1, int(float64(ticks)*or1(e.Kind.Spec().Freeze)))
}

// Frozen, düşman şu an donmuş mu? (çizimde buz rengi görünür)
func (e *Enemy) Frozen() bool { return e.freezeTicks > 0 }

// Corpse, ölen düşmanın ölüm animasyonu bitene kadar yerde kalan izi.
// Oyun mantığına katılmaz (hedef alınmaz, dalga bitişini geciktirmez).
type Corpse struct {
	Kind EnemyKind
	Pos  geom.Vec
	Dir  geom.Vec
	Age  int
}

func newCorpse(e *Enemy) *Corpse { return &Corpse{Kind: e.Kind, Pos: e.Pos, Dir: e.Dir} }

func (c *Corpse) Update()    { c.Age++ }
func (c *Corpse) Done() bool { return c.Age >= deathDuration }
