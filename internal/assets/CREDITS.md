# Görsel kaynakları

## Foozle "Spire" paketleri

Kuleler, böcek düşmanlar, karo seti ve inşaat görselleri.
Çizer: Baldur — https://twitter.com/the__baldur — Dağıtım: https://foozle.io

Lisans: **CC0 1.0** (http://creativecommons.org/publicdomain/zero/1.0/).
Ticari kullanım dahil serbesttir, atıf zorunlu değildir.

| Dosya | Kaynak paket / orijinal dosya |
|---|---|
| `images/tiles/grass.png` | Spire Tileset 1 — `Tileset/PNGs/Grass Tileset.png` |
| `images/towers/arrow_*.png` | Spire Tower Pack 1 — `Tower 01` (kaide, Level 01-03 silah/mermi, Impact) |
| `images/towers/cannon_*.png` | Spire Tower Pack 2 — `Tower 03` (kaide, Level 01-03 silah/mermi/Impact) |
| `images/towers/tesla_*.png` | Spire Tower Pack 1 — `Tower 02` (kaide, Level 01-03 silah/Impact; mermi kullanılmadı) |
| `images/towers/mage_*.png` | Spire Tower Pack 3 — `Tower 05` (kaide, Level 01-03 silah/mermi/Impact) |
| `images/towers/missile_*.png` | Spire Tower Pack 4 — `Tower 07` (kaide, Level 01-03 silah, Level X mermi/Impact) |
| `images/towers/shock_*.png` | Spire Tower Pack 4 — `Tower 08` (kaide, Level 01-03 silah; mermi = yayılan halka) |
| `images/towers/poison_*.png` | Spire Tower Pack 2 — `Tower 04` (kaide, Level 01-03 silah/mermi/Impact; Impact oyunda yeşile boyanır) |
| `images/towers/ballista_*.png` | Spire Tower Pack 3 — `Tower 06` (kaide, Level 01-03 silah/mermi, ortak Weapon - Impact) |
| `images/enemies/{leafbug,scorpion,firebug,magma_crab}.png` | Spire Enemy Pack 2 (Ground) — `Spritesheets/*.png` |
| `images/enemies/{clampbeetle,firewasp,locust,voidbutterfly}.png` | Spire Enemy Pack 1 (Flying) — `Spritesheets/*.png` |
| `images/builder/construction.png` | Spire Builder Pack — `Building Animations/PNGs/Tower Construction.png` (inşaat iskelesi, geçiş ve bitiş tozu) |
| `images/builder/collapse.png` | Spire Builder Pack — `Building Animations/PNGs/Tower - Collapse.png` (satılan kulenin yıkılışı) |
| `images/builder/wisp.png` | Spire Builder Pack — `Wisp/Spritesheet/Wisp - Animations.png` (inşaatçı) |

Yeni düşman türleri (zırhlı, koşucu, şifacı, bölünen, kıvılcım, sürü, boss)
ayrı görsel kullanmaz: yukarıdaki düşman görselleri oyunda renk ve boyla
yeniden çizilir.

## Karakter paketleri

Paketler yandan çizilmiş 100×100 / 96×96 karelerden oluşur. Oyunda her
karakterin çevresindeki 48×32'lik pencere kesilip 2 kat (en yakın komşu)
büyütüldü ve 96×64'lük karelere dizildi. Düşman sayfaları oyunun 9 satırlık
düzenindedir (bekleme / yürüme / ölüm × üç yön; üç yön de aynı yan görünüm),
asker sayfaları 4 satırlıdır (bekleme, yürüme, saldırı, ölüm).

| Dosya | Kaynak paket / orijinal dosya |
|---|---|
| `images/enemies/orc.png` | Tiny RPG Character Asset Pack 01 v2.0 (Free Soldier & Orc) — `Orc_Idle/Walk/Death.png` |
| `images/units/soldier.png` | Tiny RPG Character Asset Pack 01 v2.0 — `Soldier_Idle/Walk/Attack01/Death.png` |
| `images/enemies/demon.png` | Tiny RPG Character Asset Pack 02 v1.01 (Free Demon_A & Blood Monster_A) — `Demon_A_*.png` |
| `images/enemies/blood_monster.png` | Tiny RPG Character Asset Pack 02 v1.01 — `Blood Monster_A_*.png` |
| `images/enemies/slime.png` | Free Characters Animations Asset Pack — `Monster_Slime_*-Sheet.png` (gölgesiz) |
| `images/units/knight.png` | Free Characters Animations Asset Pack — `Human_Soldier_Sword_Shield_*-Sheet.png` (gölgesiz) |

Lisans: Free Characters Animations Asset Pack'in `License.txt` dosyası kişisel
ve ticari kullanıma ve değiştirmeye izin verir, **yeniden dağıtmayı ve satmayı
yasaklar**; atıf zorunlu değildir. Tiny RPG paketlerinin zip'inde lisans dosyası
yoktur; indirildiği sayfadaki koşullar geçerlidir. Bu dosyalar oyunun içine
gömülü kullanılır; ayrıca paylaşılmamalıdır.

## Efektler — PVFX Foundry (Pixel VFX Studio)

Lisans: **CC0 1.0**. Her efektin `lit/grid` sayfası tek satırlık şeride
çevrildi; pivot ve süreler paketteki `manifest.json`'dan alındı.

| Dosya | Efekt | Oyunda |
|---|---|---|
| `images/effects/levelup.png` | `ui/level-up` | yükseltme bitti |
| `images/effects/coin.png` | `ui/coin-pickup` | madenin dalga sonu altını |
| `images/effects/roar.png` | `telegraphs/boss-roar-wave` | bölüm sonu bossu girdi |
| `images/effects/heal.png` | `holy/holy-heal` | şifacının iyileştirmesi |
| `images/effects/slime.png` | `impacts/slime-splat` | balçık bölündü |
| `images/effects/hit.png` | `impacts/hit-spark` | asker darbesi |
| `images/effects/respawn.png` | `ui/respawn-shimmer` | asker yeniden çıktı |
| `images/effects/blood.png` | `impacts/blood-splat` | kan canavarı öldü |
| `images/effects/boom.png` | `explosions/big-explosion` | bölüm sonu bossu öldü |
| `images/effects/poof.png` | `impacts/death-poof` | ork / iblis öldü |

## Ganimet — Animated Chests ve Coin_Gems

| Dosya | Kaynak paket / orijinal dosya | Oyunda |
|---|---|---|
| `images/loot/chests.png` | Animated Chests — `Chests.png` (olduğu gibi: 48×32, 4 sandık × kapalı/açılış) | düşen sandıklar |
| `images/loot/chests_snow.png` | Animated Chests — `Chests_Snow.png` | karlı haritadaki sandıklar |
| `images/loot/coins.png` | Coin_Gems — `MonedaD/P/R.png` ve `spr_coin_ama/azu/gri/roj/strip4.png` (satır satır birleştirildi) | düşen paralar, hazine odası |

İki paketin zip'inde de lisans dosyası yoktur; indirildikleri sayfadaki
koşullar geçerlidir. Oyunun içine gömülü kullanılır; ayrıca paylaşılmamalıdır.

## Efektler — Effect and FX Pixel (All Free)

Her efekt dosyası 9 renk satırı × N kare (64×64). Oyunda tek renk satırı
şerit olarak kesildi. Zip'inde lisans dosyası yoktur; indirildiği sayfadaki
koşullar geçerlidir.

| Dosya | Orijinal dosya, satır | Oyunda |
|---|---|---|
| `images/fx2/bomb.png` | `476.png`, satır 0 (kızıl) | mağaza: bomba |
| `images/fx2/freeze.png` | `615.png`, satır 2 (mavi) | mağaza: buz fırtınası |
| `images/fx2/potion.png` | `655.png`, satır 3 (yeşil) | mağaza: can iksiri |
| `images/fx2/horn.png` | `293.png`, satır 4 (altın) | mağaza: savaş borusu |
| `images/fx2/sparkle.png` | `230.png`, satır 5 (beyaz) | ganimet toplandı |
| `images/fx2/perk.png` | `186.png`, satır 1 (mor) | hazine odasında güçlendirme alındı |
| `images/fx2/gem.png` | `427.png`, satır 2 (mavi) | sandıktan elmas çıktı |

## Zindan — Free 2D Top-Down Pixel Dungeon Asset Pack (CraftPix)

Lisans: CraftPix lisansı (https://craftpix.net/file-licenses/): oyunlarda
ticari kullanım serbest, varlıkları **ayrıca yeniden dağıtmak ve satmak
yasak**. 16 piksellik karolar 2 kat (en yakın komşu) büyütüldü.

| Dosya | Orijinal dosya | Oyunda |
|---|---|---|
| `images/dungeon/ground.png` | `walls_floor.png` (duvar örgüsü, x 160-192, y 0-16) | zindan zemini |
| `images/dungeon/path.png` | `walls_floor.png` (zemin döşemesi, x 0-32, y 336-368) | zindan yolu |
| `images/dungeon/decor.png` | `Objects.png` (kasa, fıçı, küp, kalkan) | kule kurulamayan süsler |
| `images/dungeon/litter.png` | `Objects.png` (altın yığınları) | yerdeki süsler |
| `images/dungeon/brazier.png`, `torch.png` | `fire_animation.png` (yarı saydam parıltı halkası silindi; ışığı oyun çizer) | yanan mangal ve meşale |
| `images/dungeon/trap.png` | `trap_animation.png` | yola gömülü diken tuzağı |

# Yazı tipi

`fonts/BoldPixels.otf` — **BoldPixels by YukiPixels**
(https://yukipixels.itch.io/boldpixels). Lisans: **CC BY-SA 4.0**
(https://creativecommons.org/licenses/by-sa/4.0/). Değiştirilmeden, oyundaki
bütün yazılarda kullanılır.
