# Kule Savunma

[Ebitengine](https://ebitengine.org) ile Go'da yazılmış küçük bir kule savunma oyunu. Haritanın boş karolarına kule kur, dalga dalga gelen yer ve hava düşmanlarını yolun sonuna varmadan durdur.

- **13 kule:** Okçu, Mancınık, Şimşek, Büyücü, Füze, Şok, Zehir, Balista, Buz, Nişancı, Totem, Bombacı ve Kışla. Kulelerin her biri üç seviyeye yükseltilebilir.
- **III. seviyede uzmanlaşma:** II. seviyedeki kule yükseltilirken kulenin üstünde iki kart açılır; **[1]** ya da **[2]** ile (veya tıklayarak) bir dal seçilir, sağ tık vazgeçer. Seçim kalıcıdır, bedel ikisinde de aynıdır. Kartın üstüne gelince o dalın değerleri panelde görünür. Dallar: Okçu (Keskin Okçu / Ok Yağmuru), Mancınık (Ağır Taş / Katran), Şimşek (Fırtına / Yıldırım), Büyücü (Başbüyücü / Alev Topu), Füze (Güdümlü Füze / Salvo), Şok (Buz Dalgası / Yüksek Gerilim), Zehir (Veba / Asit), Balista (Kazık / Zehirli Kazık), Buz (Buz Mızrağı / Kar Fırtınası), Nişancı (Suikastçı / Seri Nişancı), Totem (Savaş Totemi / Sis Totemi), Bombacı (Ağır Bomba / Yangın Bombası), Kışla (Şövalyeler / Akıncılar).
- **Kışla ve askerler:** Kışla kendisi saldırmaz; en yakın yol karosuna asker çıkarır (I-II. seviyede 2 piyade, III. seviyede 3 şövalye). Askerler yer düşmanını yolda durdurup kılıçla dövüşür, ölünce 10 saniye sonra kışladan yeniden çıkar. Uçanlara ve bosslara karışmazlar. Kışla yola en çok 2 karo uzağa kurulabilir.
- **Bombacı:** mancınıkla aynı kolu kullanan ama çok daha uzağa, yavaş ve yay çizerek bomba fırlatan kule. Bomba düştüğü yerde geniş bir alanı vurur (sadece yer düşmanlarını). Eskiden "Maden" olan kulenin yerini aldı; eski kayıtlarda açılmış Maden, Bombacı olarak açık kalır.
- **Kahraman:** her oyunda bedava gelen, altın zırhlı bir şövalye. **Kahraman [H]** düğmesiyle ya da üstüne tıklayarak seçilir; seçiliyken yola tıklanan yere yürür. Askerler gibi yer düşmanlarını yolda durdurup dövüşür, bosslara da saldırır (onları durduramaz). Verdiği hasar kadar deneyim kazanır ve oyun içinde 5. seviyeye kadar çıkar; her seviye canını ve hasarını artırır. Ölürse 15 saniye sonra gönderildiği yerde dirilir. Seçiliyken **Yetenek [E]** ile Kılıç Fırtınası'nı kullanır: çevresindeki herkese (uçanlar ve bosslar dahil) vurur, yer düşmanlarını 1,5 saniye dondurur; 25 saniyede bir kullanılabilir.
- **Elle asker konuşlandırma:** **Takviye [T]** düğmesi bedavadır: basınca nişan alınır, yola tıkladığın yere 2 piyade iner, 25 saniye savaşıp ayrılır. Gücü dalgayla artar; yeniden çağırmak için 20 saniye beklenir. Mağazadaki **Paralı Asker [5]** ise altınla alınan, ölene dek kalan bir şövalyedir. İkisi de sadece yola konabilir: yoldan uzakta daire kırmızıya döner.
- **Çok sayıda düşman:** yer ve hava düşmanlarının yanında zırhlı, hızlı, şifacı, bölünen, kalkanlı ve hayalet düşmanlar var. Ork Savaşçı (zırhlı), Balçık (ölünce ikiye bölünür), İblis (çok hızlı, kalkanlı) ve Kan Canavarı (zehirlenmedikçe iyileşir) kendi animasyonlarıyla gelir. Her 5. dalgada bir boss gelir; her haritanın son dalgasında da o haritaya özgü, dev ve parlayan bir bölüm sonu bossu bekler.
- **Hava durumu:** her dalga, haritanın iklimine göre bir havayla gelir; ilk dalga hep açıktır. Sıradaki dalganın havası dalgalar arasında görünür, adı alt paneldeki dalga başlığının sağında yazar (üstüne gelince etkisi çıkar). **Yağmur** yer düşmanlarını %10 yavaşlatır, 7 saniyede bir en öndeki düşmana şimşek düşürür (canının %20'si, bosslarda %4). **Kar** yer düşmanlarını %20 yavaşlatır (Alev Ruhu gibi durdurulamazlar etkilenmez). **Sis** saldıran kulelerin menzilini %15 kısaltır. **Rüzgâr** uçanları %25 hızlandırır. **Kavurucu Sıcak** kuleleri iki kat hızlı yıpratır. Çayır ve vadide yağmur ve rüzgâr, buzulda kar, volkanda sıcak, zindanda sis sık görülür; seed haritaları temalarının iklimini alır. Aynı haritanın aynı dalgası hep aynı havada gelir.
- **Kulelere karşı düşmanlar:** **Lanetçi** 4 saniyede bir, 2,5 karo içindeki en yakın saldıran kuleyi 3 saniye susturur. Susan kule mora boyanır ve ateş etmez; çözüldükten sonra 2 saniye yeniden susturulamaz, böylece birkaç lanetçi bir kuleyi sürekli kilitleyemez. **Kuşatma Orku** 5 saniyede bir, 3 karo içindeki en yakın kuleye yay çizen bir taş fırlatır. Düşen taş kulenin canının %15'ini götürür ve canı biten kuleyi yıkar; taş havadayken kule satılırsa boşa düşer. **Sıçrayan Balçık** bir asker yolunu kesince onun üstünden yaklaşık iki karo ileri atlar ve havadayken tutulamaz. İki sıçrama arasında 3 saniye bekler; bu arada yeniden tutulursa dövüşmek zorunda kalır.
- **Eğitim:** yeni oyuncuya ana menüde **Eğitim** önerilir; harita seçme ekranında da hep **Eğitim [E]** düğmesi var. Kısa ve kolay bir haritada 11 adımda kule kurmayı, dalga başlatmayı, kuleyi seçip yükseltmeyi, kahramanı yönetmeyi, Mancınık'ı ve erken çağırmayı öğretir. Her adım alttaki kutuda bir ipucu yazar, tıklanacak yeri parlayan bir çerçeveyle gösterir ve hamle yapılınca kendiliğinden geçer. Eğitimde Okçu ile Mancınık gelişim ağacına bakmadan bütün seviyeleriyle açıktır. Eğitim elmas, başarım ya da yarım oyun kaydı vermez; kazanılınca ana menü onu artık önermez, zafer ekranı da doğrudan ilk haritaya götürür.
- **7 bölüm:** Yeşil Çayır, Yılan Vadisi, Sonbahar Ormanı, Kayalık Geçit, Buzul Tepeleri, Volkan Ağzı ve Karanlık Zindan. Bir bölümü bitirince sıradaki açılır.
- **Zindan teması:** duvar örgüsü zemin, döşeme taşı yol, kasalar ve fıçılar, çevresini titrek ışıkla aydınlatan mangallar ve meşaleler, yola gömülü inip kalkan diken tuzakları. Hem 7. bölümün (bossu Zindan Efendisi) hem de seed haritalarının bir kısmının teması.
- **Ganimet:** ölen düşmanlar bazen yere para (gümüş, altın, kızıl) ya da sandık bırakır. Üstüne tıklayınca hemen toplanır; tıklamazsan birkaç saniye sonra kendiliğinden toplanır, hiçbiri kaybolmaz. Tahta ve demir sandıklardan altın, nadir altın ve buz sandıklarından elmas da çıkar. Boss demir sandık, bölüm sonu bossu elmaslı altın sandık bırakır.
- **Mağaza:** oyun sırasında **Mağaza [M]** ile altınla tek kullanımlık eşya alınır. **Bomba** (alandakilere canlarının %50'si kadar hasar, bosslara %12) ve **Buz Fırtınası** (alandakileri 5 saniye dondurur) fareyle atılır: seçince imlecin çevresinde etki alanı ve alandaki düşmanlar görünür, sol tıkladığın yere düşer, sağ tık ya da Esc vazgeçer (bedel atınca ödenir). **Paralı Asker** de aynı şekilde yola konur. **Can İksiri** (+3 can) ve **Savaş Borusu** (kuleler 15 saniye %50 sert vurur) hemen kullanılır. Aynı eşya her alınışta pahalanır.
- **Hazine Odası:** elmasla kalıcı güçlendirmeler alınır: Hazine (başlangıç altını), Surlar (başlangıç canı), Şanslı Sandık (sandık şansı) ve Bereket (paraların değeri). Her biri üç seviyelidir ve bütün haritalarda geçer (test haritası hariç).
- **Hedef seçimi:** seçili kulenin altındaki **Hedef [F]** düğmesi kulenin kimi vuracağını değiştirir: En önde (kaçmak üzere olan), En güçlü (canı en çok olan), En arkada (yeni gelen) ya da En yakın. Her kule türünün varsayılanı vardır (Nişancı: En güçlü). Totem, Kışla ve Şok hedef seçmez.
- **Dalga önizlemesi:** dalgalar arasında her girişin yanında, o girişten çıkacak düşmanın görseli ve sayısı görünür. Uçan dalga geliyorsa ve haritada uçanları vurabilen bir kulen yoksa kart kırmızı yanıp söner.
- **Yıldızlar:** her kazanılan harita, kaybedilen cana göre 1-3 yıldız verir. Yıldızlar harita kartlarında, toplamı harita seçme ekranının köşesinde görünür. Yıldızlar eklenmeden önce kazanılmış haritaların yıldızı, kayıttaki en iyi candan tahmin edilir.
- **Zorluk:** harita seçme ekranının solundan Kolay, Normal ya da Kabus seçilir; seçim kaydedilir ve seed haritalarında da geçerlidir. Kolay'da düşman canı %25 azdır ama elmas yarıya iner ve en çok 2 yıldız alınır. Kabus'ta düşmanların canı %50, hızı %10 fazladır; elmas %50 fazla gelir.
- **Sonsuz mod:** harita seçme ekranının sağından **Sonsuz** seçilirse haritanın son dalgasından sonra da dalgalar gelir. Son dalgadan sonra düşman canı her dalgada %8 artar, bölüm sonu bossu da her turda döner. Can bitince atlatılan dalga sayısı haritanın sonsuz rekoru olarak kaydedilir; rekoru aşan her dalga için 1 elmas (zorluğa göre çarpılır) verilir. Rekorlar, Sonsuz seçiliyken harita kartlarında görünür.
- **Kule istatistikleri:** her kule bu oyunda verdiği hasarı ve öldürdüğü düşman sayısını tutar. Seçili kulenin üstünde görünür; duraklatma, zafer ve oyun bitti ekranlarında en çok hasar veren beş kulenin tablosu ve toplam çıkar (satılan ve yıkılan kuleler "(yok)" diye listede kalır). Zehrin hasarı zehri bırakan kuleye, kışla askerlerinin vuruşu kışlaya yazılır; kalkanın yuttuğu ve ölümden sonra artan hasar sayılmaz.
- **İngilizce:** **Ayarlar**'daki **Dil** satırından (ya da ayarlar açıkken **L** ile) Türkçe ve İngilizce arasında geçilir; seçim kaydedilir ve oyun ortasında da değiştirilebilir. Menüler, mesajlar, kule, düşman, harita, başarım ve eşya adları, yardım ekranı ve pencere başlığı çevrilir; sayılarda ondalık ayırıcı da dile uyar (2,5 / 2.5). Oyun ilk açılışta Türkçedir. *The game can be switched to English under Settings → Language (or press L in settings).*
- **Oyun ortasında kaydetme:** oyun her dalga başlarken ve bitince, dalga arasında duraklatma menüsünden **Kaydet ve Menüye Dön** ya da **Kaydet ve Çık** seçilince, bir de pencere kapatılınca kendiliğinden kaydedilir. Ana menünün başında **Devam Et (Dalga N) [D]** belirir; kuleler (seviyesi, dalı, hedeflemesi, canı, süren inşaatı ve istatistikleri), altın, can, kahramanın seviyesi ve yeri, zorluk ve sonsuz mod olduğu gibi geri gelir. Dalga ortasında çıkılırsa o dalga başlamadan önceki hâline dönülür (duraklatma menüsü bunu yazar). Yerde toplanmamış ganimet toplanmış sayılır. Kayıt oyun bitince ya da kazanılınca silinir; başka bir haritada yeni oyun başlatmak da eski kaydın yerini alır. Test modunda ve test haritasında kayıt alınmaz.
- **Başarımlar:** ana menüdeki **Başarımlar [B]** ekranında 15 başarım var; her biri bir kez açılır ve elmas verir (toplam 215). Açılınca sağ üstte bir bildirim çıkar. Kimi bir oyunda olur (Kusursuz, Sadece Okçu, Kâbus Avcısı, Kale...), kimi bütün oyunlar boyunca birikir (Bin Düşman, Boss Avcısı, Fatih, Yıldız Koleksiyoncusu); birikenlerin ilerlemesi ekranda görünür. Başarımlar eklenmeden önce kazanılmış haritalar da sayılır. Test modunda başarım açılmaz.
- **Kule canı:** kuleler dalga sürerken yıpranır (yaklaşık 6 dalga dayanır) ve canı bitince yıkılır. Seçili kuleyi **Onar** ile altın karşılığı onarabilir ya da yükselterek yenileyebilirsin. Yıpranmış kule satılınca daha az altın getirir.
- **Elmas ve gelişim ağacı:** başta sadece Okçu kurulabilir ve hiçbir kule yükseltilemez. Kazandığın her harita elmas verir (haritanın zorluğuna ve kalan canına göre; aynı haritayı yeniden kazanmak yarısını verir). Elmaslarla **Gelişim Ağacı**'ndan yeni kuleler ve kulelerin II. ve III. seviyelerini sırayla açarsın; açtığın her şey bütün haritalarda geçerlidir. Test modunda bütün ağaç açıktır.
- **Sınırsız seed haritası:** haritalar bir sayıdan (seed) üretilir. Harita seçme ekranındaki **Seed Haritası** düğmesiyle seed'ler arasında gezinip istediğini oynayabilirsin. Aynı seed her zaman aynı yolu, temayı, bossu ve zorluğu verir; arkadaşına seed numarasını söylemen yeter.
- **Birden fazla giriş ve çıkış:** bazı haritalarda yola yandan ek kollar bağlanır. Düşmanlar girişlerden sırayla çıkar ve her biri kendi koluyla ana yolu izler; ek çıkış kolu varsa bir kısmı oradan kaçmaya çalışır. Geçit, Buzul Tepeleri ve Volkan bölümleri ile seed haritalarının bir kısmı böyledir; seed ekranı haritanın kaç girişi ve çıkışı olduğunu gösterir.
- **Ekran görüntüsü modu:** `-screenshot KLASÖR` ile açılan oyun, bütün ekranların görüntüsünü Türkçe ve İngilizce olarak PNG'ye kaydedip kapanır (bkz. [Ekran görüntüsü modu](#ekran-görüntüsü-modu)).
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
| `make ekran` | Bütün ekranların görüntüsünü iki dilde çeker | `dist/ekran/tr/*.png`, `dist/ekran/en/*.png` |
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

Test modunda her şey sınırsızdır: altın azalmaz, can düşmez (kaçan düşman can götürmez), elmas sınırsız görünür; gelişim ağacının tamamı ve hazine odasının bütün güçlendirmeleri en üst seviyede açıktır. Bütün haritalar açıktır ve hiçbir şey kaydedilmez: test modunu kapatınca gerçek ilerlemen olduğu gibi geri gelir. Test modunu ana menüden **T** tuşuyla da açıp kapatabilirsin. Test modu açıkken harita seçme ekranında bir **Test Haritası** belirir. Bu haritada istediğin düşmanı tek tek çağırabilir (**Shift**+tıklama ile bir sürü birden), dalga numarasını da **[** ve **]** tuşlarıyla değiştirebilirsin.

## Ekran görüntüsü modu

```sh
make ekran             # ya da: go run . -screenshot dist/ekran
```

Oyun kendini sahne sahne kurar ve her ekranın görüntüsünü iki dilde de PNG olarak kaydedip kapanır: `dist/ekran/tr/*.png` ve `dist/ekran/en/*.png`. Ana menü, harita seçimi, eğitim, gelişim ağacı, hazine odası, başarımlar, ayarlar, savaş, kurma menüsü, dal seçimi, kahraman, mağaza, dört hava durumu, bölüm sonu bossu, zindan, duraklatma, zafer, oyun sonu ve test haritası çekilir. Sahneler oyuncunun yapabildiği hamlelerle (harita yükleme, kule kurma, dalga başlatma) kurulur; bu yüzden görüntüler oyunda gerçekten görülebilecek anlardır. Kayıt dosyana dokunulmaz: sahneler uydurma bir ilerlemeyle oynanır ve hiçbir şey diske yazılmaz.

Arayüzde bir şeyi değiştirdikten sonra bütün ekranlara iki dilde birden göz atmanın en kısa yolu budur. Yeni bir ekran eklersen `internal/game/screenshot.go` içindeki `shotScenes` listesine de bir sahne ekle.

## Kontroller

| Tuş / fare | İşlev |
|---|---|
| Sol tık (boş karo) | Kule kurma menüsünü açar |
| `1`–`9`, `0`, `-`, `=`, `B` | Kurma menüsü açıkken kule seçer (`B`: Kışla) |
| Sol tık (kule) | Kuleyi seçer |
| `U` | Seçili kuleyi yükseltir |
| `R` | Seçili kuleyi onarır (eksik can oranında altın) |
| `S` | Seçili kuleyi satar (inşaat bitmeden basarsan bedelin tamamı geri gelir) |
| `F` | Seçili kulenin hedefini değiştirir: En önde, En güçlü, En arkada, En yakın |
| `Boşluk` | Sonraki dalgayı geri sayımı beklemeden başlatır |
| `P` | Oyunu durdurur / sürdürür (dururken kule kurma ve yükseltme emri verilebilir) |
| `Z` / `X` | Oyunu yavaşlatır / hızlandırır (0,5×, 1×, 2×, 3×) |
| Sağ tık / `Esc` | Seçimi iptal eder; seçim yoksa oyunu duraklatır |
| `F11` | Tam ekranı açar/kapatır |
| Sol tık (para / sandık) | Ganimeti toplar |
| `M` | Mağazayı açar / kapatır; açıkken `1`–`5` eşya alır |
| `T` | Takviye çağırır (nişan alınır; bekleme süresi 20 sn) |
| `H` | Kahramanı seçer; seçiliyken yola tıklamak onu oraya gönderir |
| `E` | Kahraman seçiliyken Kılıç Fırtınası (bekleme süresi 25 sn) |
| Sol tık / sağ tık (nişan alırken) | Bombayı, buzu ya da askerleri tıklanan yere bırakır / vazgeçer |
| `S` (harita seçme ekranı) | Seed haritası ekranını açar |
| `G` (ana menü, harita seçme ekranı) | Gelişim ağacını açar |
| `B` (ana menü) | Başarımlar ekranını açar |
| `D` (ana menü) | Kayıtlı oyuna devam eder |
| `O` (ana menü, harita seçme ekranı) | Hazine odasını açar |
| `←` / `→` (seed ekranı) | Önceki / sonraki seed |

Haritada kırmızı oklar düşmanların girdiği yeri, sarı oklar kaçtıkları (ve can götürdükleri) yeri gösterir; dalgalar arasında yanlarında **GİRİŞ** ve **ÇIKIŞ** yazar.

Dalgalar kendiliğinden de başlar: haritaya girince 30 saniyelik, iki dalga arasında 15 saniyelik bir geri sayım vardır. Dalgayı geri sayım bitmeden **Boşluk** ile çağırırsan **erken çağırma ödülü** alırsın: o dalganın bitiş ödülünün, sayımda kalan süre kadarı (hiç beklemeden çağırırsan tamamı, sayımın yarısında yarısı). Ödül dalga düğmesinde yazar. Dalgalar arasında verilen kurma ve yükseltme emirleri, dalga başlayınca işlemeye başlar.

Pencerenin boyutu değiştirilebilir, oyun pencereye göre ölçeklenir. Ses düzeylerini, ekran sarsıntısını ve FPS/CPU göstergelerini **Ayarlar** menüsünden değiştirebilirsin.

## Kayıt dosyası

Açılan haritalar, elmaslar, gelişim ağacında açılanlar, hazine odasının güçlendirmeleri ve ayarlar `kule-savunma/save.json` dosyasına kaydedilir. Dosya işletim sisteminin ayar klasöründe durur:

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

### Yeni yazı eklerken

Oyunun yazıları Türkçe yazılır, İngilizceleri [`internal/game/lang_en.go`](internal/game/lang_en.go) sözlüğünde Türkçe asıllarına göre durur:

- Çizilirken üretilen yazıyı `T(...)` ile sar: `T("Oyna")`, `fmt.Sprintf(T("Dalga %d"), n)`.
- Tablolardaki adlar ve açıklamalar (kule, düşman, harita, başarım...) kendiliğinden çevrilir; `ID` ve `Key` alanları kimliktir, çevrilmez.
- Sözlüğe karşılığını ekle. `make test` İngilizcesi olmayan, yer tutucuları uymayan ya da artık kullanılmayan yazıyı bildirir. Yazıların kutulara sığdığını denetleyen testler iki dilde de çalışır.

## Sürekli entegrasyon ve sürüm yayınlama

[.github/workflows/build.yml](.github/workflows/build.yml) dosyası her push'ta ve her pull request'te testleri çalıştırır, ardından Windows ve Linux sürümlerini derler. Derlenen paketler Actions sayfasında 14 gün boyunca indirilebilir.

Yeni bir sürüm yayınlamak için `v` ile başlayan bir etiket oluşturup push etmen yeterli:

```sh
git tag v0.2.0
git push origin v0.2.0
```

Etiketi gören Actions, paketleri o etiketin GitHub sürümüne (Release) yükler. Sürüm daha önce yoksa onu da oluşturur.

## Görseller ve lisans

Kuleler, böcek düşmanlar, harita ve inşaat görselleri Foozle'ın **Spire** paketlerinden alındı (çizer: Baldur, [foozle.io](https://foozle.io), CC0 1.0). Efektler **PVFX Foundry** paketinden (CC0 1.0). Ork, iblis, kan canavarı ve piyade **Tiny RPG Character Asset Pack** paketlerinden; balçık ve şövalye **Free Characters Animations Asset Pack**'ten. Bu iki karakter paketi oyunda kullanılabilir ama ham hâliyle yeniden dağıtılamaz. Sandıklar **Animated Chests**, paralar ve elmaslar **Coin_Gems**, mağaza ve ganimet efektleri **Effect and FX Pixel** paketlerinden; zindan karoları CraftPix'in **Free 2D Top-Down Pixel Dungeon Asset Pack** paketinden (oyunda kullanılabilir, ayrıca dağıtılamaz). Ayrıntılar: [`internal/assets/CREDITS.md`](internal/assets/CREDITS.md).

Oyundaki yazı tipi **BoldPixels by YukiPixels** ([yukipixels.itch.io/boldpixels](https://yukipixels.itch.io/boldpixels)), [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/) lisanslıdır; değiştirilmeden kullanılmıştır.

Hangi dosyanın hangi paketten geldiği [internal/assets/CREDITS.md](internal/assets/CREDITS.md) dosyasında yazıyor.
