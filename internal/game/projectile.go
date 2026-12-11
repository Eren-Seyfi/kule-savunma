package game

import "github.com/Eren-Seyfi/kule-savunma/internal/geom"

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
	speed  float64
	damage float64
	splash float64

	poison      float64 // çarpınca alandakileri zehirler (saniyelik hasar)
	poisonTicks int
	freezeTicks int // çarpınca hedefi dondurur

	// Delip geçen mermi (attackPierce): hedefi takip etmez, dir yönünde
	// travel kadar düz gider ve değdiği her düşmanı bir kez vurur.
	dir    geom.Vec
	travel float64
	pierce int
	hit    map[*Enemy]bool
}

// Delip geçen merminin kuralları.
const (
	pierceRadius = 0.4 * TileSize // mermiye bu kadar yakın düşman vurulur
	pierceReach  = 1.25           // menzilin bu katı kadar uçar
)

func newProjectile(from geom.Vec, target *Enemy, t *Tower) *Projectile {
	stats := t.Stats()
	p := &Projectile{
		Pos:         from,
		Kind:        t.Kind,
		Level:       t.Level,
		Angle:       target.HitPos().Sub(from).Angle(),
		target:      target,
		dest:        target.HitPos(),
		speed:       t.Kind.Spec().BulletSpeed,
		damage:      stats.Damage * t.damageScale(),
		splash:      stats.Splash,
		poison:      stats.Poison * t.damageScale(),
		poisonTicks: stats.PoisonTicks,
		freezeTicks: stats.FreezeTicks,
	}
	if t.Kind.Spec().Attack == attackPierce {
		p.dir = target.HitPos().Sub(from).Normalize()
		p.travel = stats.Range * pierceReach
		p.pierce = stats.Pierce
		p.hit = make(map[*Enemy]bool, stats.Pierce)
	}
	return p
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
				e.Hit(p.damage)
				e.Poison(p.poison, p.poisonTicks)
			}
		}
	} else if !p.target.Phased() { // görünmez olan hayaleti mermi ıskalar
		p.target.Hit(p.damage) // ölmüş hedefe Hit etkisizdir
		p.target.Poison(p.poison, p.poisonTicks)
		p.target.Freeze(p.freezeTicks)
	}
	return []*Effect{{Style: effectImpact, Pos: p.dest, Kind: p.Kind, Level: p.Level, Radius: p.splash}}
}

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
		e.Hit(p.damage)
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
	effectFloatText                    // Pos'tan yükselip solan yazı (madenin altını)
	effectHeal                         // şifacının iyileştirmesi; Radius = etki alanı
)

// Effect, çarpma/patlama gibi kısa süreli görsel efekt. Oyunu etkilemez.
type Effect struct {
	Style  effectStyle
	Pos    geom.Vec
	From   geom.Vec  // sadece effectBolt
	Kind   TowerKind // hangi kulenin görselleri
	Level  int
	Radius float64 // alan hasarı / dalga yarıçapı; 0 ise tek hedef vuruşu
	Life   int     // ömrü (tick); 0 ise impactDuration
	Text   string  // sadece effectFloatText
	Age    int
}

func (fx *Effect) Update() { fx.Age++ }

// onGround, efektin kulelerin ve düşmanların altında (yerde) çizilip
// çizilmeyeceği.
func (fx *Effect) onGround() bool { return fx.Style == effectPulse || fx.Style == effectHeal }

func (fx *Effect) Done() bool {
	life := fx.Life
	if life == 0 {
		life = impactDuration
	}
	return fx.Age >= life
}
