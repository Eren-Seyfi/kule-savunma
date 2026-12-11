package game

import "github.com/Eren-Seyfi/kule-savunma/internal/geom"

// Projectile, hedefini takip eden mermi.
type Projectile struct {
	Pos    geom.Vec
	Kind   TowerKind
	Done   bool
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
		target: target,
		dest:   target.Pos,
		speed:  spec.BulletSpeed,
		damage: spec.Damage,
		splash: spec.Splash,
	}
}

// Update, mermiyi bir tick ilerletir. Patlama olduysa efekti döndürür.
func (p *Projectile) Update(enemies []*Enemy) *Effect {
	if p.Done {
		return nil
	}
	// Hedef yaşıyorsa takip et; öldüyse son bilinen konumuna git.
	if p.target.Active() {
		p.dest = p.target.Pos
	}

	var arrived bool
	p.Pos, arrived = p.Pos.MoveToward(p.dest, p.speed)
	if !arrived {
		return nil
	}

	p.Done = true
	if p.splash > 0 {
		for _, e := range enemies {
			if e.Active() && e.Pos.Dist(p.dest) <= p.splash {
				e.Hit(p.damage)
			}
		}
		return newExplosion(p.dest, p.splash)
	}
	p.target.Hit(p.damage) // ölmüş hedefe Hit etkisizdir
	return nil
}

// Effect, patlama halkası gibi kısa süreli görsel efekt.
type Effect struct {
	Pos           geom.Vec
	Radius        float64
	Life, MaxLife int
}

func newExplosion(pos geom.Vec, radius float64) *Effect {
	return &Effect{Pos: pos, Radius: radius, Life: explosionDuration, MaxLife: explosionDuration}
}

func (fx *Effect) Update()    { fx.Life-- }
func (fx *Effect) Done() bool { return fx.Life <= 0 }
