package game

import (
	"image/color"
	"math"

	"github.com/Eren-Seyfi/kule-savunma/internal/geom"
)

// Projectile, hedefini takip eden mermi.
type Projectile struct {
	Pos   geom.Vec
	Kind  TowerKind
	Level int     // atan kulenin seviyesi (görünüş için)
	Angle float64 // uçuş yönü (radyan); okun çizimi için
	Age   int     // animasyon için
	Done  bool

	target *Enemy
	dest   geom.Vec // hedefin son bilinen konumu
	from   geom.Vec // atıldığı nokta (yay çizen merminin yüksekliği için)
	speed  float64
	splash float64
	fx     hitFx // çarpınca vurduğu her düşmana uygulanan hasar ve etkiler

	// Delip geçen mermi (attackPierce): hedefi takip etmez, dir yönünde
	// travel kadar düz gider ve değdiği her düşmanı bir kez vurur.
	dir    geom.Vec
	travel float64
	pierce int
	hit    map[*Enemy]bool
}

// hitFx, bir vuruşun düşmana yaptıkları: hasar ve isteğe bağlı zehir,
// yavaşlatma, donma. Mermi, alan hasarı, delme, zincir ve şok dalgası
// hepsi bunu kullanır; böylece III. seviyenin dalları (bkz. branches.go)
// herhangi bir saldırıya herhangi bir etkiyi ekleyebilir.
type hitFx struct {
	damage      float64
	poison      float64 // saniyelik zehir hasarı
	poisonTicks int
	slow        float64 // hız çarpanı (0 = yok)
	slowTicks   int
	freezeTicks int
	src         *Tower // vuran kule: hasar ve öldürme ona yazılır (nil olabilir)
}

// hitFx, kulenin şimdiki vuruşu (totem güçlendirmesi dahil).
func (t *Tower) hitFx() hitFx {
	s, k := t.Stats(), t.damageScale()
	return hitFx{
		damage: s.Damage * k,
		poison: s.Poison * k, poisonTicks: s.PoisonTicks,
		slow: s.Slow, slowTicks: s.SlowTicks,
		freezeTicks: s.FreezeTicks,
		src:         t,
	}
}

// apply, vuruşu e'ye uygular. Hit'ten önce ölmüş düşmana etkisizdir.
func (h hitFx) apply(e *Enemy) {
	before := e.HP
	e.Hit(h.damage)
	credit(h.src, e, before)
	e.poisonFrom(h.poison, h.poisonTicks, h.src)
	e.Slow(h.slow, h.slowTicks)
	e.Freeze(h.freezeTicks)
}

// Delip geçen merminin kuralları.
const (
	pierceRadius = 0.4 * TileSize // mermiye bu kadar yakın düşman vurulur
	pierceReach  = 1.25           // menzilin bu katı kadar uçar
)

func newProjectile(from geom.Vec, target *Enemy, t *Tower) *Projectile {
	stats := t.Stats()
	p := &Projectile{
		Pos:    from,
		Kind:   t.Kind,
		Level:  t.Level,
		Angle:  target.HitPos().Sub(from).Angle(),
		from:   from,
		target: target,
		dest:   target.HitPos(),
		speed:  t.Kind.Spec().BulletSpeed,
		splash: stats.Splash,
		fx:     t.hitFx(),
	}
	if t.Kind.Spec().Attack == attackPierce {
		p.dir = target.HitPos().Sub(from).Normalize()
		p.travel = stats.Range * pierceReach
		p.pierce = stats.Pierce
		p.hit = make(map[*Enemy]bool, stats.Pierce)
	}
	return p
}

// lobPeak, yay çizen bombanın en yüksek noktası: uçuş yolunun bu oranı
// kadar (en az lobMin piksel) havaya kalkar.
const (
	lobPeak = 0.35
	lobMin  = 0.5 * TileSize
)

// Height, yay çizen merminin yerden yüksekliği (piksel). Bomba yerde
// düz bir çizgide hedefe gider; çizimde bu kadar yukarı kaydırılarak
// havadan süzülüyormuş gibi görünür. Yol bittikçe yükseklik sıfıra iner.
func (p *Projectile) Height() float64 {
	if !p.Kind.Spec().Lob {
		return 0
	}
	total := p.from.Dist(p.dest)
	if total <= 0 {
		return 0
	}
	t := min(max(1-p.Pos.Dist(p.dest)/total, 0), 1) // 0 = atıldı, 1 = düştü
	return math.Sin(math.Pi*t) * max(total*lobPeak, lobMin)
}

// Update, mermiyi bir tick ilerletir ve çarpma efektlerini döndürür.
func (p *Projectile) Update(enemies []*Enemy) []*Effect {
	if p.Done {
		return nil
	}
	p.Age++
	if p.hit != nil {
		return p.updatePierce(enemies)
	}
	// Hedef yaşıyorsa takip et; öldüyse son bilinen konumuna git.
	if p.target.Active() {
		p.dest = p.target.HitPos()
	}

	prev := p.Pos
	var arrived bool
	p.Pos, arrived = p.Pos.MoveToward(p.dest, p.speed)
	if d := p.Pos.Sub(prev); d != (geom.Vec{}) {
		p.Angle = d.Angle()
	}
	if !arrived {
		return nil
	}

	p.Done = true
	if p.splash > 0 {
		for _, e := range enemies {
			if e.Active() && p.Kind.CanHit(e) && e.HitPos().Dist(p.dest) <= p.splash {
				p.fx.apply(e)
			}
		}
	} else if !p.target.Phased() { // görünmez olan hayaleti mermi ıskalar
		p.fx.apply(p.target) // ölmüş hedefe etkisizdir
	}
	fx := []*Effect{{Style: effectImpact, Pos: p.dest, Kind: p.Kind, Level: p.Level, Radius: p.splash}}
	if p.Kind.Spec().Lob { // bombanın etki alanı yayılan bir halkayla görünür
		fx = append(fx, &Effect{Style: effectBlast, Pos: p.dest, Radius: p.splash, Tint: colBombBlast, Life: blastTicks})
	}
	return fx
}

// colBombBlast, bombacının patlama halkasının rengi.
var colBombBlast = color.NRGBA{255, 150, 60, 255}

// updatePierce, delip geçen mermiyi düz ilerletir. Bu tick'te değdiği
// her yeni düşmanı vurur; pierce hakkı ya da yolu bitince yok olur.
func (p *Projectile) updatePierce(enemies []*Enemy) []*Effect {
	step := min(p.speed, p.travel)
	p.Pos = p.Pos.Add(p.dir.Scale(step))
	p.travel -= step

	var fx []*Effect
	for _, e := range enemies {
		if len(p.hit) >= p.pierce {
			break
		}
		if p.hit[e] || !e.Active() || !p.Kind.CanHit(e) || e.HitPos().Dist(p.Pos) > pierceRadius {
			continue
		}
		p.hit[e] = true
		p.fx.apply(e)
		fx = append(fx, &Effect{Style: effectImpact, Pos: e.HitPos(), Kind: p.Kind, Level: p.Level})
	}
	if p.travel <= 0 || len(p.hit) >= p.pierce {
		p.Done = true
	}
	return fx
}

// effectStyle, efektin nasıl çizileceği.
type effectStyle int

const (
	effectImpact    effectStyle = iota // kulenin çarpma animasyonu, Pos'ta
	effectBolt                         // From'dan Pos'a yıldırım
	effectPulse                        // Pos merkezli, Radius'a yayılan halka
	effectPoof                         // inşaat bitiş tozu; Pos = kulenin karo merkezi
	effectCollapse                     // satılan kulenin yıkılışı; Pos = karo merkezi
	effectFloatText                    // Pos'tan yükselip solan yazı (toplanan altın)
	effectHeal                         // şifacının iyileştirmesi; Radius = etki alanı
	effectSprite                       // paketten hazır efekt animasyonu (Sprite); Pos = pivot noktası
	effectBlast                        // Pos'tan Radius'a yayılıp sönen renkli şok halkası (Tint)
)

// fxID, hazır efekt animasyonlarından biri (bkz. render.go fxArt).
type fxID int

const (
	fxLevelUp fxID = iota // yükseltme bitti
	fxCoin                // altın parıltısı
	fxRoar                // bölüm sonu bossunun kükremesi
	fxHeal                // şifacının ışığı
	fxSlime               // balçık bölündü
	fxHit                 // asker darbesi
	fxRespawn             // asker yeniden çıktı
	fxBlood               // kan canavarı öldü
	fxBoom                // bölüm sonu bossu öldü
	fxPoof                // ork/iblis öldü
	fxBomb                // mağaza: bomba
	fxFreeze              // mağaza: buz fırtınası
	fxPotion              // mağaza: can iksiri
	fxHorn                // mağaza: savaş borusu
	fxSparkle             // ganimet toplandı
	fxPerk                // hazine odasında güçlendirme alındı
	fxGem                 // sandıktan elmas çıktı
	fxCount
)

// fxMs, efektlerin paketteki süreleri (milisaniye); assets.Load ile aynı.
var fxMs = [fxCount]int{1400, 600, 1050, 1680, 1120, 640, 975, 1120, 1260, 910,
	900, 1050, 1120, 900, 420, 900, 640}

// fxTicks, efektin oyundaki süresi (tick).
func fxTicks(id fxID) int { return fxMs[id] * TPS / 1000 }

// deathFx, ölen düşmanın türüne özgü efekt (yoksa nil).
func deathFx(e *Enemy) *Effect {
	switch e.Kind.Spec().Look {
	case EnemySlime:
		return &Effect{Style: effectSprite, Sprite: fxSlime, Pos: e.Pos, Scale: enemyScale(e.Kind)}
	case EnemyBloodMonster:
		return &Effect{Style: effectSprite, Sprite: fxBlood, Pos: e.Pos}
	case EnemyOrc, EnemyDemon:
		return &Effect{Style: effectSprite, Sprite: fxPoof, Pos: e.Pos}
	}
	return nil
}

// Effect, çarpma/patlama gibi kısa süreli görsel efekt. Oyunu etkilemez.
type Effect struct {
	Style  effectStyle
	Pos    geom.Vec
	From   geom.Vec  // sadece effectBolt
	Kind   TowerKind // hangi kulenin görselleri
	Level  int
	Radius float64     // alan hasarı / dalga yarıçapı; 0 ise tek hedef vuruşu
	Life   int         // ömrü (tick); 0 ise impactDuration
	Text   string      // sadece effectFloatText
	Sprite fxID        // sadece effectSprite
	Scale  float64     // sadece effectSprite; 0 = 1
	Tint   color.NRGBA // sadece effectBlast
	Age    int
}

func (fx *Effect) Update() { fx.Age++ }

// onGround, efektin kulelerin ve düşmanların altında (yerde) çizilip
// çizilmeyeceği.
func (fx *Effect) onGround() bool { return fx.Style == effectPulse || fx.Style == effectHeal }

func (fx *Effect) Done() bool {
	return fx.Age >= fx.life()
}

// life, efektin toplam ömrü (tick).
func (fx *Effect) life() int {
	switch {
	case fx.Life > 0:
		return fx.Life
	case fx.Style == effectSprite:
		return fxTicks(fx.Sprite)
	}
	return impactDuration
}
