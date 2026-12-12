# Kule Savunma

[Ebitengine](https://ebitengine.org) ile Go'da yazılmış küçük bir kule savunma oyunu. Haritanın boş karolarına kule kur, dalga dalga gelen yer ve hava düşmanlarını yolun sonuna varmadan durdur.

- **12 kule:** Okçu, Mancınık, Şimşek, Büyücü, Füze, Şok, Zehir, Balista, Buz, Nişancı, Totem ve Maden. Kulelerin her biri üç seviyeye yükseltilebilir.
- **Çok sayıda düşman:** yer ve hava düşmanlarının yanında zırhlı, hızlı, şifacı, bölünen, kalkanlı ve hayalet düşmanlar var. Her 5. dalgada bir boss gelir; her haritanın son dalgasında da o haritaya özgü, dev ve parlayan bir bölüm sonu bossu bekler.
- **6 bölüm:** Yeşil Çayır, Yılan Vadisi, Sonbahar Ormanı, Kayalık Geçit, Buzul Tepeleri ve Volkan Ağzı. Bir bölümü bitirince sıradaki açılır.
- **Kule canı:** kuleler dalga sürerken yıpranır (yaklaşık 6 dalga dayanır) ve canı bitince yıkılır. Seçili kuleyi **Onar** ile altın karşılığı onarabilir ya da yükselterek yenileyebilirsin. Yıpranmış kule satılınca daha az altın getirir.
- **Elmas ve gelişim ağacı:** başta sadece Okçu kurulabilir ve hiçbir kule yükseltilemez. Kazandığın her harita elmas verir (haritanın zorluğuna ve kalan canına göre; aynı haritayı yeniden kazanmak yarısını verir). Elmaslarla **Gelişim Ağacı**'ndan yeni kuleler ve kulelerin II. ve III. seviyelerini sırayla açarsın; açtığın her şey bütün haritalarda geçerlidir. Test modunda bütün ağaç açıktır.
- **Sınırsız seed haritası:** haritalar bir sayıdan (seed) üretilir. Harita seçme ekranındaki **Seed Haritası** düğmesiyle seed'ler arasında gezinip istediğini oynayabilirsin. Aynı seed her zaman aynı yolu, temayı, bossu ve zorluğu verir; arkadaşına seed numarasını söylemen yeter.
- **Birden fazla giriş ve çıkış:** bazı haritalarda yola yandan ek kollar bağlanır. Düşmanlar girişlerden sırayla çıkar ve her biri kendi koluyla ana yolu izler; ek çıkış kolu varsa bir kısmı oradan kaçmaya çalışır. Geçit, Buzul Tepeleri ve Volkan bölümleri ile seed haritalarının bir kısmı böyledir; seed ekranı haritanın kaç girişi ve çıkışı olduğunu gösterir.
- **Kodla üretilen ses:** müzik ve efektlerin hepsi programın içinde sentezlenir, oyunda tek bir ses dosyası yok.
- **Tek dosya:** görseller programın içine gömülüdür. Derlenen program başka hiçbir dosyaya ihtiyaç duymadan çalışır.

## Hazır sürümü indirme

[Releases](https://github.com/Eren-Seyfi/kule-savunma/releases) sayfasından işletim sistemine uygun paketi indir:

| Sistem | Dosya | Çalıştırma |
|---|---|---|
| Windows (64 bit) | `kule-savunma-windows-amd64.zip` | Zip'i aç, `kule-savunma.exe` dosyasına çift tıkla. |
| Linux (64 bit) | `kule-savunma-linux-amd64.tar.gz` | `tar -xzf kule-savunma-linux-amd64.tar.gz && ./kule-savunma` |

## Kaynaktan derleme

### Gerekenler

- **Go 1.25 veya üstü.** Kurmak için: <https://go.dev/dl/>. Kurduğun sürümü `go version` komutuyla görebilirsin.
- **Git**, depoyu indirmek için.
- **make** (isteğe bağlı). Aşağıdaki kısayollar için gerekir. `make` yoksa her komutun düz `go` karşılığı da verilmiştir.
- `make paket` komutunu kullanacaksan `zip` ve `tar` da kurulu olmalı.

C derleyicisi **gerekmez.** Ebitengine masaüstünde saf Go ile çalışır ve proje `CGO_ENABLED=0` ile derlenir. Bu sayede Linux'ta derlediğin program glibc sürümüne bağlı kalmaz, Windows sürümünü de Linux'tan çapraz derleyebilirsin.

Oyunu çalıştıracak bilgisayarda güncel bir ekran kartı sürücüsü olmalı: Windows'ta DirectX, Linux'ta OpenGL kullanılır. Linux'ta ayrıca bir masaüstü oturumu (X11 veya Wayland/XWayland) ve ses için PulseAudio ya da PipeWire gerekir. Bunlar masaüstü dağıtımlarının çoğunda zaten kurulu gelir.

### Depoyu indir ve çalıştır

```sh
git clone https://github.com/Eren-Seyfi/kule-savunma.git
cd kule-savunma
make run          # ya da: go run .
```

Go bağımlılıkları ilk derlemede kendiliğinden indirilir. Bunu önceden yapmak istersen `go mod download` komutunu çalıştırabilirsin.

### Make komutları

Bütün derleme çıktıları `dist/` klasörüne yazılır. Bu klasör git'e eklenmez.

| Komut | Ne yapar | Çıktı |
|---|---|---|
| `make` | Bu bilgisayar için derler | `dist/kule-savunma` |
| `make run` | Derler ve oyunu açar | – |
| `make run ARGS=-test` | Oyunu test modunda açar | – |
| `make windows` | Windows (amd64) için derler, konsol penceresi açılmaz | `dist/windows/kule-savunma.exe` |
| `make linux` | Linux (amd64) için derler | `dist/linux/kule-savunma` |
| `make paket` | İki sürümü de derleyip dağıtım paketlerini hazırlar | `dist/kule-savunma-windows-amd64.zip`, `dist/kule-savunma-linux-amd64.tar.gz` |
| `make test` | gofmt denetimi, `go vet` ve testler | – |
| `make clean` | `dist/` klasörünü siler | – |

### make olmadan

`make` kurulu değilse (örneğin Windows'ta) aynı işleri doğrudan `go` ile yapabilirsin:

```sh
# Bu bilgisayar için derle
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/kule-savunma .

# Linux'tan Windows için derle (konsol penceresi açılmasın diye -H=windowsgui)
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/windows/kule-savunma.exe .

# Testler
go vet ./...
go test ./...
```

Windows PowerShell'de ortam değişkenleri başka bir sözdizimiyle verilir:

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist\kule-savunma.exe .
```

Bayrakların anlamı:

- `-trimpath`: Programın içine senin bilgisayarındaki klasör yolları yazılmaz.
- `-s -w`: Hata ayıklama bilgisi atılır, program küçülür.
- `-H=windowsgui`: Windows'ta oyunun yanında boş bir konsol penceresi açılmaz.

## Test modu

```sh
make run ARGS=-test    # ya da: go run . -test
```

Test modunda altın sınırsızdır, bütün haritalar açıktır ve ilerleme kaydedilmez. Test modunu ana menüden **T** tuşuyla da açıp kapatabilirsin. Test modu açıkken harita seçme ekranında bir **Test Haritası** belirir. Bu haritada istediğin düşmanı tek tek çağırabilir (**Shift**+tıklama ile bir sürü birden), dalga numarasını da **[** ve **]** tuşlarıyla değiştirebilirsin.

## Kontroller

| Tuş / fare | İşlev |
|---|---|
| Sol tık (boş karo) | Kule kurma menüsünü açar |
| `1`–`9`, `0`, `-`, `=` | Kurma menüsü açıkken kule seçer |
| Sol tık (kule) | Kuleyi seçer |
| `U` | Seçili kuleyi yükseltir |
| `R` | Seçili kuleyi onarır (eksik can oranında altın) |
| `S` | Seçili kuleyi satar (inşaat bitmeden basarsan bedelin tamamı geri gelir) |
| `Boşluk` | Sonraki dalgayı geri sayımı beklemeden başlatır |
| `P` | Oyunu durdurur / sürdürür (dururken kule kurma ve yükseltme emri verilebilir) |
| `Z` / `X` | Oyunu yavaşlatır / hızlandırır (0,5×, 1×, 2×, 3×) |
| Sağ tık / `Esc` | Seçimi iptal eder; seçim yoksa oyunu duraklatır |
| `F11` | Tam ekranı açar/kapatır |
| `S` (harita seçme ekranı) | Seed haritası ekranını açar |
| `G` (ana menü, harita seçme ekranı) | Gelişim ağacını açar |
| `←` / `→` (seed ekranı) | Önceki / sonraki seed |

Haritada kırmızı oklar düşmanların girdiği yeri, sarı oklar kaçtıkları (ve can götürdükleri) yeri gösterir; dalgalar arasında yanlarında **GİRİŞ** ve **ÇIKIŞ** yazar.

Dalgalar kendiliğinden de başlar: haritaya girince 30 saniyelik, iki dalga arasında 15 saniyelik bir geri sayım vardır. Dalgalar arasında verilen kurma ve yükseltme emirleri, dalga başlayınca işlemeye başlar.

Pencerenin boyutu değiştirilebilir, oyun pencereye göre ölçeklenir. Ses düzeylerini, ekran sarsıntısını ve FPS/CPU göstergelerini **Ayarlar** menüsünden değiştirebilirsin.

## Kayıt dosyası

Açılan haritalar, elmaslar, gelişim ağacında açılanlar ve ayarlar `kule-savunma/save.json` dosyasına kaydedilir. Dosya işletim sisteminin ayar klasöründe durur:

| Sistem | Konum |
|---|---|
| Linux | `~/.config/kule-savunma/save.json` |
| Windows | `%AppData%\kule-savunma\save.json` |
| macOS | `~/Library/Application Support/kule-savunma/save.json` |

Kayıt dosyası bozulursa oyun onu `save.json.bak` adıyla yedekler ve ilerlemeyi sıfırdan başlatır.

## Proje yapısı

```text
main.go              Giriş noktası: pencere, kayıt ve ses kurulumu
internal/
  game/              Oyun mantığı, haritalar, kuleler, düşmanlar, arayüz
  assets/            Gömülü görseller ve yükleyicisi (kaynak listesi: CREDITS.md)
  sound/             Kodla üretilen müzik ve ses efektleri
  save/              İlerlemenin JSON olarak kaydedilip okunması
  sysstat/           FPS/CPU göstergesi için süreç ölçümü
  geom/              Geometri yardımcıları
.github/workflows/   GitHub Actions: test, derleme ve sürüm
Makefile             Yerel derleme komutları
```

## Sürekli entegrasyon ve sürüm yayınlama

[.github/workflows/build.yml](.github/workflows/build.yml) dosyası her push'ta ve her pull request'te testleri çalıştırır, ardından Windows ve Linux sürümlerini derler. Derlenen paketler Actions sayfasında 14 gün boyunca indirilebilir.

Yeni bir sürüm yayınlamak için `v` ile başlayan bir etiket oluşturup push etmen yeterli:

```sh
git tag v0.2.0
git push origin v0.2.0
```

Etiketi gören Actions, paketleri o etiketin GitHub sürümüne (Release) yükler. Sürüm daha önce yoksa onu da oluşturur.

## Görseller ve lisans

Görsellerin hepsi Foozle'ın **Spire** paketlerinden alındı (çizer: Baldur, [foozle.io](https://foozle.io)). Bu paketler CC0 1.0 lisanslıdır. Hangi dosyanın hangi paketten geldiği [internal/assets/CREDITS.md](internal/assets/CREDITS.md) dosyasında yazıyor.
