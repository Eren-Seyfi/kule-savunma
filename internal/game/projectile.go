package game

import "github.com/Eren-Seyfi/kule-savunma/internal/geom"

// Projectile, hedefini takip eden mermi.
type Projectile struct {
	Pos   geom.Vec
	Kind  TowerKind
	Angle float64 // uçuş yönü (radyan); okun çizimi için
	Age   int     // animasyon için
	Done  bool

	target *Enemy
	dest   geom.Vec // hedefin son bilinen konumu
	speed  float64
	damage float64
	splash float64
}

func newProjectile(from geom.Vec, target *Enemy, kind TowerKind) *Projectile {
	spec := kind.Spec()
	return &Projectile{
		Pos:    from,
		Kind:   kind,
		Angle:  target.HitPos().Sub(from).Angle(),
		target: target,
		dest:   target.HitPos(),
		speed:  spec.BulletSpeed,
		damage: spec.Damage,
		splash: spec.Splash,
	}
}

// Update, mermiyi bir tick ilerletir. Hedefe vardıysa çarpma efektini döndürür.
func (p *Projectile) Update(enemies []*Enemy) *Effect {
	if p.Done {
		return nil
	}
	p.Age++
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
			}
		}
	} else {
		p.target.Hit(p.damage) // ölmüş hedefe Hit etkisizdir
	}
	return newImpact(p.dest, p.Kind, p.splash)
}

// Effect, çarpma/patlama gibi kısa süreli görsel efekt.
type Effect struct {
	Pos    geom.Vec
	Kind   TowerKind // hangi kulenin çarpma animasyonu
	Radius float64   // alan hasarı yarıçapı; 0 ise tek hedef vuruşu
	Age    int
}

func newImpact(pos geom.Vec, kind TowerKind, radius float64) *Effect {
	return &Effect{Pos: pos, Kind: kind, Radius: radius}
}

func (fx *Effect) Update()    { fx.Age++ }
func (fx *Effect) Done() bool { return fx.Age >= impactDuration }
