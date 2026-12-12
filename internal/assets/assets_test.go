package assets

import (
	"slices"
	"testing"
)

// GPU gerektirmeyen kısım: gömülü dosyalar okunabiliyor ve kare
// düzenleri beklediğimiz gibi mi?
func TestFrameLayouts(t *testing.T) {
	tests := []struct {
		name   string
		fw, fh int
		want   []int
	}{
		{"enemies/leafbug.png", 64, 64, []int{6, 6, 6, 8, 8, 8, 7, 7, 7}},
		{"enemies/scorpion.png", 64, 64, []int{8, 8, 8, 8, 8, 8, 8, 8, 8}},
		{"enemies/firebug.png", 128, 64, []int{6, 6, 6, 8, 8, 8, 11, 11, 11}},
		{"enemies/magma_crab.png", 64, 64, []int{8, 8, 8, 8, 8, 8, 10, 10, 10}},
		{"enemies/voidbutterfly.png", 64, 64, []int{6, 6, 6, 4, 4, 4, 12, 12, 12}},
		{"enemies/firewasp.png", 96, 96, []int{12, 12, 12, 8, 8, 8, 12, 12, 12}},
		{"enemies/locust.png", 64, 64, []int{12, 12, 12, 8, 8, 8, 14, 14, 14}},
		{"enemies/clampbeetle.png", 64, 64, []int{8, 8, 8, 8, 8, 8, 13, 13, 13}},
		// Karakter paketleri: 2 kat büyütülmüş yan görünüm, üç yön aynı.
		{"enemies/orc.png", 96, 64, []int{6, 6, 6, 8, 8, 8, 4, 4, 4}},
		{"enemies/slime.png", 96, 64, []int{6, 6, 6, 8, 8, 8, 10, 10, 10}},
		{"enemies/demon.png", 96, 64, []int{6, 6, 6, 8, 8, 8, 4, 4, 4}},
		{"enemies/blood_monster.png", 96, 64, []int{6, 6, 6, 8, 8, 8, 4, 4, 4}},
		{"units/soldier.png", 96, 64, []int{6, 8, 6, 4}},
		{"loot/chests.png", 48, 32, []int{5, 5, 5, 5, 5, 5, 5, 5}},
		{"loot/chests_snow.png", 48, 32, []int{5, 5, 5, 5, 5, 5, 5, 5}},
		{"loot/coins.png", 16, 16, []int{5, 5, 5, 4, 4, 4, 4, 4}},
		{"dungeon/decor.png", 64, 64, []int{9}},
		{"dungeon/litter.png", 64, 64, []int{4}},
		{"dungeon/brazier.png", 96, 96, []int{6}},
		{"dungeon/torch.png", 96, 96, []int{6}},
		{"dungeon/trap.png", 64, 64, []int{5}},
		{"fx2/bomb.png", 64, 64, []int{12}},
		{"fx2/freeze.png", 64, 64, []int{14}},
		{"fx2/potion.png", 64, 64, []int{15}},
		{"fx2/horn.png", 64, 64, []int{9}},
		{"fx2/sparkle.png", 64, 64, []int{5}},
		{"fx2/perk.png", 64, 64, []int{12}},
		{"fx2/gem.png", 64, 64, []int{8}},
		{"units/knight.png", 96, 64, []int{6, 8, 8, 10}},
		{"towers/arrow_weapon_1.png", 96, 96, []int{6}},
		{"towers/arrow_weapon_2.png", 96, 96, []int{6}},
		{"towers/arrow_weapon_3.png", 96, 96, []int{6}},
		{"towers/cannon_weapon_1.png", 96, 96, []int{8}},
		{"towers/cannon_weapon_2.png", 96, 96, []int{8}},
		{"towers/cannon_weapon_3.png", 96, 96, []int{8}},
		{"towers/arrow_projectile_1.png", 8, 40, []int{3}},
		{"towers/arrow_projectile_2.png", 15, 40, []int{3}},
		{"towers/arrow_projectile_3.png", 22, 40, []int{3}},
		{"towers/cannon_projectile_1.png", 10, 10, []int{6}},
		{"towers/cannon_projectile_2.png", 10, 10, []int{6}},
		{"towers/cannon_projectile_3.png", 10, 10, []int{6}},
		{"towers/arrow_base.png", 64, 128, []int{3}},
		{"towers/cannon_base.png", 64, 128, []int{3}},
		{"builder/construction.png", 192, 256, []int{6, 5, 6, 5, 6, 5}},
		{"builder/collapse.png", 256, 192, []int{13}},
		{"builder/wisp.png", 64, 64, []int{9, 9, 9, 9, 9, 9}},
		// Yeni kuleler: iki satırlı silahlarda 0. satır bekleme, 1. satır ateş.
		{"towers/tesla_base.png", 64, 192, []int{3}},
		{"towers/tesla_weapon_1.png", 48, 48, []int{10, 16}},
		{"towers/tesla_weapon_2.png", 64, 64, []int{16, 17}},
		{"towers/tesla_weapon_3.png", 64, 64, []int{20, 19}},
		{"towers/tesla_impact_1.png", 64, 64, []int{5}},
		{"towers/tesla_impact_2.png", 64, 64, []int{6}},
		{"towers/tesla_impact_3.png", 64, 64, []int{7}},
		{"towers/mage_base.png", 64, 128, []int{3}},
		{"towers/mage_weapon_1.png", 96, 96, []int{8, 29}},
		{"towers/mage_weapon_2.png", 96, 96, []int{8, 29}},
		{"towers/mage_weapon_3.png", 96, 96, []int{8, 29}},
		{"towers/mage_projectile_1.png", 32, 32, []int{12}},
		{"towers/mage_projectile_2.png", 64, 64, []int{12}},
		{"towers/mage_projectile_3.png", 96, 96, []int{12}},
		{"towers/mage_impact_1.png", 64, 64, []int{9}},
		{"towers/mage_impact_2.png", 64, 64, []int{10}},
		{"towers/mage_impact_3.png", 96, 96, []int{12}},
		{"towers/missile_base.png", 64, 128, []int{3}},
		{"towers/missile_weapon_1.png", 64, 64, []int{6}},
		{"towers/missile_weapon_2.png", 64, 64, []int{7}},
		{"towers/missile_weapon_3.png", 64, 64, []int{9}},
		{"towers/missile_projectile.png", 32, 32, []int{8}},
		{"towers/missile_impact.png", 64, 64, []int{9}},
		{"towers/shock_base.png", 64, 192, []int{3}},
		{"towers/shock_weapon_1.png", 48, 48, []int{10}},
		{"towers/shock_weapon_2.png", 48, 48, []int{10}},
		{"towers/shock_weapon_3.png", 64, 64, []int{10}},
		{"towers/shock_projectile_1.png", 256, 256, []int{7}},
		{"towers/shock_projectile_2.png", 320, 320, []int{12}},
		{"towers/shock_projectile_3.png", 320, 320, []int{16}},
		{"towers/poison_base.png", 64, 128, []int{3}},
		{"towers/poison_weapon_1.png", 128, 128, []int{17}},
		{"towers/poison_weapon_2.png", 128, 128, []int{17}},
		{"towers/poison_weapon_3.png", 128, 128, []int{17}},
		{"towers/poison_projectile_1.png", 8, 8, []int{6}},
		{"towers/poison_projectile_2.png", 15, 12, []int{6}},
		{"towers/poison_projectile_3.png", 10, 10, []int{8}},
		{"towers/poison_impact_1.png", 64, 64, []int{7}}, // 2. kare boş: parlama ile patlama arası
		{"towers/poison_impact_2.png", 64, 64, []int{7}},
		{"towers/poison_impact_3.png", 64, 64, []int{7}},
		{"towers/ballista_base.png", 64, 128, []int{3}},
		{"towers/ballista_weapon_1.png", 64, 64, []int{6}},
		{"towers/ballista_weapon_2.png", 96, 96, []int{6}},
		{"towers/ballista_weapon_3.png", 96, 96, []int{6}},
		{"towers/ballista_projectile_1.png", 6, 26, []int{3}},
		{"towers/ballista_projectile_2.png", 8, 34, []int{4}},
		{"towers/ballista_projectile_3.png", 10, 37, []int{4}},
		{"towers/ballista_impact.png", 64, 64, []int{5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := decode(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if got := countFrames(img, tt.fw, tt.fh); !slices.Equal(got, tt.want) {
				t.Fatalf("kare sayıları = %v, beklenen %v", got, tt.want)
			}
		})
	}
}

func TestImpactsHaveFrames(t *testing.T) {
	for _, name := range []string{"towers/arrow_impact.png", "towers/cannon_impact_1.png",
		"towers/cannon_impact_2.png", "towers/cannon_impact_3.png"} {
		img, err := decode(name)
		if err != nil {
			t.Fatal(err)
		}
		if got := countFrames(img, 64, 64); len(got) != 1 || got[0] < 4 {
			t.Errorf("%s: kare sayıları = %v", name, got)
		}
	}
}
