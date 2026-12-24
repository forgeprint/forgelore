# İlerleme

Oturumlar arası günlük (plan, çalışma kuralı 9). Kronolojik, uzun, **yalnız
eklenir**: gerekçeler ve bir şeyin nasıl bulunduğu tarihli bölümlerde, en
yenisi en sonda.

**Nerede kaldığımız burada değil, `docs/durum.md`'de.** Yeni bir oturum oradan
başlar; buraya bir gerekçe ya da bir bölüm gerektiğinde gelir. Bu dosyanın
başındaki özet tablosu 2026-12-05'te oraya taşındı, çünkü 6 Ekim'de kalmıştı.

---

## Faz 0 — Depo ve yönetişim

**Durum:** Tamam. Adım 1–7 bitti, kabul kriterleri karşılandı.

### 2026-09-25

Tamamlananlar:

- `[SEN]` Ad kontrolleri yapıldı, çakışma bildirilmedi.
- `[SEN]` `forgeprint/forgelore` deposu açıldı (public).
- `[SEN]` Go kuruldu: `go1.27.0 windows/amd64`.
- `[SEN]` İlk commit `main`'e push edildi.
- `[CLAUDE]` Depo iskeleti: `go.mod` (`github.com/forgeprint/forgelore`, `go 1.26`),
  bölüm 3'teki klasör ağacı, `LICENSE`, `DCO`, `CONTRIBUTING.md`, `SECURITY.md`,
  `README.md`, `.gitignore`, `.gitattributes`, `.gitleaks.toml`.
- `[CLAUDE]` `cmd/forgelore/main.go`: yalnızca `version` ve `help`. Üç birim testi.
- `[CLAUDE]` Yerel betikler: `scripts/{test,build,crosscheck,gitleaks,ci}.sh`.
- `[CLAUDE]` `.github/workflows/ci.yml`.
- `[CLAUDE]` K1–K15 için 15 ADR + `docs/adr/README.md` dizini.
- `[CLAUDE]` `docs/plan.md` (planın repodaki kopyası), bu dosya.

Kabul kriterleri:

| Kriter | Durum |
|---|---|
| Boş main altı hedefte `CGO_ENABLED=0` ile derleniyor | ✅ linux/darwin/windows × amd64/arm64 |
| ADR'ler yazılı | ✅ 15/15 |
| Yerel test komutu çalışıyor | ✅ `./scripts/ci.sh` |

CI ilk koşusunda yeşil: Ubuntu runner, 53 saniye. Exec bit, LF normalizasyonu ve
gitleaks indirmesi CI'da da çalıştı.

### Bu fazda alınan kararlar

| Konu | Karar | Gerekçe |
|---|---|---|
| Asgari Go sürümü | `go 1.26` (N-1), toolchain 1.27 | Güncelleme gecikmesine tolerans, `modernc.org/sqlite` ile sorun yok |
| Yayın aracı | Düz betik, GoReleaser yok | K3'ün sıfır-bağımlılık ruhu |
| Dil | Kamuya açık doküman + kod İngilizce, iç notlar (bu dosya, `docs/plan.md`) Türkçe | Repo public, dış katkıya açık kalsın |
| Kamuya açık doküman adları | Plandaki Türkçe adlar İngilizceye çevrildi: `surumleme.md` → `versioning.md`, `uyumluluk.md` → `compatibility.md`. `ilerleme.md` iç not olduğu için Türkçe kaldı | Dil kararının doğrudan sonucu |
| Plan dosyası | `docs/plan.md` olarak repoda | Kilitli kararların tek kaynağı git'te izlensin (plan, bölüm 6) |
| CI zamanlaması | Faz 0'da | Dal korumasında zorunlu status check için çalışan bir kontrol gerekiyor; CGO sızmasını ilk günden yakalar |
| CI mantığı | YAML'da değil betikte; workflow yalnızca `scripts/ci.sh` çağırır | "CI yalnızca aynı komutları çağırır" (plan, Faz 0 / Adım 6) |
| Action sabitleme | Commit SHA ile, etiketle değil | Etiket sonradan taşınabilir, SHA taşınamaz |
| gitleaks | Resmî action değil, sürümü ve SHA-256'sı sabit binary | Resmî action organizasyon hesaplarında lisans anahtarı istiyor; binary yerelde ve CI'da birebir aynı çalışıyor |
| DCO kontrolü | CI'da değil, GitHub DCO uygulamasında | Yasal kontrol derleme hattına girmesin |
| Satır sonu | `.gitattributes` ile her şey LF | `core.autocrlf` açık; CRLF'e dönen betik shebang satırında kırılıyor |
| Boş paketler | `internal/*` altında boş Go paketi açılmadı, `.gitkeep` kondu | Boş paket derlemede gürültü yapar; paketler Faz 1'de ihtiyaç doğdukça açılacak |

### Doğrulanan dış sabitler

Hafızadan değil, kaynağından alındı (2026-09-25):

| Şey | Değer | Kaynak |
|---|---|---|
| `actions/checkout` | `3d3c42e5aac5ba805825da76410c181273ba90b1` (v7.0.1) | GitHub API, tag → commit |
| `actions/setup-go` | `b7ad1dad31e06c5925ef5d2fc7ad053ef454303e` (v7.0.0) | GitHub API, tag → commit |
| gitleaks | v8.30.1, beş platformun SHA-256'sı `scripts/gitleaks.sh` içinde | Release'in kendi `gitleaks_8.30.1_checksums.txt` dosyası |
| Apache-2.0 metni | `LICENSE`, 202 satır, ek bölümü şablon hâliyle bırakıldı | GitHub `licenses/apache-2.0` API'si |
| DCO 1.1 metni | `DCO`, 35 satır | developercertificate.org — sayfanın güncel hâlinde adres bloğu yok, metin birebir alındı |

`gitleaks dir` ve `gitleaks version` komut sözdizimi binary çalıştırılarak
doğrulandı, dokümantasyondan tahmin edilmedi.

---

## Faz 0 — açık maddeler

- ~~`[SEN]` GitHub DCO uygulaması~~ — kuruldu (2026-09-25).
- `[SEN]` **Dal koruması** ve zorunlu status check: CI artık bir kez koştuğu için
  `ci` kontrolü kural olarak seçilebilir.
- ~~`ubuntu-latest` imaj geçişi~~ — runner `ubuntu-24.04` olarak sabitlendi.
- `-race` ile test yok: yarış dedektörü CGO ister, Windows'ta ayrıca gcc.
  Faz 1'de eşzamanlılık girdiğinde Linux CI işi olarak yeniden değerlendirilecek.
- gitleaks sürüm yükseltme prosedürü `scripts/gitleaks.sh` başındaki yorumda;
  sürüm ve checksum birlikte değişir.
- `vendor/` henüz yok: bağımlılık girmeden `go mod vendor` bir şey üretmiyor.
  Faz 1'de `modernc.org/sqlite` eklenince oluşacak.

---


## Faz 1 — Kayıt formatı ve depolama çekirdeği

**Durum:** Adım 1 tamam (şema onaylandı, `docs/record-format.md`). Adım 2–7 sırada.

### 2026-09-25 — alınan kararlar

Kullanıcı tarafından verildi, ADR-0016/0017/0018 olarak yazıldı.

**Kayıt tipleri (ADR-0016).** Beş tip kalıyor. Enjeksiyon davranışı tipe bağlı
ve sabit:

| Tip | Oturum başı dizini | Eşleşen hatada | Aramada |
|---|---|---|---|
| `fix` | hayır | evet, tam ipucu | evet |
| `dead_end` | hayır | evet, fix'in yanında | evet |
| `command` | sadece başlık | hayır | evet |
| `decision` | sadece başlık | hayır | evet |
| `note` | hayır | hayır | evet |

- `related: [id]` tek yönlü yazılır, indeks yönsüz kabul eder.
- `superseded_by: id` olan kayıt hiçbir yoldan enjekte edilmez; aramada
  "supersede edilmiş" işaretiyle görünmeye devam eder.
- Tanınmayan tip korunur ve `note` gibi davranır (ADR-0011).

**Frontmatter ve config dili (ADR-0017).** Tek bir kısıtlı YAML lehçesi.
Destek: düz anahtar/değer, dize, tamsayı, bool, dize listesi (`[a, b]` ve `- a`),
`#` yorumu, ISO-8601 UTC tarih dizesi. Destek yok: iç içe harita, anchor/alias,
çok satırlı dize, sekme. Desteklenmeyen dosya atlanır (fail-open), `doctor`
dosya ve satırıyla raporlar. Yazıcı kanonik: sabit anahtar sırası, sabit
tırnaklama, LF. Gidiş-dönüş testi zorunlu ve bayt düzeyinde.

**Config (ADR-0018).** Aynı lehçe, noktalı anahtarla gruplama
(`inject.budget_tokens`). Ekip: `.forgelore/config.yaml` (commit edilir).
Kişisel: `.forgelore/local/config.yaml` (gitignore). Öncelik sırası:
bayrak > ortam değişkeni > yerel > ekip > varsayılan. Bilinmeyen anahtar uyarı,
hata değil.

### Adım 1 — onaylanan kararlar

- `fingerprint` **tekil** kalıyor. Aynı çözüm birden fazla varyantı kapatıyorsa
  ayrı kayıtlar olur; Faz 6'daki tekrar tespiti birleştirme önerir.
- `scope` çelişkisinde **dizin yetkili**, frontmatter alanı doğrulanır, `doctor`
  raporlar. Promote = dosyayı taşımak.
- `updated` alanı **yok**. Ekip kayıtlarının geçmişi git'te; her yazmada değişen
  bir alan gidiş-dönüş testini kirletirdi.
- ULID **büyük harf** (Crockford kanonik), arama büyük/küçük harf duyarsız.
- `fix`/`dead_end` oturum başı dizinine **girmiyor** — bu benim çıkarımımdı,
  kullanıcı itiraz etmedi. Dizin sabit bir maliyet olmasın diye.

### 2026-09-25 — Adım 2, 3, 4 tamam

- `internal/record/yaml.go` — kısıtlı YAML okuyucu. Desteklenmeyen her yapı
  satır numarasıyla ve **adıyla** hata veriyor ("anchors and aliases are not
  supported"), sadece "parse error" değil.
- `internal/record/encode.go` — kanonik yazıcı.
- `internal/record/record.go` — `Record`, `Decode`, `Encode`, doğrulama,
  `InSessionIndex()` / `InjectableOnMatch()`.
- `internal/record/ulid.go` — ULID üretimi, aynı milisaniyede ve saat geri
  giderse bile monotonik.
- `internal/store/store.go` — iki kapsam, atomik yazma (geçici dosya + rename +
  fsync), `Get`/`List`/`All`/`Promote`/`Init`, `Problem` raporlaması.

Testler: 4 dosya, `go test ./...` geçiyor. Kapsam: `record` %90.3,
`store` %75.4, `cmd/forgelore` %66.7.

Kanıtlanan davranışlar: gidiş-dönüş bayt eşitliği (tanınmayan alanlar dahil),
elle yazılmış dosyanın normalize edilip sonra sabit kalması, desteklenmeyen 16
YAML yapısının reddi, tanınmayan tipin `note` gibi davranması, dizin-kapsam
çelişkisinin düzeltilip raporlanması, bozuk dosyanın atlanması, promote'un
dosyayı taşıması.

Uygulama sırasında netleşen iki kural `docs/record-format.md`'ye yazıldı:
`#` yorumu tırnaksız değerde ancak boşluktan sonra başlar, ve tek tırnak bir
dize biçemi değil (hata veriyor).

### 2026-09-27 — Adım 5, 6, 7 tamam

- `internal/redact/` — maskeleme. 12 desen + `<private>` etiketi. Yazmadan önce
  çalışıyor: `store.Put` artık `([]redact.Finding, error)` döndürüyor ve
  kayıttaki metni de yerinde temizliyor, böylece çağıran elinde maskelenmemiş
  sürüm kalmıyor.
- `internal/store/index.go` — SQLite FTS5 indeksi. Artımlı güncelleme
  (mtime + boyut eşleşiyorsa dosya hiç okunmuyor; okunduysa hash eşleşmesi
  yeniden ayrıştırmayı atlıyor), `Rebuild`, `Search`, `ByFingerprint`, `Count`.
- Bozuk indeks sessizce siliniyor ve yeniden üretiliyor — türetilmiş veri.
- Arama FTS5 sözdizimi kabul etmiyor: her terim tırnaklı ifadeye çevrilip AND'
  leniyor, böylece kullanıcının yazdığı hiçbir şey sözdizimi hatası veremiyor.

#### Kabul kriteri ölçümü (10.000 kayıt, Windows 11 / go1.27)

| Ölçüm | Süre |
|---|---|
| Tam indeks üretimi | **1.911 s** |
| Değişiklik yokken yeniden tarama | **28 ms** |
| Arama (bm25 sıralı, 20 sonuç) | **6.5 ms** |
| Parmak izi araması | **33 µs** |
| İndeks dosyası | 8.6 MB |

Enjeksiyon yolundaki sayı 33 µs; hook bütçesi açısından sorun yok.

#### Ölçüm testinin yakaladığı hata

İlk koşuda 10.000 kaydın **4.020'si okunamadı**. Sebep: tamamı rakamdan oluşan
bir değer (ör. `fingerprint: 0000000000000000`) tırnaksız yazılınca tamsayı
olarak geri okunuyordu — baştaki sıfırlar gidiyor, kayıt bozuluyordu. Aynı şey
tamamı rakam olan bir ULID'nin de başına gelebilirdi.

İki taraflı düzeltildi: **yazıcı** geri okunduğunda sayı ya da bool olacak bir
dizeyi tırnaklıyor, **okuyucu** her skalerin metnini olduğu gibi saklıyor, yani
elle yazılmış tırnaksız dosya da yazarının kastettiği gibi okunuyor. İki
regresyon testi eklendi, `docs/record-format.md` ve ADR-0017 güncellendi.

#### İkinci bulgu: çapraz derleme aslında SQLite'ı sınamıyormuş

`scripts/crosscheck.sh` yalnızca `cmd/forgelore`'u derliyordu ve o paket henüz
`internal/store`'u import etmiyor — yani altı hedefteki "başarılı" çıktı
SQLite'a hiç dokunmamıştı. Betik artık her hedef için önce `go build ./...`
çalıştırıyor. Düzeltilmiş hâliyle **altı hedefin hepsi** `CGO_ENABLED=0` ile
derleniyor; ADR-0002'nin asıl vaadi ilk kez gerçekten doğrulandı.

#### gitleaks

Vendor ağacı taramaya 9 yanlış pozitif sokuyordu (hepsi SQLite'ın Go'ya
çevrilmiş tek bir üretilmiş dosyasında). `vendor/` allowlist'e alındı;
gerekçe `.gitleaks.toml` içinde yazılı.

### Karar — vendor depoya girdi

`go mod vendor` 10 modül, 2007 dosya, **135 MB** üretiyor (69 MB libc, 57 MB
sqlite; ikisi de her platform için üretilmiş C→Go çevirileri). ADR-0003 bunların
depoda olmasını söylüyor ama ADR yazıldığında bu sayı bilinmiyordu.

Karar: **girsin, K3 ne diyorsa o.** Kilitli bir kararı rahatsız ettiği için
değiştirmek disiplini aşındırır. Bedeli bilinerek kabul edildi.

İyi haber: çalışma dizini 135 MB ama git paketi **22.3 MiB**. Klonun ödediği
rakam bu — Go kaynağı iyi sıkışıyor. `.gitattributes` vendor ağacını satır sonu
dönüşümünden muaf tutuyor, böylece ağaç upstream'in yayımladığı baytlarla birebir
kalıyor; yerelde yeniden yazılmış bir vendor ağacı kimsenin incelediği şey
değildir.

Binary boyutu: şu an 1.6 MB, ama `cmd/forgelore` henüz `internal/store`'u
import etmiyor. SQLite bağlanınca gerçek boyut ~10 MB olacak (gösterge:
`internal/store` test binary'si 12 MB). Faz 2'de CLI indeksi kullanmaya
başlayınca kesin rakam ölçülecek.

---

## Faz 2 — Hata parmak izi ve CLI

**Durum:** Tamam. Adım 1–6 bitti, kabul kriteri elle denendi ve karşılandı.

### 2026-09-30 — Adım 2: hata örnekleri

Plan bu adımı `[SEN]` işaretlemişti; kullanıcı bana devretti. Web'den örnek
toplamak yerine hepsini **bu makinede gerçekten çalıştırarak** ürettim, çünkü
bir sitedeki çıktı "bu araç şunu basar" iddiasıdır, külliyatın amacı ise ne
bastığını gözlemlemek. Ayrıca Stack Overflow içeriği CC BY-SA lisanslı.

`scripts/capture-errors.sh` — yeniden üretilebilir toplama betiği. **56 dosya,
28 aile**, dört dil:

| Araç | Aile | Örnek |
|---|---|---|
| Go | 8 | undefined, tip uyuşmazlığı, kullanılmayan değişken, sözdizimi, bilinmeyen import, nil map panic, index panic, test hatası |
| Python | 8 | ModuleNotFound, NameError, TypeError, SyntaxError, AttributeError, ZeroDivision, FileNotFound, unittest |
| TypeScript | 4 | argüman tipi, bulunamayan ad, atanamayan tip, sözdizimi |
| Node | 3 | MODULE_NOT_FOUND, not-a-function, JSON parse |
| .NET | 5 | CS0103, CS0029, sözdizimi, tüm yollar dönmüyor, NullReference |

Her aile **iki varyant** halinde yakalandı (`a`, `b`): farklı isimli çalışma
dizini, farklı satır numarası. Yani aynı hatanın parmak izinin *aynı*, farklı
ailelerin parmak izinin *farklı* olması gerektiğini test edebilecek malzeme var.

Sürümler: go1.27.0, dotnet 10.0.103, Node v22.12.0, Python 3.14.7,
TypeScript 7.0.2.

#### Temizleme hatası ve düzeltmesi

İlk koşuda iki dosyaya gerçek kullanıcı adı sızdı. Sebep: Node yolu JavaScript
string'i olarak basıyor, yani ayraçlar çift (`C:\Users\<ad>\app.js`); tek
ayraç için yazılmış sed kuralı bunu atlıyordu. Kendi kontrolüm de hatalıydı,
sızıntıyı ilk taramada göremedim.

Düzeltme: önce çift ayraçlı biçim, sonra tek ayraçlı biçim, en sonda da hesap
adının kendisi — hangi biçimde geldiğinden bağımsız olarak. Külliyat sıfırdan
yeniden üretildi, üç yol biçiminin hepsi `dev` gösteriyor.

#### Ham malzemeden şimdiden görünen kalibrasyon soruları

- Go: `# alpha` / `# beta` paket satırı parmak izine girmeli mi? Aynı hata başka
  pakette aynı hafızayı hak ediyor mu?
- .NET: `Time Elapsed 00:00:04.57` her koşuda değişiyor — silinmeli. Ama aynı
  çıktıdaki `CS0103` kod numarası anahtar, silinmemeli.
- .NET aynı hata satırını iki kere basıyor (özet bölümünde tekrar); tekrarlar
  normalleştirilmeli mi?
- Node: `MODULE_NOT_FOUND` kodu var ama `requireStack` makineye özgü.
- Python traceback'inde `File "..."` satırlarının kaçı ayırt edici?

### 2026-10-02 — ikinci geliştirme makinesi: macOS

Proje ilk kez Windows dışında kuruldu ve doğrulandı. Makine: macOS 27.0.1,
Apple Silicon (arm64).

- Go 1.27.1, `~/.local/go` altına kuruldu: resmî `go.dev` tarball'ı, SHA-256'sı
  go.dev'in yayımladığı değerle karşılaştırıldı. Sudo kullanılmadı, sistem
  dizinlerine dokunulmadı; PATH satırı `~/.zshrc`'ye eklendi.
- gitleaks 8.30.1 betiğin kendi indirmesiyle geldi, checksum tuttu.
- `./scripts/ci.sh` tamamı yeşil, 1 dk 17 sn.

**ADR-0002'nin asıl vaadi ilk kez ikinci bir işletim sisteminde gözlendi.**
Şimdiye kadarki kanıt çapraz derlemeydi — derlenen ikililer çalıştırılmamıştı.
Artık saf Go SQLite ikinci bir platformda gerçekten koştu.

#### Aynı ölçüm, iki makinede (10.000 kayıt)

| Ölçüm | Windows 11 / go1.27.0 | macOS arm64 / go1.27.1 |
|---|---|---|
| Tam indeks üretimi | 1.911 s | 689 ms |
| Değişiklik yokken yeniden tarama | 28 ms | 56 ms |
| Arama (bm25, 20 sonuç) | 6.5 ms | 4.99 ms |
| Parmak izi araması | 33 µs | 34 µs |
| İndeks dosyası | 8.6 MB | 8.6 MB |

Enjeksiyon yolundaki rakam iki makinede de ~33 µs. Donanıma değil erişim
yoluna bağlı görünüyor (tek satır, indeksli arama) — hook bütçesi için
taşınabilir bir sayı. Yeniden tarama macOS'ta iki kat yavaş; 10.000 `stat`
çağrısının maliyeti, indeksin kendisi değil.

#### Bu makinede olmayanlar

`scripts/capture-errors.sh`'in istediği dotnet, node ve tsc yok; python var
ama 3.9.6 (külliyat 3.14.7 ile üretildi). Külliyat commit'li olduğu için Faz
2'nin testleri etkilenmiyor. Ama **külliyatı yeniden üretmek ya da ona yeni
aile eklemek bu makinede yapılamaz**: Windows makinesinde yapılmalı, ya da
araçlar buraya kurulmalı.

### 2026-10-02 — külliyat gözden geçirildi, bir boşluk bulundu

`go/unknown-import` ailesinin `a` ve `b` varyantları **bayt bayt aynı**. Sebep:
hata metni ne paket adını ne de değişen bir satır numarasını içeriyor
(`main.go:3:8` iki koşuda da aynı). Bu aile README'nin "varyantlar, parmak
izinin yok sayması gereken yönlerden farklıdır" iddiasını karşılamıyor —
varyant testine girerse hiçbir şey kanıtlamaz, sadece testi yeşil gösterir.

Kalan 27 ailenin hepsinde gerçek fark var. Açık karar: aile yeniden yakalansın
mı (farklı import yolu / farklı satır gerekir, yani Windows makinesi), yoksa
varyant testinden muaf tutulup gerekçesi mi yazılsın.

---

### 2026-10-02 — Adım 1 ve 3 tamam: `internal/fingerprint`

Kalibrasyon soruları kullanıcıya külliyattan gerçek örneklerle soruldu, sekiz
kararın hepsi onaylandı. Alınan kararlar:

| # | Konu | Karar | Gerekçe |
|---|---|---|---|
| 1 | Kapsam | Çıktıdan **hata olayları ayıklanır**, her birine ayrı parmak izi | Tüm çıktıyı tek hash'lemek, ilgisiz ikinci bir hata eklenince parmak izini değiştirir — hafıza susar |
| 2 | Tanımlayıcılar | **Girer** (`greet`, `'appendx'`, `'no-such-package-here'`) | En ayırt edici sinyal ve aynı hata tekrarladığında aynı kalıyor |
| 3 | Sayılar | Planın "sayıları sil" kuralı **konuma bağlı** daraltıldı | `CS0103`, `TS2345`, `41 != 42` silinirse hata kimliğini kaybeder; silinen yalnızca satır:sütun, hex ofset ve süreler |
| 4 | Go paket satırı | `# alpha` parmak izine **girmez** | "undefined: greet"in çözümü hangi pakette olduğuna bağlı değil |
| 5 | Yığın izleri | Kare satırları **atılır**, mesaj + hata kodu kalır | Node'un 20 kare'si kendi iç satır numaraları; Node sürümü değişince hepsi kayar |
| 6 | Python kaynak yankısı | Kaynak satırı, karet ve fonksiyon adı **atılır**, yalnızca istisna satırı kalır | Yoksa parmak izi o projenin o satırına bağlanır |
| 7 | Komut | `araç + fiil` jetonuna indirgenir | Ortam öneki ve bayraklar aynı hatayı bölmesin |
| 8 | `go/unknown-import` | Varyant testinden **muaf**, gerekçesi yazıldı | İki yakalaması bayt bayt aynı; test geçse bile hiçbir şey kanıtlamaz |

Yazılanlar: `internal/fingerprint/{fingerprint,command,extract}.go`,
`{fingerprint,corpus}_test.go`.

Pozitif eşleştirici yaklaşımı seçildi: **tanınmayan her satır gürültüdür.**
Böylece gürültü deseni listesi tutmak gerekmiyor — ilerleme çubukları,
ayraçlar, sayaçlar, süreler, bannerlar ve yığın kareleri zaten tanı değil.
Her desen satır başına çapalı; bu göründüğünden fazla iş yapıyor, çünkü
`at Object.<anonymous> (C:\work\app.js:1:13)` dosya, satır ve sütun taşıyor
ama bunlar satırın ilk jetonu değil, o yüzden konum eşleştiricisi onlara
erişemiyor.

#### Ölçüm (28 aile, 56 dosya)

| Ölçüm | Sonuç |
|---|---|
| Tanı çıkarılamayan dosya | **0 / 56** |
| Varyant eşleşmesi (kaçırma) | **27 / 27, 0 kaçırma** (1 aile muaf) |
| Aileler arası çakışma | **31 parmak izinde 0** |
| Test kapsamı | %100 |

#### Bu adımda netleşenler

- **Parmak izi uzunluğu normatif hâle geldi:** SHA-256'nın ilk 8 baytı, 16
  küçük harf hex. `docs/record-format.md` zaten örneklerinde bu biçimi
  kullanıyordu, artık yazılı.
- **Aynı metin, farklı sütun tek parmak izine düşüyor.** `tsc` bozuk dosyada
  üç tanı basıyor; ikisi farklı sütunda `':' expected.` ve sütun silinince
  birleşiyorlar. Doğru sonuç — eksik iki noktanın çözümü hangi sütunda
  olduğuna bağlı değil — ama test 3 değil 2 bekliyor, sebebi yazılı.
- **Mesaj içindeki konum bilgisi silinmedi.** Node'un
  `... at position 2 (line 1 column 3)` ifadesi duruyor. İki varyantta da
  aynı olduğu için külliyat bir şey söylemiyor; başka konumdaki bozuk JSON'ın
  *farklı* hata olması savunulabilir olduğu için olduğu gibi bırakıldı.
  Gerçek projelerden örnek gelince yeniden bakılacak.

#### Açık risk — komut jetonundaki fiil (karar 7'nin bedeli)

Aynı derleme hatası `go build`, `go test`, `go run` ve `go vet` altında
çıkabilir. Fiil parmak izine girdiği için bunlar **farklı** parmak izi
üretiyor: `go build` ile çözülmüş bir hata, aynı kod `go test` altında
patladığında bulunamaz. Külliyat bunu ölçemiyor, çünkü her aile tek komutla
yakalandı — ama `go/panic-*` ailesi `go run .`, derleme hataları
`go build ./...` ile yakalandı, yani senaryo uydurma değil.

Karar 7 onaylandığı gibi uygulandı. Öneri: **fiil çıkarılsın, yalnızca araç
(`go`, `dotnet`, `python`, `node`, `tsc`) kalsın** — mesajlar zaten
`go build` ile `go test` çıktısını birbirinden ayırmaya yetiyor. Kullanıcıya
bırakıldı, kendi başına değiştirilmedi.

---

### 2026-10-02 — karar 7 geri alındı: fiil parmak izinden çıktı

Önceki adımın "Açık risk" başlığı kullanıcıya iletildi, değişiklik onaylandı.
Komut jetonu artık `araç + fiil` değil **yalnızca araç**: `go build ./...`,
`go test ./...`, `go run .` ve `go vet ./...` hepsi `go`.

Gerekçe: aynı derleme hatası dört fiilin hepsinin altında çıkabiliyor ve
`go build` ile çözülmüş bir hata `go test` altında bulunamıyordu. Fiilin
ayırt edeceği şeyi mesaj zaten ayırıyor. Külliyatta kayıp yok: değişiklikten
sonra da 27/27 varyant eşleşiyor, 31 parmak izinde 0 çakışma.

İki test eklendi: dört fiilin aynı parmak izini ürettiği, ve araç değişince
(`python` ile `node` aynı `SyntaxError` metnini basınca) parmak izinin hâlâ
ayrıldığı.

### 2026-10-02 — Adım 4, 5, 6 tamam: CLI

Plan bu adım için iki soru soruyordu. Kullanıcı "önerilerinle ilerle" dedi,
alınan cevaplar:

**Komut adları ve bayraklar.** Plandaki adlar olduğu gibi: `init`, `record`,
`recall`, `search`, `show`, `index rebuild`, `doctor`, `stats`. Ortak
bayraklar `--json` ve `--dir`. Proje kökü git gibi yukarı yürüyerek bulunuyor
— ajan komutlarını kökte değil, derlemenin patladığı alt dizinde çalıştırır.

**`init` ne oluştursun.** `.forgelore/records/`, `.forgelore/local/` ve
`.forgelore/.gitignore`. Üçüncüsü asıl sebep: indeksini commit eden kullanıcı
her pull'da çakışan türetilmiş bir dosya commit etmiş olur, local kapsamını
commit eden de kendine ait olması gereken kayıtları paylaşmış olur.
**`config.yaml` oluşturulmadı** — henüz onu okuyan kod yok, ve hiçbir şeyin
okumadığı bir yapılandırma dosyası yazmak yükümlülüktür. ADR-0018 uygulanınca
eklenir.

`init` **AGENTS.md yazmıyor**, yazılacak tek satırı ekrana basıyor (plan
Adım 6). AGENTS.md projenin kendi dosyası; onu izinsiz düzenleyen araç
kurulmaz olur.

#### Uygulama sırasında alınan kararlar

- **Her okuma komutu önce indeksi senkronlar.** Değişiklik yokken maliyeti
  ölçülmüştü (28–56 ms / 10.000 kayıt); alternatifi bayat indeksten cevap
  veren ve bu yüzden daha az güvenilen bir araç.
- **`recall` hata döndürmüyor.** Eşleşme yoksa, hatta `.forgelore` hiç yoksa
  bile 0 ile çıkıyor ve hatayı yine de parmak izliyor. Bu enjeksiyon yolu;
  burada hata döndüren araç ajana kendisini çağırmamayı öğretir (ADR-0007).
- **`record` iki hata arasında seçim yapmıyor.** Çıktıda birden fazla hata
  varsa reddediyor ve parmak izlerini listeleyip `--fingerprint` istiyor.
  İlkini seçmek, aracın hangi tanıyı önce bastığına göre karar vermek olurdu.
- **Konumsal argümandan sonraki bayraklar da okunuyor.** Go'nun `flag`
  paketi ilk konumsal kelimede duruyor, yani `forgelore search sqlite --json`
  "sqlite --json" arıyordu. Elle denerken çıktı; `parseInterspersed` ile
  düzeltildi, testi var.

#### Kabul kriteri — elle denendi

Plan: "Hiçbir ajan entegrasyonu olmadan, bir ajan sadece AGENTS.md
yönlendirmesi ve shell ile hatayı sorgulayıp geçmiş çözümü bulabiliyor."

Derlenmiş binary ile, gerçekten patlayan iki Go projesi üzerinde koşuldu:

1. `demo` projesinde `go build ./...` → `undefined: greet`. `recall`:
   "1 error(s), 0 with something recorded".
2. Bir `fix` ve bir `dead_end` kaydedildi, parmak izi `cd023fb609411574`.
3. **Ayrı bir projede**, farklı modül adı, farklı paket, farklı dosya,
   farklı satır (`internal/svc/svc.go:7:2`) aynı hata üretildi.
4. O çıktı `demo` projesinde `--command "go test ./..."` ile — yani **kayıttan
   farklı bir fiille** — sorgulandı: ikisi de bulundu.

Yani parmak izi dosyadan, satırdan, paketten, modül adından ve fiilden
bağımsız çalışıyor. Karar 7'nin geri alınması 4. adımda doğrudan karşılığını
verdi.

#### Ölçümler

| Ölçüm | Değer |
|---|---|
| `recall` çağrı süresi | **~9.6 ms** (10 koşu / 96 ms, süreç başlatma dahil) |
| Host binary | **7.1 MB** |
| Test kapsamı | `fingerprint` %100, `cmd/forgelore` %84.4 |

Binary boyutu Faz 1'de "~10 MB olacak" diye tahmin edilmişti; `cmd/forgelore`
artık `internal/store`'u gerçekten import ettiği için ölçülen rakam bu.
`CLAUDE.md`'deki eski not düzeltildi.

#### gitleaks kendi testimi yakaladı

`TestRecordRedacts`'in fixture'ı `AWS_SECRET_ACCESS_KEY=` yanında yüksek
entropili bir dizeydi ve `scripts/gitleaks.sh` CI'ı kırdı. Değer sahteydi ama
tarayıcı haklıydı. Allowlist'e almak yerine fixture düşük entropili bir
yer tutucuyla değiştirildi — bir testi allowlist'e almak, aynı dosyadaki
gerçek bir sızıntıya karşı tarayıcıyı kör eder.

---

### Faz 2 — açık maddeler

- `[SEN/CLAUDE]` `go/unknown-import` yeniden yakalanmalı: farklı import yolu,
  kayan satır. Windows makinesi gerekiyor.
- Külliyatta gerçek projelerden hata yok — hepsi küçük ve kasıtlı örnekler.
  `testdata/errors/README.md` bunu zaten söylüyor; parmak izi kurallarının
  asıl sınavı o malzeme.
- `config.yaml` okunmuyor: ADR-0018 yazılı ama uygulanmadı, `init` de bu
  yüzden dosyayı oluşturmuyor. Bayrak > ortam > yerel > ekip > varsayılan
  önceliği hâlâ kodda yok.

---

## Faz 3 — Ölçüm altyapısı

**Durum:** Tamam. Adım 0–6 bitti. Kabul kriterinin sentetik yarısı karşılandı,
gerçek Claude Code oturumu yarısı `[SEN]` olarak açık.

### 2026-10-05 — dış gerçekler doğrulandı, plan buna göre değişti

Kural 7 gereği hafızadan değil kaynağından (resmî dokümantasyon, 2026-10-05).
Çıkan tablo planın Adım 3 varsayımını bozdu:

| Kanal | Kümülatif oturum kullanımı | Not |
|---|---|---|
| Hook stdin | **yok** | Ortak alanlar yalnızca `session_id`, `prompt_id`, `transcript_path`, `cwd`, `permission_mode`, `effort`, `hook_event_name` |
| Status line stdin | **`cost.total_cost_usd`** | "the estimated cost of all API calls in the current session" |
| Status line token alanları | **hayır** | `context_window.total_input_tokens` = "tokens currently in the context window, from the most recent API response" |
| OpenTelemetry | evet, `claude_code.token.usage` | Dosya exporter'ı yok; collector = daemon = K8 ihlali |

Üç sonuç:

1. **Enjeksiyonu yapan kod yolu kullanımı göremiyor.** Hook ile status line
   ayrı kanallar; ikisini birleştiren şey oturum kimliği.
2. **Token kümülatif değil, dolar kümülatif.** Karşılaştırma birimi dolar
   oldu. ADR-0019 olarak yazıldı.
3. **Döngü sayımı hiçbir şeye muhtaç değil.** "Aynı oturumda aynı parmak izi
   tekrar" tamamen kendi defterimizden ölçülüyor — kullanım okuyucusu olmayan
   ajanda bile bir karşılaştırma kalıyor. Bu planda yoktu, eklendi.

Bir de Faz 4'ü ilgilendiren bulgu: Claude Code'da **`PostToolUseFailure`**
diye ayrı bir olay var, planın "PostTool + başarısız çıkış" davranışı için
birebir. Faz 4 Adım 1'deki kanonik olay listesi gerçek adlarla güncellenmeli
(`UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `PostCompact` de var).

### Adım 0 (yeni) — ADR-0018 uygulandı

Plan Faz 3'te config öngörmüyordu ama Adım 2 ve 4 ayar istiyor.
`internal/config`: beş kaynak (bayrak > ortam > yerel > ekip > varsayılan),
her değer nereden geldiğini taşıyor ve `doctor` bunu basıyor — ADR-0018'in
açıkça istediği şey, çünkü beş kaynakla hiçbir dosya etkin değeri göstermiyor.

Tanımlı anahtarlar yalnızca **tüketicisi olanlar**: `measure.ledger`,
`measure.ab.control_percent`, `measure.ab.salt`, `report.period_days`.
`inject.budget_tokens` gibi Faz 4 anahtarları eklenmedi — hiçbir şeyin
okumadığı anahtar, aracın vermediği bir söz.

### Adım 1 — defter

`.forgelore/ledger/{injections,usage}-YYYY-AA.jsonl`, append-only.
**İndekse konmadı:** indeks türetilmiş ve okunamayınca siliniyor, defter ise
olanın tek kopyası. Kayıt da değil — kayıt birinin yazdığı hafıza, bu ölçüm.
`init` artık `ledger/` satırını da `.gitignore`'a koyuyor.

Satır tek `write` çağrısıyla yazılıyor: hook ile status line aynı anda
tetiklenebiliyor ve yarım satırların iç içe girmemesi gerekiyor.

### Adım 2 — A/B ataması

Durumsuz: `sha256(salt + "\x00" + session) % 100 < control_percent`.
Saklanan duruma güvenilemez çünkü her komut ayrı bir süreç (K8). Hash sayesinde
oturumun yüzüncü sorgusu birincisiyle aynı kola düşüyor; saklanacak dosya,
bozulacak durum, bayatlayacak şey yok. Varsayılan 0, yani deneme kapalı.

**Kontrol kolu bir miss'ten ayırt edilemiyor** — eşleşmeler yazdırılmadan önce
siliniyor, `--json` dahil. Defter eşleşmenin var olduğunu yine de kaydediyor;
farkı insan `report`'ta görüyor. Ajan hangi kolda olduğunu anlarsa deneme
bozulur.

### Adım 4, 5 — rapor ve anlamlılık

Bootstrap, t-testi değil: oturum maliyetleri çarpık, sıfırdan küçük olamıyor,
kollar küçük. Yeniden örnekleme yalnızca "bu oturumlar kendilerinin örneği"
varsayıyor. 2000 tur, medyan farkı üzerinde %95 aralık; aralık sıfırı
kapsıyorsa "anlamlı değil" yazılıyor, kol başına 3 oturumun altında hiç
hesaplanmıyor.

Kullanım yoksa maliyet karşılaştırması **nil** — rapor ölçmediği tasarrufu
iddia etmiyor, onun yerine nasıl bağlanacağını söylüyor.

#### İki test, iki bulgu

- **Aralık tekrarlanabilir değildi.** Seed sabitti ama kollar map üzerinde
  dönülerek kuruluyordu ve Go map sırasını rastgeleleştiriyor; aynı veriden
  farklı sıralı dilim, farklı yeniden örnekleme. Dilimler sıralanarak
  düzeltildi. Aynı defterden iki kez farklı sayı veren ölçüme kimse inanmaz.
- **Oturum kimliği olmayan satırlar döngü uyduruyordu.** Hepsi boş oturumda
  birleşince alakasız çağrılar tek bir döngüye benziyordu. Artık harcama
  tarafına sayılıyor, döngü ve maliyet tarafına sayılmıyor.

### Kabul kriteri

Plan: "Sentetik verilerle rapor doğru hesaplıyor. Gerçek bir Claude Code
oturumundan kullanım verisi okunabiliyor."

**Birinci yarı karşılandı.** Derlenmiş binary ile 24 oturumluk deneme: %50
kontrol, kontrol kolu aynı hataya üç kez toslayacak şekilde, tedavi kolu bir
kez. Rapor doğru çıkardı — döngü farkı 2.00 [2.00, 2.00], maliyet farkı
$0.5500 [$0.4900, $0.6100], ikisi de anlamlı. Ayrıca iki kolun aynı dağılımdan
geldiği durumda "anlamlı değil" dediği birim testiyle sabitlendi.

**İkinci yarı açık.** Gerçek bir oturumdan okumak için status line'ın
bağlanması gerekiyor (`forgelore usage --help-wiring` komutu tam ayarı
basıyor). Bu makinedeki mevcut oturum verisine erişmem PII gerekçesiyle
reddedildi; doğru karar. Faz 4 Adım 4 zaten gerçek örnek toplamayı `[SEN]`
işaretlemiş, aynısı burada da geçerli.

#### Ölçümler

| Ölçüm | Değer |
|---|---|
| Test kapsamı | `fingerprint` %100, `measure` %93.1, `config` %89.3, `cmd` %87.4 |
| Defter satırı | ~170 bayt |
| Bootstrap | 2000 tur, raporda gözle görülür gecikme yok |

### Sırada

Faz 4 — Claude Code adaptörü ve hook çalıştırıcı. Planın sorduğu üç soru
cevapsız: varsayılan enjeksiyon bütçesi, adayların onaya sunulma biçimi, hook
zaman aşımı. Yukarıdaki `PostToolUseFailure` bulgusu Adım 1'i etkiliyor.

### Faz 3 — açık maddeler

- `[SEN]` Status line bağlanıp gerçek bir oturumdan kullanım okunduğunun
  gösterilmesi. Kabul kriterinin ikinci yarısı.
- Token tahmini dört bayt/token; düzyazı için kaba, kod için yanlış. Gerçek
  cevap tokenizer ister (K3 yasaklıyor). Rapor bunu "estimated" diye
  etiketliyor, ama karşılaştırma zaten dolar üzerinden.
- `claude_code.token.usage` (OTel) kümülatif token veriyor. Prometheus
  exporter'ı tek seferlik bir süreçle `localhost:9464/metrics` üzerinden
  kazınabilir — daemon gerekmez. Dolar yerine token karşılaştırmak istenirse
  yol bu; ölçülmedi, denenmedi.

---

## Faz 4 — Claude Code adaptörü ve hook çalıştırıcı

**Durum:** Adım 1, 2, 3, 5, 6, 7, 8 tamam. **Adım 4 (gerçek olay örnekleri) açık**
ve kabul kriterinin bir yarısını kilitliyor.

### 2026-10-05 — doğrulananlar (resmî dokümantasyon)

| Konu | Bulgu |
|---|---|
| Olay adları | Planın listesi yanlış: gerçekte `UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `PostCompact` ve ayrıca **`PostToolUseFailure`**; 30'dan fazla olay var |
| Çıktı | `hookSpecificOutput.additionalContext` ile bağlam verilir. Çıkış **2 = engelleme**, diğer sıfırdan farklı = kullanıcıya hata bildirimi |
| Zaman aşımı | `settings.json`'da hook başına saniye; varsayılan 600 s. Ama **`SessionEnd` için tüm hook'ların paylaştığı 1.5 s bütçe** var |
| Oturum durumu | Hook girdisi `scratchpad_dir` taşıyor (v2.1.257+) — oturuma özel geçici dizin |
| Eklenti | `.claude-plugin/plugin.json`, `hooks/hooks.json` `"hooks"` sarmalayıcısıyla. **`bin/` dizini olan eklentiyi claude.ai kurmuyor** |

**Doğrulanamayan, ve kritik olan:** başarısız bir Bash komutunda `tool_response`'un
şekli. Dokümantasyon örneği düz dize gösteriyor, şema vermiyor; sıfırdan farklı
çıkışta `PostToolUse` mi `PostToolUseFailure` mi tetiklediği de yazmıyor.

### Alınan kararlar

Yedi öneri kullanıcı tarafından onaylandı. ADR-0020 ikisini kayda geçiriyor.

| # | Karar | Gerekçe |
|---|---|---|
| 1 | Bütçe 500 token (`inject.budget_tokens`) | Dizin her oturumun ödediği sabit maliyet |
| 2 | Aday asla otomatik kayıt olmaz; `forgelore review` ile onaylanır | Komutun düzelmesi, birinin nedenini anladığı anlamına gelmiyor |
| 3 | Kendi son teslimimiz 500 ms (`hook.deadline_ms`); dış guard 5 s, SessionEnd 1 s | 1.5 s paylaşımlı bütçe |
| 4 | **Dört anlamsal olay**, ajanın yaşam döngüsü değil | Mirror edersek kanonik model her ajanla büyür |
| 5 | Eşlemeler **JSON** | ADR-0017 lehçesi iç içe harita kaldırmıyor; eşleme doğası gereği iç içe |
| 6 | Oturum durumu `scratchpad_dir`, yoksa `.forgelore/cache/sessions/` | Her hook ayrı süreç (K8) |
| 7 | Örnekler tek kullanımlık projede üretilecek | Senin oturum geçmişini okumamak için |

### Belirsizliği koda değil veriye hapsettik

`tool_response`'un şekli bilinmediği için ikisini birden yaptık:

- **Alan yolu bir liste.** `["tool_response.stderr", "tool_response.stdout", "tool_response"]` —
  ilk çözülen kazanıyor. Alan bugün dize, yarın nesne olsa da metin yerinde kalıyor.
- **Yalnızca `PostToolUseFailure` başarısızlık sayılıyor.** `PostToolUse` her
  durumda "başarılı" olarak eşleniyor. Çıkarım deseni uydurmadık: o olay
  tetiklenmiyorsa bedel *kaçırılmış bir enjeksiyon*, uydurursak bedel *çalışan
  bir komuttan sonra verilen yanlış ipucu*. Sessizlik ucuz olan hata.

Her ikisi de eşleme JSON'ında, yani gerçek örnekler gelince **yeniden derleme
olmadan** düzeltilir. `verified_against` şu an boş ve testi bunu sabitliyor.

### Yazılanlar

- `internal/agent/` — kanonik olaylar, eşleme formatı, çevirici, oturum durumu.
  Gömülü `mappings/claude-code.json`.
- `cmd/forgelore/hook.go` — çalıştırıcı, davranışlar, adaylar, `review`.
- `plugin/` — manifest + `hooks/hooks.json` + README.
- Oturum kimliği dosya adına **hash'lenerek** giriyor: dışarıdan gelen bir
  değer yol bileşeni olacaksa traversal'i kendimiz kesiyoruz.

### Kabul kriteri

| Kriter | Durum |
|---|---|
| Bozuk indeks, silinmiş klasör, zaman aşımında ajan etkilenmiyor | ✅ A–E senaryosu elle koşuldu, hepsi çıkış 0 |
| Gecikme ölçülmüş | ✅ defterde `hook_ms`, raporda p50/p95; ölçülen **p50 1 ms** |
| Gerçek Claude Code oturumunda ipucu enjekte ediliyor | ❌ **açık** |

Elle koşulan tam döngü (gerçek binary): SessionStart dizini → bilinmeyen hatada
sessizlik → komut düzelince aday → `review --accept` → **başka oturumda** aynı
hatada ipucu → kontrol kolunda sessizlik.

### 2026-10-05 — Adım 4 tamam: gerçek yükler eşlemeyi yalanladı

`claude` CLI kuruldu: **2.1.289**, resmî yerel yükleyiciyle
(`https://claude.ai/install.sh` → `downloads.claude.ai`). Betik çalıştırılmadan
önce okundu: `$HOME` altına kuruyor, SHA-256'yı manifest'ten doğruluyor, sudo
istemiyor. Node/npm gerekmedi.

**Oturum açma tuzağı:** CLI masaüstü uygulamasından **ayrı** kimlik doğruluyor.
Keychain'de `Claude Code-credentials` vardı ama o uygulamanın; CLI
`loggedIn: false` diyordu. Doğru komut `claude auth login`. İlk koşu login
olmadan yapıldığı için model turu hiç olmadı ve yalnızca oturum olayları
yakalandı — o koşudan çıkarılan "`scratchpad_dir` yok" sonucu **yanlıştı**,
artefakttı.

`scripts/capture-agent-events.sh` tek kullanımlık dizinde çalışıyor, kendi
`settings.json`'ıyla, kullanıcının yapılandırmasına dokunmadan; biri patlayan
biri çalışan iki komut koşturup dört olayı da yakalıyor, hesap adını `dev` ile
değiştiriyor ve kendi işini denetliyor.

#### Asıl bulgu: eşleme yanlıştı ve sessizce yanlıştı

Başarısız Bash komutunda **`tool_response` alanı hiç yok.** Çıktı üst düzey
`error` alanında, çıkış koduyla birlikte:

```
"error": "Exit code 1\n# example.com/broken/cmd/app\ncmd/app/main.go:4:2: undefined: greet"
```

Dokümantasyondan türetilen eşleme `tool_response.stderr`, `.stdout` ve
`tool_response`'a bakıyordu; üçü de yok. Olay çıktısız üretiliyor, parmak izi
boş dönüyor, **enjeksiyon yolu sonsuza kadar sessiz kalıyordu** — ve hiçbir
yerde hata görünmüyordu. Kural 7'nin tam olarak engellemek istediği şey.

*Başarılı* komutta ise `tool_response` **var**, nesne olarak (`stdout`,
`stderr`, `interrupted`). Yani iki olay gerçekten farklı şekilde. Yol-listesi
biçimi tam bunun içindi: düzeltme `error`'ı listenin başına eklemekten ibaret,
**JSON'da, yeniden derleme yok**.

Yüklerin söylediği iki şey daha:

- `is_interrupt` / `tool_response.interrupted` — kullanıcının durdurduğu komut
  hata değil. Eşlemeye `skip_when` eklendi.
- `scratchpad_dir` **dört olayda da var**. Oturum durumu ajanın zaten
  temizlediği yere yazılıyor; `.forgelore/cache/sessions/` yedeği duruyor
  çünkü dokümantasyon alanın bulunmayabileceğini söylüyor.

#### Durum

- `testdata/agents/claude-code/2.1.289/` — dört gerçek yük, temizlenmiş.
- `verified_against: "2.1.289"`, ve bir test bu iddianın arkasında külliyat
  olmasını şart koşuyor.
- `withoutSamples` **boş**, ve boş kalması zorunlu: eşlemeye örneksiz olay
  eklenirse sözleşme testi kırılıyor.
- Gerçek yük binary'den geçirildi: hafıza boşken sessiz, doluyken ipucu,
  `is_interrupt` ile sessiz.
- `internal/agent` kapsamı %95.6.

ADR-0020'ye tarihli bir güncelleme eklendi. Doğrulanan şey eşlemenin içeriği
değil **biçimi**: yanılmanın bedeli bir JSON düzenlemesi oldu.

### Sırada

Faz 5 — kendi MCP sunucumuz (K4). Faz 4'ten devreden açık karar kalmadı.

### Faz 4 — açık maddeler

- `PostToolUse` başarı yükünde `noOutputExpected` ve `isImage` gibi alanlar
  var; hiçbiri kullanılmıyor. İhtiyaç doğarsa eşlemeye eklenir.
- `UserPromptSubmit` ve `PreCompact` hiç kullanılmıyor. Planın kanonik
  listesinde vardılar; dört olaylı modelde karşılıkları yok.
- Eklenti elle kurulup gerçek bir oturumda denenmedi. `plugin/` hazır ve
  hook'lar gerçek yüklerle test edildi, ama uçtan uca "eklentiyi kur, hatayı
  tekrarla, ipucunu gör" adımı yapılmadı.

---

## Faz 5 — MCP sunucusu

**Durum:** Tamam. Adım 1–6 bitti, kabul kriteri iki istemciyle karşılandı.

### 2026-10-05 — spesifikasyon planı çürüttü, ölçüm kararı verdi

Güncel revizyon **2026-07-28** ve `initialize` el sıkışmasını **kaldırmış**.
Protokol durumsuz: her istek kendi sürümünü ve istemci yeteneklerini
`_meta.io.modelcontextprotocol/*` içinde taşıyor, sunucu `server/discover`
uygulamak zorunda, bilinmeyen sürüm `-32022` ile reddediliyor. ADR-0004'ün
"initialize ile sürüm müzakeresi" kapsamı artık önceki dönemi tarif ediyor.

Çift dönem gerekip gerekmediğini **ölçtüm**, akıl yürütmedim. Kaydedici bir
sunucuya karşı Claude Code 2.1.289:

| Çalışma zamanı | Ne gönderiyor |
|---|---|
| varsayılan (v2) | `server/discover`, `_meta` ile `2026-07-28`; `initialize` hiç yok |
| `MCP_SDK_GENERATION=v1` | `initialize` → `2025-11-25`, `notifications/initialized`, sonra `_meta`'sız `tools/list` |

Hangisinin seçildiği feature flag'e bağlı, bizim elimizde değil. Spesifikasyonun
uyumluluk matrisi net: legacy istemci + modern-only sunucu = başarısız. Yani
**oturumların yarısında Forgelore görünmez olurdu.** ADR-0021 yazıldı,
ADR-0004'e tarihli güncelleme düşüldü.

### Yazılanlar

- `internal/mcp/` — satır ayraçlı JSON-RPC, çift dönemli yönlendirme, dört araç.
- `internal/candidate/` — adaylar `cmd`'den çıkarıldı; hem hook hem `propose`
  yazıyor. Aday artık `title` taşıyabiliyor, `review --accept` onu kullanıyor.
- `forgelore mcp` komutu.
- `testdata/mcp/claude-code/2.1.289/{modern,legacy}.jsonl` — gerçek istemci
  istekleri, testte yeniden oynatılıyor.

Sunucu tek bir bağlantı durumu tutuyor: "bu süreç `initialize` ile açıldı"
bayrağı. Modern yol onu hiç okumuyor — durumsuzluk şartını dürüst tutan şey bu.

### Gerçek istemcinin yakaladığı uyum hatası

Elle sürdüğüm testlerin hepsi geçiyordu; `claude mcp list` ise bağlanmayı
reddetti:

```
Invalid result for tools/list: expected number, received undefined, path: ttlMs
```

**`cacheScope` gönderip `ttlMs` göndermemiştim.** İstemci kendi şemasına göre
doğruluyor ve araç listesini tümden atıyor. Yakalanan trafiği yeniden oynatmak
bunu göremezdi, çünkü külliyat isteği tutuyor, istemcinin cevap şemasını değil.
Kabul kriterinin "gerçek istemci bağlanabiliyor" demesinin sebebi tam olarak bu.

### İkinci bulgu: `command` atlanırsa hafıza kaçıyor

`recall_error`'ı `command` olmadan çağırınca parmak izi farklı çıkıyor, çünkü
araç adı parmak izinin parçası (Faz 2, karar 7). Aynı çıktı, `command` ile
`cd023fb609411574` ve eşleşiyor; onsuz `8bd855593ebb1628` ve eşleşmiyor. Araç
açıklaması artık bunu açıkça söylüyor ve bir test doğru kalmasını sağlıyor.

### Kabul kriteri — iki istemci

| İstemci | Sonuç |
|---|---|
| **Claude Code 2.1.289** | `claude mcp add` ile bağlandı (`✔ Connected`), model `recall_error`'ı çağırıp kaydedilmiş düzeltmeyi döndürdü |
| **@modelcontextprotocol/inspector** (resmî, CLI) | `tools/list`, `search`, `recall_error` çalıştı |

İkinci istemci için Node LTS v24.21.0 `~/.local/node` altına kuruldu
(nodejs.org tarball'ı, `SHASUMS256.txt` ile doğrulandı). Projenin kendi
bağımlılık kuralını etkilemiyor — Forgelore'un derlenmesi ya da test edilmesi
için gerekmiyor, yalnızca ikinci istemciyi koşturmak için.

### Sırada

Faz 6 — ekip akışı. **Adım 1 (`review`) zaten yazıldı**, Faz 4'te adaylar için
gerekmişti. Kalanı: `promote`, commit öncesi maskeleme kontrolü, tekrar
tespiti, ve `[SEN]` iki kişilik bir hafta denemesi.

### Faz 5 — açık maddeler

- `tools/list` sayfalama desteklemiyor (`cursor` yok sayılıyor). Dört araçla
  gereksiz; araç sayısı artarsa gerekir.
- MRTR (`InputRequiredResult`), abonelikler ve `notifications/tools/list_changed`
  uygulanmadı. Araç seti derleme zamanında sabit, hiçbirine ihtiyaç yok.
- Yalnızca stdio. Streamable HTTP ve yetkilendirme kapsam dışı (ADR-0004).

---

## Faz 6 — Ekip akışı

**Durum:** Adım 1–5 ve 7 tamam. Adım 6 (bir haftalık deneme) `[SEN]`.

### 2026-10-05 — koda bakınca plan kısaldı

| Adım | Durum |
|---|---|
| 1 `review` | **Zaten yazılmıştı**, Faz 4'te adaylar için gerekmişti |
| 2 `promote` | `store.Promote` Faz 1'den beri vardı; eksik olan CLI ve `tainted` kapısıydı |
| 3 `check` | Redaksiyon `Put`'ta zaten çalışıyordu; açık olan elle düzenlenmiş/merge'den gelmiş dosyaydı |
| 4 tekrar tespiti | **Bir boşluk açığa çıktı** (aşağıda) |

#### `superseded_by` hiç yazılmıyormuş

Kayıt formatı schema 1'den beri tanımlıyor, ADR-0016 davranışını belirliyor,
indeks saklıyor, `stats` sayıyor, `recall` superseded kayıtları enjekte
etmiyor — ama **hiçbir kod onu set etmiyordu.** Formatın yazılmamış yarısıydı.
`forgelore dedupe --supersede <eski> --by <yeni>` bunu kapatıyor.

### Alınan kararlar

| # | Karar | Gerekçe |
|---|---|---|
| 1 | `check` komutu + `init`'in bastığı hook satırı; `init --with-git-hook` isteğe bağlı kurar, mevcut hook'u **ezmez** | AGENTS.md'de aldığımız tavırla aynı: projenin dosyası projenindir |
| 2 | gitleaks zorunlu değil — kendi desenlerimiz her zaman, gitleaks varsa ek olarak; `doctor` hangisinin koştuğunu söyler | Kullanıcının duymadığı bir araç olmadan koşmayan kontrol, atlanan kontroldür |
| 3 | Tekrar tespiti yeni `dedupe` komutunda | |
| 4 | `tainted` için `--force-tainted` | Promote etmek, kimsenin yazmadığı bir şeyi paylaşmak demek (ADR-0013) |
| 5 | `check` yalnızca ekip kapsamını tarar | Local zaten makineden çıkmıyor; birinin kendi notlarını ona rapor etmek bu komutun işi değil |
| 6 | Deneme protokolü `docs/team-trial.md` | |

### Kabul kriteri — ikisi de ölçüldü

**Eşzamanlı kayıtta merge çakışması yok.** İddia edilmedi, koşuldu: bare bir
origin, iki klon, her birinde bir kayıt, sonra merge. Çakışma yok, iki hafıza
da sağ, ve `git ls-files` `ledger/`, `cache/`, `local/` içermiyor. Sebebi
tasarımda: her kayıt ULID adlı ayrı dosya, paylaşılan değişken dosya yok.

**Sır içeren kayıt commit edilemiyor.** Gerçek binary, gerçek git hook:
temiz kayıt commit oldu; dosyaya elle `DEPLOY_TOKEN=...` eklenince hook
commit'i engelledi ve `git log` 1'de kaldı.

Burada iki tarayıcının **birbirini tamamladığı** görüldü: gitleaks bu değere
"no leaks found" dedi (düşük entropi), yakalayan bizim `assigned-secret`
desenimiz oldu. Tersi de doğru — Faz 2'de gitleaks benim yüksek entropili
test fixture'ımı yakalamıştı, bizim desenlerimiz yakalamazdı.

### Düzeltme: Node zaten kuruluymuş

Faz 5'te ikinci MCP istemcisi için Node LTS v24.21.0'ı `~/.local/node` altına
kurmuştum. Makinede **zaten Node v22.23.3 vardı**, `~/.local/opt/node`
altında, sadece PATH'te değil — `~/.local/bin`'deki `pnpm`/`yarn` sembolik
bağları oraya işaret ediyormuş. `command -v node` boş dönünce kurulu değil
diye sonuçlandırmıştım, yeterince bakmamışım. Inspector mevcut Node ile de
çalışıyor; kurduğum kopya kaldırıldı.

Aynı şekilde gitleaks de `~/.local/bin/gitleaks`'te zaten varmış — `check`'in
gitleaks yarısı bu makinede gerçekten koşuyor.

### Sırada

Faz 7 — diğer ajanlar. Faz 6'dan devreden tek şey `[SEN]` bir haftalık deneme.

### Faz 6 — açık maddeler

- `[SEN]` İki kişi, bir hafta. Protokol `docs/team-trial.md`'de.
- `dedupe` yalnızca parmak izine bakıyor. Aynı şeyi söyleyen ama farklı
  parmak izine sahip iki kayıt görünmüyor; metin benzerliği aramıyoruz.
- `check` ekip kayıtlarını tarıyor, commit edilecek **diff'i** değil. Bir sır
  kayda girip aynı commit'te silinirse yakalanmaz; bu hâliyle depoda duran
  hâli kontrol ediyor, ki asıl mesele de o.

---

## Faz 7 — Diğer ajanlar

**Durum:** Copilot CLI doğrulandı (1.0.91, üç gerçek yük). Codex CLI'nin
eşlemesi yazıldı ama **doğrulanmadı** — oturum açılmasını bekliyor.
`docs/compatibility.md` yayımlandı.

### 2026-10-05 — dördü de A adayı çıktı

| Ajan | Hook yapılandırması | Olay adları | Hata olayı |
|---|---|---|---|
| Codex CLI | `~/.codex/hooks.json` veya `config.toml`; **varsayılan kapalı** (`features.hooks`), proje kapsamı güven istiyor | `PreToolUse`, `PostToolUse`, `SessionStart/End`… (12) | yok |
| Copilot CLI | `.github/hooks/*.json`, `~/.copilot/hooks/` | camelCase: `postToolUse`, **`postToolUseFailure`** | var |
| Gemini CLI | `.gemini/settings.json` | **`BeforeTool`/`AfterTool`** | doğrulanmadı |
| Cursor | `.cursor/hooks.json` | `beforeShellExecution`, `afterFileEdit`, `afterMCPExecution` | yok |

Planın A/B/C seviyelendirmesi beklenenden az ayırt edici: 2026 sonunda büyük
dördün hepsinde hook **ve** MCP var. Bu yüzden tabloda seviye, **reklam
edileni değil doğrulananı** gösteriyor.

### Eşleme formatında gerçek bir boşluk çıktı

Copilot CLI bağlamı **üst düzey `additionalContext`** ile istiyor; Claude Code
`hookSpecificOutput` sarmalayıcısıyla. Eşleme formatında cevap şekli yoktu —
`cmd/forgelore/hook.go` Claude Code'un şeklini kodda sabitlemişti. K5'in
engellemesi gereken şey tam buydu ve ikinci ajan gelene kadar görünmedi.

Format `response` bölümü kazandı:

```json
"response": { "context_path": "hookSpecificOutput.additionalContext",
              "event_name_path": "hookSpecificOutput.hookEventName" }
```

Copilot için yalnızca `"context_path": "additionalContext"`. Noktalı yoldan iç
içe nesne kuruluyor. Artık yeni bir ajan için Go değişikliği gerekmiyor —
gerekirse bu, formatın bir eksiği demektir ve öyle kaydedilmeli.

### Yazılanlar

- `internal/agent/mappings/{codex-cli,copilot-cli}.json` — ikisi de
  `verified_against: ""`, ve bir test boş olmayan bir iddianın arkasında
  külliyat olmasını şart koşuyor.
- `scripts/capture-agent-events.sh` artık **profil alıyor**: ajan başına
  binary adı, sürüm komutu, hook config yolu ve biçimi, headless çağrı.
  Codex için `features.hooks=true` ve hook güvenini atlama da profilde.
- `docs/compatibility.md` — seviye, doğrulanan sürüm, ve her ajan için neyin
  test edilmediği.
- Belgelenen yükleri sabitleyen testler. **Geçmeleri doğrulama değil**;
  eşleme yazıldığı gün neye inanıldığının kaydı, ki ilk gerçek yük bir fark
  olarak görünsün, gizem olarak değil.

### Kurulanlar

Codex CLI 0.160.0 ve GitHub Copilot CLI 1.0.91, mevcut Node ile
`~/.local` altına. İkisi de **oturum açmamış** — `codex login`,
`copilot login` senin hesaplarını istiyor.

### 2026-10-05 — Copilot CLI doğrulandı, iki tahmin de yanlış çıktı

Oturum açıldı, `./scripts/capture-agent-events.sh copilot-cli` üç gerçek yük
topladı (1.0.91). Dokümantasyondan türettiğim eşlemenin **iki varsayımı da**
yanlıştı, ve ikisi de Forgelore'u sessiz bırakırdı.

**1. Yük kendi olayını adlandırmıyor.** Hiçbir yazımıyla `hookEventName` yok:
yük `sessionId`, `timestamp`, `cwd` ve olaya özgü alanlardan ibaret. Olay
yalnızca hangi hook girdisinin tetiklendiğinden belli. Eşleme formatı boş
`event_name` kazandı — "adı çağıran verir" — ve hook komutu taşıyor:
`forgelore hook --adapter copilot-cli --event postToolUse`.

**2. Patlayan komut, patlayan araç değil.** `go build`'in 1 ile çıkması
`postToolUse` olarak geliyor, `toolResult.resultType: "success"` ile, ve
kabuk çıkış kodu sonuç metninin sonunda:

```
<shellId: 0 completed with exit code 1>
```

Eşleme artık `output_matches` ile `completed with exit code [1-9]` arıyor.
Başarıda aynı yerde `exit code 0` var; ikisi de test edildi.
`postToolUseFailure` var ama *aracın* başarısızlığını anlatıyor, ki bozuk bir
derleme onu tetiklemiyor — örneği yok, `withoutSamples`'da gerekçesiyle
kayıtlı.

Üçüncü bir şey: Copilot proje içindeki `.github/hooks`'u geçici dizinde
okumadı. Kullanıcının gerçek `~/.copilot`'una yazmak yerine **`COPILOT_HOME`**
ile ajana kendi evi verildi; profil bunu yapıyor.

Yakalama betiği de değişti: olay adı artık hook girdisinden **argüman olarak**
geliyor, yükten ayrıştırılmıyor. Ayrıştırma zaten yalnızca Claude Code için
çalışıyordu.

### 2026-10-05 — Codex atlandı

Üç oturum açma denemesi: tarayıcı akışı iki kez, `--device-auth` bir kez.
Cihaz kodu kabul edilmedi; muhtemelen hesabın Codex CLI erişimiyle ilgili,
yani bizim tarafımızda bir iş değil. Kullanıcı atlamaya karar verdi.

Codex CLI'nin eşlemesi depoda duruyor, `verified_against: ""` ile, ve
`docs/compatibility.md` onu **"A, doğrulanmamış"** diye gösteriyor. Copilot'ta
dokümantasyondan türetilen iki varsayımın da yanlış çıktığı düşünülürse, bu
eşlemenin de yanlış olduğu varsayılmalı. Tabloda öyle duruyor.

Faz 4 ve Copilot'un dersi Codex'te de beklenmelidir: dokümantasyondan yazılan
eşleme yanlış çıkacak, ve yanlışın bedeli bir JSON düzenlemesi olacak.

### Faz 7 — açık maddeler

- `[SEN]` Codex CLI doğrulanmadı — oturum açılamadı, atlandı. Erişim
  olduğunda `./scripts/capture-agent-events.sh codex-cli` ve aynı döngü.
- Gemini CLI ve Cursor ayrı turlar. Cursor'ın olay modeli (kabuk öncesi /
  dosya sonrası) dört anlamsal olaya en uzak duran; `command_failed`
  karşılığı olup olmadığı bakılmalı.
- Plan `docs/uyumluluk.md` diyor; dosya `docs/compatibility.md` olarak
  yazıldı. Faz 0 kamuya açık doküman adlarını İngilizceye çevirmişti, planın
  bu satırı güncellenmemiş.
- Kullanım okuyucusu hâlâ yalnızca Claude Code'da. Diğerlerinde karşılığı
  görünmüyor; ADR-0012'nin dürüstlük sınırı zaten kapsıyor.

---

## Faz 8 — Dağıtım ve yayın

**Durum:** Adım 1–4 tamam. Adım 5 ve 6 `[SEN]`.

### Alınan kararlar

| # | Karar | Gerekçe |
|---|---|---|
| 1 | Release **etiketle tetiklenen CI**'da derleniyor, **taslak** çıkıyor | Yerelde derlemek imzalamanın önünü kapatıyor; taslak birinin okumasını zorunlu kılıyor |
| 2 | npm sarmalayıcı **ertelendi** | Plan "isteğe bağlı" diyor; `install.sh` aynı ihtiyacı karşılıyor ve npm yeni bir yayın yüzeyi açıyor |
| 3 | `~/.local/bin`'e kuruyor, PATH'te değilse **söylüyor** | Bugün `codex`/`copilot` ile tam bunu yaşadık: ikili oradaydı, kabuk görmüyordu |
| 4 | İlk sürüm `v0.1.0` | |
| 5 | İlk release'te **imzalama yok** | cosign keyless CI kimliğine bağlı; karar 1 sayesinde sonraki release'te ucuz |
| 6 | `docs/versioning.md` | Faz 0'ın İngilizceye çevirme kararı; plan `surumleme.md` diyor, `uyumluluk.md` gibi güncellenmemiş |

### Yazılanlar

- `scripts/release.sh` — kirli ağacı reddediyor, `ci.sh`'i koşuyor, altı
  hedefi etiket sürümüyle derliyor, `SHA256SUMS` yazıyor ve **kendi ürettiğini
  doğruluyor**. Yayımlamıyor; komutu basıyor.
- `scripts/install.sh` — platformu saptıyor, indiriyor, doğruluyor, kuruyor.
  `FORGELORE_BASE_URL` ile başka bir kaynağa yönlendirilebiliyor, kabul testi
  bunu kullanıyor.
- `.github/workflows/release.yml` — `v*` etiketinde, action'lar SHA ile
  sabitli, `contents: write`, taslak release.
- `docs/versioning.md` — üç bağımsız sürüm numarası ve 1.0 için gereken üç
  şey.

#### Eşleme formatı neden hâlâ 1

Faz 7'de iki kez genişledi (cevap şekli, çağıran-verir olay adı) ama ikisi de
**ekleme**ydi: ikisini de kullanmayan bir eşlemeyi eski Forgelore hâlâ
okuyabiliyor. Numara, var olan bir alanın anlamı değiştiğinde 2 olur.
`versioning.md` bunu yazılı hâle getirdi.

### Kabul kriteri — ölçüldü

Plan: "Temiz bir makinede tek komutla kurulum çalışıyor, checksum
doğrulanıyor."

`dist/` yerel bir HTTP sunucusundan servis edildi ve `install.sh` boş bir
`HOME` ile, kırpılmış `PATH` ile koşuldu: indirdi, doğruladı, kurdu,
`forgelore v0.1.0-test darwin/arm64 go1.27.1` bastı, ve `~/.local/bin`'in
PATH'te olmadığını söyledi.

**Asıl test reddetme tarafıydı:** ikiliye bir bayt eklendi, aynı koşu
checksum uyuşmazlığını iki hash'i de yazarak bildirdi ve **hiçbir şey
kurmadı**. GitHub olmadan gerçek test; gerçek release sonrası tekrarlanacak.

### Sırada

Faz 9 — kayma dedektörü ve bakım.

### Faz 8 — açık maddeler

- `[SEN]` İlk release'i yayımla: `./scripts/release.sh v0.1.0` çıktısını oku,
  etiketle, push et. Workflow taslağı üretir, yayımlamak sende.
- `[SEN]` Forgeprint marketplace kaydı, ayrı depoda.
- İmzalama sonraki release'e bırakıldı.
- npm sarmalayıcı yazılmadı.
- `release.sh` `crosscheck`'i iki kez koşuyor (biri `ci.sh` içinde, biri
  etiket sürümüyle). Birkaç saniye; bölmeye değmedi.

---

## Faz 9 — Kayma dedektörü ve bakım

**Durum:** Tamam. Adım 1–4 bitti, kabul kriteri karşılandı.

### Planın 1. adımı kaymayı göremezdi

Adım 1 "son sürümleri kurar ve **toplanan olay örnekleriyle** sözleşme
testlerini çalıştırır" diyordu. Ama toplanan örnekler ajan güncellendiğinde
değişmiyor — o testler bizim değişikliklerimizi yakalar, ajanınkileri değil.
Yeni sürümü kurmak hiçbir şeye dokunmaz.

Gerçek kayma ancak canlı ajandan **yeniden yakalayarak** görülür, o da oturum
açmış bir hesap ister. CI'da kimlik yok ve olmamalı. İkiye bölündü:

| | Ne görür | Nerede koşar |
|---|---|---|
| `drift-versions.sh` | "Yeni sürüm çıktı, kimse bakmadı" | CI, haftalık, kimliksiz |
| `drift-payloads.sh` | Alan gerçekten taşındı mı | Bakımcının makinesi, ajan oturum açmış |

Üç sürüm kaynağı da kimlik doğrulamadan sorgulanabiliyor: Claude Code
`downloads.claude.ai/.../latest`, Copilot ve Codex npm registry.

`drift-payloads.sh` **değerleri değil alan yollarını** karşılaştırıyor. Oturum
kimliği ve zaman damgası her koşuda değişir ve hiçbir şey anlatmaz; kaybolan
ya da beliren bir alan ise hikâyenin tamamı, çünkü eşlemenin bağlı olduğu şey
tam olarak bir alan yolu.

### Kabul kriteri — ve açtığı kör nokta

Plan: "Bir eşleme alanı bilerek bozulduğunda kayma dedektörü bunu yakalıyor."

İki bozma denendi:

1. `tool_input.command` → `tool_input.cmd`: **yakalandı**, dosya adıyla
   birlikte ("the command did not resolve").
2. `common.event_name` → `hookEvent`: **yakalanmadı.**

İkincisi gerçek bir kör noktaydı. Replay olay adını yedek olarak geçiriyordu
ve bu, eşlemenin bozuk `event_name` yolunu maskeliyordu — test geçerdi, ajanın
önünde çalışmazdı, çünkü Claude Code hook'u `--event` göndermiyor. Yedek artık
yalnızca eşleme "adı çağıran verir" (`event_name: ""`) dediğinde veriliyor.
Düzeltmeden sonra ikisi de yakalanıyor.

Canlı kontrol: `./scripts/drift-payloads.sh copilot-cli` gerçek ajana karşı
koşuldu, üç olayda da "unchanged" dedi.

### Yazılanlar

- `scripts/drift-versions.sh` — "hiç doğrulanmadı" ayrı bir durum olarak
  raporlanıyor, sessizce düşmüyor; Codex şu an onu tetikliyor.
- `scripts/drift-payloads.sh` + `capture-agent-events.sh`'e
  `FORGELORE_CAPTURE_OUT` (külliyatı ezmeden yakalamak için).
- `.github/workflows/drift.yml` — haftalık, **ajan başına tek issue**,
  başlıktan bulup yorum ekliyor. Her pazartesi yeni issue açan dedektör,
  insanların filtrelediği dedektördür.
- `doctor` artık kurulu ajan sürümlerini `verified_against` ile
  karşılaştırıyor ve **uyarıyor** — çıkış kodunu değiştirmiyor.
- `docs/mappings.md` + `CONTRIBUTING.md`'nin adaptör bölümü güncellendi (eski
  `adapters/` yolunu gösteriyordu).

İkisi de bilerek `ci.sh`'in dışında: biri ağ, diğeri oturum açmış ajan
istiyor, `ci.sh` ise her makinede çevrimdışı koşabilmeli.

### Sırada

Dokuz fazın tamamı bitti. Kalan işler `[SEN]`:

- İlk release (`./scripts/release.sh v0.1.0`, etiket, push).
- Forgeprint marketplace kaydı.
- İki kişilik bir haftalık ekip denemesi (`docs/team-trial.md`).
- Codex CLI doğrulaması, erişim olduğunda.
- 11 commit hâlâ yerelde; release workflow'u etikete bağlı, yani önce
  `git push origin main` gerekiyor.

### Faz 9 — açık maddeler

- Sürüm kayması yalnızca üç ajanı biliyor. Dördüncüsü eklenince
  `drift-versions.sh`'e bir kaynak eklenmeli.
- Dokümantasyon kayması ölçülmüyor. Bir ajan hook sayfasını değiştirirse
  sürüm değişmeden kayma olabilir; bunu yakalayan tek şey yeniden yakalama.

---

## 2026-10-05 — v0.1.0 taslak release, ve CI'ın hangi Go'yu kullandığı

Dokuz faz push edildi (`a8cd53f..0d1f0da`), CI yeşil. `v0.1.0` etiketlendi,
release workflow altı ikiliyi ve `SHA256SUMS`'u **taslak** release'e koydu.
Yayımlamak `[SEN]`.

### CI ile yerel derleme aynı baytları üretmiyor

Taslağı kontrol ederken çıktı: CI'ın ürettiği ikililer yereldekilerle
eşleşmiyor.

```
CI    go1.26.8 linux   darwin_arm64 -> 860b20b7...
yerel go1.27.1 darwin  darwin_arm64 -> 754facb9...
```

Sebep: `go-version-file: go.mod` + `check-latest: true`, ve `go.mod` `go 1.26`
diyor. Yani bu "**1.26'nın en son yaması**" demek, Go 1.27 değil. Üç sonuç:

1. Kullanıcıların indirdiği ikililer, desteklediğimizi iddia ettiğimiz asgari
   Go ile derleniyor. Kasıtlı değildi ama **doğru olan bu** — yoksa
   "Go 1.26 veya üstü" iddiası hiçbir yerde sınanmıyor.
2. `release.sh`'i daha yeni bir toolchain'le koşan biri eşleşmeyen baytlar
   üretir ve tekrarlanabilirlik sanıp kafası karışır.
3. En yeni Go yalnızca benim makinemde 1.27 olduğu için **kazara** kapsanıyordu.

Karar: asgari sürümle derlemeye devam, ve `docs/versioning.md`'ye "Which Go
builds a release" bölümü. Ayrıca `ci.yml`'ye ikinci bir iş eklendi
(`latest-go`, `go-version: stable`) — en yeni Go artık kaza eseri değil,
gerçekten test ediliyor. Matris yerine iki iş: setup-go ikisi için farklı
girdi alıyor, iki kez okunması gereken bir koşuldansa açık açık yazmak daha
iyi.

### v0.1.0 yayımlandı

https://github.com/forgeprint/forgelore/releases/tag/v0.1.0 — altı ikili ve
`SHA256SUMS`, CI'ın temiz runner'ında derlenmiş.

Yayımlarken iki karar:

- **Notlar yeniden yazıldı.** `--generate-notes` önceki etiket olmadığı için
  tek satırlık bir bağlantı üretmişti. İlk release'in neyin çalıştığını ve
  **neyin doğrulanmadığını** söylemesi gerekiyordu; Codex CLI'nin eşlemesinin
  dokümantasyondan yazıldığı ve aynı şekilde yazılan diğer her eşlemenin
  yanlış çıktığı notlarda açıkça yazılı.
- **Prerelease işaretlenmedi.** 0.x zaten erken olduğunu söylüyor, ama asıl
  sebep pratik: GitHub `/releases/latest` uç noktasından prerelease'leri
  dışlıyor ve `install.sh` tam olarak onu kullanıyor. İşaretlenseydi kurulum
  betiği release'i bulamazdı.

#### Faz 8 kabul kriteri artık gerçek

Gerçek release'e karşı, tek komutla, boş `HOME` ve kırpılmış `PATH` ile
koşuldu: indirdi, checksum'ı doğruladı, kurdu, `forgelore v0.1.0
darwin/arm64 go1.26.8` bastı, PATH uyarısını verdi, `init` ve `doctor`
çalıştı. Daha önce yalnızca yerel bir HTTP sunucusuyla test edilmişti.

`go1.26.8` damgası da yukarıdaki kararın kanıtı: kullanıcının indirdiği ikili
asgari Go ile derlenmiş.

### Kalanlar — hepsi `[SEN]`

- Forgeprint marketplace kaydı (ayrı depo).
- İki kişilik bir haftalık ekip denemesi (`docs/team-trial.md`).
- Codex CLI doğrulaması, erişim olduğunda:
  `./scripts/capture-agent-events.sh codex-cli`, sonra eşlemeyi düzelt,
  `verified_against`'i doldur, `docs/compatibility.md`'yi güncelle.
- Sonraki release'te imzalama (cosign keyless, artık CI'da derlendiği için
  mümkün) ve istenirse npm sarmalayıcı — ikisi de Faz 8'de bilerek ertelendi.

---

## 2026-10-05 — README demosu yazarken bulunan hata: `go vet` tanınmıyormuş

README'ye gerçek bir transcript koymak için demoyu koştururken çıktı:
**Forgelore `go vet` çıktısını hiç tanımıyordu.**

```
vet: ./main.go:3:2: undefined: greet
```

Konum eşleştiricisi satırın **ilk jetonuna** çapalı (bu, Node yığın
karelerini dışarıda tutan şeydi) ve ilk jeton `vet:` olunca nokta-uzantı
taşımadığı için hiç eşleşmiyordu. Hata `v0.1.0`'da var.

Acısı şurada: Faz 2'de fiili parmak izinden çıkarmanın **gerekçesi** "aynı
derleme hatası `go build`, `go test`, `go run` ve `go vet` altında çıkar"
idi. Fiili çıkardık, ama `go vet`'in çıktı biçimi yüzünden o yola hiç
varamıyorduk. Karar doğruydu, uygulaması yarımdı.

### Düzeltme

- `scripts/capture-errors.sh`'e `go/vet-undefined` ailesi eklendi, iki
  varyantla. Külliyat 58 dosya / 29 aile.
- `fileLineDiag` artık konumun önünde isteğe bağlı bir `kelime: ` öneki
  kabul ediyor. Çapa korunuyor, yani Node kareleri hâlâ dışarıda.

### Test düzeltmeyi yasaklıyordu

Düzeltmeden sonra `go/undefined-identifier` ile `go/vet-undefined` **aynı
parmak izini** üretti — `cd023fb609411574` — ve `TestFamiliesSeparate` bunu
çakışma sayıp kırıldı. Oysa istenen tam olarak buydu: iki aile, bir hata, iki
komut.

Test yeniden yazıldı. `sameError` listesi "bunlar bilerek aynı" diyor,
ayrışma kontrolü onları muaf tutuyor, ve yeni `TestOneErrorThroughTwoCommands`
**paylaştıklarını zorunlu kılıyor** — kesişim alarak, deterministik olarak.
Yani test artık özelliği yasaklamak yerine kanıtlıyor.

### v0.1.1 çıkarıldı

Karar: çıkarılsın. `go vet` kullanan biri hiçbir şey görmez ve sebebini
anlayamaz; bir sonraki sürümü beklemek, sessiz kalan bir aracı sahada
bırakmak olurdu.

https://github.com/forgeprint/forgelore/releases/tag/v0.1.1

Gerçek release'ten kurulup doğrulandı: `go vet` çıktısıyla kaydedilen
düzeltme, `go build` altında ve başka bir dosyada bulundu. Kurulan ikili
`v0.1.1 darwin/arm64 go1.26.8` — asgari Go kararı bu sürümde de geçerli.

Notlarda "nothing to migrate" yazılı ve doğru: `v0.1.0`'ın yazdığı kayıtlar
olduğu gibi okunuyor, o dönemde kaydedilmiş parmak izleri hâlâ geçerli.
`v0.1.0` yalnızca `go vet`'ten hiç parmak izi üretmiyordu.

README'ye gerçek transcript eklendi (demo GIF'in birinci alternatifi) ve
durum paragrafı düzeltildi: "yayımlanmış release yok" diyordu, oysa v0.1.0
yayımlanmıştı.

### Yeniden üretme külliyatı bozuyordu — iki şey daha çıktı

`./scripts/capture-errors.sh go` yalnızca yeni aileyi eklemedi, **mevcut
sekiz aileyi de yeniden üretti** ve macOS'ta koştuğu için Windows yol
biçimlerini sildi: `.\main.go` → `./main.go`, `C:/Users/...` →
`/var/folders/...`. Oysa külliyatın README'si tam olarak "bir Windows ev
dizini Windows ev dizini olarak kalır, çünkü normalleştirmenin başa çıkması
gereken şey budur" diyor. Eski dosyalar geri alındı, yalnızca
`go/vet-undefined` tutuldu.

İkincisi: frontmatter'daki `platform` alanı betikte **sabit** yazılmıştı
(`windows/amd64`). macOS'ta üretilen dosyalar darwin yolları taşırken
Windows olduklarını iddia ediyordu. Artık `go env GOOS/GOARCH`'tan türüyor.

Sonuç beklenmedik biçimde daha iyi: paylaşan iki aile artık farklı
işletim sistemlerinde yakalanmış durumda, yani
`TestOneErrorThroughTwoCommands` parmak izinin işletim sistemi, yol biçimi,
satır numarası ve alt komuttan **aynı anda** bağımsız olduğunu kanıtlıyor.

---

## 2026-10-05 — README demosu: transcript evet, GIF hayır

Soru "kurulum rozetinin altına kısa bir demo GIF ekleyelim mi" idi. İki
alternatif önerildi ve sırayla denendi.

### 1. Gerçek transcript — yapıldı

README'ye `## What it looks like` bölümü eklendi: `go build` patlıyor,
`recall` bilmiyor, kayıt yapılıyor, `go vet` aynı hatayı **farklı biçimde**
raporluyor, `recall` buluyor. Parmak izi ikisinde de `cd023fb609411574`.

Her bayt gerçek bir koşudan, yayımlanmış `v0.1.1` ikilisiyle üretildi.
Bağımlılık yok, `cat README.md` ile okunuyor, ekran okuyucuda çalışıyor,
kopyalanabiliyor, diff'leniyor.

### 2. VHS ile GIF — yapılmadı

Varsayım "VHS kurulur, `.tape` commit edilir, yeniden üretilebilir olur"
idi. Maliyet ölçülünce başka çıktı:

| Engel | Bulgu |
|---|---|
| `ttyd` (VHS'in zorunlu bağımlılığı) | macOS ikilisi **yayımlamıyor** — son sürümün 12 varlığının hepsi Linux. Kaynaktan derleme CMake + libwebsockets + json-c + openssl ister, brew de yok |
| Docker yolu | Resmî VHS imajı 10 dakikada **sıfır bayt** indirdi, imaj gelmedi |
| İmaj gelseydi | İçinde Go yok. Demonun can alıcı kısmı `go build`'in gerçekten patlaması; ya committed bir Dockerfile ile Go eklenecek ya da derleyici hiç gösterilmeyecekti |

Karar: **yapılmadı.** Üçünün toplamı bir README GIF'i için fazla, ve asıl
mesele şu: o GIF bu depodaki **yeniden üretilemeyen tek artefakt** olurdu.
Hata külliyatının betiği var, ajan yüklerinin betiği var, release'in betiği
var; Dockerfile'lı kurguda bile bu makinede regenerate edilemediği sürece
çizgi bozulurdu.

İstenirse iki makul yol var, ikisi de bu makinenin dışında: Linux'ta
üretmek (VHS'in bağımlılıkları paket yöneticisinde var), ya da ttyd'nin
macOS ikilisi yayımlamasını beklemek. `.tape` dosyası her hâlükârda commit
edilmeli.

### Rozetler

İki rozet eklendi: CI (**GitHub'ın kendi uç noktası**, üçüncü taraf yok) ve
release sürümü (shields.io — bunun için pratik tek seçenek, ama README'yi
açan herkesin tarayıcısı üçüncü tarafa istek yapıyor; bilerek kabul edildi).

---

## 2026-10-05 — ekip denemesi protokolü gözden geçirildi

Faz 6'da yazılmıştı; o günden beri v0.1.1 yayımlandı ve Faz 7 geldi. Üç
**gerçek hata** bulundu, üçü de denemeyi sessizce bozardı:

1. **"`init --with-git-hook` bir kişi yapar, sonra commit edilir" yanlıştı.**
   Hook `.git/hooks/` altına yazılıyor ve git orayı hiç commit etmiyor.
   İkinci kişi sırrı durduran kontrolden tamamen yoksun kalırdı. Protokol
   artık herkesin kendi makinesinde koşmasını söylüyor ve sebebini yazıyor.

2. **MCP ölçüme hiç girmiyor.** `internal/mcp` deftere tek satır yazmıyor —
   `grep -c "measure\." internal/mcp/*.go` → 0. Protokol MCP'yi hook'a
   denk bir seçenek gibi sunuyordu; o yolu seçen kişi bir hafta çalışıp
   **boş bir rapor** alırdı ve sebebini anlayamazdı.

3. **Elle `forgelore recall` de ölçülmüyor.** `--session` varsayılanı boş ve
   `loopsPerSession` boş oturumları atlıyor (Faz 3'te bilerek böyle
   yapılmıştı, alakasız çağrılar döngü uydurmasın diye). Doğru davranış, ama
   protokolde yazılı olması gerekiyordu.

Artık hangi yolun ölçüldüğünü gösteren bir tablo var.

### Eklenen: "gün sıfır" duman testi

Protokolün en büyük eksiğiydi. Hafta sonunda "kimse bir şey promote etmedi"
bulgusu ile "hook'lar hiç tetiklenmedi" ayırt edilemiyordu. Artık gerçek işe
başlamadan önce kasıtlı bir hata kırdırıp `report --days 1` ile hook'un
gördüğü doğrulanıyor, `doctor` ile ajanın doğrulanmış olup olmadığına
bakılıyor.

Bu sezgi bu oturumdan geliyor: Copilot'un `.github/hooks`'u geçici dizinde
okumaması ve Claude Code'un eklentiyi etkinleştirme gerektirmesi, ikisi de
"çalışıyor sandım, çalışmıyormuş" vakasıydı.

### Diğer düzeltmeler

- Kurulum satırı güncellendi (release artık var).
- Copilot CLI eklendi (Faz 7'de doğrulandı).
- Günlük not defterinin depo **dışında** tutulması söylendi.
- Günde en az bir kez pull — iki kişinin ağacı buluşmazsa merge iddiası
  sınanmamış olur.
- Maliyet karşılaştırmasının status line bağlanmadan çıkmayacağı yazıldı.
- A/B oranı 20'de bırakıldı ama **gerekçesi yazıldı**: bir hafta zaten
  anlamlılık üretemez, büyük kontrol kolu kullanışlılıktan götürür ve
  istatistik getirmez.

### MCP ölçüm boşluğu kapatıldı

`recall_error` isteğe bağlı bir `session` argümanı aldı ve artık deftere
yazıyor: inject / control / miss, bayt, tahmini token, A/B kolu.

Durumsuzluk ihlali değil — spesifikasyonun kendi "Stateful Tools" bölümü
tam bunu söylüyor: birden fazla isteğe yayılan durum, istemcinin her çağrıda
geçirdiği açık bir tanımlayıcıyla taşınmalı. Sunucu hiçbir şey çıkarsamıyor.

Kontrol kolu burada da görünmez: eşleşme varsa bile `hits` boşaltılıyor ve
çağrı bir miss'ten ayırt edilemiyor; defter eşleşmenin var olduğunu yine de
kaydediyor. Boş liste olarak, `nil` olarak değil — JSON her hâlükârda dizi
kalsın diye.

Oturum kimliği verilmezse arama yine cevap veriyor, yalnızca harcama
tarafına sayılıp oturum başına karşılaştırmalardan düşüyor. Araç açıklaması
bunu açıkça söylüyor.

Gerçek istemciyle doğrulandı: MCP inspector'dan `session` geçirilerek
yapılan bir `recall_error`, `report --days 1` çıktısında "hints injected 1,
bytes injected 42" olarak göründü.

Protokolün tablosu güncellendi: MCP artık "istemci `session` geçirirse
ölçülür". Modelin bunu güvenilir biçimde geçirip geçirmediği denemenin
kendi bulgularından biri olacak — gün sıfırda bakılmalı, cuma günü değil.

---

## 2026-10-05 — v0.1.2

https://github.com/forgeprint/forgelore/releases/tag/v0.1.2

MCP üzerinden yapılan aramalar artık ölçülüyor (`recall_error`'ın `session`
argümanı) ve `docs/team-trial.md`'nin üç düzeltmesi de içeride.

Yayımlanan ikiliyle doğrulandı: temiz bir `HOME`'a kuruldu, MCP inspector'dan
`session` geçirilerek bir `recall_error` yapıldı, ve `report --days 1` onu
"hints injected 1, bytes injected 31" olarak gösterdi — yani ölçüm yolu
gerçek release'te uçtan uca çalışıyor.

### Üç sürümün ritmi

`v0.1.0` → `v0.1.1` → `v0.1.2` aynı günde çıktı, ve ikisi de bir **dokümanı
yazarken** bulunan şeyler yüzünden:

- `v0.1.1`: README demosu yazılırken `go vet`'in hiç tanınmadığı görüldü.
- `v0.1.2`: ekip denemesi protokolü gözden geçirilirken MCP'nin hiçbir şey
  ölçmediği görüldü.

İkisi de sessiz hatalardı — hiçbir test kırılmıyordu, hiçbir kullanıcı hata
mesajı görmeyecekti. Ortak nokta: **aracı anlatmaya çalışmak, onu
kullanmaktan daha iyi bir kontrol yöntemi çıktı.** Testler yazdığımız şeyin
çalıştığını kanıtlıyor; bir doküman, yazmadığımız şeyin eksik olduğunu
gösteriyor.

---

## 2026-10-05 — compatibility.md gözden geçirildi

Dört düzeltme, biri kopuk bağlantı.

**1. Copilot CLI "A" olarak fazla iddia ediyordu.** A'nın tanımı "hook + MCP
+ CLI". Copilot'un hook'ları doğrulandı ama **MCP istemcisi hiç
bağlanmadı** — yani A hak edilmemişti. **B**'ye indirildi, gerekçesi
tabloda yazılı. Tam olarak bu tablonun engellemek için var olduğu hata.

**2. `docs/team-trial.md` buraya yönlendiriyordu ama kurulum talimatı
yoktu.** Protokol "Copilot CLI: hooks per `docs/compatibility.md`" diyor,
burada ise tek satır yazmıyordu. Artık tam hooks dosyası var — olay başına
bir girdi, her biri kendi adını `--event` ile geçiriyor.

`COPILOT_HOME` tercihinin sebebi de dürüstçe yazıldı: `.github/hooks`
yakalama betiğinin geçici dizininde okunmadı, ama o dizin git deposu değil,
yani sebep bu da olabilir. "Genel kural" diye yazmak elimizdeki kanıtı
aşardı.

**3. Codex'in ikinci tahmini de işaretlendi.** Eşleme `interrupted` /
`is_interrupt` alanını atlıyor — bu Claude Code'dan kopyalandı. Oysa Codex
`Interrupt`'ı bir **olay** olarak dokümante ediyor, alan olarak değil. Yani
atlama hiç tetiklenmeyebilir ve iptal edilen komut hata olarak
hatırlanabilir. Üç oturum açma denemesinin başarısız olduğu da yazıldı.

**4. "MCP sunucusu ajana özgü değil" bölümü eklendi.** Tablodaki "never
connected" o ajanın istemcisi hakkında bir ifade, Forgelore hakkında değil
— sunucu iki revizyonu da sunuyor ve iki gerçek istemciyle sınandı.
v0.1.2'nin `session` argümanı da burada: MCP üzerinden yapılan arama ancak
çağıran onu geçerse rapora giriyor.

Ayrıca "Keeping this table true" bölümü eklendi — iki drift betiği ve
`doctor`, tabloyu dürüst tutmanın yolu olarak. "Adding an agent" listesine
de "kontrol **etmediğin** sütunları da güncelle" maddesi kondu.

---

## 2026-10-05 — v0.1.3 çıkarılmadı, v0.1.2'nin notları güncellendi

`v0.1.3` istendi. `git diff --stat v0.1.2..HEAD` yalnızca iki doküman
gösterdi, tek satır Go kodu yok. Yeni bir etiket, işlevsel olarak aynı
ikilileri farklı bir sürüm dizesiyle yayımlamak olurdu — patch sürüm
yazılımdaki bir düzeltme için, ve burada yazılımda düzeltilen bir şey yoktu.
Dokümanlar zaten `main`'den canlı.

Bunun yerine **`v0.1.2`'nin notlarına** düzeltilmiş uyumluluk bilgisi
eklendi: hangi ajanın neye karşı sınandığı, Copilot'un A değil B olduğu ve
neden, ve Codex'in iki spesifik tahmininin neden güvenilmemesi gerektiği.
Notun kendisi "bu yayımlandıktan sonra eklendi, hiçbir ikili değişmedi"
diye başlıyor.

Varlıklar ve checksum'lar değişmedi (7 dosya yerinde); yalnızca metin
düzenlendi.

### Kural olarak

Doküman düzeltmesi sürüm çıkarmaz. Okuyucunun release sayfasında görmesi
gereken bir şeyse, o sürümün notu güncellenir. Bir sonraki kod
değişikliğinde doküman değişiklikleri zaten onunla gider.

---

## 2026-10-05 — marketplace kaydı: yayında

Plan bunu `[SEN]` ve "ayrı depoda" işaretlemişti; kullanıcı buradan
yapılmasını istedi.

Marketplace zaten `forgeprint/forgeprint/.claude-plugin/marketplace.json`'da
duruyordu, dört eklentiyle. Forgelore beşinci girdi olarak eklendi:

**PR: https://github.com/forgeprint/forgeprint/pull/207** — altı kontrol de
yeşildi (validate, DCO, lint-setup, render-check, similarity, setup-test).
Kullanıcı 12:37 UTC'de birleştirdi; `forgeprint/forgeprint` main'de `5df475d`.
Girdi canlı, ve `forgelore.git` içindeki `plugin/` yolu çözülüyor.

### Kaynak tipi ve açıklama kasıtlı

`git-subdir`, `github` değil: eklenti **başka** bir deponun alt dizininde
(`plugin/`), ve spesifikasyon tam bu durum için `git-subdir` diyor. `ref`
sabitlenmedi — `plugin/` bir manifest ve bir hooks dosyasından ibaret,
nadiren değişiyor; etikete bağlamak her Forgelore release'inde katalogu
güncellemeyi gerektirirdi.

Açıklama **"Requires the forgelore binary on your PATH"** ile bitiyor. `bin/`
dizinini bilerek koymamıştık (o dizin varsa claude.ai eklentiyi kurmuyor), ve
bunun sonucu şu: kullanıcı eklentiyi kurar, binary yoksa hook'lar sessizce
hiçbir şey yapmaz. Bugünün tekrar eden hatası bu aileden; cümle o yüzden
orada.

### Eklenti ilk kez doğrulandı

`claude plugin validate ./plugin` — geçti, `--strict` dahil. Dokümantasyon
bunu yetkili kontrol diye tanımlıyor ama Faz 4'te manifesti yazarken hiç
çalıştırmamışız. Birleşmiş `marketplace.json` da aynı doğrulayıcıdan
geçirildi.

### Üç şey öğrenildi, ikisi benim hatamdı

1. **Prettier.** O depo `marketplace.json`'ı Prettier ile biçimlendiriyor;
   `json.dump(indent=2)` çıktısı uymadı ve `validate` kırıldı. Kendi
   `.prettierrc.json`'larıyla (printWidth 100) yeniden biçimlendirildi —
   `tags` tek satıra indi.
2. **DCO imzası yazarla eşleşmeli.** Forgelore'un biçimini
   (`aliosman.mho@gmail.com`) kullandım, oysa o deponun commit'leri
   `aliosmanmho@users.noreply.github.com` ile imzalanıyor. İki deponun iki
   ayrı konvansiyonu var.
3. **Dalı base'e sıfırlamak PR'ı kapattırdı.** Düzeltilmiş commit'i atmak
   için önce dalı main'e force ettim; o anda fark sıfır olunca GitHub PR'ı
   otomatik kapattı. Geri açıldı, dal tek temiz commit taşıyor. Doğrusu tek
   adımda yeni commit'e force etmekti.

### Neden doğrudan main'e değil PR

`branches/main/protection` 404 veriyor ("Branch not protected"), yani klasik
API'ye göre koruma yok. Ama son beş commit'in hepsi bir PR numarası
taşıyordu, ve ruleset API'si bakılınca `protect-main` gerçekten `pull_request`
ve `required_status_checks` dayatıyor. Klasik koruma uç noktasının 404'üne
bakıp "doğrudan yazılabilir" demek yanlış olurdu.

### Birleştikten sonra: kurup denedik, ve `ref` notu yanlıştı

Marketplace'ten kurulum denendi: `claude plugin marketplace add
forgeprint/forgeprint`, sonra `claude plugin install forgelore@forgeprint`.
İkisi de sorunsuz. `git-subdir` doğru çözüldü — önbelleğe deponun tamamı
değil yalnızca `plugin/` içeriği indi.

Yukarıda "`ref` koymadığımız için her commit kuranları anında etkiler"
yazmıştım. **Yanlış.** `~/.claude/plugins/installed_plugins.json` kurulumu
commit sha'sına sabitliyor ve `installPath`'i sürüme göre adlandırıyor:

```
"installPath": ".../cache/forgeprint/forgelore/0.1.0",
"version": "0.1.0",
"gitCommitSha": "08658f5da309f0790244cdc9c05fe47b15e790c7"
```

Yani `ref` koymamanın etkisi **yeni** kurulumlarda: onlar main'in o anki
hâlini alıyor. Mevcut kurulumlar güncellenene kadar sabit kalıyor.

Doğrulanmayan kısmı olduğu gibi bırakıyorum: `plugin.json` içindeki sürüm
`0.1.0` dururken sha ilerlerse `claude plugin update` ne yapıyor? Dizin adı
aynı sürüme düşüyor, ve bunu denemeden söylemeyeceğim. Pratik sonuç: `plugin/`
altında bir şey değişirse `plugin.json` sürümünü de artır.

### Hook'un enjekte ettiği ölçüldü

Scratchpad'de kırık bir Go projesi (`undefined: greet`), bir kayıt, sonra
gerçek yakalanmış `PostToolUseFailure` payload'ı o dizine yönlendirilip
çalıştırıldı:

```
{"hookSpecificOutput":{"additionalContext":"forgelore has seen this error
before:\n- fix: greet lives in ... (01M461QEF80ZCNA9ADQ0PV57P8)",
"hookEventName":"PostToolUseFailure"}}
```

Bilinmeyen bir hatada çıktı boş. `report --days 1`: 3 arama, 2 enjeksiyon,
1 "bilinmiyor", hook gecikmesi p95 9 ms.

Canlı oturum içinde denenemedi: `claude -p` "OAuth session expired" verdi.
Eklenti kurulu ve binary PATH'te olduğunda gerçek bir oturumda `go build`
kırmak kalan tek adım — `[SEN]`, çünkü CLI'ya giriş kullanıcıya ait.

### Canlı oturumda denendi: çalışıyor, ve bir kör nokta çıktı

CLI'ya giriş yapıldı, ikili `~/.local/bin`'e kuruldu, ve marketplace'ten
kurulu eklenti gerçek oturumlarda çalıştırıldı. Beş oturumda kayıt enjekte
edildi, hepsi gerçek Claude Code oturum kimlikleriyle ledger'da:
`report --days 1` 8 arama, 7 enjeksiyon, 6 oturum, hook p95 10 ms.

İlk iki oturum hiçbir şey üretmedi ve bunu "hook çalışmıyor" diye okudum.
Yanlıştı. Yakalanan payload'da model komutu şöyle yazmıştı:

```
go build ./... 2>&1 | head -40
```

Pipeline'ın çıkış kodu `head`'inki, yani sıfır. Komut gerçekten başarıyla
bitmiş; Claude Code doğru şekilde `PostToolUse` göndermiş, Forgelore da doğru
şekilde "başarı" deyip hiçbir şey yazmamış. Düz `go build ./...` ile
`PostToolUseFailure` geliyor ve enjeksiyon oluyor — `default`, `acceptEdits`
ve `bypassPermissions` ile ayrı ayrı doğrulandı.

**Kör nokta bu:** çıkış kodu payload'ın hiçbir yerinde yok. Başarısızlık
yalnızca hangi olayın tetiklendiğinden anlaşılıyor. Ajan build'i `head`,
`tail` veya `tee`'ye borularsa hata Forgelore'a hiç ulaşmaz, ve bu sessizce
olur — ajanın hiç hata görmemesinden ayırt edilemez. Bugünün ailesinden bir
hata daha: doğru çalışan kod, hiçbir testin yakalayamayacağı bir boşluk.

Düzeltmek mümkün ama bedava değil: başarısızlığı olaydan değil çıktı
metninden okumak gerekir, yani Copilot CLI eşlemesindeki
`failure.output_matches`. Bu, bu ajan için "başarısız" tanımını değiştirmek
demek; tek bir gözleme dayanarak yapılmadı. `docs/compatibility.md`'ye de
yazıldı.

### Yöntem notu

Teşhis, tahminle değil, aynı komutu üç izin modunda çalıştırıp payload'ları
yan yana koyarak çıktı. Çıktıyı dosyaya döken geçici bir `settings.json`
hook'u, eklentininkinin yanında çalıştı ve ikisi birbirine karışmadı —
sonraki bir ajan için en ucuz teşhis aracı bu.

---

## 2026-10-05 — borulanmış komutun gizlediği hata kapatıldı (ADR-0022)

Karar kullanıcınındı: `output_matches`'a geç. Ama Claude Code'un
`PostToolUse` payload'ında Copilot'taki `completed with exit code [1-9]`
gibi bir işaret yok — çıkış kodu hiçbir alanda geçmiyor. Geriye tek soru
kalıyor: çıktı hataya **benziyor** mu?

İki cevap vardı ve ikisi aynı değildi:

1. **Mapping'e regex.** Go'ya dokunmaz, format 1'de kalır. Ama
   fingerprinter'ın desenini JSON'da ikinci kez yazmak demek, ve
   dosya:satır deseni `testdata/errors`'taki 29 ailenin ancak yarısına
   yetişir. Panic'ler, `ModuleNotFoundError`, `npm ERR!` yine sessiz kalır.
   Tam görünüp yarısını kapatan bir düzeltme, hiç düzeltmemekten kötü —
   kimse geri dönmüyor.
2. **Fingerprinter'a sor.** Bilgi tek yerde, 29 ailenin hepsi kapsanıyor.

İkincisi seçildi: `failure.output_has_diagnostic`.

### Sürüm numarası neden 2'ye çıktı

`docs/versioning.md` "ekleme ise 1'de kalır, mevcut bir alan anlam
değiştirirse 2 olur" diyordu. Bu kural bu vakada yanlış cevap veriyor ve
düzeltildi. Doğru soru şu: **eski bir ikili bu dosyayı okuyup yine de haklı
olabilir mi?** Yanıt şekli ve çağıran-kaynaklı olay adı için evet. Bunun
için hayır — eski ikili alanı tanımaz, düşürür, ve her borulanmış
başarısızlığa "başarı" der. Sessizce. O yüzden dosya 2 diyor ve o ikili onu
yüksek sesle reddediyor. Sürüm 1 iddia edip alanı kullanan bir mapping de
reddediliyor; yoksa numara garanti değil etiket olurdu.

`copilot-cli.json` ve `codex-cli.json` 1'de kaldı — ihtiyaçları yok, ve eski
bir Forgelore onları hâlâ okuyabiliyor.

### Bedeli açıkça yazıldı

Format artık saf bildirimsel değil: bir failure testini Go cevaplıyor.
ADR-0020'nin "ajan eklemek Go gerektirmez" sözünün artık bir istisnası var.
Ayrıca başarılı ama hata biçimli çıktı veren komut (`cat build.log`) artık
başarısız sayılıyor. Zarar sınırlı — `onCommandFailed`, `Scan` bir şey
bulamazsa hiçbir şey yapmadan dönüyor — ve üç yerde görünür: `report`,
enjekte edilen metin, `review`. Hiçbiri kayıt yazmıyor.

### Doğrulama

Yeni ikili kuruldu, canlı Claude Code oturumunda `go build ./... 2>&1 | head
-40` çalıştırıldı: ledger 8 → 9, enjeksiyon oldu. Korpusa gerçek payload
`PostToolUse-2.json` olarak eklendi; `TestAPipedBuildStillCountsAsAFailure`
onu ve başarılı `go version`'ı yan yana tutuyor, çünkü davranışın tamamı
ikisinin farkında.

Dokunulan dosyalar: `internal/agent/mapping.go`,
`internal/agent/mappings/claude-code.json`,
`internal/agent/contract_test.go`,
`testdata/agents/claude-code/2.1.289/PostToolUse-2.json`,
`docs/adr/0022-a-failure-test-that-is-not-data.md`, `docs/versioning.md`,
`docs/mappings.md`, `docs/compatibility.md`.

---

## 2026-10-05 — v0.1.3

https://github.com/forgeprint/forgelore/releases/tag/v0.1.3

Borulanmış komutun gizlediği hata (ADR-0022) ve mapping formatının 2'ye
çıkışı. Tag push → CI taslağı kurdu → notlar yazılıp yayımlandı, `latest`
işaretlendi.

Yayımlanan ikiliyle doğrulandı — v0.1.0 dersinin gereği: indirildi, checksum
tuttu, `v0.1.3 darwin/arm64 go1.26.8`. Borulanmış build payload'ı enjeksiyon
üretti, başarılı `go version` payload'ı sessiz kaldı. Yani düzeltme ağaçta
değil, **release'te** var.

Notların söylemesi gereken şeyler `docs/versioning.md`'nin listesinden
geldi; bu sefer kritik olan madde "mapping formatı taşındı mı, hangi
ajanları etkiliyor" idi. Not açıkça `--mapping` ile kendi dosyasını ezen
kullanıcıya da sesleniyor: hiçbir şey kırılmıyor, yeni testi istiyorsa
`"mapping_version": 2` yazacak.

### Dördüncü sürümün ritmi

`v0.1.1` ve `v0.1.2` bir **doküman yazarken** bulunan hatalardan doğmuştu.
`v0.1.3` farklı bir yerden geldi: **kendi aracımızı bir kullanıcı gibi
kurup çalıştırmaktan.** Marketplace'ten kurulmasaydı ve gerçek bir oturumda
denenmeseydi borulanmış komut sonsuza kadar sessiz kalırdı — hiçbir test
kırılmıyordu, korpustaki dört payload da geçiyordu.

Dört sürümün dördü de aynı aileden: kod doğru çalışıyordu, eksik olan şey
kodun hiç görmediği bir girdiydi. Sırayla anlatmak, kullanmak, kurmak.

---

## 2026-10-05 — imzalama ve npm (ADR-0023, ADR-0024)

Faz 8'in bilerek ertelediği iki madde. İkisi de araştırıldı, iki karar
soruldu, ikisi de önerilenle gitti.

### İmzalama: attestation, cosign değil

`SHA256SUMS` "bu baytlar mı yayımlandı" sorusunu cevaplıyor ama "kim
yayımladı"yı cevaplayamıyor — çünkü aynı release'in içinde duruyor; birini
değiştirebilen ikisini de değiştirir. `install.sh` de checksum'ları aynı
release'ten okuyor.

`actions/attest-build-provenance` (SHA'ya sabitlendi, her action gibi),
`subject-path: dist/*`, ve **release oluşturulmadan önce** çalışıyor: adım
patlarsa düzeltilecek bir release kalmıyor.

cosign elenmedi, tartıldı: GitHub'dan bağımsız doğrulama ve Rekor kaydı
veriyordu, ama bir installer adımı, iki yeni varlık ve kullanıcıda cosign
şartı getiriyordu. Attestation tek adım ve sıfır varlık.

Bedeli ADR-0023'te: kanıt GitHub'da duruyor (çevrimdışı doğrulanamıyor),
kolay yol `gh` istiyor, ve release job'ı artık `id-token: write` taşıyor —
job'ın başka hiçbir şey yapmamasının sebebi bu. Bir de bu **işletim sistemi
imzalaması değil**: Gatekeeper ve SmartScreen Sigstore'u tanımıyor.

### npm: platform başına bir paket

Plan "postinstall indirip checksum doğrulasın" diyordu. Yapılan o değil, ve
sebebi yazıldı: `npm install --ignore-scripts` artık yaygın, ve o bayrakla
paket "başarıyla" kuruluyor ama içinde binary olmuyor. Sessiz başarısızlık —
bu projenin bütün gününü aldığı tür.

Onun yerine esbuild'in yöntemi: altı platform paketi, `os`/`cpu` alanlarıyla,
ve hepsine `optionalDependencies` ile bağlanan tek bir `forgelore`
sarmalayıcısı. Kurulumda script yok, indirme yok, registry dışında ağ yok.

Sarmalayıcı tek dosya. `stdio: "inherit"` — araya girmemek bilinçli, çünkü
`forgelore mcp` stdin/stdout üzerinde protokol konuşuyor ve araya giren her
şey framing konusunda sonsuza kadar haklı kalmak zorunda olurdu.

`scripts/npm-pack.sh` paketleri `dist/`'ten kuruyor ve `release.sh` gibi
yayımlamıyor, komutları yazdırıyor. Platform paketleri **önce** yayımlanmalı:
sarmalayıcı bağımlılıklarını tam sürümle sabitliyor, registry'de yoksa
binary'siz kuruluyor.

### Yerelde uçtan uca denendi

`v0.1.3` artefaktlarıyla yedi paket üretildi ve boş bir dizine tarball'dan
kuruldu:

- `--ignore-scripts` ile kuruldu ve `forgelore v0.1.3 darwin/arm64` dedi;
- çalıştırma bitinin tarball'da korunduğu doğrulandı;
- çıkış kodu sarmalayıcıdan birebir geçti (ikili 1 → sarmalayıcı 1);
- MCP isteği sarmalayıcıdan ve ikiliden **aynı** baytları döndürdü;
- `--no-optional` ile kurulduğunda modül çözümleme hatası değil, ne olduğunu
  anlatan bir cümle çıktı.

### İki şey açık

- **Attestation v0.1.3'te yok.** Bir sonraki etiketten itibaren geçerli;
  yayımlanmış v0.1.3 varlıkları attestation taşımıyor.
- **npm paketleri yayımlanmadı.** `dist/npm/` hazır ama `npm publish` bir
  hesap ve giriş istiyor — `[SEN]`. CI'dan yayımlamak bir automation token
  istiyor, ve o yapılırsa npm provenance de gelir; şu hâliyle release
  attested, npm paketleri değil.

---

## 2026-10-05 — v0.1.4

https://github.com/forgeprint/forgelore/releases/tag/v0.1.4

Programda değişiklik yok; bu release nereden geldiğini kanıtlamakla ve
ikinci bir kurulum yolu eklemekle ilgili. Notlar da bu cümleyle açılıyor.

### Attestation gerçek bir release'te doğrulandı

İndirilen `forgelore_darwin_arm64` için `gh attestation verify` 0 ile
çıktı, ve `--format json` kanıtın ne iddia ettiğini gösterdi:

```
workflow : .../.github/workflows/release.yml@refs/tags/v0.1.4
repo     : https://github.com/forgeprint/forgelore
sha      : 95c60b49cc051f0ecda0e88309a0e2370066ff4d
issuer   : https://token.actions.githubusercontent.com
```

Olumlu sonuç tek başına yeterli değildi, negatif de denendi: **yerelde
derlenmiş** aynı kaynaklı ikili 404 ile reddedildi — o digest için
attestation yok. Doğrulamanın gerçekten bir şey kontrol ettiğini gösteren
şey bu, "başarılı" demesi değil.

Bu arada bir kullanılabilirlik ayrıntısı çıktı ve dokümana girdi: gh 2.102
başarıda **hiçbir şey yazmıyor**. Komutu çalıştıran biri hiçbir şey olmadı
sanabilir; cevap çıkış kodunda. README ve SECURITY.md bunu söylüyor, bir de
attestation'ın v0.1.4'ten önce bulunmadığını.

### `npm-pack.sh` ilk gerçek kullanımında iki hata verdi

Kullanıcı script'i v0.1.4 için çalıştırınca ikisi de çıktıda görünür oldu:

1. **"dist/npm holds 14 packages"** — `ls | wc -l` dizinleri *ve* tarball'ları
   sayıyordu. Altındaki liste yedi satırdı; sayı ile liste birbirini
   yalanlıyordu.
2. **Yazdırılan publish komutu çalışmazdı.** `for p in dist/npm/forgelore-*`
   artık tarball'ları da yakalıyor (tarball'ları `dist/npm` içine taşıdığım
   için), ve `cd` bir `.tgz`'ye giremez. Dahası glob sarmalayıcıyı da
   yakalıyordu — yani şans eseri çalışsaydı **sarmalayıcı önce** yayımlanmış
   olabilirdi, ki bu tam olarak kaçınılması gereken sıra.

İkisi de yerel testimden kaçtı, çünkü ben publish komutunu hiç çalıştırmadım
— sadece tarball'lardan kurulumu denedim. Script'in *yazdırdığı* şey de
teslim edilen şeyin parçası.

Düzeltme: sayım yalnızca dizinleri sayıyor, ve publish komutları glob yerine
**tek tek adlandırılıyor** — script platform listesini zaten biliyor.
Yazdırılan her tarball'ın diskte var olduğu doğrulandı.

### npm'e yanlış ikili gitti — benim hatam

`forgelore@0.1.4` npm'de `v0.1.4-1-g9b2beba-dirty` damgalı bir ikili
taşıyor, ve baytları GitHub release'indeki attested baytlarla **aynı değil**.

Zinciri: kullanıcı `release.sh v0.1.4` çalıştırdı, doğru ikililer `dist/`'e
yazıldı. Sonra ben `npm-pack.sh`'deki hatayı düzeltirken `./scripts/ci.sh`
çalıştırdım — ci.sh `crosscheck.sh` çağırıyor, o da `dist/`'teki ikilileri
`git describe` damgasıyla **yerinde yeniden yazıyor**. `SHA256SUMS` eski
haliyle kaldı. Ardından `npm-pack.sh v0.1.4` o ikilileri paketledi.

Go kodu aslında aynı: `9b2beba` yalnızca dokümanlara dokundu, `-dirty` de
benim `npm-pack.sh` düzenlememdi. Ama kullanıcının gördüğü sürüm dizesi
yanlış, ve baytlar attestation'ın kapsadığı baytlar değil — provenance
üzerine çıkılmış bir release için kabul edilemez.

**Koruma eklendi.** `npm-pack.sh` artık paketlemeden önce `dist/`'i kendi
`SHA256SUMS`'ına karşı doğruluyor (çalıştırılamayan çapraz hedefler dahil
her şeyi yakalar) ve host hedefinin sürüm damgasını okuyup istenen sürümle
karşılaştırıyor. Bayat `dist/` ile denendi: reddediyor.

Asıl ders şu: `dist/` bir yapı çıktısı değil, **paylaşılan mutable durum**.
release.sh onu bir anlık görüntü sanıyordu, ci.sh ise çalışma alanı.

---

## 2026-10-05 — v0.1.5: npm düzeltildi, Windows paketleri yeniden adlandırıldı

https://github.com/forgeprint/forgelore/releases/tag/v0.1.5

Kod değişikliği yok; 0.1.4'ün npm tarafını düzelten bir paketleme sürümü.

### npm'e giden baytlar artık attested baytlar

Bu sefer `dist/`'i yerelde derlemedim, **release'ten indirdim**. Yedi paket o
baytlardan kuruldu. Kanıt, kurulum sonrası karşılaştırmayla:

```
npm      70df577968205691cee51949d3b3640c38b4d188d529ecfd0727aa5fe94890d3
release  70df577968205691cee51949d3b3640c38b4d188d529ecfd0727aa5fe94890d3
```

Bu, `npm-pack.sh`'in `dist/` korumasından daha güçlü bir alışkanlık: koruma
yalnızca `dist/`'in kendi içinde tutarlı olduğunu söylüyor, release'ten
indirmek ise yayımlananla aynı olduğunu garanti ediyor. Bir sonraki sürümde
de böyle yapılmalı.

`forgelore@0.1.4` npm'de deprecated, mesajı 0.1.5'e yönlendiriyor. GitHub
release'i v0.1.4 zaten doğruydu, ona dokunulmadı.

### `win32` adı npm'de yayımlanamıyor

`forgelore-win32-x64` iki ayrı gün, iki ayrı yayın turunda **403 "Package
name triggered spam detection"** aldı. Aynı turda diğer dördü sorunsuz
geçti, yani hız sınırı değil, isme bağlı. `win32` token'ı typosquat
paketlerinde sık geçiyor; muhtemel sebep bu.

Paketler `forgelore-windows-x64` ve `-arm64` olarak yeniden adlandırıldı ve
ilk denemede geçti. **İçerideki `"os": ["win32"]` olduğu gibi kaldı** —
npm o alanı `process.platform` ile eşleştiriyor, "windows" yazsaydık paket
Windows'ta hiç seçilmezdi. Yani ad ile alan bilerek uyuşmuyor ve çeviriyi
sarmalayıcı yapıyor. ADR-0024'e bu cümleyle yazıldı, çünkü ileride biri
"tutarsızlık" diye düzeltmeye kalkar.

Filtreyi üçüncü kez yoklamamak üzerine anlaşılmıştı; bir deneme yetti.

### Son kontrol

Boş dizinde registry'den: `npm install forgelore@0.1.5` →
`forgelore v0.1.5 darwin/arm64 go1.26.8`, `--ignore-scripts` ile de aynısı.
Yedi paket de registry'de, `latest` 0.1.5.

### npm yayını yapıldı — sıradaki sefere not

`forgelore` artık npm'de: yedi paket, `latest` 0.1.5, `0.1.4` deprecated.
Yayımlarken öğrenilen, dokümandan çıkmayan şeyler:

**Sıra gerçekten önemli, ve ilk seferinde kaçırıldı.** 0.1.4'te sarmalayıcı
**önce** yayımlandı. Bağımlılıklar `optionalDependencies` olduğu için npm
eksik olanları sessizce atlıyor: o pencerede kuran biri binary'siz bir
sarmalayıcı alırdı. Script bunu yazdırıyordu, yine de oldu — sıralamayı bir
insanın okumasına bırakmak yeterli değil. CI'a taşımanın asıl gerekçesi bu,
provenance ikincil.

**Her `npm publish` ayrı bir tarayıcı doğrulaması istiyor** (2FA açıkken).
Etkileşimsiz bir kabuktan çalıştırınca `EOTP` ile düşüyor, `--otp=` bekliyor.
Yani yayımlama adımı otomatikleştirilmeden önce automation token şart; bu da
CI yolunu kendiliğinden gerektiriyor.

**Registry hemen görünür olmuyor.** `npm publish` "+ paket@sürüm" dedikten
sonra `npm view` birkaç dakika `MISSING` diyebiliyor. Yayımdan hemen sonraki
doğrulama buna takılmamalı; beklemek gerekiyor.

**Aynı `npm deprecate`'i ikinci kez çalıştırmak 422 veriyor.** Zaten
uygulanmış bir deprecation'ı tekrar yazmaya çalışmak hata döndürüyor;
durum bozulmuyor. `npm view <pkg>@<sürüm> deprecated` gerçek cevabı veriyor.

### npm yayımı CI'a taşındı — Trusted Publishing

Kullanıcı Trusted Publisher'ı sordu, ve bir önceki maddenin ("automation
token gerekiyor") varsayımını geçersiz kıldı: **token gerekmiyor.** npm
Temmuz 2025'ten beri OIDC ile yayımlamayı destekliyor, ve provenance'ı
kendiliğinden üretiyor. Yani eksik bıraktığımız iki şey tek çözümle
kapanıyor.

Belgelerden doğrulananlar (ezberden değil):

- npm **≥ 11.5.1**, Node **≥ 22.14**. Node 22 npm 10.x ile geliyor, workflow
  yayımlamadan önce npm'i yükseltmek zorunda — yoksa olmayan bir token
  aranmaya düşüyor.
- Yapılandırma **paket başına** npmjs.com'da: depo + workflow dosya adı.
  Yedi kayıt. Ve kayıtta **`npm publish`'e açıkça izin verilmeli**;
  varsayılan yalnızca `npm stage publish`.
- `repository.url` depoyla birebir eşleşmeli. Bizimki uyuyor.
- Tarball (`.tgz`) ile yayımlamak destekleniyor; provenance tarball'ın
  içinden değil OIDC iddialarından üretiliyor, ve registry'ye yüklenen
  baytlar bizim tarball'ımızın baytları.
- Reusable workflow (`workflow_call`) doğrulamayı şaşırtabiliyor — publish
  komutu üst seviye dosyada kalmalı. Kaldı.

**Tetikleyici `release: published`**, etiket değil. Sen taslak release'i
okuyup yayımladıktan sonra çalışıyor. npm'de geri alma penceresi 72 saat
olduğu için insan kapısının önce gelmesi GitHub'dakinden daha değerli.

İki yapısal kazanç, ikisi de bu oturumda yaptığımız hataların tekrarını
imkânsız kılıyor:

1. İkililer release'ten **indiriliyor**, yeniden derlenmiyor. npm'in
   gönderdiği baytlarla attestation'ın kapsadığı baytlar ayrışamaz.
2. Sıra `npm-pack.sh`'in yazdığı `dist/npm/PUBLISH_ORDER` dosyasından
   okunuyor. Doğru sırayı bir insanın okuyup uygulamasına bırakmak zaten
   yetmemişti.

**Henüz kanıtlanmadı.** Hiçbir release bu yoldan geçmedi; `SECURITY.md`
bunu "ayarlandı, gösterilmedi" diye yazıyor. İlk gerçek sınav bir sonraki
release.

---

## 2026-10-05 — v0.1.6: yayım zinciri uçtan uca otomatik, ve kanıtlandı

https://github.com/forgeprint/forgelore/releases/tag/v0.1.6

Kullanıcı yedi Trusted Publisher kaydını girdi. İlk gerçek sınav:

1. Etiket itildi → `release.yml` derledi, attest etti, taslak çıkardı.
2. Taslak okunup yayımlandı → `release: published` `npm.yml`'ı tetikledi.
3. `npm.yml` 1 dk 7 sn'de bitti: npm yükseltildi, artefaktlar **release'ten
   indirildi**, `npm-pack.sh` paketledi, `PUBLISH_ORDER` sırasıyla yedi
   paket yayımlandı. Tek bir token yok.

Doğrulamalar:

- Yedi paket de registry'de `0.1.6`, `latest` 0.1.6.
- `npm audit signatures` → **"2 packages have verified attestations"**.
  npm provenance artık var; 0.1.4 ve 0.1.5'te yoktu.
- `gh attestation verify` GitHub artefaktında 0 ile çıktı.
- npm'deki ikilinin SHA-256'sı release'inkiyle birebir aynı:
  `8784370d71d74fe2…`.

Yani bu oturumda elle yaparken düşülen iki hata — yanlış baytlar ve yanlış
sıra — artık yapılabilir değil, sakınılması gereken şeyler değil.

### Bugünün özeti: altı sürüm, hepsi aynı aileden

`v0.1.1` ve `v0.1.2` doküman yazarken, `v0.1.3` aracı kullanıcı gibi
kurarken, `v0.1.4` imzalama/npm eklerken, `v0.1.5` npm'e yanlış bayt
gönderdiğim için, `v0.1.6` o hatayı imkânsız kılmak için çıktı.

Ortak nokta: hiçbirinde kod yanlış değildi. Hepsinde eksik olan, kodun hiç
görmediği bir girdi ya da insanın tekrarlaması beklenen bir adımdı. Testler
yazdığımız şeyin çalıştığını kanıtlıyor; anlatmak, kurmak ve yayımlamak
yazmadığımız şeyin eksik olduğunu gösteriyor.

---

## 2026-10-05 — Gemini CLI eklendi, yarısı doğrulanmış

Eşleme resmî kaynaktan yazıldı: `google-gemini/gemini-cli`,
`docs/hooks/reference.md`, **v0.62.0 etiketinde** — main'den değil, kurulu
sürümün etiketinden. Kurulu CLI de 0.62.0.

Yapı Claude Code'a benziyor: `settings.json` içinde `hooks`, olay başına
dizi, araç olaylarında `matcher` **regex**. İki fark: `timeout`
**milisaniye** (Claude Code'da saniye), ve **`scratchpad_dir` yok** — oturum
durumu store'un kendi cache'ine düşüyor.

Kabuk komutu `AfterTool` ile geliyor, `tool_name: run_shell_command`, komut
`tool_input.command`, sonuç `tool_response` içinde `llmContent`,
`returnDisplay` ve **isteğe bağlı** `error`. Ayrı bir hata olayı yok, çıkış
kodu payload'ın hiçbir yerinde yok — yani Claude Code'un durumu. Eşleme
başarısızlığı **iki kez** test ediyor: `field_present: tool_response.error`
ve `output_has_diagnostic`. ADR-0022 ikinci kez işe yaradı.

### Yarısı doğrulandı, ve yarısı neden doğrulanamadı

`SessionStart` ve `SessionEnd` gerçek payload olarak korpusa girdi; ikisi de
`scratchpad_dir`'in yokluğunu doğruluyor.

`AfterTool` **yok**, sebebi hesapta:

```
IneligibleTierError: This client is no longer supported for Gemini Code
Assist for individuals.
```

Google hesabıyla giriş bu istemciden artık modele ulaşmıyor. Oturum hook'lar
ateşlendikten sonra, hiçbir araç çalışmadan duruyor. `verified_against` boş
kaldı, `doctor` "no mapping has been verified against any version" diyor,
tablo "unverified". Önemli olan tek olay belgeye dayanıyor — ve bu projede
belgeye dayanan her olay yanlış çıktı.

Sentetik bir `AfterTool` ile eşlemenin kendi içinde çalıştığını gördüm:
enjeksiyon üretti, `error` alanı olmadan — işi `output_has_diagnostic`
yaptı. Bu eşlemenin tutarlı olduğunu gösterir, Gemini'nin o şekli
gönderdiğini **değil**. Korpusa konmadı.

### Dokümanın iki yanlışı

İkisi de çalıştırınca çıktı, okuyunca değil.

1. **Folder trust varsayılan olarak açık.** `docs/cli/trusted-folders.md`
   "disabled by default" diyor; kod `settings.security?.folderTrust?.enabled
   ?? true` okuyor. Güvenilmeyen klasörde workspace `settings.json` hiç
   okunmuyor — hook'lar yüklenmezdi — ve `--yolo` sessizce onay istemeye
   düşüyor. Geçici dizin hiçbir zaman güvenilmez, o yüzden profil kaynaktan
   bulduğum `GEMINI_CLI_TRUST_WORKSPACE=true` kullanıyor; kullanıcının
   `~/.gemini/trustedFolders.json`'ına dokunmuyor.
2. **`run_shell_command` manuel onay istiyor**, etkileşimsiz yakalamada
   verecek kimse yok — `--yolo`.

Beşinci ajan, beşinci kez: dokümandan okunan ile ajanın yaptığı ayrışıyor.
Bu sefer ayrışma hook formatında değil, ona ulaşmanın önündeki koşullardaydı.

---

## 2026-10-06 — Gemini CLI doğrulandı: tier B, 0.62.0

`AfterTool` yakalandı ve dokümandan yazdığım eşlemeyi **yine** yalanladı.
Beşinci ajan, beşinci kez, ve yine sessizce başarısız olacak türden.

### Belgedeki `error` alanı başarısız komutta hiç yok

Hooks reference "`tool_response` ... ve isteğe bağlı `error`" diyor. `go
build` 1 ile çıktığında payload yalnızca `llmContent` ve `returnDisplay`
taşıyor. Yalnız o alanı test eden bir eşleme her kırık build'i başarı
sayardı.

Ama çıkış kodu payload'da **var**, `llmContent` metninin içinde:

```
<untrusted_context>
Output: # example.com/broken/cmd/app
cmd/app/main.go:4:2: undefined: greet
Exit Code: 1
Process Group PGID: 72958
</untrusted_context>
```

Başarılı komutta `Exit Code` satırı hiç yok. Yani Copilot CLI'ın
(`completed with exit code [1-9]`) tam karşılığı: `output_matches` ile
`Exit Code: [1-9]`.

**`output_has_diagnostic` kaldırıldı ve mapping_version 1'e indi.** Gerçek
bir çıkış kodu varken "çıktı hataya benziyor mu" testini kullanmak gereksiz
yanlış pozitif demekti; `compatibility.md` zaten "ajan sana daha dar bir
test veriyorsa onu tercih et" diyor. Yazdığımız kurala kendimiz uyduk:
mapping yalnızca ihtiyacı olan sürümü taşıyor, yani eski bir Forgelore de
bu dosyayı okuyabiliyor.

### Ölçülen asıl şey: sarmal parmak izine ulaşmıyor

`llmContent` çıktı olarak seçildi (çünkü çıkış kodunu o taşıyor), ama içinde
her çalıştırmada değişen bir `Process Group PGID` satırı var. O parmak izine
girseydi aynı hata her seferinde farklı hash'lenirdi — ve bu **sessizce**
olurdu, çünkü tek tek her arama yine başarılı görünür, sadece hiçbir zaman
eşleşme bulunmazdı.

Ölçüldü: PGID değişse de parmak izi sabit, **ve Gemini'nin sarmalı
çıktısı Claude Code'un temiz çıktısıyla aynı parmak izini veriyor**
(`cd023fb609411574`). Projenin dayandığı "bir hata, bir parmak izi, hangi
ajan bildirirse bildirsin" özelliği ilk kez iki ajan arasında ölçüldü.
`TestGeminiWrappingDoesNotReachTheFingerprint` bunu tutuyor.

### Çözülmemiş bir nokta

Kullanıcının durdurduğu komut 130 ile çıkıyor ve `[1-9]` ile eşleşiyor.
Claude Code bunu `is_interrupt` ile işaretliyor, Gemini'de karşılığı
belgelenmemiş. İptal edilen bir komut başarısızlık olarak hatırlanabilir.
`compatibility.md`'ye yazıldı.

### Yakalamanın önündeki iki engel

Hiçbiri hook'larla ilgili değildi, ikisi de script içinde çözüldü:

- Google hesabıyla giriş modele ulaşmıyor (`IneligibleTierError`).
  `GEMINI_API_KEY` gerekiyor.
- Değişkeni ayarlamak da yetmiyor: CLI yöntemi **birleşik** ayarlardan
  (`security.auth.selectedType`) okuyor, ve bir kez Google ile girmiş makine
  onu kullanmaya devam ediyor. Script artık `GEMINI_API_KEY` varken geçici
  workspace'in kendi `settings.json`'ına `"gemini-api-key"` yazıyor —
  kullanıcının `~/.gemini/settings.json`'ı `oauth-personal` olarak kalıyor.

### Bir güvenlik notu

Kullanıcı anahtarı `export GEMINI_API_KEY="..."` diye terminale yazdı; o
pane benim okuyabildiğim bir yer ve değer orada göründü. Söylendi,
değiştirildi. Bir sonraki sefer için doğru biçim komutun önüne tek
kullanımlık değişken koymak ve satırı geçmişe sokmamak.

---

## 2026-10-06 — Claude Code 2.1.290: drift aracı ilk kez iş gördü

Kullanıcı "claude çalışıyor değil mi" diye sordu. Ölçmeye kalkınca canlı
oturumda bir **ıskalama** çıktı: arama yapıldı (sayaç 16 → 17) ama eşleşme
bulunamadı. Ve kurulu CLI 2.1.290'dı, korpus ise 2.1.289'a doğrulanmış.

`./scripts/drift-payloads.sh claude-code` dört satır döndü ve ikisi gerçek:

### 1. Yanlış alarm: "PostToolUseFailure no longer captured"

Bunu ciddi bir regresyon sandım ve kullanıcıya öyle söyledim. **Değildi.**
Yeni yakalanan payload gösterdi ki model komutu yine borulamış
(`go build ./... 2>&1 | head -40`), yani komut gerçekten 0 ile çıkmış ve
doğru şekilde `PostToolUse` gelmiş.

Bu, aynı tuzağa **üçüncü** düşüşümüz: borulanmış komut önce ADR-0022'ye,
sonra v0.1.3'e, şimdi de bir yanlış drift alarmına yol açtı. Yakalama
promptu artık açıkça "no pipes, no redirection, no extra flags" diyor.
Düzeltince gerçek `PostToolUseFailure` payload'ı ilk denemede geldi.

Ders: drift aracı "alan kayboldu" diyebilir ama bunun iki sebebi olabilir —
ajan değişmiştir, ya da o oturumda o olay hiç oluşmamıştır. Araç ikisini
ayıramaz; ayıran şey yeni payload'a bakmak.

### 2. Gerçek değişiklik: `scratchpad_dir` gitti

Üç olaydan da kalkmış. 2.1.289'da dördü de taşıyordu, 2.1.290'da hiçbiri
taşımıyor. Hiçbir şey kırılmıyor — oturum durumu store'un cache'ine
düşüyor, ki bu zaten belgelenmiş davranıştı — ama **yedek yol artık
olağan yol**.

Bu alan hakkında iki kez yanıldık: önce "hiç gelmiyor" dedik (oturum
açılmamış bir yakalamadan), sonra düzeltip "gerçek oturumda dördü de
taşıyor" dedik. Şimdi üçüncü hali. Test bu yüzden yeniden yazıldı:
`TestTheScratchpadCameAndWent` **iki korpusu birden** tutuyor — 2.1.289'da
var, 2.1.290'da yok, ve her iki durumda durum dosyasının nereye gittiğini
doğruluyor. Artık hiçbir okuma sessizce varsayıma dönüşemez.

### Yakalama script'inde iki düzeltme

- Prompt borulamayı yasaklıyor.
- Çıktı dizini yazmadan önce **temizleniyor**. Payload'lar olay başına
  numaralandığı için, daha az araç çağıran bir yakalama öncekinin
  dosyalarını bırakıyordu; dizin iki oturumu birden tutuyordu ve tek
  oturum gibi okunuyordu. Gerçekten de bir dosya öyle kalmış, elle silindi.

### Durum

Her iki korpus da replay'den geçiyor, `verified_against` 2.1.290 oldu ve
ikisi de saklanıyor — aralarındaki fark zaten bulgunun kendisi.
`compatibility.md` tabloda "two corpora" diyor.

**Açıklanmadan kalan bir şey var:** kullanıcının canlı oturumundaki
ıskalamanın parmak izi `b9bd373fd700b328` idi, ve ne kayıtlı hata, ne
yakalanan 2.1.290 payload'ları, ne de denediğim beş komut biçimi onu
üretiyor. O oturumun payload'ı kaydedilmediği için geriye dönük
bakılamıyor. Uydurmak yerine açık bırakıldı; bir dahaki denemede o projeye
payload döken geçici bir hook koymak yeterli olur.

---

## 2026-10-06 — zincirli komut: ıskalamanın sebebi bulundu ve düzeltildi

Önceki notta "açıklanamadı" diye bıraktığım `b9bd373fd700b328` çözüldü.
Projeye payload döken geçici bir hook konup oturum tekrarlandı, ve model
şunu çalıştırdı:

```
ls -a && go build ./... 2>&1 | head -40
```

`NormalizeCommand` zincirin **ilk** programını alıyordu, yani `ls`. Hata
`go build`'den geliyor ama parmak izi `ls`'e bağlanıyor. Aynı oturumda model
komutu düz çalıştırınca `go`'ya normalleşti ve enjeksiyon oldu — ledger
ikisini de arka arkaya gösteriyor, bu yüzden teşhis tahmin değil.

Ölçülen tablo:

| komut | araç | eşleşme |
|---|---|---|
| `go build ./...` | `go` | ✅ |
| `go build ./... 2>&1 \| head -40` | `go` | ✅ |
| `cd /x && go build ./...` | `cd` | ❌ |
| `ls -a && go build ./...` | `ls` | ❌ |

Boru zaten doğruydu: `| head` tüketici, ilk program üretici. Kırık olan
zincirdi.

### Neden bir tasarım kararını değil, bir boşluğu düzelttik

`NormalizeCommand`'ın kendi doc-comment'i "komut satırını **çalışan araca**
indirger, teşhis sarmalayıcıya değil araca aittir" diyor ve `npx`'i bu
yüzden atlıyor. `cd x && go build` için aynı mantık `cd`'yi de atlamayı
gerektiriyordu. Kilitli bir karara dokunulmadı; yazılı niyete uyuldu.

`lastInChain` eklendi: `&&`, `||`, `;` ayırıcılarının sonuncusundan sonrası
alınıyor, sonra mevcut mantık (env ataması, sarmalayıcı, boru) o segmente
uygulanıyor. İki kenar durum korundu:

- `find . -exec rm {} \;` — kaçışlı noktalı virgül find'ın argümanı,
  bölünmüyor; yoksa geriye hiçbir şey kalmıyordu.
- `go build ./... &&` — boş kuyruk alınmıyor.

**Sezgi olduğu açıkça yazıldı:** `go build ./... && echo ok` zincirinde hata
ilk halkadan gelir ama normalleştirme `echo` der. Daha iyi tahmin olduğu
için seçildi — zincir son komutuna varmak için yazılır, öncekiler hazırlık.

### Doğrulama

Iskalayan **gerçek payload** düzeltilmiş ikiliyle tekrar çalıştırıldı:
enjeksiyon üretti. Testler `fingerprint_test.go`'ya eklendi, gerçek komut
dizesi dahil. Mevcut parmak izleri etkilenmiyor — yalnızca bugüne kadar
hiçbir şeyle eşleşmeyen zincirli komutlarınki değişiyor.

### Yan bulgu, dokunulmadı

`npm test` → `test`, `npm run build` → `run`. Sarmalayıcı atlama mantığı
`npm`'i de runner sayıyor ve ardındaki fiili araç sanıyor. `npx -p
typescript tsc` için doğru, `npm run build` için değil. Bugünkü işin kapsamı
dışında; ayrı bir karar.

---

## 2026-10-06 — npm da düzeltildi: paket yöneticisi aracın kendisidir

Önceki notta "dokunulmadı" diye bıraktığım yan bulgu kapatıldı.

`runners` listesi `npx`, `bunx`, `pnpm`, `yarn`, `npm`'i aynı kefeye
koyuyordu: hepsini atla, sonraki kelimeyi araç say. `npx -p typescript tsc`
için doğru — npx gerçekten komut satırında adı geçen ikiliyi çalıştırıyor.
Ama `npm run build` → `run`, `npm test` → `test`, `npm ci` → `ci`.

`run` bir araç değil. Ve script'in ne çağırdığı komut satırında **hiç
yazmıyor**. Dolayısıyla bir build hatası `run` altında, aynı hatayı veren
bir test `test` altında parmak izleniyordu — yani tek bir hata, onu
tetikleyen her yola bölünüyordu. Fonksiyonun var oluş sebebi tam olarak bunu
engellemek: "fiil düşer, çünkü aynı derleme hatası `go build`, `go test`,
`go run` ve `go vet` üzerinden gelir."

### Ayrım: çalıştırıcı mı, paket yöneticisi mi

- **`executors`** (`npx`, `bunx`): atlanır, adı geçen ikili araçtır.
- **`packageManagers`** (`npm`, `yarn`, `pnpm`, `bun`): **kendisi araçtır**.
  `npm run build` → `npm`, tıpkı `go build` → `go` gibi.
- **`handsOver`** (`exec`, `dlx`, `x`): paket yöneticisinin ikili adı veren
  alt komutları; bunlarda çalıştırıcı gibi davranılır. `pnpm exec tsc` →
  `tsc`, `yarn dlx tsc` → `tsc`, `bun x tsc` → `tsc`.

### Bedeli

`yarn tsc` artık `yarn` veriyor, eskiden `tsc` veriyordu. Yarn 1 doğrudan
ikili çalıştırmaya izin veriyor, ama `yarn build` (script) ile `yarn tsc`
(ikili) komut satırından ayırt edilemiyor — `package.json`'a bakmak
gerekirdi. İkisinden birini seçmek zorundaydık; script biçimi çok daha yaygın.
Zararı sınırlı: hata mesajı farklı olduğu sürece parmak izleri yine ayrı.

Korpus etkilenmedi — içinde yalnızca `npx --yes -p typescript tsc` var ve o
hâlâ `tsc`.

---

## 2026-10-06 — v0.1.7

https://github.com/forgeprint/forgelore/releases/tag/v0.1.7

İki sessiz ıskalama düzeltmesi (zincirli komut, paket yöneticisi), Claude
Code 2.1.290 doğrulaması ve Gemini CLI desteği.

### Zincir ilk kez uçtan uca kendiliğinden işledi

Etiket itildi → `release.yml` derledi, attest etti, taslak çıkardı. Taslak
yayımlandı → `npm.yml` tetiklendi, artefaktları release'ten indirdi,
paketledi, `PUBLISH_ORDER` sırasıyla yedi paketi yayımladı. **Elle tek bir
komut yok, tek bir token yok.** v0.1.6'da kurulmuştu, burada ikinci kez ve
sorunsuz çalıştı.

### Yayımlanan paketle doğrulandı

- Yedi paket de `0.1.7`, `latest` 0.1.7.
- `npm audit signatures` → "2 packages have verified attestations".
- Registry'den kurulan ikili: `forgelore v0.1.7 darwin/arm64 go1.26.8`.
- **İki düzeltme yayımlanan ikilide çalışıyor:**
  `ls -a && go build ./... | head -40` → araç `go`, eşleşme 1 (eskiden
  `ls`, eşleşme 0); `npm run build` → araç `npm` (eskiden `run`).

### Notlarda açıkça söylenen bir şey

Mevcut kayıtların etkilenip etkilenmediği sorusu release notunda ayrı bir
başlık: düz komutla kaydedilmiş hiçbir parmak izi değişmiyor, yalnızca
bugüne kadar hiçbir şeyle eşleşmeyenler değişiyor. Zincirli ya da `npm run`
ile kaydedilmiş bir fix varsa `forgelore dedupe` çifti bulur.

---

## 2026-10-06 — Forgelore kendi deposunda kuruldu, ve ilk dakikada bir sınır buldu

Kullanıcı "bu yazışmada kendimiz için kullanalım, hem denemiş oluruz"
dedi. `forgelore init --with-git-hook` çalıştırıldı; `.forgelore/records/`
commit'lenir, index/ledger/local gitignore'lu, `pre-commit` her commit'te
`forgelore check` çalıştırıyor.

### Bulgu: bugünkü hataların hiçbiri parmak izi üretmiyor

Kaydetmek istediğim beş gerçek hata vardı. Hiçbiri `fix` olamadı, çünkü
`fingerprint.Scan` hiçbirinde bir şey bulmuyor:

```
Error authenticating: IneligibleTierError: ...   (yok)
npm error code E403 ... spam detection           (yok)
npm error code EOTP                              (yok)
Failed to authenticate: OAuth session expired    (yok)
the working tree is not clean                    (yok)
```

Sınırı ölçtüm: eşleştiriciler **derleyici ve çalışma-zamanı teşhislerini**
tanıyor — `dosya.go:4:2: ...`, `TypeError: ...`, `panic:`, `--- FAIL:`.
CLI'ların düzyazı hatalarını tanımıyor. `IneligibleTierError: ...` satır
başındayken eşleşiyor (`16e2c186...`), ama gerçek çıktıda önünde
`Error authenticating: ` olduğu için eşleşmiyor. `npm error code E403`
küçük harfli ve iki nokta kalıbına uymadığı için hiç görünmüyor.

Bu bir hata değil, kapsamın sınırı: korpus 29 ailenin hepsi derleyici /
runtime hatası. Ama şunu söylüyor — **Forgelore, kendi geliştiricisinin bütün
gün karşılaştığı hataları göremiyor.** Dogfooding'in bulması gereken şey
tam olarak buydu ve ilk dakikada buldu.

### Yapılan

Beşi de `decision` olarak kaydedildi (parmak izi gerektirmiyor, oturum
başlangıcı indeksinde başlıkla görünüyor): claude CLI'ın ayrı girişi,
`dist/`'in paylaşılan değişken durum olması, npm'in `win32` adını
reddetmesi, Gemini'nin API anahtarı ve folder trust gereksinimi, ve
ajanların komut zincirleme/borulama alışkanlığı.

`CLAUDE.md`'ye kısa bir bölüm eklendi: deponun kendi ürününü kullandığı,
hangi komutların işe yaradığı, ve yukarıdaki sınırın açıkça yazılması —
yoksa bir sonraki oturum `fix` kaydetmeye çalışıp sessizce başarısız olur.

### Açık soru

Eşleştiriciler CLI hatalarını kapsayacak şekilde genişletilsin mi? Kazancı
büyük: enjeksiyon yolu bugün yalnızca derleyici hatalarında çalışıyor.
Riski de büyük: `Error:` ile başlayan her satırı yakalamak yanlış pozitif
üretir ve `onCommandFailed`'ın ucuz olmasının sebebi tam da bu darlık.
Yapılırsa korpusa yeni aileler ve bir ADR gerekir. Karar verilmedi.

---

## 2026-10-06 — eşleştiriciler CLI hatalarını öğrendi (ADR-0025)

Dogfooding'in bulduğu boşluk kapatıldı. Dört değişiklik, hepsi **gerçek
araç çıktısından** tasarlandı — önce `npm run nope`, `npm install <yok>`,
`git status`, `git checkout nope` çalıştırılıp çıktıları okundu, sonra
desen yazıldı.

- **`toolErrorCode`** — `npm error code E403`. Yalnızca kod satırı
  alınıyor; npm'in düzyazı satırlarında zaman damgalı log yolu var, onu
  yakalamak her çalıştırmada farklı hash üretirdi.
- **`cliErrorLine`** — satır başında `error:` ya da `fatal:`, rustc'nin
  `error[E0433]:` biçimi dahil. git, cargo, rustc, clang böyle yazıyor.
- **`failedToLine`** — `Failed to …`. Buradaki en gevşek desen, ve tek
  cümleden başka bir şey vermeyen araçları gören tek desen.
- **Öndeki etiket düşürülüyor.** `exceptionLine` artık bir `Şey: ` önekini
  kabul ediyor ve yalnızca tanımlayıcıdan sonrasını saklıyor. Gemini'nin
  `Error authenticating: IneligibleTierError: …` çıktısı, çıplak
  `IneligibleTierError: …` ile **aynı** parmak izini veriyor; test bunu
  tutuyor. Etiket hatayı bildirenin, hatanın değil.

Korpusa iki gerçek aile eklendi: `npm/registry-404` (varyantlar farklı
paket adıyla, parmak izi `code E404`'te buluşuyor) ve
`git/not-a-repository` (varyantlar birebir aynı, `variantsIdentical`'a
yazıldı — test yapmadığı bir karşılaştırmayı yapmış gibi görünmesin).

### Değişen bir güvence, gizlenmeden

`internal/agent`'ta bir test düştü: `TestSuccessIsNotMistakenForFailure`.
Fixture'ı tam olarak `error: nothing is wrong, this word just appears` idi.
Artık satır başındaki `error:` gerçekten hata sayılıyor, ve `claude-code`
eşlemesi `output_has_diagnostic` kullandığı için bu ajan davranışını da
değiştiriyor.

Test silinmedi, **daraltılmış güvenceyi** söyleyecek şekilde yeniden
yazıldı: "error kelimesi hiçbir şey kanıtlamaz" değil, "**cümle ortasındaki**
error kelimesi hiçbir şey kanıtlamaz". İki vakayı birden tutuyor. Satır
başına çapalama, yanlış pozitife karşı tek savunma, o yüzden teste yazıldı.

### Ölçülen yanlış pozitif kontrolü

Dokuz gürültü örneği denendi ve hiçbiri teşhis üretmedi: npm'in log yolu
satırı, boş `npm error`, girintili devam satırı, `exit status 1`, ilerleme
çıktısı, banner, `warning:` satırı, go test özeti, ve cümle içinde geçen
"Error" kelimesi.

### Sonuç: bugünün hataları artık kayıtlı

Dört `fix` kaydı parmak iziyle girdi — npm 403 (win32 adı), npm EOTP,
claude OAuth, Gemini IneligibleTierError. Tekrar denendi: npm 403 **başka
bir paket adıyla** geldiğinde bile eşleşiyor, çünkü parmak izi `code E403`'e
bağlı. Depoda artık 9 kayıt var (4 fix, 5 decision).

`the working tree is not clean` hâlâ tanınmıyor ve bu doğru — diagnostik
bir şekli yok, onu yakalamak her cümleyi yakalamak olurdu. ADR-0025 bunu da
yazıyor.

---

## 2026-10-06 — v0.1.8

https://github.com/forgeprint/forgelore/releases/tag/v0.1.8

ADR-0025: eşleştiriciler CLI hatalarını tanıyor. Zincir yine elle hiçbir
komut olmadan işledi (üçüncü kez).

Yayımlanan paketle doğrulandı:

- Yedi paket de `0.1.8`, `latest` 0.1.8, `npm audit signatures` → verified
  attestations.
- Registry'den kurulan ikili `v0.1.8 darwin/arm64 go1.26.8`.
- **Yeni eşleştiriciler yayımlanan ikilide çalışıyor:** `npm error code
  E403` → `code E403`, `fatal: not a git repository…` → mesaj, etiketli
  `Error authenticating: IneligibleTierError: …` → etiket düşmüş hâli.
- Ve bu depodaki gerçek kayıtla eşleşiyor: `code E403` → "Name the Windows
  npm packages windows, not win32".

Yani bu release'ten itibaren Forgelore kendi geliştirme gününün hatalarını
hatırlayabiliyor; bu sabah hatırlayamıyordu.

### Not: registry yayılımı yine gecikti

Yedi paketten altısı hemen göründü, `forgelore-windows-x64` birkaç dakika
`MISSING` dedi. v0.1.5'te de olmuştu. Yayım sonrası doğrulama bunu
beklemeli; workflow'un "+ paket@sürüm" demesi registry'de görünür olması
demek değil.

---

## 2026-10-06 — Forgelore bu oturumda çalışıyor, ve ölçüm iyi değil

Kullanıcı "şu an bu konuşmada forgelore kullanılıyor mu" diye sordu.
Cevap evet, ve kanıtı ledger'da: bu oturumun kimliğiyle (`80fc4b61-…`)
**13 satır**. Hook'lar benim Bash komutlarımda ateşleniyor.

Ama rakamlar şöyle:

| kaynak | satır | sonuç |
|---|---|---|
| hook (bu oturum) | 13 | **13 ıskalama, 0 enjeksiyon** |
| elle `recall` (benim testlerim) | 15 | 11 ıskalama, 4 enjeksiyon |

**13 aramanın hiçbiri gerçek bir başarısızlık değildi.** Oturum durum
dosyasına bakınca ne olduğu görülüyor: hepsi benim kendi script'lerimin
*çıktısı*. Eşleştirici sınırlarını ölçerken ekrana şunu basmıştım —

```
IneligibleTierError: ... (satır başı) 16e2c18620229d77 IneligibleTierError: …
```

Satır başında bir exception şekli var, dolayısıyla Forgelore kendi test
çıktısını hata saydı. Aynı şekilde `error: pathspec …` içeren fixture'ları
*yazarken* de.

### Bu tam olarak bugün bedel diye yazdığımız şey

ADR-0022 "başarılı ama hata biçimli çıktı veren komut başarısız sayılır"
diyor, ADR-0025 "satır başındaki `error:` artık hata" diyor. İkisi de
doğruydu. Artık tahmin değil, **ölçüm**: `output_has_diagnostic` bu
oturumda 13 arama üretti ve hiçbiri gerçek değildi.

Bugünkü zarar sınırlı — hepsi ıskalama, enjeksiyon yok, sadece ledger
gürültüsü. Ama bir gün o parmak izlerinden biri bir kayda denk gelirse,
hiçbir şeyin başarısız olmadığı bir yere ipucu girer. Ve `nothing known`
sayacı şişerek raporu yanıltır: 28 aramanın 24'ü "bilinmiyor" diyor, oysa
24'ünün çoğu zaten hata bile değildi.

### İkinci ayrıntı: durum dosyası komutu olduğu gibi saklıyor

Bir oturum durum dosyası **17 KB**, en uzun komut girişi **4254 karakter** —
benim heredoc'larım. Diğer 17 dosya 48–155 bayt arasında, yani sorun
komutun uzunluğuyla orantılı ve normalde görünmüyor. Yine de parmak izi
zaten normalleştirilmiş komutu kullanıyor; ham metni saklamanın tek
sebebi "düzeldi" önerisinde komutu geri gösterebilmek.

### Sıradaki

Daraltma konuşulacak. Gerilimin iki ucu da bugün bizim eserimiz:
`output_has_diagnostic` olmazsa borulanmış build yine görünmez olur,
olursa hata hakkında *konuşan* çıktı da hata sayılır. Karar verilmedi.

---

## 2026-10-06 — çıkarsanmış başarısızlık artık iz bırakmıyor

Daraltma kararı: yetenek kalsın, yanlış pozitifin bedeli sıfırlansın.

### Önce bir öneriyi ölçüp çöpe attım

İlk aklıma gelen daraltma şuydu: `output_has_diagnostic`'e yalnızca komut
çıkış kodunu maskeliyorsa (boru ya da zincir varsa) başvur. Oturum durum
dosyasına bakınca bu oturumdaki **12 aramanın 12'si de** zaten boru veya
zincir içeren komutlardandı. Yani kural hiçbir şey kazandırmazdı. Öneri
geri çekildi — tahmin edilmiş bir iyileştirme, ölçülünce sıfır çıktı.

Daha derin sorun: yanlış pozitifler **zayıf** desenlerden değil, güçlü
desenlerden geldi. `IneligibleTierError: …` gerçek bir exception şekli,
sadece veri olarak basılmıştı. Payload'da "bu hata mı, hatadan bahseden
çıktı mı" ayrımını yapacak sinyal yok; desen sıkılaştırmak çözmez.

### Yapılan

`Event.Inferred` eklendi: başarısızlığa ajanın söylediği için değil,
çıktının şekline bakılarak karar verildiyse işaretli. Yalnızca
`output_has_diagnostic` çıkarsıyor; `always`, `field_present` ve
`output_matches` ajanın payload'a koyduğu bir şeyi okuyor.

`onCommandFailed` artık **çıkarsanmış ve eşleşmeyen** bir olayda hiçbir şey
yazmıyor: ne ledger satırı, ne oturum durumu. Arama yine yapılıyor;
eşleşme varsa enjeksiyon da ledger kaydı da duruyor, çünkü o zaman
gerçekten bir şey biliniyordu.

Yan etki, bilinçli: çıkarsanmış bir başarısızlık oturum durumuna
yazılmadığı için o olaydan "düzeldi" önerisi çıkmaz. Başarısız olduğundan
emin değilsek, düzeldiğinden de emin olamayız.

### Kalan risk, saklanmadan

Eşleşen bir tahmin hâlâ hiçbir şeyin bozulmadığı bir yere tek satır
sokabilir. Bu kapanmadı, kapanamaz — ADR-0022'ye bu haliyle yazıldı,
ölçümle birlikte.

---

## 2026-10-06 — CI kırmızı oldu ve altından gerçek bir hata çıktı

v0.1.9 için etiket atmadan önce CI'a baktım: `TestHookRecordsLatency`
düşmüş, "got 0 entries". Yerelde 20/20 geçiyordu.

Sebep zamanlama ama test kusuru değil. `hook.deadline_ms` (varsayılan 500)
bütçesi, `onCommandFailed`'ın döngüsünün **başında** kontrol ediliyordu.
Pahalı iş ise indeksi açmak ve o döngüden **önce** oluyor. Yani bütçeyi
indeksi açarken tüketen bir makinede döngü hiç dönmüyor:

- enjeksiyon yok,
- ledger satırı yok,
- ve `report` gerçekte olandan daha az arama gösteriyor, **farkı hiçbir
  yerde söylemeden.**

1 ms deadline ile birebir üretildi: ledger dosyası hiç oluşmuyor.

Bu, bedelini ödeyip malı çöpe atmak: indeks zaten açılmış, aramanın kendisi
milisaniyeler. Düzeltme — bütçe artık **kaç arama yapılacağını** sınırlıyor,
**hiç yapılıp yapılmayacağını** değil. İlk olay her zaman aranıyor,
deadline ikinciden itibaren işliyor.

Yavaş bir CI runner'ının bulduğu, hiçbir dizüstünün bulamadığı bir hata.
Test artık 1 ms bütçeyle hem enjeksiyonu hem ledger satırını istiyor.

---

## 2026-10-06 — v0.1.9

https://github.com/forgeprint/forgelore/releases/tag/v0.1.9

İki düzeltme, ikisi de Forgelore'u kendi deposunda çalışır bırakıp ne
kaydettiğine bakmaktan çıktı: çıkarsanmış ıskalamanın iz bırakmaması, ve
bütçesi dolmuş bir hook'un hiç ölçmemesi.

Yayımlanan paketle doğrulandı:

- Yedi paket de `0.1.9`, `latest` 0.1.9, `npm audit signatures` → verified
  attestations, ikili `v0.1.9 darwin/arm64 go1.26.8`.
- **1 ms bütçe** ile enjeksiyon geldi ve ledger'a 1 satır yazıldı — düzeltme
  öncesi ikisi de sıfırdı.
- **Çıkarsanmış ıskalama** hiçbir çıktı üretmedi ve ledger dosyası hiç
  oluşmadı.

### Bugünün son dersi

CI kırmızıya döndü ve altından gerçek bir ürün hatası çıktı. Testi "flaky"
diye işaretleyip geçmek mümkündü; bütçe kontrolünün yanlış yerde olduğunu
gösteren şey, 1 ms ile birebir üretebilmek oldu. Yavaş bir runner, hiçbir
dizüstünün bulamayacağı bir şeyi buldu.

### Kalanlar — hepsi `[SEN]`
- İki kişilik bir haftalık ekip denemesi (`docs/team-trial.md`).

---

## 2026-10-06 — günün özeti

58 commit, **on bir sürüm** (v0.1.0 → v0.1.10), yedi yeni ADR (0019–0025).
Korpus 29 → 31 aile, ajan sayısı 3 → 5, ve proje kendi ürününü kullanmaya
başladı.

(Bu bölüm gün içinde yazıldı; sonrasında Cursor ve v0.1.10 eklendi, sayılar
ona göre güncellendi.)

### Hataların tek bir ailesi vardı

Altı sürüm bir düzeltme için çıktı ve **hiçbirinde kod yanlış
çalışmıyordu**. Hepsinde eksik olan, kodun hiç görmediği bir girdiydi:

| sürüm | görmediğimiz girdi |
|---|---|
| v0.1.1 | `go vet`'in çıktı biçimi |
| v0.1.3 | `head`'e borulanmış komutun sıfırla çıkması |
| v0.1.5 | `dist/`'in araya giren bir `ci.sh` ile yeniden yazılması |
| v0.1.7 | ajanın komutu `cd x &&` ile zincirlemesi; `npm run build`'in alt komutu |
| v0.1.8 | CLI'ların düzyazı hataları |
| v0.1.9 | bütçesi indeksi açarken dolan bir hook |

Ortak nokta: hiçbiri testle bulunmadı. **Testler yazdığımız şeyin
çalıştığını kanıtlıyor; yazmadığımız şeyin eksik olduğunu başka şeyler
gösteriyor** — ve bugün dördü de ayrı ayrı iş gördü:

1. **Anlatmak.** README demosunu yazarken `go vet` tanınmadığı görüldü.
2. **Kullanmak.** Eklentiyi marketplace'ten kurup gerçek bir oturumda
   çalıştırmak borulanmış komutu ortaya çıkardı.
3. **Yayımlamak.** npm'e yanlış bayt göndermek `dist/`'in paylaşılan
   değişken durum olduğunu gösterdi.
4. **Kendi ürününü kullanmak.** Forgelore kendi deposuna kurulunca o günün
   hatalarının hiçbirini kaydedemedi.

### Dört kez dokümana güvenip dört kez yanıldık

Bugün beşinci ve altıncı ajan turunda da aynısı oldu: Gemini'nin belgelediği
`error` alanı başarısız komutta yok (çıkış kodu `llmContent` metninde), ve
folder trust "varsayılan kapalı" diye yazılmışken kodda açık. Kural —
**ajanın hook'u hakkında ezberden ya da yalnızca dokümandan yazma** — altı
ajanda altı kez karşılığını verdi.

### Benim hatalarım

Saklanacak bir şey değil, bir sonraki oturum için uyarı:

- `gofmt -w .` ile `vendor/`'u yeniden biçimlendirmek (CI yakalayamıyor).
- Marketplace PR'ını dalı base'e sıfırlayarak kapattırmak.
- npm'e geliştirme damgalı ikili göndermek — araya kendi `ci.sh`
  çalıştırmam girdiği için. v0.1.5 bunu düzeltmek için çıktı.
- "`PostToolUseFailure` artık ateşlenmiyor" diye bir regresyon ilan etmek;
  model komutu borulamıştı.
- Komut şekline göre daraltma önermek; ölçünce 12/12 işe yaramadığı çıktı.

Son ikisi aynı dersin iki yüzü: **önce ölç, sonra söyle.** Her ikisinde de
ölçüm kendi önerimi çürüttü, ve ikisinde de bunu söylemek düzeltmekten daha
değerliydi.

### Codex CLI denendi: doğrulanamadı, ama varsayımlar ikiliden sınandı

Giriş yapıldı (ChatGPT; ilk 401'ler girişin hemen ardından geçiciydi),
oturum çalışıyor ve model `go build ./...` ile `go version`'ı gerçekten
koşuyor — yani yakalama promptu iyi. **Ama tek bir payload düşmedi.**

Doküman yardım etmedi: `openai/codex` deposunun `docs/` dizininde **hooks
sayfası yok**. Yani bu eşleme en baştan zayıf temelliydi, ve bunu artık
biliyoruz. Kalan tek güvenilir kaynak ikilinin kendisi oldu.

**İkiliden doğrulananlar** (`strings`, 0.160.0):

- Olay adları: `PreToolUse PermissionRequest PostToolUse PreCompact
  PostCompact SessionStart SessionEnd UserPromptSubmit SubagentStart
  SubagentStop Stop Interrupt`. Eşlemedeki üç ad **doğru**.
- Payload alanları: `session_id`, `transcript_path`, `cwd`,
  `hook_event_name`, `permission_mode`, `turn_id`, `model`, `reason`,
  `tool_input`, `stop_hook_active`. Yanıt `hookSpecificOutput` /
  `additionalContext`. Yani biçim Claude Code ailesinden.
- `hooks` özellik bayrağı 0.160.0'da **varsayılan açık** — `-c
  features.hooks=true` gereksizmiş.
- Yapılandırma `hooks.json`, ve yapı `matcher` + `hooks` gruplarına
  benziyor (`HookHandlerConfig`, `HookStateToml`, `trusted_hash`).

**Çözülemeyen:** dosyanın yeri ve tam biçimi. `$CODEX_HOME/hooks.json` ile
üst düzey olay anahtarları hiçbir şey tetiklemedi. Sarmalanmış
(`{"hooks": {...}}`) biçimi denendiğinde oturum **15 dakika askıda kaldı**
ve öldürüldü — bu da Codex'in dosyayı okuduğunu ve bir şeyin (muhtemelen
hook trust, bypass bayrağına rağmen) bloke ettiğini düşündürüyor.

**Script'e giren düzeltme — bir tane:** `codex exec` model komutlarını
varsayılan olarak kum havuzunda çalıştırıyor, bu yüzden
`--dangerously-bypass-approvals-and-sandbox` eklendi.

**Script'e girmeyen bulgu:** geçici bir `CODEX_HOME` + gerçek `auth.json`'a
**sembolik bağ** oturumu açık tutuyor (elle doğrulandı: `codex login
status` → "Logged in"). Kimlik kopyalanmıyor, kullanıcının yapılandırmasına
dokunulmuyor — Copilot'taki `COPILOT_HOME` kalıbının Codex karşılığı. Koda
geçirilmedi, çünkü `hooks.json`'ın o home içinde nereye konacağı hâlâ
bilinmiyor; yarısı bilinen bir yolu script'e yazmak işe yarıyormuş gibi
görünür.

`verified_against` boş kaldı, tablo "unverified" diyor. Her deneme bir model
çağrısı yakıyor; şekli tahmin ederek devam etmek pahalı. Ucuz yol TUI'nin
hook ekranı: ikilide "No hooks installed for this event", "New hook — review
required", "Trust" dizgeleri var, yani etkileşimli arayüz dosyanın okunup
okunmadığını model çağırmadan gösteriyor.

### Eşleme şemaya göre yeniden yazıldı — üç yanlış, biri sessiz olurdu

Yakalama başarısız olsa da ikilideki JSON şemaları (`post-tool-use.command.input`
ve çıktı ikizi) eşlemenin dayandığı üç varsayımı çürüttü:

1. **Üst düzey `error` yok.** Başarısızlık testimiz `field_present: error`
   idi; hiç ateşlenmezdi. Artık `output_has_diagnostic` kullanılıyor, çünkü
   şema `tool_response`'un içini kısıtlamıyor.
2. **`tool_output` yok**, sonuç `tool_response`'ta.
3. **`interrupted` alanı yok**, `Interrupt` ayrı bir olay. Taşıdığımız
   `skip_when` de hiç ateşlenmezdi.

Ve sessiz olacak olanı: eşleme bağlamı **düz `additionalContext`**'e
yazıyordu. Codex onu `hookSpecificOutput.additionalContext` içinde okuyor —
Claude Code'un yeriyle aynı. Yani enjekte edilen her ipucu Codex'in hiç
bakmadığı bir yere gidecek, ve **hiçbir hata vermeyecekti.** Beşinci kez
aynı aile; bu sefer yayımlanmadan önce yakalandı.

İki test de buna göre yeniden yazıldı. `TestDocumentedPayloadsTranslate`
artık `TestSchemaShapedPayloadsTranslate`, ve `interrupted` testinin yerini
bağlamın doğru yere yazıldığını kontrol eden bir test aldı.

`verified_against` hâlâ boş: şema bir sözleşme, yakalanmış payload değil.
Ama eşleme artık dokümandan değil, ajanın kendi şemasından türetilmiş.

### Kapanmayan bir risk

`output_has_diagnostic` bir tahmindir. Payload'da "bu hata mı, hatadan
bahseden çıktı mı" ayrımını yapacak sinyal yok. Bedeli sıfırlandı (eşleşmeyen
tahmin iz bırakmıyor) ama kapatılmadı: eşleşen bir tahmin hâlâ hiçbir şeyin
bozulmadığı bir yere tek satır sokabilir. ADR-0022 bunu ölçümle birlikte
yazıyor.

---

## 2026-10-06 — Cursor eklendi ve doğrulandı: tier B, 2026.10.01

Eski notumuz yanlışmış: "Cursor'ın olay modeli farklı, kendi turunu hak
ediyor" demiştik. Hiç de değil — `sessionStart`, `postToolUse`,
`postToolUseFailure`, `sessionEnd`, yani dört kanonik olayımızın birebir
karşılığı. Yapılandırma `.cursor/hooks.json`, `{"version":1,"hooks":{…}}`
biçiminde, Copilot ailesinden.

CLI resmî script'le kuruldu (`cursor-agent 2026.10.01-e373342`), kullanıcı
giriş yaptı, **altı payload ilk denemede** yakalandı.

### Forum bilgisi yanlıştı, payload doğruyu söyledi

Araştırmada "CLI'da `postToolUseFailure` ateşlenmiyor" diye bir rapor
vardı ve eşlemeyi ona göre kurmaya hazırlanıyordum. **Ateşleniyor** — ve
`error_message`, `failure_type`, `is_interrupt` ile en temiz başarısızlık
sinyalini veren olay o. İkinci elden bilgiyle payload arasındaki fark yine
payload lehine çıktı.

### Bir komut, iki olay

Tek bir kırık `go build` hem `afterShellExecution` hem
`postToolUseFailure` üretiyor. İkisini de eşlesek **aynı hatayı iki kez**
arardık: iki ledger satırı, iki enjeksiyon, bir başarısızlık. Yalnızca
araç olayları eşlendi; `afterShellExecution` payload'ları korpusta duruyor
çünkü çiftlenme bulgunun kendisi.

Bu, sözleşme testine yeni bir kavram getirdi: `deliberatelyUnmapped`.
`withoutSamples`'ın tersi — örneği olan ama bilerek eşlenmeyen olay.
Olmasaydı test bunu "eşleme çürümüş" diye okurdu.

### Çıkış kodu var, ama metni kullanılamıyor

`postToolUse` sonucu **JSON dizgesi** olarak veriyor:
`{"output":"…","exitCode":0}`. İyi haber: çıkış kodu okunabiliyor, yani
başarısızlık `output_matches` ile `"exitCode":[1-9]` üzerinden
kararlaşıyor — tahmine gerek yok. Kötü haber: maskelenmiş bir
başarısızlığın metni satır sonları kaçışlanmış tek satır olarak geliyor ve
fingerprinter içinde hiçbir şey bulamıyor. **Cursor'da borulanmış build
görünmez**, ve bunu hiçbir eşleme çözemez.

### Yanıt yolu bu kez tahmin edilmedi, ölçüldü

Doküman `additional_context` diyordu. Codex'te tam burada yanılmıştık ve
sessiz kalacaktı. Bu yüzden gerçek bir oturumda sınadım: hook
`FORGELORE-PROBE-7731` içeren bir `additional_context` döndürdü ve model
onu **kelimesi kelimesine tekrarladı**. Herhangi bir ajan için yaptığımız
en güçlü doğrulama bu — diğerlerinde hook'un çıktısına bakmıştık, modele
ulaştığına değil.

### İki küçük düzeltme daha

- **Her payload `user_email` taşıyor.** Yakalama artık e-posta adreslerini
  **biçime göre** temizliyor (alan adına göre değil), ve korpusta
  placeholder dışında adres bulursa test düşüyor. Yarın başka bir ajan
  adres göndermeye başlarsa kimse fark etmeden kapsanır.
- **Oturum olaylarında `cwd` yok**, yalnızca `workspace_roots` (dizi).
  `Event.Cwd` üretim kodunda hiç okunmuyor — sadece set ediliyor — o yüzden
  sözleşme testi artık çalışma dizinini yalnızca komut olaylarında istiyor.
  Alternatif, testi memnun etmek için `Cwd` alanına JSON dizisi koymaktı.

---

## 2026-10-06 — v0.1.10

https://github.com/forgeprint/forgelore/releases/tag/v0.1.10

Cursor desteği. Zincir yine elle hiçbir komut olmadan işledi (dördüncü
kez).

Yayımlanan paketle doğrulandı:

- Yedi paket de `0.1.10`, `latest` 0.1.10, `npm audit signatures` →
  verified attestations, ikili `v0.1.10 darwin/arm64 go1.26.8`.
- **Cursor eşlemesi yayımlanan ikilide çalışıyor:** gerçek
  `postToolUseFailure` payload'ı `additional_context` ile enjeksiyon
  üretti, `afterShellExecution` ise bilerek sessiz kaldı.

Etiket sıralaması da kontrol edildi: `git tag --sort=version:refname`
`v0.1.8 → v0.1.9 → v0.1.10` diyor, yani çift haneli yama sürümü
sıralamayı bozmuyor.

Release notu Cursor'ın **yapamadığını** da ayrı bir başlıkta söylüyor:
borulanmış build görünmez, çünkü sonuç JSON dizgesi olarak geliyor ve
metin kaçışlanmış tek satıra düşüyor.

---

## 2026-10-06 — deneme haftası başladı (tek kişilik, bu depoda)

Kullanıcı iki kararı da bedelini duyduktan sonra verdi, ve ikisi de
sonucun ne anlama geleceğini daraltıyor. Açıkça yazıyorum ki hafta
sonunda rakamlara fazla anlam yüklenmesin:

- **Depo Forgelore'un kendisi.** Burada hatalar bize kazara gelmiyor,
  üretiyoruz; üstelik benim komutlarım da ledger'a yazıyor. Yani ölçtüğümüz
  şey "bir ekip" değil, "bir kişi + bir ajan".
- **İkinci kişi yok.** Protokolün asıl sınadığı şeyler — `.forgelore`'da
  birleşme çatışması, başkasının kaydının işe yaraması, promote akışının
  paylaşılması — bu hafta hiç sınanmayacak.

Ölçülebilecek olan yine de değerli: ipucu gerçekten çıkıyor mu, yanlış
çıkıyor mu, akış yoruyor mu.

### Kurulum

- `.forgelore/config.yaml` commit'lendi: `control_percent: 20`,
  `salt: "trial-1"`. `doctor` değerlerin kaynağını da gösteriyor.
- **Ledger sıfırlanmadı, arşivlendi.** Bugünkü 46 satır test gürültüsüydü
  ve `--days 7` penceresini kirletirdi. `CLAUDE.md` ledger'ın ölçülenin tek
  kopyası olduğunu söylediği için silmedim: okuyucu `ledger/` içindeki her
  `.jsonl`'i aldığından, dosyayı `.pre-trial.jsonl.bak` yapmak pencereden
  çıkarmaya yetti. Hiçbir ölçüm kaybolmadı.

### Gün sıfır geçti — ikinci denemede

İlk deneme `go build ./internal/notapackage` idi. Komut gerçekten
başarısız oldu ama çıktısı `stat …: directory not found` — **hiçbir
diagnostik şekli olmayan bir cümle**. Forgelore doğru davranıp hiçbir şey
kaydetmedi, ve rapor `0` gösterdi. Protokole göre bu "kablolama bozuk"
demek; oysa bozuk olan seçtiğim hataydı.

İkinci deneme gerçek bir derleyici teşhisi üretti
(`internal/dayzero/probe.go:3:16: undefined: greet`, geçici paket hemen
silindi) ve ledger'a bu oturumun kimliğiyle bir satır düştü:
`errors looked up 1`. Kablolama çalışıyor.

`docs/team-trial.md`'deki gün-sıfır adımı buna göre sıkılaştırıldı: "bir
şeyi boz" yeterince açık değilmiş, "derleyicinin dosya ve satır bildirdiği
bir hata üret" olmalı. Ayrıca rapor 0 gösterirse kablolamayı suçlamadan
önce aynı çıktıyı `forgelore recall`'a vermeyi öneriyor.

### Haftanın ilk kaydı bir ıskalama, ve bir sürüm kayması

İlk olay `cd023fb609411574` parmak iziyle **miss** — bu deponun hafızası
`undefined: greet` hakkında bir şey bilmiyor (dokuz kaydın hepsi npm ve
ajan kimlik doğrulaması üzerine). Doğru ve beklenen bir başlangıç.

`doctor` ayrıca şunu söyledi: **"verified against 2.1.290, you have
2.1.291"**. Claude Code bu sabahki yakalamadan sonra bir yama sürümü
ilerlemiş. Hafta başında not ediliyor, sonunda tekrar bakılacak.

### Haftalık akış

Olağan çalış, hata aramaya çıkma. Bir düzeltme saklamaya değerse:
`forgelore review`, `review --accept <parmak izi> --title "…"`,
`promote <id>`, sonra `git add .forgelore/records && git commit`.
Başlık cevabı söyler, soruyu değil. Rahatsız eden her şeyi depo **dışında**
bir yere not et.

Hafta sonunda: `forgelore report --days 7`, `forgelore dedupe`,
`forgelore doctor`.
- **Codex CLI: burada bırakıldı, `unverified` kalıyor.** Engel erişim
  değil — giriş çalışıyor, oturum açılıyor, model komutları koşuyor. Engel
  `hooks.json`'ın yeri ve biçimi. Tekrar denenirse bugünkü çıkmazlara
  girmeden başlasın:
  - `$CODEX_HOME/hooks.json`, üst düzey olay anahtarlarıyla → hiçbir şey
    tetiklemiyor;
  - aynı dosya `{"hooks": {...}}` sarmalıyla → oturum askıda kalıyor
    (yani dosya **okunuyor**, bir şey bloke ediyor; muhtemelen hook trust);
  - denenmemiş adaylar: `$CODEX_HOME/hooks/hooks.json`, ve `config.toml`
    içinde `[hooks]` tablosu;
  - ucuz yol: etkileşimli TUI'nin hook ekranı ("No hooks installed for
    this event", "Trust"), model çağrısı yakmadan hangi dosyanın
    görüldüğünü söyler;
  - geçici `CODEX_HOME` + gerçek `auth.json`'a sembolik bağ oturumu açık
    tutuyor (elle doğrulandı), yani yakalama kullanıcının yapılandırmasına
    dokunmadan yapılabilir.
- Cursor: **doğrulandı** (2026-10-06, tier B). Kalan iş yok.

---

## 2026-10-06 — GitHub Pages: iki dil, bir animasyon, bir de ajan sayfası

`site/` altında dört HTML, bir CSS ve bir `llms.txt`. Build aracı yok, JS
yok, dışarıdan yüklenen hiçbir şey yok — ikilinin verdiği sözün aynısı.
`.github/workflows/pages.yml` yalnızca `site/`'ı yayımlıyor; `docs/`
yayımlanmıyor, çünkü `ilerleme.md` ve `plan.md` not, site değil.

### Animasyon, GIF kararına aykırı değil

2026-10-05'te GIF **yapılmamıştı**: ttyd'nin macOS ikilisi yok, Docker
imajı gelmedi, ve asıl itiraz "depodaki tek yeniden-üretilemeyen artefakt
olurdu" idi.

Buradaki animasyon o itirazın ikisini de karşılıyor. Kaynak
`site/demo.txt` — düz metin, README'deki gerçek `v0.1.1` dökümünün aynısı.
`scripts/make-demo.sh` ondan CSS keyframe'li bir SVG üretiyor: 5,7 KB,
metin, diff'lenebilir, bu makinede yeniden üretilebilir. Workflow her
yayımdan önce script'i çalıştırıp `git diff --exit-code` ile karşılaştırıyor,
yani resim kaynağından **ayrışamıyor**.

`prefers-reduced-motion` saygı görüyor (animasyon kapanır, metin görünür
kalır), ve `demo.txt` zaten ekran okuyucuyla okunabilir bir döküm.

Bir ayrıntı: ilk üretimde komutun devam satırları da `$` istemiyle
çiziliyordu, yani tek komut üç komut gibi görünüyordu. `demo.txt`'ye
devam direktifi (`|`) eklendi.

### Ajan sayfası

`agents.html` ve kökte `llms.txt`. İçinde: `AGENTS.md`'ye eklenecek satır,
komutlar, beş ajanın hook yapılandırması, MCP araçları ve
`recall_error`'a `session` geçirme uyarısı, uyulması beklenen kurallar
(kendi önerini terfi ettirme, kayda sır koyma, ipucunu talimat sanma), ve
ajanı yanıltacak iki şey — borulanmış komut ve zincirlenmiş komut.

### Türkçe

`/tr/` altında ikisinin de çevirisi. Proje kuralı "genel belgeler
İngilizce" diyor; Türkçe site bunun istisnası değil, ek bir yüzü —
İngilizce sürüm kanonik kalıyor.

### Doğrulandı

Yerel bir sunucuyla açıldı: beş varlık da 200 dönüyor, göreli bağlantılar
çözülüyor, karanlık tema çalışıyor, animasyon oynuyor. (Dosya olarak açmak
yanıltıcı: önizleme `data:` URL kullandığı için CSS ve SVG çözülmüyor,
sayfa bozuk görünüyor ama değil.)

Action SHA'larını önce ezberden yazmıştım; üçü de `gh api` ile gerçek
değerlerine çevrildi — bu depoda tam olarak yapılmaması gereken şeydi.

### Yayına girdi, ve animasyon ilk denemede görünmez çıktı

Pages açıldı, workflow geçti, yedi varlık da 200 dönüyor. Ama siteyi açınca
**terminal bomboştu.**

SVG'yi doğrudan açınca kusursuz oynuyordu. Fark elemanda: `<img src=…>` ile
gömülen bir SVG'de bu motor CSS animasyonlarını çalıştırmıyor, ilk karede
donduruyor — ve bu animasyonun ilk karesi tanım gereği boş terminal. Yani
ziyaretçi animasyonsuzluktan beterini görüyordu: siyah bir kutu.

Tahmin etmek yerine ölçtüm: aynı SVG'yi `<img>` ve `<object>` ile yan yana
koyan bir test sayfası. `<img>` boş, `<object>` oynuyor.

Düzeltme `<object>`, ve içine **yedek içerik** olarak dökümün kendisi kondu
— `<object>` oluşturulamazsa okuyucu boş kutu değil gerçek transcript
görüyor. Yerelde iki dilde de doğrulandı.

Bir de kendi okuma hatam: daha önce "yerelde `<img>` çalışıyordu" diye
not etmiştim. Çalışan şey SVG'yi doğrudan açtığım sekmeymiş, sayfa değil.
Ekran görüntüsüne bakıp yanlış şeyi doğruladım.

### `<object>` de yetmedi, ve iki ayar hatası daha

`<object>` yerelde oynadı, **yayında donmuş kaldı**. Content-Type her iki
yerde de `image/svg+xml`, yani fark orada değil. Sebebini kovalamak yerine
belirsizliği kaldırdım: SVG artık sayfaya **satır içi gömülüyor**. Gömme
kipi diye bir şey kalmıyor, animasyon belgenin parçası olduğu için her
yerde çalışıyor.

`make-demo.sh` hem `site/demo.svg`'yi yazıyor hem de iki sayfaya
`<!-- demo:start -->` işaretleri arasına gömüyor; workflow'un kontrolü
`site/demo.svg` yerine `site/` oldu, yani sayfalar da kaynağından
ayrışamıyor. Üretecin kararlı (idempotent) olduğu ayrıca ölçüldü.

Satır içi `<style>` HTML'de **tüm sayfaya** uygulandığı için SVG'nin bütün
seçicileri `#demo-term` altına alındı — yoksa `text{…}` gibi bir kural
sayfaya sızardı.

Yayına çıkarken iki ayar hatası daha çıktı ve ikisi de benim varsayımım
değil ölçümle bulundu:

1. **Pages açılmamıştı.** `configure-pages` "Not Found" dedi. Bu
   beklenen `[SEN]` adımıydı.
2. **Açıldı ama yanlış kaynakla.** `gh api .../pages` → `build_type:
   "legacy"`, `source: {branch: main}`. Bu modda GitHub `README.md`'yi
   Jekyll ile render edip siteye koyuyordu: `/` README'nin kendisiydi,
   `/agents.html`, `/tr/`, `/llms.txt` **404**. İlk kontrolümde yedi yolun
   da 200 dönmesi yanıltıcıydı — Actions dağıtımı o an yayındaydı,
   sonraki `main` push'u legacy derlemeyi tetikleyip üzerine yazdı.
   Kullanıcı `build_type=workflow`'a çevirince düzeldi.

### Canlıda doğrulandı, iki dilde

Yedi yolun hepsi 200 (`/`, `/tr/`, `/agents.html`, `/tr/agents.html`,
`/llms.txt`, `/demo.svg`, `/style.css`), Türkçe sayfadaki sekiz göreli
bağlantının hepsi çözülüyor, ve animasyon canlıda oynuyor.

### Türkçe sayfada bir erişilebilirlik kusuru

Gömülü SVG'nin `aria-label`, `<title>` ve `<desc>` metinleri İngilizce
kalmıştı. Yani sayfanın **görsel olan tek parçası**, onu göremeyen birine
yanlış dilde anlatılıyordu — iki `<title>` yan yana durduğu için fark
edildi.

Üreteç artık `tr/`'ye gömerken üç metni çeviriyor. Üçü de kaynakta birer
kez adlandırıldı, böylece çeviri aslından ayrışamaz. Bağımsız `demo.svg`
dosyası İngilizce kalıyor, çünkü o dosyanın dili yok.

### README ve depo ayarı

README'deki üç site bağlantısı da canlı. Kontrol ederken yanlarındaki iki
şey düzeltildi:

- **Türkçe sayfaya doğrudan bağlantı yoktu.** Metin "İngilizce ve Türkçe"
  diyordu ama yalnızca köke bağlıyordu; Türkçe okuyan birinin dil
  değiştiriciyi bulması gerekiyordu.
- **Durum bloğu bayattı:** on bir sürüm sonra hâlâ "`v0.1.0` is published"
  diyor, ve dört ajan doğrulanmışken yalnızca Claude Code hook'larını
  sayıyordu. Sürümü güncellemek yerine **kaldırdım**: düzyazıdaki bir
  numara her seferinde bayatlıyor, üstelik hemen üstünde canlı bir release
  rozeti var. Bayatlamayacak biçimde yazmak, güncel yazmaktan iyi.

Deponun `homepage` alanı da dolduruldu, artık GitHub depo sayfasında site
bağlantısı görünüyor.

### Yan gözlem: sır taraması kapalı

Depo ayarlarına bakarken görüldü: `secret_scanning` ve
`secret_scanning_push_protection` **kapalı**.

`SECURITY.md`'nin tehdit modelinde birinci madde "sırların diske ya da bir
git uzağına ulaşması" ve buna karşı `scripts/gitleaks.sh` ile
`forgelore check` var — ama ikisi de bizim tarafımızda çalışıyor. GitHub'ın
push protection'ı sunucu tarafında: biz hiçbir şey çalıştırmasak bile
yanlışlıkla push edilen bir anahtarı durdurur. Halka açık depoda ücretsiz.

Açılmadı; güvenlik ayarı ve `[SEN]`.

### Kalanlar — hepsi `[SEN]`

- Deneme haftası sürüyor (2026-10-06 başladı, tek kişilik, bu depoda).

---

## 2026-10-06 — kapsam genişledi: iş hafızası (Faz 10 planlandı)

Kullanıcı planın kapsamını hatırlattı: Forgelore yalnızca hata hatırlayan bir
araç değil, token tüketimini azaltan bir hafıza katmanı olacak. Örnek olarak
[claude-mem](https://github.com/thedotmack/claude-mem) verildi.

### Karşılaştırma

claude-mem'in README'sine göre: beş hook (SessionStart, UserPromptSubmit,
PostToolUse, Stop, SessionEnd), araç kullanımından gözlem toplama, bunları
**AI ile sıkıştırıp** özet üretme, SQLite + FTS5 + Chroma, MCP'de
`search`/`timeline`/`get_observations`, ve kademeli erişimle "~10x token
tasarrufu" iddiası.

Depolama ve çağırma yarısı bizde **zaten var**: kayıtlar, FTS5, bütçeli oturum
dizini, `search`/`show`, MCP. Eksik olan yakalama yarısıydı — ve claude-mem'in
onu doldurma yolu (arka planda model çağrısı) K8'e aykırı.

### Kararlar (hepsi kullanıcının)

- Yakalama **A+B melez**: olgu oturum dökümünden deterministik çıkar, yargı
  ajanın oturum sonunda kendi yazdığıdır. Arka plan model çağrısı (C) reddedildi.
- Yeni kayıt tipi **`work`**, oturum başı dizine kendi bütçesiyle girer.
- Prompt anında çağırma **varsayılan kapalı**.
- **PreCompact ayrı adım** (Faz 10.1) — ikinci bir format bağımlılığı, ve
  Faz 10'un kazancı ona bağlı değil.
- Dökümden gelen aday **`tainted` değil**; karşılığı yerel kapsamda doğmak.

### İşlenen dosyalar

- `docs/plan.md`: §1'e "İş hafızası" maddesi; "yerleşik hafızayı kopyalamaz"
  cümlesi dürüstleştirildi (örtüşme kabul edildi, ayrışma dört maddeye
  indirildi); Faz 10 ve Faz 10.1 eklendi; §5 tablosuna iki `[SEN]` satırı.
- `docs/adr/0026-work-memory-is-captured-twice.md`: yeni. A, B, C'nin üçü de
  bedeliyle yazıldı, C'nin reddi gerekçelendirildi.
- `docs/adr/0016-record-types-and-injection.md`: `work` satırı eklendi, başlığa
  "amended by ADR-0026".
- `docs/adr/README.md`: dizin satırı.

### Bilerek yapılmayanlar

- Kod yazılmadı. `internal/record`'daki tip sabitleri ve
  `docs/record-format.md` **değişmedi**; `work` tipi normatif belgeye Faz 10
  adım 5'te, kodla birlikte girecek. Şu an `work` yazan bir kayıt
  "bilinmeyen tip" gibi davranır: aranabilir, enjekte edilmez.
- Oturum dökümünün (`transcript_path`) formatı **doğrulanmadı**. Payload'da
  alan var ama kodda hiçbir yer okumuyor, ve format resmî olarak dokümante
  değil. Faz 10 adım 1 bunu doğrulamakla başlıyor; doğrulanamazsa ADR-0026'nın
  söylediği gibi kayma yüzeyi olarak kalır.

### Açık kalanlar

- Keşif aracı sayımı hangi araçları kapsayacak?
- `work` kayıtlarının oturum başı bütçesi ne, mevcut bütçeden ayrı mı?
- Deneme haftası sürüyor (2026-10-06 başladı, tek kişilik, bu depoda).

## 2026-10-06 — Faz 10 adım 1: oturum dökümü formatı incelendi

### Resmî dokümantasyon ne diyor

Kaynak: <https://code.claude.com/docs/en/hooks> (eski `docs.claude.com/en/docs/claude-code/hooks` adresi buraya 301 veriyor).

- `transcript_path` dokümante: "Path to conversation JSON", ve ortak alanlar
  tablosunda, yani **her olayda** var (SessionEnd, Stop, PreCompact dahil).
- **Dosyanın şeması dokümante değil.** Sayfa girdi tiplerinden, alanlardan,
  satır biçiminden hiç söz etmiyor. Yani formata dair aşağıdaki her şey
  **doğrulanmadı** sayılır; yalnızca bu makinedeki gerçek dosyalardan ölçüldü.
- Sayfa bir de şunu söylüyor: döküm **eşzamansız yazılır** ve hook ateşlendiğinde
  son turu henüz içermeyebilir. Son asistan metni gerekiyorsa Stop'taki
  **`last_assistant_message`** alanı önerilir — bu alan dokümante.

### Gerçek dosyalardan ölçülen (bu proje, sürüm 2.1.286)

Dosya `~/.claude/projects/<kodlanmış-yol>/<oturum>.jsonl`. 8.269 satır,
17,4 MB tek oturum. Satırların tip dağılımı:

```
2198 attachment     2133 assistant     1222 user        406 custom-title
 403 last-prompt     399 agent-name     399 atis-latch   338 mode
 282 queue-operation 226 pr-link        138 system        96 file-history-snapshot
  24 file-history-delta   5 cost-state
```

**Asıl bulgu: dökümün içinde iki ayrı katman var.**

1. **API biçimli olanlar** — `type: user|assistant`, ve `message.content[]`
   içinde `text`, `thinking`, `tool_use`, `tool_result` blokları. Bu şekil
   Claude Code'un icadı değil, Messages API'nin tel biçimi.
   - `tool_use`: `name` + `input` → Edit/Write'ta `file_path`, Bash'te `command`.
   - `tool_result`: `is_error` → ölçülen oturumda 920 `false`, 19 `true`,
     140 alan yok.
2. **Claude Code'un iç kayıtları** — `attachment`, `atis-latch`,
   `custom-title`, `agent-name`, `queue-operation`, `pr-link`,
   `file-history-snapshot`/`-delta`, `cost-state`, ve girdi düzeyindeki
   `toolUseResult`. Bunlar dokümante değil, sürümlenmiş değil, adlarından
   belli ki iç mesele.

Buradan çıkan tasarım kuralı: **çıkarıcı yalnızca 1. katmanı okur.** Komutun
geçip geçmediği `is_error`'dan, düzenlenen dosya `tool_use.input.file_path`'ten
çıkıyor; yani `toolUseResult` gibi dokümante olmayan hiçbir alana ihtiyaç yok.
Kayma yüzeyi bir ajanın iç günlüğünden bir API'nin tel biçimine iniyor.

Her girdi `version` taşıyor (bu dosyada 2.1.286), yani sözleşme testi hangi
sürümden ölçtüğünü dosyanın kendisinden söyleyebilir.

Boyut: 17,4 MB'ın %83'ü `user` + `assistant`. Kuyruktan okuma ve bayt tavanı
tartışma dışı.

### Sıkıştırma dökümün içinde görünüyor

Ölçülen oturumda bir `subtype: compact_boundary` girdisi ve
`compactMetadata: {trigger: "manual", preTokens: 87339}`, ayrıca
`isCompactSummary: true` taşıyan bir girdi var. Yani Faz 10.1 sıkıştırmanın
**olduğunu** hook'suz da görebilir; PreCompact'in tek üstünlüğü atılmadan
önceki an olması.

### Diğer ajanlar: A yarısı bedava taşınmıyor

Toplanmış payload'lara göre döküm yolu veren üç ajan var, üçü farklı biçimde:
Claude Code (`~/.claude/projects/…jsonl`), Cursor
(`~/.cursor/projects/…/agent-transcripts/…jsonl`), Gemini CLI
(`~/.gemini/tmp/…/chats/session-…jsonl`). Copilot CLI hiç vermiyor.

Sonuç: **yol veridir, ayrıştırıcı koddur.** K5 eşlemeye `transcript` alanı ve
bir `transcript_format` adı eklemekle korunur (alan adı değişirse yeniden
derleme gerekmez), ama her biçim için bir ayrıştırıcı yazılır. B yarısı
(ajanın kendi yazması) tüm ajanlarda çalışır, A yarısı ajan ajan kazanılır.
Faz 7'nin seviye tablosuna yeni bir sütun gelecek.

### Adım 3 ve 4 için çıkan iki karar

1. **Çıkarma anı.** Dokümantasyon dökümün son turu eksik olabileceğini
   söylüyor, yani SessionEnd'de okumak yapısal olarak eksik okumaktır. Öneri:
   **bir sonraki SessionStart'ta önceki oturumun dökümünü oku** — o dosya
   artık tamamlanmış, zaman baskısı yok, ve enjeksiyon tam ihtiyaç anında
   oluyor. Bedeli: SessionStart'ın işi büyür, bütçe ve zaman aşımı oraya yüklenir.
2. **`last_assistant_message`.** Stop'ta dokümante bir alan ve içeriği tam
   olarak "ajanın kendi son sözü" — çoğu oturumda ne yapıldığının raporu.
   Dürtmeye hiç gerek olmadan B yarısının bir kısmını verir. Dürtme yerine
   (ya da yanında) bunun aday üretmesi tartışılmalı.

### Açık kalanlar

- Yukarıdaki iki karar.
- Keşif aracı sayımı hangi araçları kapsayacak?
- `work` kayıtlarının oturum başı bütçesi ne, mevcut bütçeden ayrı mı?
- Döküm şeması hiç dokümante olmadığı için sürüm sürüm değişebilir; Faz 9'un
  kayma dedektörüne bu yüzey eklenecek.

### Adım 1'in iki kararı verildi

- **Çıkarma anı: SessionStart, önceki oturumun dökümünden.** Faz 10 adım 3 ve
  ADR-0026 buna göre yazıldı. Beraberinde gelen iş: dosya seçimi, hâlâ koşan
  paralel oturumların dökümüne dokunmamak, ve her dökümü bir kez işlemeyi
  sağlayan işaret (`cache/` altında, türetilmiş).
- **`last_assistant_message` dürtmenin yanında.** Dürtmeye uyulmazsa ajanın
  son sözü yine bir aday veriyor.

### Adım 2: yakalama script'i dökümü de saklıyor

Elle maskeleme yerine `scripts/capture-agent-events.sh` genişletildi; planın
adım 2'si de buna göre `[CLAUDE]` + `[SEN]` olarak bölündü.

- Temizleme altı `sed` ifadesiyle tek yerdeydi, `scrub()` fonksiyonu oldu:
  döküm payload'la **aynı** temizlikten geçiyor, ikinci bir kopya kural yok.
- Döküm yolu yakalanan payload'ın `transcript_path` alanından okunuyor — bir
  ajanın oturumlarını nerede tuttuğuna dair tahminden değil. Windows'un
  kaçışlanmış ters bölü yolları da çözülüyor. Copilot CLI bu alanı hiç
  göndermediği için dosya bırakmıyor, ve bu yokluk ajan hakkında doğru bir
  ifade.
- Döküm eşzamansız yazıldığı için (dokümante) SessionEnd'den sonra beş
  saniyeye kadar bekleniyor.
- Hesap adı kontrolü artık `*.json` değil `$out`'un tamamına bakıyor. Döküm
  prompt'ların ve dosya içeriklerinin tamamını taşıdığı için bir adın hayatta
  kalmasının en olası yeri orası.
- Script'in başlığına bir dürüstlük notu: ajan dökümü geçici dizine değil
  kullanıcının kendi ev dizinine yazıyor, yani bu tek yerde script
  kullanıcının ağacından **okuyor**. Yazmıyor, silmiyor — dolayısıyla
  yakalamanın oturum dosyası ajanın geçmişinde kalıyor.

Test edilenler (model kullanmadan): `bash -n` geçiyor; yol çıkarma
`claude-code` ve `cursor` payload'larında doğru yolu veriyor, `copilot-cli`'de
boş dönüyor, ve kaçışlanmış Windows yolu doğru çözülüyor. shellcheck bu
makinede kurulu değil.

**Script koşulmadı** — giriş yapmış `claude` CLI gerektiriyor ve model
kullanımı yakıyor, yani `[SEN]`.

Bir açık nokta: `drift-payloads.sh` yalnızca `*.json` okuduğu için
`transcript.jsonl`'i görmüyor. Dökümün kayma kontrolü ayrı iş: değerler her
koşuda değişir, karşılaştırılması gereken şey girdi `type`'ı başına alan
şekilleri. Faz 9'a ya da Faz 10 adım 3'e bağlanacak.

## 2026-10-06 — K8 değişti: damıtma var, ama kullanıcının kendi CLI'ıyla

Kullanıcı kuralı değiştirdi: Forgelore ihtiyacı olduğunda arkada yapay zekâ
kullanabilir, yeter ki net etki token tüketimini azaltmak olsun. K8 kilitli bir
karardı, bu yüzden önce `plan.md` ve ADR'ler değişti; kod değişmedi.

### Üç soru, üç cevap (kullanıcı verdi)

- **Mekanizma: yalnızca kurulu ajan CLI'ı.** `claude -p` ve dengi. Forgelore'un
  API anahtarı yok, HTTP model istemcisi yok, ayrı fatura yok. K3 sağlam kalıyor.
- **Tetik: oturum sınırlarında otomatik.** Ama hook beklemiyor: tek seferlik bir
  çocuk süreç bırakıp K7'nin zaman aşımı içinde çıkıyor, çocuk işini bitirip
  ölüyor. Daemon yasağı duruyor — kalıcı süreç, denetim, oturumdan uzun yaşayan
  durum yok.
- **Varsayılan: kapalı.** Forgelore kurduğu için kimsenin dökümü bir sağlayıcıya
  gitmiyor. `config` ile açılıyor, `doctor` açık mı kapalı mı ve hangi ikiliyi
  çağıracağını söylüyor.

Buna iki sınır daha eklendi: damıtma **aday** üretir, kayıt üretmez (`review`
yine arada duruyor), ve gönderilen metin önce maskelemeden geçer; `<private>`
hiç gönderilmez.

### Güncellenenler

- `docs/plan.md`: K8 satırı yeniden yazıldı; §1'e "Damıtma" maddesi; "ne
  yapmaz" listesinin iki maddesi dürüstleştirildi; Faz 10'un başlığı C'yi
  reddetmiyor artık; ölçüm adımına damıtma harcaması eklendi; yeni **adım 10**
  damıtmayı tarif ediyor; iki yeni açık soru.
- `docs/adr/0027-distillation-runs-the-agents-own-cli.md`: yeni. Dört kısıt ve
  bedelleri.
- `docs/adr/0008-no-background-model-calls.md`: "superseded in part by
  ADR-0027" + hangi yarısının durduğunu söyleyen bir not. Metin silinmedi;
  ADR geçmiş kaydıdır.
- `docs/adr/0026-…`: başlığındaki "and never by a model" düştü (artık doğru
  değil), ve C'nin reddi aynı gün geri alındığı için o paragraf yeniden yazıldı.
- `docs/adr/README.md`: 0027 satırı, 0008'e "amended by 0027".

### Bilerek yapılmayan: README ve site

`README.md` "No background model calls", "No network access, no telemetry"
diyor; `site/index.html` "It will not send anything anywhere"; `site/agents.html`
"It makes no network calls"; `site/llms.txt` "no network calls". Bunlar
**bugün yayında olan ikili için doğru** — v0.1.10 gerçekten model çağırmıyor.
Şimdi değiştirmek siteyi bugünün ürünü hakkında yalancı yapardı.

Bu yüzden düzeltme, damıtmayı taşıyan sürümle **aynı** sürümde yapılacak,
öncesinde değil. ADR-0027 bunu sonuç olarak yazıyor ki sürüm hazırlığında
kaçmasın.

### Açık kalanlar

- Damıtma adayının `source` alanı ne olsun (öneri: `distill`), ve bir oturumda
  en fazla kaç damıtma çağrısına izin verilsin?
- Keşif aracı sayımı hangi araçları kapsayacak?
- `work` kayıtlarının oturum başı bütçesi.
- Döküm yakalama script'i hâlâ koşulmadı (`[SEN]`).

### Damıtmanın iki ayrıntısı verildi

- **`source: distill`.** Bir kaydın cümlesini kimin yazdığı kaydın kendisinde
  duruyor. Bedeli: `source` katı doğrulanan kapalı bir enum (`user`, `hook`,
  `import`), yani bu bir şema değişikliği. ADR-0011 bilinmeyen *alanları*
  korur, bilinmeyen *enum değerlerini* korumaz: eski bir ikili damıtılmış bir
  kaydı "problem" olarak bildirip dışarıda bırakır. Güvenli yön, ama görünmez
  değil. `work` tipiyle birlikte `docs/record-format.md`'ye Faz 10 adım 5'te
  girecek.
- **Oturum başına en fazla bir çağrı.** Sayaç oturum kimliğine bağlı ve çocuk
  süreç onu çağrıdan **önce** yazıyor; iki hook aynı anda tetiklenirse ikinci
  çağrı yapılmaz. Sınırsız bırakmak "harcama ölçülüyor" cümlesini anlamsız
  yapardı.

Faz 10 adım 10'un "sorulacaklar" listesi bu ikisi kadar kısaldı; kalan iki soru
keşif aracı sayımı ve `work` bütçesi.

### Döküm yakalaması: filtre, ve ilk filtrenin yanlış kuralı

Yakalama koştu (`2.1.291`): dört payload + 254 KB döküm. Dökümün **%96'sı**
oturumun işi değil, bu makinenin envanteriydi — `deferred_tools_delta` 83 KB,
`prompt_snapshot` 64 KB, `skill_listing` 58 KB, `mcp_instructions_delta` 18 KB.
Hesap adı temizlenmişti, ama hangi MCP sunucularının ve hangi skill'lerin
kurulu olduğu Apache-2.0 bir depoya girecekti. Çıkarıcı bu satırların hiçbirini
okumuyor.

**İlk filtre yanlış kuraldı.** 200 karakterden uzun dizeleri kısaltıyordu; 254
KB yalnızca 87 KB'a indi ve envanter içinden geçti, çünkü 59 skill adı 59 tane
*kısa* dizedir. `skill_listing.names[]` özel `daktilo` skill'i dahil olduğu
gibi duruyordu.

Kural değişti: API biçimli olmayan girdilerde **her yaprak gider**. Dizeler
`"<string>"`, sayılar `0`, listeler ilk elemanına iner; yalnızca okuyanın
girdinin ne olduğunu anlaması için gereken ayırıcılar kalıyor (`type`,
`subtype`, `version`). `user` ve `assistant` girdilerine dokunulmuyor — çıkarıcının
okuduğu ve sözleşme testinin konusu olan katman onlar, ve yakalama oturumunun
tek prompt'u script'in içinde yazılı olduğu için saklanmaları güvenli.

Ölçülen sonuç: 254 KB → **19,8 KB**; kaybolan ya da eklenen alan yolu yok,
`user`/`assistant` girdileri bayt bayt aynı, sekiz girdi tipi de hâlâ temsil
ediliyor, ve `daktilo`/`mcp__`/hesap adı/yol probları sıfır eşleşme veriyor.

Eldeki yakalama yeniden koşulmadan aynı dönüşümden geçirildi (script zaten
yakalamadan sonra bunu yapıyor), yani model harcanmadı.

### Korpus 2.1.291, ve eşleme o sürüme çekildi

Hafta başında `doctor` "verified against 2.1.290, you have 2.1.291" diyordu;
bu kayma kapandı. Dört payload ve filtrelenmiş döküm `2.1.291` altında,
`verified_against` 2.1.291.

`TestTheScratchpadCameAndWent` tablosuna üçüncü satır eklendi: 2.1.289'da
`scratchpad_dir` dört olayda da vardı, 2.1.290 hepsinden düşürdü, **2.1.291
geri getirmedi**. Testin yorumu bunu da söylüyor artık; alanın gerçekten
isteğe bağlı olduğu ve geri dönüş yolunun taşıyıcı olduğu üçüncü kez
doğrulandı.

Korpusa ilk kez bir döküm girdi (19,8 KB). Buradan sonra `drift-payloads.sh`'ın
onu da karşılaştırması gerekir — şu an yalnızca `*.json` okuyor, yani dökümün
şekli değişse kimse görmez. Faz 10 adım 3'ün ya da Faz 9'un işi.

## 2026-10-06 — deneme haftası, 1. günün turu

Günlük akış ilk kez koşturuldu. Protokolün istediği dört satır (promote
edilen, çıkan ipucu, yanlış ipucu, engel olan) `~/Documents/Projects/
forgelore-trial.md`'de tutuluyor — `docs/team-trial.md` günlük logun depo
**dışında** kalmasını istiyor, yoksa diff'in parçası olur.

Günün sayıları: 8 arama, **0 ipucu**, 0 bayt enjekte, hook gecikmesi p50
8 ms / p95 9 ms, iki oturum ve ikisi de `treatment`. Promote edilen hafıza
yok.

### Haftayı yanlış ikili ölçüyormuş

PATH'teki `forgelore` **`v0.1.7-2-g7420af2-dirty`** çıktı: sabah 06:22'de
kirli bir ağaçtan derlenmiş bir geliştirme ikilisi. Yani deneme, yayımladığımız
şeyi değil elde kalmış bir ara derlemeyi ölçüyordu — içinde ADR-0025
matcher'ları, inferred-miss düzeltmesi, hook bütçesi düzeltmesi ve Cursor
eşlemesi yoktu. `doctor`'ın Cursor'ı hiç listelememesinin sebebi de buydu:
eksik olan eşleme değil, ikiliydi.

`./scripts/install.sh` ile v0.1.10 kuruldu, checksum doğrulandı,
`gh attestation verify` sessiz geçti. `doctor` artık beş ajanı da görüyor.

Bunun dersi protokole ait: **gün sıfır adımı "hangi ikili koşuyor" diye
sormuyor.** Hook'ların ateşlendiğini kanıtlıyor ama hangi sürümün ateşlediğini
sormuyor, ve bir hafta boyunca ölçülen şeyin yayımlanan şey olmaması tam da
bu boşluktan geçiyor.

### Sürüklenme: şekil aynı

Paralel oturum 2.1.291 korpusunu zaten yakalamıştı, o yüzden ikinci bir
`claude` yakalaması başlatılmadı; `drift-payloads.sh`'ın karşılaştırma yarısı
eldeki iki korpusa uygulandı. **Dört olayın dördü de birebir aynı**, kaybolan
ya da eklenen alan yok.

`doctor` yine de "verified against 2.1.290, you have 2.1.291" diyor ve bu
doğru: kaynaktaki eşleme 2.1.291'e çekildi, ama kurulu v0.1.10 ikilisi hâlâ
2.1.290'ı gömülü taşıyor. Bir sonraki sürümde kapanır.

### Bekleyen aday düşürüldü

`9568df536005f3f1` — `--- FAIL: TestSuccessIsNotMistakenForFailure`.
Matcher'lar genişletilince **bilerek** yeniden yazılan testti. Parmak izi
testin *adına* anahtarlanıyor: kaydetseydim o test bambaşka bir sebeple
patladığında "geçen sefer şuydu" diyen bir ipucu çıkardı. Bir test adı neyin
bozulduğunu söyler, nedenini değil.

### Maliyet/oturum artık ölçülüyor

Status line `.claude/settings.local.json`'a bağlandı (gitignore'lu, depoya
girmez). Bunu kurarken `usage --help-wiring`'in önerdiği komutun
**çalışmadığı** görüldü — aşağıda.

### İki kusur, ikisi de kullanmaktan çıktı

1. **`usage --help-wiring` çalışmayan bir komut öneriyordu.**
   `tee >(forgelore usage >/dev/null) | …` — process substitution bir
   bash'çilik; `/bin/sh` buna ``syntax error near unexpected token `('``
   diyor ve status line forgelore'a varmadan ölüyor. Yani yardımı okuyup
   yapıştıran biri hiçbir şey ölçmez ve nedenini söyleyen bir şey de görmez.
   Yerine `in=$(cat); printf '%s' "$in" | forgelore usage …` kondu, ve test
   artık yardımın bastığı komutu ayıklayıp `sh -n`'e veriyor: iddia "bu komut
   çalışır" olduğuna göre testin de o olması gerekiyordu.
2. **`review --drop` hiçbir şey yazdırmıyordu**, `--accept` yeni kaydın
   id'sini basarken. Olup olmadığını anlamanın tek yolu `review`'u tekrar
   çalıştırmaktı. Artık ne düştüğünü ve kaç tane kaldığını söylüyor.

Yan etki: yardım metnine kabuk `printf '%s'` girince `go vet`, `Fprintln`
çağrısındaki `%s`'i biçim direktifi sanıyor. `Fprintf(w, "%s\n", help)` ile
geçildi ve nedeni koda yazıldı, yoksa biri "sadeleştirip" geri kırar.

Kayıt: `01M48C2AKQ4A4AKG5ER61M1BN2` (decision, team) — status line komutu
`/bin/sh`'de parse olmalı.

### Açık soru: kabuk sözdizimi hatası parmak izi almıyor

``/bin/sh: -c: line 0: syntax error near unexpected token `('`` için
`recall` "no error recognised" diyor. Ajan işinde en sık patlayan
şeylerden biri bu.
`syntax error near` / `parse error near` gibi dar bir kalıp eklenmeli mi,
yoksa ADR-0025'in çizdiği sınır ("düz cümleyi eşleştirmek her cümleyi
eşleştirmek olur") burada da mı geçerli? **Karar `[SEN]`**, dokunulmadı.

### Küçük ama tekrar edecek

Tanı için elle çalıştırılan `recall` deftere **oturumsuz** bir satır düşürüyor:
harcamaya sayılıyor, oturum karşılaştırmalarından düşüyor. Beklenen davranış,
ama hafta boyunca günün sayısını şişirecek. Status line'ı denerken deftere
giren iki sentetik `usage` satırı da silindi; dosyada başka bir şey yoktu.

### Kabuk sözdizimi hatası artık parmak izi alıyor

Bir önceki bölümde `[SEN]` olarak bırakılan soru karara bağlandı: dar bir
kalıp eklendi. ADR-0025'e ek bölüm olarak yazıldı, yeni bir ADR açılmadı —
aynı karar, aynı gün, aynı yoldan bulundu.

`shellSyntaxError`, metni `syntax error` ya da `parse error`'dan itibaren
alıyor ve yalnızca bu ifadeyi ` near `, `: ` ya da `:` izliyorsa. Önündeki
her şey — kabuğun adı, script, satır numarası — **konum**, ve her yerde
olduğu gibi düşüyor. Kabuğun adını verdiği token kalıyor: bu hataları
birbirinden ayıran tek şey o.

Düzyazıya karşı tek savunma şu: ifadenin önünde ya satır başı ya da iki
nokta + boşluk olmalı. "that was a syntax error near the top of the file"
cümlesinin önünde boşluk var, `TestNoDiagnostic`'te bir vaka olarak tutuluyor.

Korpusa iki aile girdi, yakalanarak: `shell/unexpected-token` ve
`shell/unexpected-eof` (31 → 33 aile). `capture-errors.sh shell` ile
üretiliyor; ağ ya da ek araç istemiyor, yalnızca `/bin/sh`.

Üç şey ölçüldü, üçü de kayda değer:

- **zsh bu matcher'a hiç uğramıyor.** `probe.sh:3: parse error near …`
  yazıyor, satır numarasından önce boşluk yok, yani `fileLineDiag` önce
  yakalıyor ve aynı metne iniyor. İki yol da teste bağlandı.
- **Kelimeleri kabuk belirliyor, dolayısıyla parmak izi kabuk başına.**
  Aynı hata bash'te ve zsh'de iki ayrı hafıza. Tek'e indirmek "bu cümleler
  aynı şeyi söyler" demek olurdu; bu, metin hakkında değil kabuklar
  hakkında bir iddia.
- **Komut da parmak izinin parçası olduğu için ayrıca ayrışıyor:**
  `sh deploy.sh` ile `bash -lc …` aynı mesajda bile farklı iz veriyor.
  Tasarım böyle (`TestDifferentToolsStaySeparate`), ama kabuk hatalarında
  bunun pratik sonucu ilk kez görüldü.

Büyük harfli biçim (`Syntax error: "(" unexpected`) kalıba giriyor ama
**yakalanmadı**: bu makinenin `/bin/sh`'ı bash. Test şekli tutuyor, hangi
kabuğun böyle yazdığına dair bir iddiada bulunmuyor. Korpus bir gün başka
bir makinede üretilirse iki aile farklı metinle döner — bu yakalamanın
işini yapması, gerileme değil.

Ve ürün kendi bulgusunu hatırlıyor artık: `01M48CMK7VV256D812YC89KJB1`
(fix, team, iz `a9007ed6c31f8983`). Başka bir script, başka bir satır,
başka bir bayrakla denendi — `recall` buldu.

## 2026-10-06 — Faz 10 adım 3: çıkarıcı ve `recap` komutu

İlk kod. Yazdıkları: `internal/worklog/` (ayrıştırıcı, dosya seçimi, işaret) ve
`cmd/forgelore/recap.go`. K6 gereği önce CLI; hook kablolaması yok.

### Ne okuyor, ne okumuyor

Yalnızca API biçimli katman: `type: user|assistant` girdileri ve
`message.content[]` içindeki `tool_use` / `tool_result` blokları. Edit ve
Write'ın `file_path`'i, Bash'in `command`'ı, sonucun `is_error`'ı. Dökümün
geri kalanı — `attachment`, `cost-state`, `atis-latch`, `file-history-snapshot`
— hiç açılmıyor, ve bunu doğrulayan ayrı bir test var.

Tek çıkarım `Fixed()`: önce başarısız olup sonra aynı metinle geçen komutlar.
Bir düzeltmenin izi, ne olduğuna dair iddia olmadan.

### Kararlar ve sayılar

- **`recall` değil `recap`**, ve adım 10'un model çağıran komutu `distill`
  kalıyor.
- **Bitmiş sayma eşiği 60 saniye** (`worklog.Settled`, `--settled` ile
  değiştirilebilir). Altında paralel bir oturumun yarısı okunur, çok üstünde
  arka arkaya açılan oturumlarda birincinin işi atlanır.
- **Bayt tavanı 8 MB** (`--max-bytes`). Üstündeki dosya **kuyruktan** okunuyor
  ve `truncated` işaretlenerek söyleniyor, çünkü eksik okunmuş bir dökümde
  "düzenleme yok" bir kanıt değil.
- **Satır tavanı 4 MB**: sistem prompt'unu taşıyan bir satır oturum hakkında
  olgu değil, ve bir satırın uzunluğu bu işin ne kadar bellek yediğine karar
  vermesin. Atlanan satır `unreadable` olarak sayılıyor.
- Dosya seçimi, verilen dökümün **üst dizinindeki** kardeş `.jsonl`'ler. Yol
  kodlaması bilinmiyor ve bilinmesi gerekmiyor: yolu ajan veriyor.
- **İşaret** (`cache/worklog.json`) yolları hash'lemeden, düz tutuyor; burada
  yol bir dosya adı kurmuyor, dolayısıyla `session.go`'daki hash'leme gerekçesi
  geçerli değil. 30 günden eski işaretler kaydetmede budanıyor.

### Yazmıyor

`recap` varsayılan olarak hiçbir şey yazmıyor; bunu `.forgelore`'un dosya
listesini önce ve sonra karşılaştıran bir test tutuyor. Tek yazan yol
`--mark`, ve o da yalnızca "bu döküm okundu" diyor.

### Gerçek dökümlerle denendi

- 346 KB, 2.1.289: dört komut, hepsi "passed".
- 19,5 MB, 2.1.286: varsayılan tavanla kuyruktan okundu, **43 ms**, 14 dosya.
  Tavanı 20 MB'a çıkarınca 24 dosya ve 1068 komut, okunamayan satır sıfır.
  Yani tavan gerçekten erken düzenlemeleri kaybediyor — `truncated` tam bu
  yüzden var.

### Bildiği ve bilmediği: boruların kör noktası

346 KB'lık dökümdeki dört komutun biri `go build ./... | tail -20`'ydi ve
`recap` onu "passed" diye okudu. `is_error` aracın sonucunu yansıtıyor, borunun
çıkış kodu da `tail`'in. Bu zaten bilinen bir şey (kayıt
`01M47KN8KW33QGPP4R25D8MZDA`: zincir ve boru bir başarısızlığı saklıyordu), ama
artık iş hafızasının da aynı kör noktası var: **borulanmış bir derleme
başarısızlığı olgu olarak görünmüyor.** `Fixed()` de bu yüzden borulanmış bir
döngüyü fark etmez.

### Açık kalanlar

- Adım 4 (aday üretimi, `last_assistant_message`) ve adım 6'nın (prompt anında
  çağırma) iki açık sorusu: keşif aracı sayımı hangi araçları kapsar, `work`
  bütçesi ne olur.
- Dökümün kayma kontrolü hâlâ yok (`drift-payloads.sh` yalnızca `*.json`).

## 2026-10-06 — Faz 10 adım 4: aday üretimi, ve iki yanlış okumanın düzeltilmesi

Adım 4 planlandığı gibi uygulanamadı; iki şey doğrulamadan çıktı ve ikisi de
`plan.md` ile ADR-0026'ya işlendi.

### Bir: SessionEnd ajana konuşamıyor

[Hooks dokümantasyonu](https://code.claude.com/docs/en/hooks) SessionEnd için
"No decision control" diyor ve `additionalContext` eklenemediğini söylüyor; tek
kanalı `systemMessage`, o da kişiye gidiyor. Yani **oturum sonunda dürtme
mümkün değil** ve fikir düştü.

Dahası bu mevcut bir hatayı ortaya çıkardı: `onSessionEnded`'ın "şu kadar aday
bekliyor" satırı `hookSpecificOutput.additionalContext`'e yazılıyordu, yani
**hiç kimseye ulaşmıyordu**. Eşleme biçimine `notice_path` eklendi
(claude-code'da `systemMessage`), olay da `"reply": "notice"` diyor — hangi
kanalda cevap verileceği ajan bilgisi, dolayısıyla kodda değil veride (K5).
Testi de düzeltildi: artık hem bildirimin göründüğünü hem de modele hiçbir şey
söylenmediğini kontrol ediyor.

### İki: `last_assistant_message` payload'da yok

Doküman bu alanı SessionEnd ve Stop için tanımlıyor. Yakalanan 2.1.291
SessionEnd payload'ında **yok**: `reason` var (doküman `exit_reason` diyor) ve
mesaja benzer hiçbir şey yok. Yakalama `claude -p` ile, yani etkileşimli bir
oturumda farklı olabilir.

Dökümün kendisi aynı şeyi taşıyor, ve o gerçek bir dosyada doğrulandı: son
asistan girdisinin son `text` bloğu. `worklog.Session.Closing` bu. Böylece B
ayrı bir kanal olmaktan çıkıp ikinci bir olgu türü oldu — ajan ne yaptı, ve
ajan onun hakkında ne dedi — ikisi aynı dosyadan, tek kod yolundan.

### Yazılanlar

- `internal/worklog`: `Closing`.
- `internal/candidate`: `Kind` (`fix`/`work`; boş olan `fix`, çünkü daha önceki
  her aday oydu), `Key()` (parmak izi varsa o, yoksa oturum kimliği), ve
  `Upsert` — bir oturumun iki parçası tek kuyruk girdisine katlanıyor, aynı
  metin iki kez eklenmiyor.
- `internal/agent`: `Response.NoticePath`, `Match.Reply`, `Event.Reply`,
  `Mapping.Notice`. Yalnızca claude-code eşlemesi güncellendi; diğer ajanların
  bildirim kanalı doğrulanmadı, o yüzden onlara dokunulmadı.
- `cmd/forgelore/recap.go`: `--propose`. Gövde önce ajanın sözü, sonra olgular;
  başlık yok (enjekte edilecek satırı kişi yazar) ve yazmadan önce maskeleme.
- `review`: iki tür adayı birlikte listeliyor, anahtarla alıyor. Kabul edilen
  iş adayı şimdilik `note` olarak kaydediliyor — `work` tipi adım 5'te geliyor
  ve o güne kadar `work` yazan bir kayıt kendi ikilisinin doğrulamasından
  geçmezdi.

### Denendi

Gerçek bir dökümle baştan sona: `recap --propose` oturum kimliğiyle bir aday
yazdı, `review` onu listeledi, `--accept --title` bir `note` kaydı üretti,
gövdesinde ajanın son sözü ve dokunulan dosyalar vardı, parmak izi yoktu.
Sırların maskelendiği ayrı bir testle tutuluyor.

### Açık

- Dokümante olup payload'da görünmeyen `last_assistant_message` eşlemeye
  **yedek yol olarak** eklenecek mi? Döküm zaten yetiyor; eklenirse
  "doğrulanmadı" diye işaretlenmeli. Ya da etkileşimli bir oturumun SessionEnd
  payload'ı yakalanıp mesele kapatılabilir (`[SEN]`, ve yakalama script'i şu an
  yalnızca `-p` koşuyor).
- Keşif aracı sayımı (adım 8) ve `work` bütçesi (adım 6) hâlâ açık.

## 2026-10-11 — Faz 10 adım 5: `work` tipi ve ikinci bütçe

- `record`: `TypeWork`, `SourceDistill`, doğrulama (`work` parmak izi istemiyor),
  ve `InWorkIndex()`. `InSessionIndex()` dokunulmadı: `work` oraya girmiyor,
  kendi yarısına giriyor.
- **İki bütçe.** `inject.budget_tokens` 500 (komut + karar), yeni
  `inject.work_budget_tokens` **200** (iş hafızası). Ayrı olmasının gerekçesi
  ADR-0016'ya yazıldı: karar birisi bir şeye karar verdiğinde yazılır, iş ise
  her oturumda; tek bütçe olsa yoğun bir iki hafta bütün kararları sessizce
  dizinden atardı. 200 token dört-altı başlık, yani son birkaç oturum — "ne
  yapıyordum" sorusunun gerçekten geriye gittiği mesafe.
- Oturum başı dizin artık iki parçalı; iş yarısı `What recent sessions learned:`
  başlığı altında, en yeniler önce.
- `review --accept` iş adayını artık `note` değil **`work`** kaydediyor; adım
  4'ün geçici çözümü kalktı.
- `docs/record-format.md`: `type` ve `source` enum'ları, davranış tablosunda
  `work` satırı ve ne olduğu.

Testler: `work` + `distill` doğrulaması, süperseded `work`'ün enjekte
edilmemesi, ve kırk iş kaydının tek bir kararı dizinden atmadığı (kabul
kriterinin kendisi bir test). Elle de bakıldı: iki yarım da doğru görünüyor.

**Açık kalanlar:** keşif aracı sayımı (adım 8), `recap`'in hook'a bağlanması,
adım 6/7/10, Faz 10.1. Deneme haftasının son günü 13 Ekim.

## 2026-10-12 — A1: hasat kendiliğinden çalışıyor

Eksik halka kapandı: SessionStart hook'u önceki oturumun dökümünü okuyup adayı
kendiliğinden kuyruğa yazıyor. Kullanıcı kararı: kendiliğinden yazsın, çünkü
her oturum elle komut istemek bu işin tamamını pratikte durdurur — ve aday
zaten hafıza değil, `review` arada duruyor.

- Eşlemeye iki alan: `transcript` (yol) ve `transcript_format`. **Yol veri,
  ayrıştırıcı kod.** Claude Code, Cursor ve Gemini CLI üçü de bir döküm yolu
  gönderiyor ve üçü de aynı dosyayı yazmıyor; formatı tanınmayan ajan boş
  bırakılıyor ve hiç dokunulmuyor. Şu an tek tanınan format
  `claude-code-jsonl`.
- `work.harvest` ayarı (varsayılan açık) kapatmaya yarıyor.
- Hasat oturum başına **tek döküm** okuyor. On dökümlük birikme bir hook'un
  zaman aşımında on ayrıştırma olmasın; kalanlar sıradaki oturumda duruyor.
- Okunamayan döküm de işaretleniyor: bir sonraki oturumda daha iyi okunmayacak,
  ve her seferinde yeniden denemek zaman aşımını ona harcar.

**K7 testi:** olmayan dizin, JSON olmayan döküm, hiç döküm olmaması — üçünde de
hook sessiz kalıyor ve oturum başı dizini yine teslim ediyor. Ayrıca hâlâ
yazılan bir dökümün (iki saniye önce) hasat edilmediği ve aynı dökümün iki kez
hasat edilmediği testleri var.

**Gecikme ölçüldü:** 19,5 MB'lık önceki dökümle ilk çağrı **20 ms**, sonraki
çağrılar 0 ms (işaretli). Zaman aşımı 500 ms.

Sözleşme testine bir satır daha: 2.1.291'in gerçek SessionStart payload'ı
`transcript_path` taşıyor — dokümandan değil, payload'dan doğrulandı.

### A2 (adım 6): prompt anında çağırma, varsayılan kapalı

**Beşinci kanonik olay.** ADR-0020 dört olayda ısrar ediyordu; prompt anı o
dördünden hiçbiri değil. Gerekçe ve bedeli **ADR-0028**'de, ADR-0020 "amended
by" diye işaretlendi. Testi geçti: bu da Forgelore'un cevapladığı bir soru
("birisi bir şeyi adıyla andı mı"), bir ajanın yaşam döngüsünün kopyası değil.

- `internal/inject` (plandan beri boş duran dizin) artık `Terms()` taşıyor:
  yollar ve tanımlayıcılar (`snake_case`, `kebab-case`, iki yönlü camelCase),
  prose hiç değil. Prompt'un tamamını FTS5'e sormak her şey için bir şey
  döndürür, yani tur başına maliyetle hiçbir işe yaramaz. En fazla sekiz terim.
- **Pasted içerik kesiliyor.** Dokümantasyon `<pasted_content>` sınırları
  arasında geldiğini söylüyor; orada yazan şey kişinin söylediği şey değil.
- Verilen şey `work` ve `decision` **başlıkları**, kendi bütçesiyle
  (`inject.prompt_budget_tokens`, 150), oturumda kayıt başına bir kez
  (`State.Shown`). `fix` dışarıda: o henüz olmamış bir hatayı cevaplıyor ve
  hata yolu zaten taşıyor.
- Deftere kendi olayı girdi: `prompt`. Bu tek harcama bir başarısızlığı
  cevaplamıyor, ve ikisini karıştıran bir rapor hangi yarının kendini
  ödediğini söyleyemez. Kontrol grubunda hiçbir şey enjekte edilmiyor ama satır
  yine düşüyor.
- **`prompt` alanı yalnızca dokümandan doğrulandı.** Yakalama script'i artık
  `UserPromptSubmit`'i de istiyor; o koşulana kadar sözleşme testinin
  `withoutSamples` listesinde gerekçesiyle duruyor — yani test "doğrulanmış"
  gibi davranmıyor.
- `UserPromptSubmit` bir kişinin yazmasından daha sık ateşliyor: zamanlanmış
  iş, arka plan alt-ajanı, başka oturumdan mesaj. Varsayılanın kapalı olmasının
  bir sebebi de bu.

Prompt hiçbir yere yazılmıyor: deftere kimlik ve bayt sayısı, oturum durumuna
kayıt kimliği giriyor, metin hiçbirine girmiyor.

### A3 (adım 7): maskeleme döküm için sertleştirildi

Mevcut desen kümesi build log'u için yazılmıştı. Dökümün getirdiği iki şekil
eksikti, ikisi de bir oturumun çoğunun kabuk komutu olmasından geliyor:

- **`flag-secret`** — kimlik bilgisi atama değil bayrak olarak yazılıyor:
  `--token s3cr3t`, `--api-key=abcd1234`. Yalnızca uzun bayraklar. `-p` bir
  araçta parola, sonrakinde port, ve port numarasını maskelemek insana işareti
  görmezden gelmeyi öğretir — bunun testi de var.
- **`basic-auth-header`** — `Authorization: Basic <base64>`. `Bearer` zaten
  kapsanıyordu.

`<private>` ve bütün desenlerin **hasat yolunda** çalıştığı ayrı bir testle
tutuluyor: aday kuyruğu diskten okunuyor, `review` çıktısından değil, yani
görüntülemenin hiçbir ayrıntısı neyin yazıldığını saklayamıyor. Testteki döküm
hem başarısız olup sonra geçen bir komutta (yani düzeltme izi üzerinden gövdeye
giren) hem de ajanın son sözünde sır taşıyor.

**Kapsanmayan, ve kapanamayan:** kişinin prompt'una düz cümle içinde yazdığı
bir sır. Desen yok, atama yok, bayrak yok. `<private>` bunun için var, ama
kullanılması gerekiyor. Dürüstlük sınırı ADR-0013'ün zaten söylediği yerde:
bu bir katman, garanti değil, ve ekip kayıtları commit'ten önce ikinci kez
taranıyor.

Bir not: `recap` ekrana bastığı metni maskelemiyor — o kişinin kendi oturumu,
kendi terminali. Maskeleme yazma anında, ve hangi yoldan yazılırsa orada
çalışıyor.

### A4 (adım 8): ölçüm — keşif sayımı

Kullanıcı kararı: araç adları **ve** kabuk keşif komutları birlikte sayılıyor.
(Cevap iki okumaya açıktı; yalnızca araç adları isteniyorsa tek satır.)

- `worklog` artık `Calls`, `Discovery` ve `CallsBeforeFirstEdit` sayıyor.
  Keşif = `Read`/`Grep`/`Glob`/`NotebookRead`, **artı** kabukta `cat`, `head`,
  `sed -n`, `grep`, `rg`, `find`, `ls`, `git log/show/diff/blame/grep` gibi
  komutlar. Zincirde **yalnızca ilk komut** karar veriyor: `grep … && go build`
  bakmak, `go test … | grep FAIL` değil.
- Bedeli yazıldı: bu bir komut satırında kalıp eşleştirmesi, ve `grep -c`'yi
  bir testin içinde de sayıyor. Proxy, ve rapor bunu söylüyor.
- Deftere `session` olayı: biten bir oturumun şekli (çağrı ve keşif sayısı),
  hasat anında yazılıyor. **Kol, ölçülen oturumun kendi kimliğinden**
  hesaplanıyor — hasadı yapan oturumun kolundan değil; atama deterministik
  olduğu için doğru kol o.
- `report`'a yeni karşılaştırma: "Discovery tool calls per session". Hasat
  edilmemiş oturum veri noktası değil (hiç bakmamış oturumla aynı şey değil),
  ve bunu bir test tutuyor.

**Test gerçek bir hata yakaladı:** `file_path` taşıyan her çağrı "düzenlenen
dosya" sayılıyordu, oysa `Read` de taşıyor. Adım 3'ten kalma. Yani bir
oturumun yaptığı iş şişiyor ve bakmakla geçen kısmı gizleniyordu — iki yönden
yanlış. Düzenleme artık **araç adıyla** belirleniyor
(`Edit`/`Write`/`MultiEdit`/`NotebookEdit`).

Gerçek bir oturumla (19,5 MB, 2.1.286): **1227 çağrı, 276'sı keşif (%22), ilk
düzenlemeye kadar 532 çağrı**, 24 dosya. "Tekrarlanan keşif en çok token yakan
şey" iddiasının ilk gerçek sayısı bu.

### A5 (adım 10): damıtma

Kullanıcı kararı: damıtma **başlık** öneriyor, gövdeyi yeniden yazmıyor. Aday
gövdeyi zaten taşıyor; eksik olan tek şey enjekte edilecek satır, ve `review`
onu kişiden istiyor. Gövdeyi yazdırmak daha büyük çağrı, daha uzun cevap, ve
modelin uydurduğu şeyi kanıtın yerine koymak olurdu.

- Eşlemeye `distill` bölümü: komut, argümanlar (`{{instruction}}` yer tutucusu),
  malzemenin nereye gittiği (`stdin`), zaman aşımı. **Doğrulandı:**
  `claude -p "query"` ve `cat file | claude -p "query"` CLI reference'ta
  (`--output-format` print modunda `text`/`json`/`stream-json`).
- `forgelore distill --key <anahtar>`; `--dry-run` hiçbir şey koşmadan ne
  gönderileceğini basıyor. `distill.enabled` varsayılan kapalı, `--dry-run`
  kapalıyken de çalışıyor çünkü hiçbir şey koşmuyor.
- **Hook beklemiyor:** `startDistill` kendini `distill` komutuyla çocuk süreç
  olarak başlatıp `Release()` ediyor. Akışlar **bilerek kopuk** — ajanın
  borularını devralmak onları açık tutar ve EOF bekleyen bir ajan askıda
  kalırdı; yani bu özellik tam olarak yardım etmesi gereken şeyi bozabilirdi.
- **Oturumda bir çağrı için sayaç yok, gerekmiyor:** damıtma boş başlığı
  dolduruyor ve başlığı olanı atlıyor, yani ikinci çağrının yapacak işi yok.
  Sayaç, doğru tutulması gereken ikinci bir şey olurdu.
- Modelin cevabı biçim olarak güvenilmiyor: ilk satır alınır, tırnaklar ve
  sondaki nokta atılır, `SKIP` ya da 120 karakterden uzun cevap başlık değil,
  ve yazmadan önce yine maskeleme geçer.
- `source: distill` adaydan kayda taşınıyor — ama yalnızca kaydedilen satır
  modelin yazdığıysa. Kendi `--title`'ını yazan kişi o satırın yazarıdır.
- Defterde `distill` olayı, ve `report` çağrı sayısıyla gönderilen token
  tahminini basıyor. **Fiyatlayamıyor,** ve bunu açıkça yazıyor: çağrı kendi
  oturumunda koşuyor, dolayısıyla ajanın dolar rakamlarını veren kullanım
  raporu onu ölçülen oturuma hiç yazmıyor.

Testler model, hesap ve ağ olmadan: stub bir ajan CLI'ı (stdin'de malzeme
gelmezse hata veren bir kabuk betiği) ve ona bakan bir eşleme dosyası. Gerçek
`claude -p` ile **koşmadım** — kullanıcının kullanımını harcar, o `[SEN]`:

    forgelore distill --key <anahtar>

### B grubu: kayma kontrolü, `doctor`, ve bir açık soru kapatılmadı

**B1 — döküm kayma kontrolü.** `drift-payloads.sh` artık `transcript.jsonl`'i de
karşılaştırıyor: girdi `type`'ı başına alan yolları. Değerler her koşuda değişir
(uuid, zaman, oturumun kendi içeriği), yani karşılaştırılan şey payload'larla
aynı şey — hangi alanların var olduğu.

Üç durum ayrı ayrı konuşuyor: korpusta döküm yok ama şimdi var (`+`, bilgi),
korpusta var ama yakalama üretmedi (`!`, kayma), ve bir girdi tipi bu
yakalamada yok (`?`, kayma değil — ajanın bazen yazdığı bir tip, provoke
edilmemiş olabilir).

Doğrulandı: aynı korpusa karşı sessiz; `attachment` girdisinden bir alanı
silip bir alan ekleyince `rendered[].content is gone` ve `newField is new`
diyor, çıkış kodu 1.

**B2 — `last_assistant_message` eşlemeye eklenmedi.** Kullanıcı kararı: döküm
zaten yetiyor, ve yakalama script'i artık `UserPromptSubmit`'i de istediği için
bir sonraki `[SEN]` koşusu meseleyi kapatacak. Doğrulanmamış bir alanı eşlemeye
koymak, kapanacak bir soruya kalıcı bir cevap yazmak olurdu.

**B3 — `doctor`'a "work memory" bloğu.** Ayarlar listesi yeni anahtarları
zaten gösteriyordu (`cfg.Effective()`); eksik olan, ayarlardan görünmeyen şey:
kuyrukta kaç aday var ve kaçının başlığı var, hasat kaç döküm okudu ve en son
ne zaman, ve **damıtma açıkken çağıracağı CLI gerçekten kurulu mu.**

Son madde bu bloğun asıl sebebi: `distill.enabled: true` ama `claude` PATH'te
değilse, açık görünen ve hiçbir şey yapmayan bir ayar olur — ve fail-open bir
tasarımın (K7) bunu söylemek için başka yolu yok.

### C grubu: şema kararı, ve yayın için hazırlık

**C10 — şema `1`'de kaldı.** Kullanıcı kararı. `docs/versioning.md`'ye yeni bir
başlık: kapalı bir enum'a değer eklemek şema değişikliği değil. Eski ikili
kaydı reddediyor ve `doctor`'da bildiriyor; yanlış okumuyor ve dosyaya
dokunmuyor, yani çözüm o ikiliyi güncellemek, ve o arada kaybedilen şey bir
kayıt, depo değil. `schema: 2` demek, güvenli bozulan iki değeri duyurmak için
bütün kayıtları her `0.1.x` ikilisine okunamaz yapmaktı.

`docs/compatibility.md`'ye "Work memory" sütunu: Claude Code 2.1.291 ile
doğrulanmış, Cursor ve Gemini CLI yol gönderiyor ama biçimlerini okumuyoruz,
Copilot CLI hiç göndermiyor. Okunmayan bir biçimi tahmin etmek, aday kuyruğuna
kendinden emin saçmalık koymak olurdu. Tabloda Claude Code satırı 2.1.290'dan
2.1.291'e çekildi.

**C11 — "no network calls" iddiası düzeltildi.** Altı yerde: `README.md`,
`site/index.html`, `site/agents.html`, `site/llms.txt`, ve Türkçe karşılıkları.
Yeni ifade iki şeyi ayırıyor — telemetri **hiç** yok, ve Forgelore'un kendi ağ
çağrısı yok; bir modele ulaşan tek şey damıtma, o da varsayılan kapalı ve
kullanıcının zaten kurduğu CLI'ı çağırıyor. README'nin "What it does" listesine
iş hafızası maddesi de eklendi.

**Dikkat:** `site/` main'e push edilince yayına giriyor
(`.github/workflows/pages.yml`). Bu commit yayımlanmamış bir ikiliyi anlatıyor,
yani **push, sürümle aynı anda olmalı.**

**C12 — sürüm notu taslağı** scratchpad'te: `v0.2.0-release-note.md`.
`docs/versioning.md`'nin dört şartını karşılıyor (bayrak/çıktı değişiklikleri,
şema, eşleme biçimi, doğrulanan ajan sürümleri) ve sonunda üç dürüst sınır var.
Sürüm `v0.2.0`: son etiket `v0.1.11`, ve bu sürüm yeni komutlar, yeni config
anahtarları ve beşinci bir kanonik olay getiriyor.

Yayımlama `[SEN]`.

## 2026-10-12 — deneme haftası kapandı: ölçülen şey hafta değil, kurulum

Protokolün üç komutu koşuldu (`report --days 7`, `dedupe`, `doctor`).

### Rakamlar

```
errors looked up    17        hints injected   1
nothing known       16        bytes injected   99  (≈25 token)
hook latency        p50 8 ms, p95 9 ms, worst 9 ms over 14 call(s)
sessions            treatment 2, control 0
```

`dedupe`: hiçbir parmak izinin birden fazla kaydı yok. `stats`: 11 kayıt
(5 `fix`, 6 `decision`), hepsi ekip kapsamında, yerel kapsam boş, bekleyen aday
yok. Hafta boyunca **iki** kayıt eklendi (`01M48CMK…`, `01M48C2A…`).

### Haftanın asıl bulgusu: hafta koşmadı

Defter yalnızca **iki günde** satır taşıyor: 6 Ekim (14 satır) ve 12 Ekim
(3 satır). Aradaki beş gün boş. Sebebi araç değil, iş: o günlerde yazılan şey
belge ve plandı, derleyici hatası üreten bir çalışma değildi. "Olağan çalış,
hata aramaya çıkma" talimatı, hata üretmeyen bir haftada hiçbir şey ölçmüyor.

Bundan çıkan üç şey, ve üçü de `docs/team-trial.md`'ye işlendi:

1. **A/B bu ölçekte işe yaramaz.** `control_percent: 20` ve iki oturumla
   beklenen kontrol oturumu sayısı 0,4 — nitekim sıfır çıktı, ve rapor doğru
   davranıp "anlamlı değil" dedi. Bir haftalık tek kişilik denemede A/B'yi
   açmak, hiçbir şey kazandırmadan bazı oturumlardan ipucunu esirgemek demek.
2. **Kullanım kablolaması gün sıfırın parçası olmalı.** Rapor "no usage was
   reported" dedi, yani maliyet tarafı hiç oluşmadı. Doğru davranış (ölçmediği
   tasarrufu iddia etmiyor) ama hafta sonunda görülecek bir şey bırakmıyor.
3. **Günlük not tutulmadı.** Protokol istiyordu; 2.–6. günler boş. Bu dosyadaki
   kayıtlar oturumların kendi işini anlatıyor, denemeyi değil.

### Tek enjeksiyon doğruydu, ama bağımsız değil

`a9007ed6c31f8983` parmak izi, kendisinden **22 saniye önce** yazılmış
`01M48CMK…` kaydıyla eşleşti (kayıt 10:37:35, enjeksiyon 10:37:57). İçerik
doğru: kabuğun ayrıştıramadığı `(`, yani süreç ikamesi. Kanıtladığı şey parmak
izinin çağrılar arasında tutması; kanıtlamadığı şey oturumlar arası değer —
hafıza aynı kişinin aynı işinde, yarım dakika önce yazılmıştı.

### Protokolün sınadığı şeylerin çoğu sınanmadı

Birleşme çatışması, başkasının kaydının işe yaraması, `promote` akışının
paylaşılması — ikinci kişi olmadığı için hiçbiri. Bu hafta başında da
yazılmıştı; şimdi sonuç olarak duruyor.

**Başarısızlık ölçütlerinden hiçbiri gerçekleşmedi:** `.forgelore/`'da çatışma
yok, commit'e sır girmedi, yanlış ipucu yok. "Kimse bir şey terfi ettirmedi"
maddesi de gerçekleşmedi — iki kayıt eklendi — ama akışın kolay olduğunu
söylemek için iki örnek az.

### Bir de sürüm kayması

`doctor`: **"verified against 2.1.291, you have 2.1.293"**. Hafta 2.1.291 ile
başladı, iki yama sürümü ilerledi. Yakalama koşulduğunda hem bu kapanır hem de
`UserPromptSubmit`'in `prompt` alanı doğrulanır.

### Yakalama denendi, oturum giriş yapamadı — ve script bunu fark etmiyordu

`./scripts/capture-agent-events.sh claude-code` koştu ve şunu yazdı:
`Failed to authenticate: OAuth session expired and could not be refreshed`.
Sonuç: üç payload (SessionStart, UserPromptSubmit, SessionEnd), iki araç olayı
**yok**, çünkü oturum hiç modele ulaşmadı. Ama script yine de korpusu yazdı,
`2.1.291`'in yerine geçmeden yeni bir dizin açtı ve sonunda "scrubbed" dedi —
yani başarılı bir yakalama gibi göründü.

Bu deponun daha önce bir kez yanlış sonuç çıkardığı durum tam bu
(`TestTheScratchpadCameAndWent`'in yorumu: "that run never reached a model").

**Düzeltme script'te:** profil artık "yalnızca modele ulaşan bir oturumun
üretebileceği" olayları sayıyor (`needs_model`), ve biri eksikse **hiçbir şey
yazmadan** çıkıyor, sebebi ve çözümü söyleyerek (CLI masaüstü uygulamasından
ayrı giriş yapıyor: `claude`, sonra `/login`). Mesaj ayrıca "elindeki korpus
hâlâ eskisi" diyor, çünkü script `rm -rf` ile başlıyor ve bu cümle o korkuyu
cevaplıyor.

Sözleşme testi zaten yakaladı: `claude-code maps PostToolUse but has no
captured payload for it`. Yani test doğru davrandı, script yanlış.

**Bir şey de kazandık:** `UserPromptSubmit` payload'ı **gerçekten `prompt`
alanını taşıyor** (gözlenen değer, script'in gönderdiği prompt'un ta kendisi).
Prompt modele ulaşmadan önce gönderildiği için bu payload, giriş başarısız
olsa bile gerçek. Yani ADR-0028'in dokümandan aldığı alan adı artık gözlenmiş
— ama o yakalama korpusa girmediği için sözleşme testindeki satır duruyor,
gerekçesi "field seen in a real payload; corpus still has none" olarak
güncellendi.

Başarısız yakalama **silinmedi**, scratchpad'e alındı
(`failed-capture/2.1.293/`), çünkü içindeki `UserPromptSubmit` payload'ı yine
bir kanıt.

`doctor` hâlâ "verified against 2.1.291, you have 2.1.293" diyor. Giriş
yapıldıktan sonra tek koşu üç şeyi birden kapatıyor: sürüm kayması, korpusun
`prompt` satırı, ve `last_assistant_message` sorusu.

### Yakalama koştu: 2.1.296, ve iki soru kapandı

Giriş yapıldıktan sonra beş payload ve 20 KB'lık bir döküm geldi. Sürüm bu
arada 2.1.293'ten **2.1.296**'ya ilerlemişti.

**`UserPromptSubmit` artık korpusta** ve `prompt` alanını taşıyor; sözleşme
testindeki `withoutSamples` satırı kaldırıldı, yani ADR-0028'in dokümandan
aldığı alan adı artık gerçek bir payload'a karşı tutuluyor.

**`last_assistant_message` kapandı — yokluğuyla.** Modele ulaşan, araç
çalıştıran gerçek bir oturumda da yok; payload `reason` taşıyor (doküman
`exit_reason` diyor). Etkileşimli bir oturumda var mı bilinmiyor ve CLI'ı
etkileşimsiz süren bir script bunu yakalayamaz. ADR-0026 bunu "açık soru"
olmaktan çıkarıp "gözlenebilir olan bu alanı taşımıyor" diye yazdı. Dökümden
okuma kararı yerinde.

`scratchpad_dir` dördüncü sürümde de yok — testin tablosunda `2.1.296` satırı.
`verified_against` 2.1.296, `doctor` artık "verified against this version"
diyor.

### Kayma kontrolü ilk sınavında gürültü verdi, daraltıldı

2.1.291 ile 2.1.296 dökümlerini karşılaştırınca onlarca satır "kayma" çıktı —
ama hiçbiri kayma değildi:

- `wireToolInputs`, anahtarları **araç çağrısı kimlikleri** olan bir harita.
  Her koşuda yeni anahtarlar, yani kalıcı yanlış alarm.
- `attachment.entries[].input_schema.properties.*`, makinede **yüklü araçların**
  JSON şeması. Ortama göre değişiyor.

İkisi de ayrıştırıcının hiç okumadığı katman. Kontrol artık yalnızca
`user`/`assistant` girdilerini ve `message.` altındaki yolları (artı
`worklog`'un okuduğu üst düzey alanları) karşılaştırıyor. Yani sorduğu soru
tek: **ayrıştırıcının okuduğu şeyin şekli değişti mi?**

Daraltıldıktan sonraki sonuç: `assistant` 44 alan, `user` 12 alan,
**ikisi de değişmemiş**. Tek rapor "UserPromptSubmit: new event, not in the
corpus" — doğru ve bilgilendirici.

Okunamayan bir kontrol, koşulmayan bir kontroldür; ilk gerçek sınav bunu
gösterdi.

### D13: Cursor'ın dökümü okunuyor, ve üç şey ters çıktı

Yakalama koştu (6 payload + 4 KB döküm) ve üç sorun birden açtı. Üçü de
"gerçek dosyaya bakmadan yazmayın" kuralının karşılığı.

**1. Kendi kırpmamız Cursor'ın dökümünü boşalttı.** Kırpma "API biçimli"
katmanı `type: user|assistant` ile tanıyordu; Cursor `role` kullanıyor, yani
hiçbir girdi eşleşmedi ve hepsinin içeriği `<string>` oldu. Korpusa giren dosya
ayrıştırıcı yazmaya yaramazdı. Kırpma artık `type` **veya** `role` bakıyor, ve
korpus ham dosyadan yeniden üretildi (ham döküm ev dizininde duruyor, script
silmiyor).

**2. Cursor aynı sürüm dizesiyle farklı payload gönderiyor.** 6 Ekim
yakalamasında araç olaylarında `cwd` vardı; 12 Ekim yakalamasında `cwd: ""` ve
yol yalnızca `workspace_roots` listesinde. Sürüm dizesi `2026.10.01`, yani
hiçbir şey olmamış gibi görünüyor. Sözleşme testi yakaladı.

Eşleme artık `["cwd", "workspace_roots.0"]` okuyor. Bunun için kodda tek
değişiklik gerekti: bir eşleme yolu artık liste elemanını indeksle
adresleyebiliyor. `Event.Cwd` bilgilendirici ve hiçbir yer onu okumuyor, yani
"testi gevşet, kanarya sussun" seçeneği vardı — bu projenin yapmamak için var
olduğu takas. Test gerçek bir değişikliği yakaladı; cevap alanı çözmeye devam
etmek, kontrolü kesmek değil.

**3. Sözleşme testi yeni bir olayı eski korpuslarda arıyordu.**
`UserPromptSubmit` yalnızca 2.1.296'da var; test her sürüm dizininde
arıyordu, yani bir eşlemeye olay eklemek eski korpusları siler gibi bir baskı
yaratıyordu. Soru artık ajanın **bütün korpusuna** soruluyor.

### Cursor'da iş hafızası ne veriyor, ne vermiyor

Döküm aynı Messages API blok şekli, o yüzden tek ayrıştırıcı ikisini de
okuyor. Ama Cursor'ın dosyasında **hiç `tool_result` yok**: komutun geçip
geçmediği orada değil. Yani Cursor'da aday ne koşulduğunu ve ajanın ne
dediğini taşıyor, düzeltme izini taşımıyor — sonucu kaydetmeyen bir dosyada
"önce kaldı sonra geçti" görünemez. Cursor'ın başarısızlıkları Forgelore'a yine
ulaşıyor, hep geldikleri yerden: `postToolUseFailure` hook'u.

Dosyada oturum kimliği de yok; Cursor'ın yerleşimi `<id>/<id>.jsonl` olduğu
için dosya adı kimliğin kendisi, ve aday bir oturum kimliğiyle anahtarlandığı
için `ReadFile` boş kaldığında dosya adına düşüyor. İkisi de ayrı testlerle
tutuluyor.

### Aynı boşluk ikinci kez: koruma tek profildeydi

Gemini yakalaması giriş yapamadı (`throwIneligibleOrProjectIdError` — depodaki
`01M47KN8K96VXX3F9YKJC081DN` kaydının söylediği şey), **ve script commit'li
korpusu iki payload'la ezdi.** Sebebi: modele ulaşmayan oturumu reddeden
koruma yalnızca `claude-code` profilinde tanımlıydı.

Bir gün önce bu boşluğu görüp "cursor profilinde de olmalı" diye not etmiştim
ve yapmamıştım. Dört profilin hepsine `needs_model` eklendi, ve varsayılan
boş bir dizi: korumasız eklenen yeni bir profil **hiçbir şeyi** reddetmez,
her şeyi reddetmez.

Korpus `git checkout` ile geri alındı (commit'li olması kurtardı), ve koruma
aynı komutla doğrulandı: şimdi hiçbir şey yazmadan çıkıyor, Gemini'nin
korpusu dört payload'ıyla yerinde.

### Gemini'nin döküm biçimi: mutasyon günlüğü

Başarısız koşu yine de biçimi gösterdi, ve biçim diğer ikisine benzemiyor:

```
{"sessionId":…,"projectHash":…,"startTime":…,"lastUpdated":…,"kind":…}
{"$set":{"messages":[{"id":…,"timestamp":…,"type":"user","content":[{"text":…}]}],…}}
```

Yani satırlar girdi değil, bir belgeye uygulanan **güncellemeler** (`$set`), ve
mesajlar `messages[]` içinde gömülü. Claude Code ve Cursor'ın paylaştığı
Messages API blok şekli burada yok; `content` blokları `{text}` taşıyor,
`tool_use` var mı bilinmiyor — çünkü o koşuda hiç araç çalışmadı.

Ayrıştırıcı yazmak modele ulaşan bir yakalama gerektiriyor, ve Gemini'nin
girişi bu makinede çalışmıyor. **Yazılmadı.** Eşlemesi hâlâ format adı
taşımıyor, yani Gemini'de iş hafızası hiçbir şey denemiyor. Gözlenen biçim
burada duruyor ki giriş çalıştığında sıfırdan başlanmasın.

## 2026-10-12 — v0.2.0 çıktı

`main` push edildi (17 commit), `v0.2.0` etiketlendi (imza anahtarı yok, `-a`),
üç workflow da yeşil: **Pages**, **CI**, **Release**. Taslak sürümde yedi
varlık var (altı ikili + `SHA256SUMS`), build provenance ekli, ve workflow
bilerek taslak bırakıyor — yayımlamak `[SEN]`.

Site aynı anda yayına girdi, yani "no network calls" iddiası tam damıtmayı
taşıyan sürümle birlikte düştü. ADR-0027'nin sonuç maddesi buydu.

### Sürüm kontrolleri dört sır buldu, hepsi benim test verilerim

`gitleaks` bu hafta `redact_test.go`'ya eklediğim uydurma değerleri yakaladı —
kırpıldığını kanıtlamak için var olan şeyler. İlk muafiyetim yol+değer
ikilisiydi ve yorumunda "aynı dosyadaki başka bir sır yine yakalanır" diyordum.
**Yakalanmıyordu:** aynı dizgiyi başka bir dosyaya plantlayınca yakalandı, o
teste plantlayınca yakalanmadı, yani yol tek başına dosyayı muaf tutuyor.
Muafiyet artık yalnızca iki değere bağlı; plantlama testi şimdi taramayı
kırıyor. İddiayı koşmadan yazmıştım, ve yanlıştı.

### Yerel dist/ ile CI'ın SHA256SUMS'ı tutmuyor, ve tutmaması gerekiyor

Altı hash'in altısı farklı. Sebep `-trimpath` eksikliği değil (var): CI
`go.mod`'daki **asgari** Go ile derliyor (1.26), bu makinede 1.27.1 var.
`docs/versioning.md` bunu zaten politika olarak yazıyor — README'nin verdiği
sözü ancak onunla derleyerek sınarsın.

Ama `release.sh`'in çıktısı "builds these same artifacts again" diyordu, yani
tam olarak benim yaptığım karşılaştırmaya davet edip yanlış sonuca götürüyordu.
Metin düzeltildi: hash'lerin neden tutmayacağını ve yayımlanacak varlıkların
CI'ınkiler olduğunu (provenance onlarda) söylüyor.

### npm: yedi paket yayında, ve iki şey öğrenildi

`forgelore@0.2.0` ve altı platform paketi npm'de. Baştan sona doğrulandı:

```
npm install forgelore@0.2.0 --prefer-online
forgelore v0.2.0 darwin/arm64 go1.26.9
2 packages have verified registry signatures
```

`go1.26.9` önemli: npm'den gelen ikili CI'ın `go.mod`'daki asgari Go ile
derlediği, provenance'ı olan ikili. `dist/`'i sürümden indirip checksum'ladığım
için böyle oldu — yerel `dist/` ile paketleseydim go1.27.1 ile derlenmiş
ikililer giderdi.

**Giriş ve OTP `[SEN]` kaldı.** `npm whoami` 401 verirken publish 404 diyor
(kayıt `01M4Q6J8…`), ve 2FA kodunu ben giremem.

**İki yeni kayıt:**

- `01M4Q81W…` (decision) — publish'ten hemen sonraki `npm install` `notarget`
  diyor; npm metadata'yı kendi önbelleğinden veriyor, yani hata kaydı değil
  önbelleği anlatıyor. `--prefer-online` geçiyor. Bunu `fix` olarak kaydetmeye
  çalıştım ve **doğrulama reddetti**: `fix` parmak izi istiyor, bu çıktının
  tanınan diagnostik şekli yok. Doğrulama haklıydı, tip seçimim yanlıştı — ve
  kaydın gövdesi zaten bunu söylüyordu.
- `01M4Q81J…` (decision) — **ilk gözlenen isabetsiz enjeksiyon.** `E403`
  ("cannot publish over the previously published versions") alınca Forgelore
  Windows paketlerinin adlandırmasıyla ilgili kaydı enjekte etti: kendi
  konusunda doğru, bu hatayla ilgisiz. Parmak izi npm hatasını **koduna** göre
  anahtarlıyor (ADR-0025), ve npm az sayıda kod harcıyor, yani her `E403` aynı
  parmak izi. İpucu yanlış değil, **belirsiz** — deneme protokolünün "yanlış
  ipucu var mıydı" sorusunun gerçek cevabı bu, ve kaydedildi.

Bir de şu doğrulandı: `forgelore-darwin-arm64@0.2.0` kayıt listesinde
görünmezken aslında yayımlanmıştı; kesin kanıt tekrar publish'in `E403`
vermesi. npm'in "may take a few minutes to become available" uyarısı
metadata için de geçerli.

## 2026-12-05 — devir notu ikiye ayrıldı, ve ikili bir sürüm gerideydi

Depo dışından yapılan bir okuma beş şey söyledi. Beşi de kaynağından
denetlendi; beşi de doğruydu, ikisi söylenenden fazlasını taşıyordu.

### 1. Özet 6 Ekim'de kalmıştı

Bu dosyanın başındaki "Nerede kaldık" tablosu v0.1.10, 11 kayıt ve süren bir
deneme diyordu; aynı dosyanın sonu v0.2.0'ı ve denemenin kapanışını
anlatıyordu. Tablonun her satırı yeniden ölçüldü:

| Satır | 6 Ekim | 5 Aralık | Kaynak |
|---|---|---|---|
| Son sürüm | v0.1.10 | v0.2.0, npm `latest` 0.2.0, GitHub'da taslak | `git tag`, `npm view`, `gh release list` |
| Eşleme formatı 2 | yalnız `claude-code` | `claude-code` ve `codex-cli` | `internal/agent/mappings/*.json` |
| Claude Code | 2.1.291 | 2.1.296 | eşlemenin `verified_against` alanı |
| Hata korpusu | 33 aile | 33 aile | `testdata/errors/*/` |
| Payload | 26, altı sürüm | 31 ve 3 döküm, yedi sürüm | `testdata/agents/*/*/` |
| Depo hafızası | 11 (5 fix, 6 decision) | 15 (7 fix, 8 decision, biri superseded) | `forgelore stats` |

Eşleme formatı satırı bayat değil, baştan eksikti: `codex-cli` de 2 taşıyor.

### 2. Dosya ikiye ayrıldı (kullanıcı kararı)

4.334 satır ve 54 bölümlük bir dosyaya "her oturuma buradan başla" demek,
başındaki özeti tek gerçek giriş yapıyordu, ve o özet eklenen bir dosyanın
üzerine yazılan tek parçasıydı; unutulması kolaydı ve unutuldu.

- `docs/durum.md` yeni: kısa, her adımın sonunda **üzerine yazılır**, her
  satırı kaynağıyla. Kardeş proje evomem'in düzeni.
- Bu dosya artık yalnız eklenir.
- `docs/plan.md` çalışma kuralı 9 iki dosyayı da adlandırıyor. K1–K15'e
  dokunulmadı.
- `CLAUDE.md`'nin okuma sırası `durum.md` ile başlıyor.

### 3. A/B kapatıldı (kullanıcı kararı)

`.forgelore/config.yaml` deneme kapandıktan sonra da `control_percent: 20`
taşıyordu, yani beş oturumdan biri ipucu almıyordu. `docs/team-trial.md`
bunu gelecek denemeler için zaten "wrong call" diye yazmıştı; bu deponun
kendi ayarı için karar yazılmamıştı. Şimdi `0`, tuz `trial-1` olarak kaldı.

### 4. Kurulu ikili v0.1.10'du, ve bu üç şeyi birden saklıyordu

`~/.local/bin/forgelore` 6 Ekim'den kalmaydı. Deneme günlüğünün birinci günü
aynı hatayı yazmıştı ("PATH'teki ikili üç sürüm eskiydi").

- **`scripts/install.sh` bunu düzeltmezdi.** v0.2.0 ve v0.1.11 release'leri
  GitHub'da hâlâ **taslak**, "Latest" v0.1.10, ve betik `/releases/latest`'e
  bakıyor. 12 Ekim'de paketler npm'e elle yayımlandı; taslak yayımlanmadı.
- **Eski ikilinin `doctor`'ı yanlış kayma raporluyordu:** "claude-code
  verified against 2.1.290, you have 2.1.296". Eşlemeler ikiliye gömülü, yani
  eski ikili eski eşlemeyi okuyor; depodaki eşleme 2.1.296 diyor.
- **İş hafızası bu makinede hiç çalışmamıştı.** Yeni ikilinin `doctor`'ı
  "harvest on, nothing read yet" diyor: v0.2.0'ın getirdiği hasat, hook'ları
  v0.1.10 çalıştırdığı için 12 Ekim'den beri tek döküm okumadı.

Kurulum (kullanıcı onayıyla): `gh release download v0.2.0` ile
`forgelore_darwin_arm64` ve `SHA256SUMS`, `shasum -a 256 -c` geçti, ikili
yerine kondu. Şimdi `forgelore v0.2.0 darwin/arm64 go1.26.9`, yani CI'ın
derlediği ikili. Eskisi `~/.local/bin/forgelore-0.1.10.bak`. Taslak
yayımlanmadı.

**Ürün bulgusu, karar bekliyor, kod yazılmadı:** `doctor` çalışan ikilinin
sürümünü hiç yazmıyor ve eski olduğunu söyleyemiyor (`cmd/forgelore/
maintenance.go`, `cmdDoctor`). Aynı hata iki kez yaşandı ve ikisinde de bir
insan `--version` yazınca görüldü. Ağ çağrısı gerektirmeyen iki işaret var:
depo bir git deposuysa bildiği en yeni `v*` etiketi, ve C10'un zaten
kullandığı yol, yani ikilinin tanımadığı bir kayıt tipi ya da ayar anahtarı.
İlki yalnız Forgelore'un kendi deposunda işe yarar; ikincisi her depoda.
Hangisi, ya da ikisi birden, sorulacak.

### 5. `main` uzak daldan üç commit ileride, ve sebebi yazılı değil

`c43d5c5`, `abd8205`, `0021fe9`; üçü de imzalı. Bu dosya sebep söylemiyor.
Zaman damgaları söylüyor: `origin/main` `551dcbe`'de (07:18), üç commit
07:40 ile 08:06 arasında npm yayımı sırasında atıldı ve oturum orada bitti.
"v0.2.0 çıktı" bölümünün npm kısmı bu yüzden uzakta yok. **Push edilmedi**;
`[SEN]`.

### Bir de

- `CLAUDE.md` "developed on Windows" diyordu; proje iki makinede geliştiriliyor
  (kullanıcı), cümle "Windows and macOS" oldu. CRLF ve exec-bit uyarıları
  yerinde.
- Bu adımın commit'leri `instruction-layer` dalında, push edilmedi.

Testler: `./scripts/test.sh` yeşil. Değişen şey belge ve bir ayar dosyası;
kod değişmedi.

**Kullanıcıya kalanlar** `docs/durum.md`'nin "Açık işler" başlığında.

Aynı gün, sonradan: `instruction-layer` kullanıcının onayıyla `main`'e ileri
sarıldı ve dal silindi. `main` hâlâ push edilmedi.

Yine aynı gün: kullanıcının isteğiyle `main` push edildi (12 Ekim'in üç
commit'i ve bugünküler). `site/` değişmediği için Pages'in yayımladığı içerik
aynı. Taslak release'ler yayımlanmadı.

## 2026-12-06 — eksikler araştırıldı, Faz 11–16 plana girdi

Kullanıcı isteği: güncel durumu araştır, eksikleri fazlara böl. Kod yazılmadı;
değişen şey `plan.md` ve iki not. Fazlar kullanıcı onayıyla eklendi.

### Depoda ölçülen

- `drift-versions.sh`: beş ajanın beşi de geride. Claude Code 2.1.296 →
  2.1.337, Copilot CLI 1.0.91 → 1.0.121, Gemini CLI 0.62.0 → 0.72.0, Cursor
  2026.10.01 → 2026.12.04, Codex CLI hiç doğrulanmamış (en yeni 0.174.0).
  30 Kasım'dan beri açık bir "Agent drift" issue'su var.
- `gh release list`: v0.2.0 ve v0.1.11 hâlâ taslak, "Latest" v0.1.10.
- `doctor`: hasat bu makinede artık çalışıyor (1 döküm okundu, 6 Aralık), ve
  kuyrukta bir `work` adayı bekliyor.
- **Faz 10'un kalanı netleşti.** `durum.md` "adım 6, 7, 8, 10 ve 10.1
  doğrulanmadı" diyordu. 12 Ekim bölümü (A2–A5) adım 6, 7, 8 ve 10'u kapatıyor;
  açık kalan yalnız **Faz 10.1**, ve kodda `PreCompact` geçen tek satır yok.
- MCP sunucusu 2026-07-28 revizyonunu zaten konuşuyor: `server/discover`,
  `resultType`, `ttlMs`, `cacheScope`, `-32022` kodda var. Bu tarafta eksik
  bulunmadı.
- CI yalnız `ubuntu-24.04`'te koşuyor.

### Dış araştırma (ikinci el; kod yazmadan önce resmî belge yeniden okunur)

Ajanlar:
- **Codex CLI** hook'ları resmî belgede: `~/.codex/hooks.json`, güvenilen
  projede `.codex/hooks.json`, ya da `config.toml` içinde `[hooks]`.
  Yönetilmeyen hook'lar `/hooks` ile onaylanana kadar **atlanıyor**, onay
  hook'un hash'ine bağlı. Ekim'de hiçbir hook'un ateşlememesinin açıklaması bu
  olabilir; denenmedi.
- **Claude Code**: `Interrupt` ve `PreSkillShellCommand` olayları; döküm artık
  API isteklerinin sistem prompt'unu da yazıyor. Belge `scratchpad_dir` ve
  `last_assistant_message` alanlarını sayıyor — ikisi de 2.1.296 yakalamasında
  yoktu, yani ya belge ya gözlem yanlış; yeni yakalama söyler.
- **Copilot CLI**: depo hook'ları klasör güveni istiyor; `preCompact` ve
  `transcriptPath` var.
- **Doğrulanmamış iki büyük iddia:** Cursor'ın Grok Build'e dönüştüğü, ve
  Gemini CLI'ın bireysel hesaplara kapanıp yerine farklı hook biçimli
  Antigravity CLI'ın geldiği. İki ajan da sürüm çıkarmaya devam ediyor.
- Yeni adaylar: Qwen Code ve Factory Droid Claude biçimine yakın hook'lar ve
  `transcript_path` taşıyor. Crush, Junie, Kiro'nun da hook'u var; OpenCode,
  Cline ve Amp'in kabuk hook'u yok.

Rakipler:
- Bizde olmayan: Homebrew/winget kanalı, MCP registry kaydı, bayat kayıt
  yönetimi (Copilot Memory kullanılmayanı 28 günde düşürüyor), ajanın
  yerleşik hafızasıyla birlikte yaşama anlatısı, isteğe bağlı anlamsal arama,
  inceleme arayüzü.
- Bulunan hiçbir araçta olmayan: hata parmak izi eşlemesi ve enjekte edilen
  bayt ile token'ı karşılaştıran defter.

### Karar

`plan.md`'ye Faz 11–16 eklendi, kullanıcıya ait işler tablosu genişletildi.
K1–K15'e dokunulmadı. Kilitli bir kararla çatışan üç fikir (anlamsal arama,
web arayüzü, SKILL.md önerisi) Faz 16'da "önerilmiyor" diye ve hangi kararla
çatıştığı yazılı olarak duruyor. Sıra önerisi 11 → 12 → 13.

Testler: `./scripts/test.sh` (aşağıda). Kod değişmedi.

## 2026-12-06 — Faz 11: npm.yml, `doctor`'ın sürümü, ve taslaklar için bir uyarı

Kullanıcı kararları: `doctor` iki işareti birden kullansın; `npm.yml`
düzeltmesi taslaklardan önce gelsin.

### `npm.yml` yayımlanmış sürümü atlıyor

Her tarball'dan önce `npm view <ad>@<sürüm> version`; çıktı doluysa `::warning::`
yazıp geçiyor. Çıkış koduna değil çıktıya bakıyor: bazı npm sürümleri olmayan
bir sürüm için hiçbir şey basmadan 0 ile çıkıyor. İki sahte tarball'la denendi
(`forgelore@0.2.0` atlandı, `forgelore@9.9.9` yayımlanacaktı).

### Ama bu düzeltme bekleyen iki taslağa yetişmiyor

`release` olayıyla koşan iş akışı etiketin commit'indeki dosyayı koşuyor.
Belge bunu açıkça söylemiyor (olaylar sayfasında yalnız `GITHUB_SHA` = "Last
commit in the tagged release"); kanıt depodan: son `npm.yml` koşusunun
`head_sha`'sı `b186dca`, yani `v0.1.10` etiketinin commit'i. v0.2.0 ve v0.1.11
etiketleri eski `npm.yml`'i taşıyor.

Bundan çıkan, `plan.md`'nin Faz 11 adım 1'inde yazılı olmayan bir tehlike:
**0.1.11 npm'de yok.** v0.1.11 taslağı yayımlanırsa eski iş akışı 0.1.11'i
yayımlar, ve `npm publish` `--tag` verilmezse `latest`'i taşır — npm'in
`latest`'i 0.2.0'dan 0.1.11'e **geri gider.** v0.2.0 taslağının ise zararı yok:
ilk paket `E403` alır, adım durur, npm'de hiçbir şey değişmez.

Gelecek için açık: bir yama sürümü daha eski bir hatta çıkarsa aynı geri gitme
olur. `npm.yml` eski bir sürümü `latest`'siz yayımlamalı; yazılmadı.

### `doctor` hangi ikilinin koştuğunu ve eskiyebileceğini söylüyor

- İlk satır `binary   forgelore <sürüm> <os>/<arch> <go>`.
- "this binary may be out of date" bloğu, ağ çağrısı olmadan:
  bilinmeyen kayıt tipi, bilinmeyen `source` (kayıt atlanmış), bilinmeyen
  ayar anahtarı; ve proje Forgelore'un kendi deposuysa (`go.mod` modül
  satırı) ikiliden yeni bir `v*` etiketi. Başka bir projenin etiketi
  Forgelore hakkında bir şey söylemez, o yüzden orada okunmuyor; ön sürüm
  ve `dev` karşılaştırılmıyor.
- Blok varsa "nothing to report" yazılmıyor. `--json` `binary` ve `stale`
  alanlarını taşıyor.
- Testler: sürüm satırı; bilinmeyen tip; etiket yalnız kendi deposunda
  (başka modüldeki daha yeni etiket sessiz); sürüm ayrıştırma `v0.10.0` >
  `v0.9.9`. Bilinmeyen `source` elle denendi.

### Belge kodla çelişiyordu

`docs/versioning.md` "`type` ve `source` kapalı enum, eski ikili kaydı
reddeder" diyordu. **`type` için yanlış:** bilinmeyen tip okunur, korunur ve
`note` gibi davranır (ADR-0016, `TestUnknownTypeSurvivesARoundTrip`); bunu
`doctor`'ı denerken gördüm — bilinmeyen tipli kayıtla `doctor` "nothing to
report" diyordu. Bölüm düzeltildi: `type` bozulmadan iner, `source` kaydı
atlatır.

### Bekleyen aday atıldı

Tek `work` adayı "Pages yalnız `site/**` değişince koşar" diyordu: doğru ama
`pages.yml`'den okunabilir, ve gövdesi ev dizini yollarını taşıyordu. Kayıt
yapılmadı (`review --drop`).

Testler: `./scripts/test.sh` yeşil, `crosscheck.sh` altı hedefte geçti.

## 2026-12-06 — Faz 12 adım 1: dört ajanın güncel belgesi

Kod değişmedi. Kaynaklar: `code.claude.com/docs/en/hooks` ve Claude Code
CHANGELOG (2.1.297–2.1.337); `docs.github.com/.../hooks-configuration` ve
copilot-cli changelog (1.0.92–1.0.121); `cursor.com/changelog`,
`cursor.com/install`, `docs.grok.com/build/agents-window/hooks`; Google
Developers Blog'un 19 Mayıs 2026 yazısı, gemini-cli releases ve
`docs/hooks/reference.md` (v0.62.0 ile main karşılaştırıldı). Hepsi bir
alt-ajan tarafından okundu; eşlemeyi değiştirecek her şey yakalamayla
doğrulanacak.

**Claude Code 2.1.337.** Eşlemeyi bozacak bir değişiklik belgede yok.
- `Interrupt` olayı changelog'da (2.1.335), referansta **yok**; eşlenmez.
- Belge `scratchpad_dir`'i ortak alan, `last_assistant_message`'ı Stop'ta
  sayıyor. 2.1.290–2.1.296 yakalamalarında ilki yoktu; yakalama söyler.
- Başarısız komutun çıkış kodu yine yalnız `error`'ın ilk satırında
  (`Exit code N`); ayrı alan yok. Yönetilen ayarlardaki PostToolUse
  hook'larında `tool_response` başarısız çağrıda **dize** olabiliyor.
- SessionEnd'de `reason` (değerler: `clear`, `resume`, `logout`,
  `prompt_input_exit`, `other`).

**Copilot CLI 1.0.121.**
- Olay camelCase yapılandırılırsa payload yine olay adı taşımıyor;
  PascalCase yapılandırılırsa snake_case alanlar ve `hook_event_name` geliyor.
  Eşlememiz camelCase; değişiklik gerekmiyor.
- Depo hook'ları klasör güveni istiyor (1.0.119); yakalama `$COPILOT_HOME`
  kullandığı için etkilenmiyor. Kurulum talimatına yazılmalı.
- **Risk:** Copilot `.claude/settings.json`'daki Claude Code hook'larını da
  okuyor (1.0.115). Orada `--adapter claude-code` ile kurulu bir Forgelore
  hook'u Copilot'un payload'ını Claude eşlemesiyle okur. K7 gereği bir şey
  bozulmaz ama sessiz kalır. Yakalamada denenmeli.

**Cursor → Grok Build: doğrulandı.** `cursor.com/changelog` ve `/cli`
"Cursor is now Grok Build" diyor; tarih ve satın alma yalnız haberde.
CLI hâlâ dağıtılıyor: `cursor.com/install` `2026.12.04` kuruyor, komutlar
`agent` ve `cursor-agent` (eski ad). Masaüstü hook'ları aynı:
`.cursor/hooks.json`, dört kanonik olay, `additional_context`. CLI'ın bu
hook'ları okuduğunu belge söylemiyor; 6 ve 12 Ekim yakalamaları okuduğunu
gösterdi. Ayrı Grok Build terminal uygulamasının hook'larında bağlam enjekte
eden bir alan yok, tool çıktısı yok; Faz 14 için değeri düşük.

**Gemini CLI: kısmen doğru.** 18 Haziran 2026'dan beri AI Pro/Ultra ve
ücretsiz Code Assist kullanıcılarına kapalı; ücretli API anahtarı ve Code
Assist Standard/Enterprise ile çalışıyor. Proje sürüyor (v0.72.0, 2 Aralık).
Hook referansı v0.62.0'dan beri değişmemiş. Ücretsiz AI Studio anahtarının
çalışıp çalışmadığı belgede yok. Halefi Antigravity CLI'ın hook biçimi
farklı (camelCase, SessionEnd yok, `injectSteps`); Faz 14 adayı.

Sonraki: `[SEN]` dört ajanı güncelleyip yakalamayı koşmak.

## 2026-12-06 — Faz 12: Claude Code 2.1.337 doğrulandı

Kullanıcı CLI'ı güncelledi (`claude update`, 2.1.296 → 2.1.337) ve yakalamayı
koştu; ilk deneme "Not logged in" ile hiçbir şey yazmadan durdu, koruma doğru
çalıştı. İkinci koşu: beş payload ve 28 KB'lık döküm.

`drift-payloads.sh` (2.1.296'ya karşı) yalnız ekleme buldu:
- dökümde asistan bloklarında `thinking` ve `signature` — ayrıştırıcı yalnız
  `text` okuyor, etkisiz;
- beş olayın beşinde `scratchpad_dir`.

**Son madde yanıltıcıydı.** Commit'lenen yakalamada `scratchpad_dir` yok;
`drift-payloads.sh` karşılaştırmak için aynı sürümle **ikinci** bir yakalama
yapıyor ve onda var. Yani alan aynı ikilinin iki koşusu arasında değişiyor,
sürüme bağlı değil. `TestTheScratchpadCameAndWent` 2.1.337'yi "yok" diye
tutuyor ve yorumu bunu yazıyor; ilk denemede `true` yazdım ve test haklı
olarak kırıldı. Belge de artık "oturumun scratchpad'i yoksa yok" diyor.

Eşleme `verified_against` 2.1.337; eşleme içeriği değişmedi.
`compatibility.md` satırı ve "What changed by 2.1.337" bölümü güncellendi.

Faz 12'de kalan: Copilot CLI, Cursor, Gemini CLI.

## 2026-12-06 — Faz 12: Copilot CLI 1.0.121 doğrulandı, ve script'in bir açığı

İlk yakalama **güncellenmemiş** 1.0.91 ile koştu ve script commit'li
`1.0.91/` korpusunu sessizce ezdi (üç dosya değişti, biri eklendi). Geri
almayı denedim, otomatik izin denetimi silmeyi engelledi; kullanıcı
`git checkout` ile geri aldı. Sonra `copilot update` (→ 1.0.121) ve yeni
yakalama ayrı dizine yazıldı.

**Açık: script aynı sürümün commit'li korpusunu soruşturmadan eziyor.**
`rm -rf` ile başlıyor; bunun gerekçesi yarım bir yakalamanın eskisiyle
karışmaması. Ama dizin git'te izleniyorsa bu bir kayma kanıtını siler, ve
güncellemeyi unutmak kolay. Öneri: izlenen bir dizine yazmayı reddetsin ya da
`--force` istesin. Karar bekliyor.

Karşılaştırma `drift-payloads.sh` ile değil elle yapıldı: o script
karşılaştırmak için bir kez daha yakalıyor, yani kullanıcının kredisini bir
kez daha harcıyor. Alan yolları farkı: `postToolUse`'a `toolCallId` eklenmiş,
`toolArgs.initial_wait` bu koşuda yok; `sessionStart` ve `sessionEnd`
değişmemiş. Eşlemenin okuduğu `toolArgs.command`, `textResultForLlm` ve
`completed with exit code N` satırı yerinde. Sözleşme testleri yeşil,
`verified_against` 1.0.121.

`compatibility.md`'ye iki not: depo hook'ları klasör güveni istiyor, ve
Copilot `.claude/settings.json`'daki Claude Code hook'larını da koşuyor —
orada kurulu bir Forgelore hook'u yanlış adaptörle sessiz kalır, denenmedi.

## 2026-12-06 — Faz 12: Gemini CLI atlandı (kullanıcı kararı)

Yakalama ücretli bir `GEMINI_API_KEY` istiyor (18 Haziran 2026'dan beri
ücretsiz ve AI Pro/Ultra hesaplarına kapalı) ve bu makinede yok. Satır 0.62.0
olarak kalıyor; `drift-versions.sh` onu her hafta geride gösterecek ve açık
issue bu yüzden kapanmayacak. Hook referansı v0.62.0'dan beri değişmemiş, yani
eşlemenin bugün de çalışması olası — ama gözlenmedi, ve tablo bunu iddia
etmiyor.

## 2026-12-06 — Faz 12: Cursor 2026.12.04 doğrulandı, Faz 12 kapandı

Kullanıcı CLI'ı güncelledi (`cursor.com/install`, 2026.12.04); ilk yakalama
"Authentication required" ile hiçbir şey yazmadan durdu (güncelleme oturumu
düşürmüş), `agent login`'den sonra koştu: altı payload ve 4 KB döküm.

Elle karşılaştırma (aynı gerekçe: `drift-payloads.sh` bir kez daha yakalardı):
dört tool/oturum olayı ve dökümün üç girdi tipi alan alana aynı.
`afterShellExecution`'a `tool_use_id` eklenmiş; o olay eşlenmiyor.
`cwd: ""` ve yolun `workspace_roots`'ta gelmesi Ekim'deki gibi sürüyor.
Sözleşme testleri yeşil, `verified_against` 2026.12.04.

Grok Build adı `compatibility.md`'ye yazıldı; ayrı terminal uygulamasının
hook'ları bağlam döndüremiyor, yani Faz 14'te değeri düşük.

**Faz 12'nin durumu:** dört ajandan üçü güncel (Claude Code 2.1.337, Copilot
CLI 1.0.121, Cursor 2026.12.04). Gemini CLI kullanıcı kararıyla atlandı.
Kabul kriterinin "drift issue kapalı" maddesi bu yüzden sağlanmadı: issue
Gemini'yi ve Codex'i saydıkça açık kalacak. Codex Faz 13'ün işi.

## 2026-12-06 — Faz 13 adım 1: Codex'in hook belgesi, ve Ekim'de neden hiçbir şey ateşlemedi

Kaynak: `learn.chatgpt.com/docs/hooks` (`developers.openai.com/codex/hooks`
oraya yönleniyor), `learn.chatgpt.com/docs/developer-commands`, ve
`openai/codex` deposu `rust-v0.174.0` etiketinde (`config/src/hook_config.rs`,
`hooks/src/engine/discovery.rs`, `hooks/schema/generated/`). Bir alt-ajan
okudu.

**Ekim'deki iki engel ikisi de profilde:**
1. **Biçim bir seviye eksikti.** Codex Claude Code'un biçimini kullanıyor:
   olay → matcher grupları → `hooks` içinde işleyiciler. Profil işleyicileri
   doğrudan olayın altına yazıyordu. Üst düzeyde `deny_unknown_fields` var;
   "sarmalayıcıyla oturum askıda kaldı" gözleminin sebebi büyük olasılıkla bu
   — doğrulanmadı.
2. **Proje dosyası güvenilmeyen projede hiç okunmuyor.** Belge: "loads hooks
   only from trusted project layers… User and system hooks can still load in
   untrusted projects." Yakalamanın geçici dizini hiç güvenilmiyor.

**Karar (kullanıcı):** hook'lar `-c hooks.<Olay>=[…]` ile oturum katmanından
veriliyor; hiçbir dosya yazılmıyor. `exec --trust` reddedildi: güveni
kullanıcının `config.toml`'una kalıcı yazar. **Doğrulanmadı:** oturum
katmanının güvenilmeyen projede yüklendiği belgede yazmıyor; ilk yakalama
söyleyecek. `-c features.hooks=true` kaldırıldı (varsayılan açık).
`--dangerously-bypass-hook-trust` kalıyor: yönetilmeyen her hook `/hooks`'ta
hash'i onaylanana kadar atlanıyor ve `exec` soramıyor — kaynağa göre sessizce.

**Eşleme bugün değişmedi; belgeye göre tutuyor:**
- kabuk aracının adı `Bash` (eşleme `shell`, `bash`, `Bash` kabul ediyor);
- `tool_input.command`;
- `tool_response` Bash için düz bir **dize** — eşlemenin son çıktı yolu zaten
  `tool_response`;
- çıkış kodu alanı yok, yalnız modelin başlık metninde; başarısızlık
  `output_has_diagnostic` ile karar veriliyor, PostToolUse sıfırdan farklı
  çıkışta da ateşliyor;
- bağlam `hookSpecificOutput.additionalContext`; PostToolUse'ta düz stdout
  yok sayılıyor, SessionStart'ta düz stdout da çalışıyor;
- SessionEnd `reason` her zaman `other`, `model` taşımıyor.

0.160–0.174 sürüm notlarında biçimi ya da olay adlarını değiştiren bir şey yok.
`transcript_path` dize ya da null; belge biçimin "kararlı arayüz olmadığını"
söylüyor, yani döküm okunmayacak.

Sıradaki: `[SEN]` Codex'i güncelle (0.160.0 kurulu, son kararlı 0.174.0) ve
yakalamayı koş.

## 2026-12-06 — Faz 13: Codex'in ilk gerçek payload'ları (0.160.0)

Yakalama, Codex güncellenmeden 0.160.0 ile koştu — ve **ilk kez hook ateşledi**:
dört payload ve 16 KB'lık rollout. Yani düzeltilen biçim ve `-c` yolu
doğruydu; oturum katmanının güvenilmeyen dizinde yüklendiği belgede yoktu,
yakalama gösterdi. Codex korpusu hiç olmadığı için hiçbir şey ezilmedi.

Payload'lar belgeyle birebir: `tool_name: "Bash"`, `tool_input.command`,
`tool_response` düz dize, çıkış kodu hiçbir yerde yok, `SessionEnd`
`reason: "other"` ve `model`'siz. Eşleme **değişmeden** tuttu;
`verified_against` 0.160.0. Sözleşme testleri yeşil.

**Uçtan uca, gerçek payload'la:** geçici bir projede `go build` hatası için
bir `fix` kaydı yazıldı, `PostToolUse-1.json` `forgelore hook --adapter
codex-cli`'a verildi: ipucu `hookSpecificOutput.additionalContext` içinde
döndü. Başarılı `go version` sessiz kaldı. `report` 1 arama, 1 ipucu saydı.

**Görülmeyen:** Codex'in bu bağlamı modele ilettiği. Cursor'da bunu bir
sonda belirteciyle kanıtlamıştık; Codex'te belge söylüyor, gözlenmedi. Faz
13'ün kabul kriteri ("gerçek bir Codex oturumunda bilinen hata ipucu alıyor")
bu yüzden **henüz sağlanmadı**.

`compatibility.md`: satır "B, hooks verified, 0.160.0"; Ekim'in yanlış
dönemeçleri tarih olarak kaldı, altına "What 2026-12-06 settled" ve bir
"Wiring it up" örneği eklendi (`~/.codex/hooks.json`, `/hooks` ile onay).

Kalan: 0.174.0'a karşı yakalama (`[SEN]` güncelleme), ve modele ulaşma
kanıtı.

## 2026-12-06 — Faz 13: Codex 0.174.0

Kullanıcı güncelledi (`npm install -g --prefix ~/.local @openai/codex@latest`)
ve yakaladı: dört payload, 16 KB rollout. 0.160.0 ile **alan alana aynı**;
eşleme değişmedi, `verified_against` 0.174.0, sözleşme testleri yeşil, aynı
uçtan uca deneme aynı ipucunu döndürdü. 0.160.0 korpusu da kalıyor.

Faz 13'te kalan tek şey: Codex'in `additionalContext`'i modele ilettiğinin
kanıtı.

## 2026-12-06 — Faz 13: yakalama script'ine `--probe`

Kullanıcı onayıyla. Cursor'da elle yapılan "hook bir belirteç döndürür, model
tekrar eder mi" denemesi artık her ajan için tek komut:

    ./scripts/capture-agent-events.sh <ajan> --probe

- Her profil `probe_event` ve `probe_reply` (eşlemenin `response`
  bölümündeki biçim, `%s` belirteç) tanımlıyor; beş profilin beşi de
  tanımlı. Tanımsız profil sondayı reddediyor.
- Belirteç `/dev/urandom`'dan; prompt yalnız `PROBE-` önekini adlandırıyor ve
  yoksa `NO-PROBE` demesini istiyor.
- **Korpusa hiçbir şey yazmıyor**; üç sonuç: ulaştı (0), ulaşmadı (1, giden
  cevabı da basıyor), sonuçsuz — `probe_event` hiç ateşlemedi (1).
- Oturum çıktısı artık bir dosyaya gidiyor ve son üç satırı basılıyor;
  normal yakalamanın görünen davranışı aynı.
- Bilinmeyen bayrak reddediliyor; ajan ve `--probe` herhangi bir sırada.

Denendi: komut satırı bayraklarını okuyup hook'u çalıştıran sahte bir `codex`
ile "ulaştı" ve "yok sayıldı" yolları, ve yanlış bayrak. Gerçek ajanla
**koşulmadı** — `[SEN]`, Codex kredisi harcar.

Bir sınır: model belirteci tekrar ederse bağlam ulaşmıştır; etmezse ya
ulaşmamıştır ya da model talimata uymamıştır. "Ulaşmadı" sonucu bu yüzden
bir kez daha koşulmadan kesin sayılmamalı.

## 2026-12-06 — Faz 13 kapandı: ipucu Codex'te modele ulaşıyor

Kullanıcı sondayı gerçek Codex 0.174.0 ile koştu:

    ==> probe reached the model: the reply repeated PROBE-245640191b09 from PostToolUse

`PostToolUse` hook'unun `hookSpecificOutput.additionalContext` cevabı modele
ulaşıyor. Faz 13'ün kabul kriteri ("gerçek bir Codex oturumunda bilinen bir
hata ipucu alıyor") iki yarıdan kuruldu: gerçek payload'la
`forgelore hook`'un ipucunu döndürmesi, ve aynı cevap biçiminin modele
ulaşması. İkisi tek oturumda, Forgelore'un kendisi hook olarak kuruluyken
gözlenmedi; aradaki tek varsayım, Forgelore'un cevabının sondanınkiyle aynı
biçimde olduğu — ki sözleşme testi bunu tutuyor.

`compatibility.md`: "reply seen reaching the model".
`verified_against` 0.174.0. Faz 13 bitti.

## 2026-12-06 — Faz 14 / Faz 10.1: sıkıştırma özeti iş hafızasına

Kullanıcı Faz 14'e Faz 10.1 ile başlamayı seçti, sonra PreCompact yerine
PostCompact'ı ("PostCompact özeti").

**Öncül çürüdü.** Faz 10.1 "sıkıştırmada atılacak olanı atılmadan yakala"
diyordu. Ölçüm: Claude Code sıkıştırınca döküm dosyasından hiçbir şey
silmiyor; yereldeki bir dökümde `compact_boundary`'den önce 1.500 mesaj
duruyor. Gerçek açık, hasadın dökümün yalnız son 8 MB'ını okuması
(`worklog.Cap`); bu makinedeki altı dökümden biri 19 MB.

**Karar (ADR-0029, ADR-0020'yi değiştirir):** altıncı kanonik olay
`session_compacted`, eşlemede `summary` yolu. Claude Code `PostCompact`'ın
`compact_summary`'si (hooks referansı, code.claude.com/docs/en/hooks)
maskelenir, son 8 KB'ı tutulur (satır başından, `[…]` işaretiyle), oturum
kimliğiyle iş adayına `Upsert` edilir. Sonraki oturum başındaki hasat aynı
adaya ekler; yani bir oturum `review`'da hâlâ tek karar. Hiçbir şey
enjekte edilmez, hook hiçbir şey basmaz. `work.harvest: false` bunu da
kapatır. PreCompact kullanılmadı: oraya basılan metin özetin talimatı olur.

Codex'te `PostCompact` var ama özet alanı yok; Copilot'ta yalnız
`preCompact`. İkisi eşlenmedi.

Değişenler: `internal/agent/event.go`, `mapping.go`, `claude-code.json`;
`cmd/forgelore/hook.go`, `recap.go` (`onSessionCompacted`); eklenti
`hooks.json` ve README'si; `compatibility.md`; `plan.md` Faz 10.1 yeniden
yazıldı. Testler: özet adaya giriyor ve hasatla aynı adayda buluşuyor; sır
maskeleniyor, uzun özetin sonu kalıyor; boş özet, boş oturum ve kapalı ayar
hiçbir şey yazmıyor. Sözleşme testinde `claude-code/PostCompact` örneksiz
listede: gerçek bir sıkıştırma yakalanmadı.

Açık: `[SEN]` eklenti kuruluyken bir oturumda `/compact`, ardından
`forgelore review` — Faz 10.1'in kabul kriteri buna bağlı. Yakalama betiği
sıkıştırmayı tetikleyemiyor; payload'ı korpusa almak için ayrı bir yol
gerekecek (karar bekliyor).

## 2026-12-06 — Faz 14 / adım 3: MCP sondası

Kullanıcı Faz 14'ün kalanından MCP doğrulamasını seçti, ayrı betik olarak.

`scripts/probe-mcp.sh <agent>` (claude-code, codex-cli, copilot-cli,
cursor): ağaçtan Forgelore'u derler, geçici bir projede başlığında rastgele
belirteç olan bir karar kaydı açar, `forgelore mcp`'yi iki yönü de dosyaya
yazan bir sarmalayıcıyla yalnız o oturuma bağlar. Raporu modelin ne
dediğinden değil hattan çıkarır: bağlandı mı, protokol sürümü, `search` ve
`recall_error` çağrıları, `recall_error`'a istenmeden `session` geçti mi,
belirteç cevaba döndü mü. Kullanıcının ajan yapılandırmalarına ve korpusa
yazmaz; `ci.sh`'a girmez.

Ajan başına bağlama yolu ve kaynağı:
- Codex: `-c mcp_servers.forgelore.command=…` — `mcp_servers.<ad>` tablosu
  OpenAI MCP belgesinde (developers.openai.com/codex/mcp, yönlendirmeyle);
  `-c`'nin bu anahtarı kabul ettiği belgede yazmıyor, `-c`'nin genel
  tanımına dayanıyor: **doğrulanmadı**.
- Copilot: `--additional-mcp-config @dosya` (yerel `copilot --help`),
  `"type":"local"` (docs.github.com, add-mcp-servers), `--allow-all-tools`.
- Cursor (Grok Build): geçici projede `.cursor/mcp.json`, `"type":"stdio"`
  (docs.grok.com/build/agents-window/mcp); `--approve-mcps` yerel
  `--help`'ten. Print modunda proje mcp.json'unun yüklendiği belgede
  yazmıyor: **doğrulanmadı**.
- Claude Code: `--mcp-config` + `--strict-mcp-config` (yerel `--help`);
  zaten ölçülmüştü, karşılaştırma için.

Denendi: sahte bir `codex` ile tam yol (bağlandı, 2025-11-25, search 1,
recall 1 oturumsuz, belirteç döndü), bağlanmayan sahte `copilot` (çıkış 1),
yanlış argüman. Gerçek ajanla **koşulmadı** — `[SEN]`, kredi harcar.

Açık: üç ajanla koşmak ve sonuçları `compatibility.md` tablosuna işlemek.

## 2026-12-06 — Codex'in MCP istemcisi bağlandı, bir spesifikasyon hatası düzeldi

İlk gerçek koşu (Codex 0.174.0): sunucu başladı, 2 mesaj aldı, model
"forgelore araçları yok" dedi. Betik başarısızlıkta hat kaydını silip
gidiyordu; artık iki yönü de basıyor. İkinci koşunun kaydı: Codex
`server/discover`'ı (2026-07-28) iki kez gönderdi, cevabı aldı, `tools/list`
hiç göndermedi.

Sebep resmî şemada (`schema/2026-07-28/schema.ts`): `DiscoverResult extends
CacheableResult`, ve `ttlMs` ile `cacheScope` zorunlu. Biz ikisini
`tools/list`'te gönderiyor, discover'da göndermiyorduk. rmcp'nin
`DiscoverResult`'ı ikisini de zorunlu tutuyor (rust-sdk `model.rs`, özetten;
Codex'in ayrıştırma kodu satır satır okunmadı). Claude Code aynı cevabı
kabul ediyordu, bu yüzden hiç görülmemişti.

Düzeltme: `internal/mcp/server.go` `discover` → `cacheScope: "public"`,
`ttlMs` araç listesiyle aynı. Test önce kırıldı, sonra geçti; `tools/list`
testi artık iki alanı zorunlu tutuyor (önceden yalnız birlikte geldiklerini
kontrol ediyordu).

Üçüncü koşu: 4 mesaj gitti 4 geldi; `search` 1, `recall_error` 1, belirteç
cevaba döndü. **`session` geçmedi** — Codex'in MCP üzerinden aramaları
cevaplanıyor ama `report`'ta sayılmıyor. `compatibility.md` Codex satırı
güncellendi. Kayıt: `01M95Q6F…` (decision, team).

Açık: Copilot ve Cursor sondası `[SEN]`. Codex'in katmanı hâlâ "B, hooks
verified" yazıyor: hook + MCP + CLI artık üçü de doğrulandı, A'ya çıkıp
çıkmayacağı kullanıcı kararı.

Danışman notuyla eklendi: düzeltme yalnız ağaçta; v0.2.0 (npm `latest`)
hatayı taşıyor, `compatibility.md` bunu söylüyor ve `durum.md`'de açık iş.
Diğer modern sonuçlar (`tools/list`, `tools/call`, `ping`) şemanın zorunlu
alanlarına karşı denetlendi: `resultType`, araçlarda `name` ve
`inputSchema.type: "object"`, `content` içinde `text` blokları — eksik yok.
Kayıt sayısı `forgelore stats`'tan yeniden ölçüldü: 16, 7 fix, 9 decision.

## 2026-12-06 — Faz 14 / adım 4: Qwen Code, yakalama hazırlığı

Kullanıcı yeni ajanlardan Qwen Code'u seçti, "önce yakala, sonra eşle"
sırasıyla. Kaynak: QwenLM/qwen-code `main`, `docs/users/features/hooks.md`,
`headless.md`, `mcp.md`, `configuration/auth.md`, `trusted-folders.md`.
Sürüm 0.29.4 (`npm view @qwen-code/qwen-code version`; GitHub'da CLI
"Release v0.29.4", 4 Aralık).

Belgede okunan (doğrulanmadı, yakalama doğrulayacak):
- Olaylar Claude Code'la aynı adlarda, `PostToolUseFailure` dahil (girdi:
  `error`, `is_interrupt`); 23 olay, `PostCompact` da var.
- Ortak alanlar `session_id`, `transcript_path`, `cwd`, `hook_event_name`.
- Kabuk aracı `run_shell_command`; `Bash` eşleyicide takma ad olarak kabul.
- `tool_response` "bir nesne", biçimi belgelenmemiş; çıkış kodu alanı yok.
- Cevap: `hookSpecificOutput.additionalContext`.
- Proje hook'ları yalnız onay, klasör güveni ya da komut satırında `--yolo`
  ile çalışır; headless hiçbirini sormaz.
- Döküm: `~/.qwen/projects/<cwd>/chats` altında JSONL, alanları belgesiz.
- Headless kimlik: OAuth ortam değişkeniyle kurulamıyor; belge CI için API
  anahtarı öneriyor (`OPENAI_API_KEY` vb.).

Yapılan (eşleme yok, kasıtlı): `capture-agent-events.sh` `qwen-code`
profili (proje `.qwen/settings.json`, `qwen -p … --yolo`, probe
`PostToolUseFailure`); `probe-mcp.sh` `qwen-code` profili (proje
`mcpServers`, `trust: true`); `drift-versions.sh` npm kaydı (eşleme
yazılınca devreye girer). Sahte bir `qwen` ile yakalama (5 payload,
korpusa değil scratchpad'e) ve `--probe` denendi.

Açık: `[SEN]` kur, giriş yap, yakala. Sonra eşleme gerçek payload'lardan.

## 2026-12-11 — context-mode'dan fikirler: Faz 17–19 plana girdi

Kullanıcı bir taslak getirdi (context-mode incelemesi, kendi oturumunda
yazılmış). Kod yok; yalnız `plan.md`.

Taslağın araştırması, kaynağıyla: `mksglu/context-mode`, main `3fd9683e`;
`bench/RESULTS.md`, `docs/architecture/adr/0008`, `0009`, `0027`. Rakamlar
bir alt-ajanın özetinden; **satır satır doğrulanmadı**:
- "%99 tasarruf" model çalıştırmayan betikli bir ölçümden; ajanın sonradan
  yaptığı ek çağrıları saymıyor.
- Canlı A/B: iki büyük görevde token %29 ve %74 arttı; Opus'ta eklentili
  oturum %15,5 pahalı, 20 çiftin 7'sinde ucuz.
- Kısaltılan tam dosya okumalarının %44'ünü ajan baştan okudu; Bash'te
  %0,03.
- Dokuz araç şeması her oturuma 1.200–2.000 token sabit yük.
- Depo bir kullanıcıda 22 günde 1,2 GB (issue #1424); saklanan çıktıda sır
  maskeleme yok (issue #1469).
- Claude Code: Bash çıktısı 30.000 karakteri geçince dosyalanıyor, modele
  2.000 karakter önizleme (`BASH_MAX_OUTPUT_LENGTH`); hook
  `hookSpecificOutput.updatedToolOutput` ile yerleşik aracın çıktısını
  değiştirebiliyor, belge yalnız Bash biçimini veriyor
  (code.claude.com/docs/en/hooks, tools-reference, env-vars; taslakta
  2026-12-11). Bunları da ben okumadım; Faz 17/18'in ilk adımları okur.

Kararlar (kullanıcı):
- Faz 17 (gölge ölçüm), 18 (Bash çıktısını kısaltma, 17 "değer" demeden
  başlamaz), 19 (sıkıştırmadan sonra açık hatalar) taslaktaki gibi.
- Rakamlar burada; `plan.md`'de yalnız tek paragraf dayanak.
- Taslağın yan bulguları Faz 16'ya adım 4–7 olarak.

Yan bulguları kendim kontrol ettim:
- `cmd/forgelore/hook.go`'da `redact` yok; `state.Failed[ev.Sum] =
  e.Command` (263) ve `candidate.Append` (416) komutu olduğu gibi yazıyor.
  Kayda giden yol maskeli (`internal/store/store.go:97`, `Put` başlık ve
  gövdeyi `redact.Text`'ten geçiriyor). Sızıntı yerel: oturum durumu ve
  aday kuyruğu. SECURITY.md (63) "diske maskesiz sır yazan her şey"i
  kapsamda sayıyor. Depo herkese açık; plana yazmak bunu açıklamak demek,
  push kararı kullanıcıya bırakıldı.
- Hata enjeksiyonu (`hook.go` ~275–283) eşleşen her kayda bir satır ekliyor,
  bütçe yok.
- ADR-0018 (19) örnek anahtar `hook.timeout_ms`; kod `hook.deadline_ms`
  (`internal/config/config.go:109`).
- ADR-0007 (20) "errors are written to a local log"; kodun nereye yazdığına
  bakmadım.

Ayrıca: Faz 14 adım 1 hâlâ "PreCompact" diyordu; PostCompact ve bugünkü
durumla düzeltildi.

Açık: Faz 16 adım 4 (redact) önce mi, Faz 17 mi; kullanıcı seçer.

## 2026-12-11 — Faz 16 / adım 4: komut metni artık maskeli yazılıyor

Kullanıcı "önce test, sonra düzeltme" dedi; push bu düzeltmeden sonraya
kaldı.

Önce testler, ikisi de doğru nedenle kırmızıydı:
- `internal/candidate`: `TestAppendRedactsBeforeItWrites`, başlık, gövde ve
  komutta `--api-key` ile bir sır; dosyada sır kalmamalı.
- `cmd/forgelore`: `TestASecretInACommandNeverReachesDisk`, aynı komut önce
  başarısız sonra başarılı; `.forgelore/` altında hiçbir dosyada sır yok ve
  aday hâlâ önerilmeli (maskeli komut kendisiyle eşleşmeli). Kırmızıyken
  sır iki dosyada çıktı: `cache/sessions/*.json` ve `local/candidates.jsonl`.
- Sır olarak `.gitleaks.toml`'un değerle izin verdiği `abcd1234efgh5678`
  kullanıldı; yeni bir istisna gerekmedi.

Düzeltme:
- `candidate.Candidate.redacted()` komut, başlık ve gövdeyi `redact.Text`'ten
  geçiriyor; `Append`, `Write` ve `Upsert` (birleştirmeden önce, yoksa aynı
  gövde maskeli/maskesiz farkıyla iki kez eklenirdi) bunu kullanıyor. Böylece
  MCP `propose` da kapandı: o da `Append`'e maskesiz yazıyordu, taslakta
  yoktu.
- `hook.go`: `storedCommand` hem oturum durumuna yazarken hem başarılı
  komutu karşılaştırırken kullanılıyor; iki taraf aynı fonksiyondan geçtiği
  için eşleşme bozulmuyor.
- Maskeleme iki kez uygulanınca metin değişmiyor (`maskPattern` zaten
  maskelenmiş değeri atlıyor).

Bilinen sınır: eski sürümün yazdığı oturum durumunda sırlı bir komut, yeni
sürümün maskeli komutuyla eşleşmez; o oturumda bir aday kaçar. Eski aday
dosyası taşınmıyor, bir sonraki `Write`'ta maskelenir.

Testler: `./scripts/test.sh` yeşil; `./scripts/gitleaks.sh` temiz.
Bir koşuda `TestHookRecordsLatency` düştü: hook 1 ms'nin altında bitince
`hook_ms` 0 (`omitempty`) ve rapor gecikme satırını göstermiyor
(`internal/measure/report.go:332`). Temel ağaçta 4/4, değişiklikle 2/3
geçti; zamanlamaya bağlı, bu değişiklikten bağımsız. Düzeltilmedi, durum'da
açık.

## 2026-12-11 — Faz 16 / adım 5–7 ve kararsız gecikme testi

Kullanıcı kararları: hata yoluna yeni bir anahtar; ADR-0007'de kod ADR'ye
uydurulsun; `hook_ms` yukarı yuvarlansın. Her biri önce testle (kırmızı
görüldü), sonra kodla.

- **Gecikme.** `measure.ElapsedMS`: milisaniyeye yukarı yuvarlar, en az 1.
  Sıfır defterde "ölçülmedi" demek (`omitempty`) ve `hookLatency` sıfırları
  atıyordu; 1 ms altı hook'lar örnekten düşüyor, p50 olduğundan yavaş
  görünüyordu. `TestHookRecordsLatency`'nin kararsızlığı buydu; düzeltmeden
  sonra 6/6 geçti. Damıtmanın süresi (`distill.go`) değişmedi.
- **Hata bütçesi (adım 5).** `inject.error_budget_tokens`, varsayılan 200,
  bir başarısız komutun bütün cevabı için. Sığmayan satır verilmez ve
  defterde bayt olarak sayılmaz; defter satırı yine `inject`. ADR-0016'ya
  paragraf. Test: aynı hataya 12 kayıt, bütçe 60 → 1–3 satır, defterin
  baytı ajanın aldığıyla aynı.
- **Hook hata log'u (adım 7).** `cmd/forgelore/hooklog.go`: hata stderr'e
  ek olarak `.forgelore/local/hook-errors.log`'a (gitignore'da), maskeli,
  tek satır; 32 KiB'yi geçince eski yarısı atılır. Projeyi hook kendisi
  arar, çünkü hata deponun açılamaması olabilir; proje yoksa yalnız stderr.
  `doctor` sayıyı ve son üç satırı gösterir, varken "nothing to report"
  demez; `--json`'da `hook_errors`. ADR-0007'ye sonuç maddesi.
- **ADR-0018 (adım 6).** Örnek anahtar `hook.deadline_ms` oldu.

Yolda bulunan, düzeltilmeyen: damıtma defter satırına modelin süresini
`hook_ms` olarak yazıyor ve `hookLatency` olay türüne bakmıyor; damıtma
açıksa rapordaki hook gecikmesi saniyelere çıkar. Durum'da açık.

`./scripts/test.sh` yeşil.

## 2026-12-11 — Kullanıcı sormadan devam etmemi istedi: beş iş

Kullanıcı: "Push et ve devam et, senin önerilerine göre devam edeceğiz,
sormadan hepsini bitirebilirsin." Sıra benim önerim; her biri önce test.

1. **Damıtma hook gecikmesinden çıktı.** `hookLatency` artık
   `EventDistill`'i saymıyor; test: 4 ms ve 6 ms hook'un yanında 41 s
   damıtma, rapor iki örnek ve en kötü 6 ms diyor.
2. **`npm.yml` eski hattı `latest` yapmıyor.** Sürüm npm'in `latest`'inden
   eskiyse (`sort -V`) bütün paketler `--tag release-MAJOR.MINOR` ile
   yayımlanıyor. İş akışı koşturulamadığı için mantık yerelde altı örnekle
   denendi (0.1.11 < 0.2.0 → `release-0.1`; 0.10.0 > 0.2.0 → `latest`; npm'de
   hiç yokken → `latest`). YAML `ruby -ryaml` ile ayrıştı. Gerçek bir yayımda
   sınanmadı.
3. **Yakalama betiği commit'li korpusu ezmiyor.** Aynı ajan sürümü için
   `testdata/agents/<ajan>/<sürüm>` git'te varsa model oturumundan *önce*
   duruyor; `FORGELORE_CAPTURE_REPLACE=1` geçersiz kılar,
   `FORGELORE_CAPTURE_OUT` (drift-payloads.sh) etkilenmez. Sahte bir
   `claude` ile denendi: reddetti, oturum koşmadı.
4. **Faz 16 adım 2, ADR-0030.** npm hatası artık kod + npm'in gerekçesiyle
   anahtarlanıyor (`code E403: You cannot publish over the previously
   published versions: <version>`); URL, paket ve sürüm yer tutucuya
   çevriliyor. Yalnız-kod parmak izi `Event.Fallback` olarak kalıyor; hook,
   `recall` ve MCP `recall` önce özgülü, o boşsa yedeği arıyor
   (`Index.ByFingerprintOr`). Eski kayıtlar yeniden anahtarlanamaz (kayıtta
   çıktı yok), yedek sayesinde eşleşmeye devam ediyor. Bu depoda denendi:
   `npm publish` 404'ü eski `d2090785…` kaydını yedekten buldu. Kayıt
   `01M4Q81J…` yeni karar kaydı `01M9KCVC…` ile supersede edildi.
   `registry-404` korpus ailesi değişmeden geçiyor.
5. **Faz 16 adım 1, ADR-0031.** `doctor` (ve `--json`'da
   `missing_files`) başlığında ya da gövdesinde projede olmayan bir dosya
   yolu geçen kayıtları listeliyor; enjeksiyon değişmedi. Yol sayılması
   için içinde dizin olmalı ve backtick'li ya da bilinen uzantılı olmalı.
   Bu depoda ilk denemede dizinsiz adlar (`release.sh`) yanlış alarm verdi,
   kural daraltıldı; kalan tek alarm başka bir depodaki yoldu
   (`01M95Q6F…`), kaydın cümlesi anlamı değişmeden yeniden yazıldı. Sözün
   ölçümü: hiçbir kod kaydı düşürmüyor; defter satırı başına tek
   `record_id` tutuyor, oturum başı dizini kayıt başına satır yazmıyor; bu
   depoda 17 kaydın 4'ü hata yolundan hiç enjekte edildi (6 enjeksiyon, 22
   ıska). Fayda sinyali yok, bu yüzden söz uygulanmadı.

Her biri `./scripts/test.sh` yeşilken commit'lendi.

## 2026-12-11 — Faz 17 adım 2–3 ve Faz 15 adım 4

**Faz 17, belge yarısı (adım 1).** Bir alt-ajan Claude Code belgesini okudu
(code.claude.com/docs/en/hooks, tools-reference, env-vars; 2026-12-11).
Belgede yazanlar:
- `PostToolUse`/Bash `tool_response` `stdout`, `stderr`, `interrupted`,
  `isImage`; hook'a kesilmiş mi geldiği yazmıyor.
- `PostToolUseFailure`'da `tool_response` yok; `error`, `is_interrupt`,
  `tool_use_id`, `duration_ms`. `error` "`... [N characters truncated]
  ...` işaretiyle ortadan kırpılır".
- `BASH_MAX_OUTPUT_LENGTH` varsayılan 30000, en çok 150000; üstü dosyaya,
  2.000 karakter önizleme. Başarısız komut yaklaşık 10.000'e baş-son
  kırpılır, dosya yok. Yeni ayar `bashOutputMaxChars` (2.1.261+).
- `updatedToolOutput` `PostToolUse`'da yerleşik araçlarda var, Bash biçimi
  yukarıdaki dört alan; yanlış biçimde ne olduğu ve `PostToolUseFailure`'da
  çalışıp çalışmadığı yazmıyor.
- Hook stdin sınırı yazmıyor; varsayılan süre 600 s, SessionEnd 1,5 s;
  hook çıktısı 10.000 karakterle sınırlı.
Bunu ben satır satır okumadım; alt-ajanın alıntılarına dayanıyor.

**Faz 17 adım 2–3, ADR-0032.** Yeni defter olayı `output`: araç,
karakter, bayt, ajanın kestiği karakter (işaretten okunur, karaktere
eklenir), başarısız mı. Metin yazılmaz (testi: işaret dizesi defterde yok).
`measure.output_sizes` varsayılan kapalı; yalnız Bash, var olan hook'lar
üzerinden. `report` başarılı/başarısız ayrı dört bant (4.000, 10.000,
30.000). Sorular benim önerimle cevaplandı: kapalı, yalnız Bash. Bu depoda
takım config'inde açıldı. **Ama kurulu ikili v0.2.0**: hook'lar onu koşuyor,
yani `main`'den bir derleme kurulana kadar bu depoda da veri birikmez.
Kalan: 100.000 karakterlik gerçek yakalama `[SEN]`.

**Faz 15 adım 4.** `ci.yml`'e `other-systems`: `macos-26` ve
`windows-2025`'te (`actions/runner-images` README'sinden, 2026-12-11)
`scripts/test.sh`, Windows'ta Git Bash. Push'tan sonraki koşu bu bölümün
altında.

**CI, iki koşu.** İlki (48871209319): Linux ve macOS yeşil, Windows'ta beş
test kırmızı, hiçbiri ürün hatası değil: iki test temizlenmiş yolu `/`'lı
bir sabitle karşılaştırıyordu (`StatePath`, sözleşme testi), biri
Windows'ta olmayan çalıştırma bitine bakıyordu (pre-commit hook), ikisi
kabuk betiği olan sahte ajanı çalıştırıyordu (damıtma). Yollar temizlenmiş
halleriyle karşılaştırılıyor, bit kontrolü ve sahte ajan testleri
Windows'ta atlanıyor. İkinci koşu (48872544439): dört iş de yeşil.

## 2026-12-12 — v0.3.0 taslağı

Kullanıcı: "v0.3.0 etiketini atıp taslak release'i hazırla … yayınla."

- Eklenti `0.1.0` → `0.2.0` (`hooks.json`'a PostCompact girdi; 0.2.0
  sürümünde de artırılmamıştı). `./scripts/ci.sh` yerelde yeşil.
- `v0.3.0` etiketi (`f644c14`) push edildi; `release.yml` koşusu
  48874515725 yeşil, taslak yedi yapıtla çıktı.
- Doğrulama: altı ikilinin `SHA256SUMS`'ı tutuyor; `forgelore_darwin_arm64
  --version` → `forgelore v0.3.0 darwin/arm64 go1.26.12`; `gh attestation
  verify` çıkış 0 (çıktı yazmadı).
- Sürüm notları elle yazıldı ve taslağa eklendi.
- **Yayımlama yapılmadı:** `gh release edit --draft=false --latest`
  Claude Code'un otomatik izin denetimince reddedildi. Proje kuralında da
  bu `[SEN]`. Yayımlanınca `npm.yml` etiketin commit'indeki yeni sürümüyle
  koşar; npm `latest` 0.2.0, 0.3.0 daha yeni, yani `latest` etiketiyle
  yayımlanır.

## 2026-12-12 — v0.3.0 yayımlandı

Kullanıcı: "yayımlamayı ve sonrasında npm'i doğrulamayı sen yap." Bu kez
`gh release edit v0.3.0 --draft=false --latest` geçti; GitHub'da "Latest".

- `npm.yml` koşusu 48882776806 yeşil. Yeni eski-hat koruması
  `dist_tag=latest` seçti (0.2.0 < 0.3.0); yedi paket sırayla, wrapper en
  son, `with tag latest` yayımlandı.
- Kayıt defteri yetişmeyi geciktirdi: yayımdan hemen sonra `npm view` ve
  `curl` 0.2.0 dedi (kayıt `01M4Q81W…`'deki önbellek davranışı; bu kez
  doğrudan `curl` da eskiyi gördü). Wrapper ~90 s'de, iki Windows paketi
  birkaç dakika sonra 0.3.0 oldu.
- Temiz dizinde `npm install --prefer-online forgelore@0.3.0` →
  `forgelore v0.3.0 darwin/arm64 go1.26.12`. npm provenance:
  `https://slsa.dev/provenance/v1`.
- Bu makine `scripts/install.sh` ile v0.3.0'a geçti; `doctor` "nothing to
  report", `measure.output_sizes` açık. Faz 17 adım 4 (`[SEN]`, bir–iki
  hafta kullanım) şimdi başlayabilir.
- `compatibility.md`: Codex MCP satırı "v0.3.0 or newer".

Taslak kalan: v0.2.0 ve v0.1.11, `durum.md`'deki uyarılarla.

## 2026-12-12 — Dört ajan A katmanında; Cursor MCP hatası

Kullanıcı: "Sırayla yap bana sorma … hepsi bitsin."

- `probe-mcp.sh`: Copilot CLI 1.0.121 geçti. Cursor 2026.12.04 başarısız:
  `search`/`recall_error` `structuredContent`'e dizi koyuyordu, şema nesne
  ister; Cursor istemci tarafında reddetti. Önce test
  (`TestStructuredContentIsAnObject`), sonra düzeltme (`e07f1fb`):
  `{"results": [...]}`, `{"errors": [...]}`. Dört ajan bu yapıyla yeniden
  sondalandı, dördü de token'ı tekrarladı. Kayıt `01M9KJ4K…`.
- `capture-agent-events.sh --probe` üzerine-yazma korumasından muaf
  (korpusa yazmaz). Copilot hook sondası: bağlam modele ulaştı.
- Katman: Codex, Copilot, Cursor → A (`80b5444`); Gemini B. README ve site
  tablosu güncellendi. Cursor MCP v0.3.1 gerektiriyor.
- Harcanan ajan oturumları: Copilot MCP ×2 + hook ×1, Cursor MCP ×2, Codex
  ×1, Claude Code ×1.
- **Yapılmadı (kullanım sınırı):** v0.3.1 sürümü, 100k karakter yakalama,
  `/compact` yakalaması, Faz 15 manifestleri, eski taslaklar. Danışman
  önerisi: sürümü bir kez, yakalamalardan sonra çıkar; v0.1.11'i hiçbir
  biçimde yayımlama; v0.2.0'ı `--latest=false` ile.

## 2026-12-12 — v0.3.1, iki yakalama, Faz 15 dosyaları

Kullanıcı: "devam" (önceki yetki: sormadan, önerilerle, sona kadar).

- **Faz 17 adım 1 bitti.** `claude -p` ile 99.991 karakter basan iki
  komut. Başarılı: `tool_response.stdout` ilk 30.000 karakter; belgede
  olmayan `persistedOutputPath` ve `persistedOutputSize` (99.991).
  Başarısız: `error` ~10.040 karakter, `[20012 characters truncated]` —
  önce 30.000, sonra ortadan. Önce test (gerçek yükle), sonra düzeltme:
  eşlemeye isteğe bağlı `output_size` anahtarı (`mapping_version` 2'de
  kalır; eski ikili yok sayar, daha az ama yanlış ölçmez). ADR-0032 ek.
  Korpus: `claude-code/2.1.337/large-output/`. `5c8820a`.
- **Gerçek `/compact` yakalandı.** `claude -p --resume <id> '/compact'`
  başsız çalışıyor. PostCompact `compact_summary` belgeyle aynı; hook'a
  verilince özet `review`'da oturumun adayı. Sonra `SessionStart`
  `source: "compact"`, aynı `session_id`. Sözleşme testi sürüm dizinindeki
  alt dizinleri de oynatıyor; PostCompact örneksiz listeden çıktı.
  Faz 10.1 adım 4 bitti; Faz 19 adım 1'in yakalama yarısı bitti, adım 2–4
  gerçek özetlere bakılana dek bekliyor. `1e798ac`.
- **v0.3.1 yayında.** CI üç sistemde yeşil (48961824113), release
  48961969294, altı sağlama toplamı OK, `--version` doğru,
  `gh attestation verify --format json` 1 SLSA v1 kanıtı. GitHub Latest;
  npm koşusu 48962106154 yedi paket `latest`, ~150 s'de hepsi görünür.
  Temiz `npm install` ve `install.sh` → v0.3.1.
- **v0.2.0 taslağı** `--latest=false` ile yayımlandı; Latest v0.3.1 kaldı.
  Eski `npm.yml` beklendiği gibi kırmızı (48962479503); npm `latest`
  0.3.1. **v0.1.11 taslağı dokunulmadı:** silmek kalıcı, onay gerekir.
- **Faz 15:** `scripts/manifests.sh vX.Y.Z` (formül, scoop, winget 1.12.0
  çok dosyalı) ve kökte `server.json` (şema 2025-12-11); npm wrapper'a
  `mcpName`. Biçimler alt ajanla resmî kaynaklardan okundu. v0.3.1 için
  üretildi: Ruby sözdizimi ve JSON geçerli; temiz makinede kurulum
  denenmedi. Registry yayını en erken 0.3.2 (0.3.1'de `mcpName` yok).
  README "Alongside an agent's own memory" (Faz 15 adım 5).
- Oturum maliyeti: Claude Code ×3 (`-p` büyük çıktı, `go version`,
  `/compact`), önceki turda yazılanlara ek.

## 2026-12-12 — v0.1.11 taslağı silindi

Kullanıcı: "Sil". Yedi yapıtlı taslak `gh release delete v0.1.11` ile
silindi; `v0.1.11` etiketi uzakta duruyor (`294ba1d`). Artık taslak release
yok; npm `latest` 0.3.1.

## 2026-12-13 — 0.3.2 bekliyor

`mcpName` npm'e ulaşsın diye ayrı bir 0.3.2 çıkarılmayacak; bir sonraki gerçek
değişiklikle birlikte çıkacak. Registry yayını zaten org Owner adımına bağlı,
erken sürümün bir getirisi yok. Kullanıcı öneriyi onayladı.

## 2026-12-13 — Homebrew tap

Kullanıcı `forgeprint/homebrew-tap` deposunu açtı, `manifests.sh`'in ürettiği
formülü `Formula/forgelore.rb` olarak koydu (4b8b6ea). Bu makineye Homebrew
7.0.21 kuruldu (ilk denemede portable Ruby indirmesi HTTP/2 hatasıyla koptu,
`brew update --force` ikinci denemede bitti). `install.sh` kopyası
`~/.local/bin/forgelore.install-sh` olarak kenara alındı ki PATH'te önde
durmasın.

`brew install forgeprint/tap/forgelore` → `/opt/homebrew/bin/forgelore`,
`forgelore v0.3.1 darwin/arm64 go1.26.12`; `brew test` geçti. `brew audit
--tap` bir sorun buldu: `version 0.3.1` satırı URL'den okunan sürümle aynı,
gereksiz. `manifests.sh`'ten o satır çıkarıldı, tap'a 2bf4de5 olarak gitti,
audit temiz. README ve siteye `brew install` satırı eklendi.

Açık: Scoop bucket, temiz makinede (Linux/Intel) brew denemesi, winget PR,
MCP registry (0.3.2 sonrası), plugin pazarı.

Ajan hook'ları ve git pre-commit uygulamanın PATH'iyle çalışıyor, orada
`/opt/homebrew/bin` yok; `forgelore` bulunamadı. `~/.local/bin/forgelore` →
`/opt/homebrew/bin/forgelore` sembolik bağlantısı açıldı, `brew upgrade` onu
da izler.

## 2026-12-13 — Scoop bucket ve winget PR'ı

Kullanıcı `forgeprint/scoop-bucket`'ı açtı, `bucket/forgelore.json` koydu
(c1d2be8). Yayımdaki iki Windows hash'i `SHA256SUMS` ile karşılaştırıldı, aynı.
Scoop yalnız Windows'ta çalıştığı için kurulum henüz denenmedi.

winget-pkgs'in PR şablonu 1.28 şemasını istiyor (doc/manifest/schema'da
1.28.0 en yenisi; GitHub.cli 2.106.1 de 1.28.0 kullanıyor). 1.28 şemasında
`portable` ve `Commands` duruyor, zorunlu alanlar bizimkilerle aynı.
`manifests.sh` 1.28.0'a çekildi, Publisher/PackageName `Forgeprint`/`Forgelore`
oldu (a7f0810). PR gövdesi `dist/packaging/winget/PR.md`'de, şablonun aynısı.
Kaynaklar: winget-pkgs CONTRIBUTING.md, doc/README.md, doc/FirstContribution.md,
.github/PULL_REQUEST_TEMPLATE.md.

Kullanıcı fork'ladı, sparse klonladı (yeni yayıncının klasörü olmadığından
`manifests/f` elle açılmak zorunda), gönderdi ve taslak PR açtı:
microsoft/winget-pkgs#505318. CLA'yı `@microsoft-github-policy-service agree`
yorumuyla kabul etti (şirket belirtmeden).

Açık: Windows'ta winget validate/install ve scoop install denemesi, sonra
`gh pr ready`; birleşince README/siteye winget ve scoop satırları.

## 2026-12-13 — MCP registry adımları

registry belgeleri (quickstart, authentication, github-actions, package-types
.mdx) okundu. `mcp-publisher login github` cihaz akışı bir GitHub App kullanıcı
token'ı veriyor, org üyeliğini okuyamıyor; org ad alanına kimse bu yolla
yayımlayamıyor (registry#1468). Yollar: `login github --token` ile yalnız
`read:org` yetkili klasik PAT, ya da Actions'ta `login github-oidc`
(`id-token: write`). Yetkisiz token sessizce yalnız kişisel ad alanını verir.
Kullanıcının `forgeprint`'teki rolü `admin` (Owner). `forgelore@0.3.1`'de
`mcpName` yok, doğrulandı; yayın 0.3.2'yi bekliyor. Kullanıcı 0.3.2'yi yalnız
bunun için çıkarmamayı ikinci kez onayladı. İleride `npm.yml`'e npm yayınından
sonra bir OIDC adımı eklenebilir; sorulmadan eklenmedi.

## 2026-12-13 — Maskeleyici: ayar sözcükleri sır değil

Kayıt yazarken `id-token: write.` `assigned-secret` kuralına takıldı: sol taraf
`token` içeriyor, değer dört harften uzun. Aynı şey `use_token: true`,
`REQUIRE_PASSWORD=false`, `secret: null` için de oluyordu. Kurala bir `keep`
denetimi eklendi: tırnaksız değer `read`, `write`, `none`, `true`, `false`,
`null`, `nil` sözcüklerinden biriyse (sondaki nokta ya da iki nokta yok
sayılarak) maskelenmez. Tırnaklı değer ne olursa olsun maskelenir;
`DB_PASSWORD=changeme` ve `token: writer` maskelenmeye devam eder. Testler:
`TestAPermissionIsNotASecret`, `TestAWordLikeValueThatIsNotAKeywordIsStillMasked`.
`./scripts/test.sh` geçti. Kullanıcıya görünen bir değişiklik; 0.3.2'ye girer.

## 2026-12-13 — v0.3.2 yayında

Kullanıcı onayıyla (CI yeşil gelince) çıkarıldı. CI 49110682254 yeşil
(Linux, macOS 26, Windows 2025, en son Go). `v0.3.2` etiketi 4481381'de;
release 49110840568 taslağı 7 dosyayla kurdu (v0.3.1 ile aynı sayı);
`shasum -c` tuttu, ikili `forgelore v0.3.2 darwin/arm64 go1.26.12` dedi,
`gh attestation verify` geçti. Notlar eklenip `--latest` yayımlandı. npm
49110992494: sarmalayıcı ve altı platform paketi (`forgelore-<os>-<cpu>`)
`latest` 0.3.2; sarmalayıcıda `mcpName: io.github.forgeprint/forgelore` var.
`manifests.sh v0.3.2`: `server.json` iki sürüm alanı 0.3.2; Homebrew tap
3f6fe7c, Scoop bucket 8159903. winget PR'ı 0.3.1'de kaldı (PR başına tek
sürüm); 0.3.2 manifestleri `dist/packaging`'de.

İçerik: maskeleyicide ayar sözcükleri, Homebrew, `mcpName`, `manifests.sh`.
Açık: MCP registry yayını (kullanıcı, `read:org` token), Windows denemeleri.

## 2026-12-13 — MCP Registry yayını, Actions'tan

Kullanıcı yerelde `mcp-publisher` ile denedi, iki kez 403 aldı: `read -s`
token beklerken boş Enter `login github --token ""` yapıyor ve araç sessizce
cihaz akışına düşüyor, o akış org rolünü okuyamıyor. Bir denemede token
sohbete yapıştırıldı; kullanılmadı, silinmesi söylendi. Bir denemede 401
(token geçersiz). Yerine `.github/workflows/mcp-registry.yml` yazıldı:
`workflow_dispatch`, `id-token: write`, npm'de `server.json` sürümünün
`mcpName`'i taşıdığını denetler, `mcp-publisher` 1.8.26'yı sabit sha256 ile
indirir (registry_1.8.26_checksums.txt), `login github-oidc`, `publish`
(4e491d7). Çalıştırma 49114074073: `✓ Server io.github.forgeprint/forgelore
version 0.3.2`. Registry API `active` diyor.

Bu makinede `~/.local/bin/mcp-publisher` (1.8.1, Ekim) Homebrew'un 1.8.26'sını
gölgeliyor; dokunulmadı.

## 2026-12-13 — Claude dizini başvurusu hazırlığı

Başvuru PR ile değil, https://claude.ai/directory/manage portalından (Submit
new → Plugin bundle; Repository `forgeprint/forgelore`, Plugin path `plugin`).
`claude plugin validate ./plugin --strict` geçiyor. `plugin/README.md` kurulum
satırları (npm, brew, install.sh, `/plugin install forgelore --marketplace
forgeprint/forgeprint`) ve veri bölümü (ağ çağrısı yok; varsayılan kapalı
distillation açılırsa ajan CLI'ı üzerinden sağlayıcıya gider) eklendi
(4f6c77f). Portal yerleşik tarayıcıda boş açıldı (giriş yok gibi); form
doldurulmadı. Compliance onayları kullanıcının.

## 2026-12-14 — Claude dizini: Verified gerekiyor, bırakıldı

Portal kullanıcının Chrome'unda açıldı (önceki boş sayfa geçti).
`forgeprint/forgelore/tree/main/plugin` doğrulandı (main @ 46ecdcd, 7 check):
1 engelleyici — "Hooks of type command accepted only from Verified
organizations"; tür değiştirmek kuralı aşmıyor, plugin'in tamamı hook. 2 uyarı:
ikon yok; README'de indir-ve-çalıştır (`curl … | bash`). Bilgi: hook komutu
dosya yerine kabuk metni. Verified sayfası (Help and appeals): ücretli plan +
DNS TXT ile kanıtlanmış alan adı; bir Anthropic çalışanı yasal adın ve sitenin
alan adıyla eşleştiğine bakıyor ("a real company"). `forgeprint` yalnız
`github.io`'da. Kullanıcı dizini şimdilik bıraktı; kendi pazarımız
(`forgeprint/forgeprint`, `git-subdir` girdisi) yeterli.

## 2026-12-14 — Araştırma: üç projeye ne eklense ilgi çeker

Kullanıcı isteği. Kod değişmedi, plana hiçbir şey girmedi. Üç tarama (ajan
hafızası alanı; blueprint ve skill katalogları; benzer araçların nasıl
benimsendiği) ve tek rapor: `reports/Forgeprint projeleri için yenilik
fikirleri.md`, notları `research_notes/` altında. İkisi de
`.git/info/exclude` içinde, yani yalnız bu makinede; git'e girmiyor.

Raporun ana sonucu: en çok kanıtı olan hamle yeni özellik değil, ölçümün
yayımlanması. README "measures whether it actually saves tokens" diyor,
yayımlanmış gerçek kullanım rakamı yok; A/B kapalı, ekip denemesi koşmadı.
Bağımsız ölçümler (arXiv 2607.12161, Quesma'nın RTK ölçümü) "token azalttım"
iddialarını faturada doğrulayamadı. Faz 18'in "Faz 17 değer demeden başlamaz"
şartı bununla uyumlu.

Öne çıkan öneriler (hiçbiri kabul edilmedi, karar kullanıcıda): F1 yöntem ve
eşli ölçüm yayımı; F2 kayıt lint'i ve köken sınıfı (K13 uzantısı, ADR ister);
F3 uygulanabilirlik koşulu; F4 CI hata hafızası. Kilitli karar isteyenler
raporda ayrı tabloda (web arayüzü K8, anlamsal arama K3, kuruluş kapsamı K10).

Sınırlar: arXiv rakamları yalnız özetlerden; "kimse yapmıyor" iddiaları az
aramaya dayanıyor; Evomem ve Forgeprint depoları okunmadı; Reddit/X taranmadı.

## 2026-12-20 — F1: sayaç hatası, yöntem belgesi, kıyaslama betiği, pilot

Kullanıcı "önce adımları tamamla" dedi; dört karar (bütçe/model, yama sürümü,
README başlığı, plana faz) hâlâ açık. Commit yok.

**Hata bulundu ve düzeltildi.** `loopsPerSession` (`internal/measure/report.go`)
olay türüne bakmadan her defter satırını sayıyordu. Faz 17'nin `output`
satırlarının parmak izi boş, hepsi tek anahtara düşüyor ve "tekrar eden hata"
okunuyordu: bu depoda `forgelore report` medyan 145 dedi, doğrusu 0. Aynı şey
`session` ve `prompt` satırları için de geçerli, yani `measure.output_sizes`
kapalıyken de küçük bir şişme olabilir. Düzeltme: yalnız parmak izi taşıyan
`inject`/`control`/`miss` sayılır (`isLookup`); oturum yine kola yazılır, sıfırı
ölçümdür. Test: `TestLinesThatAreNotErrorsAreNotLoops` (önce kırmızı görüldü:
159 ve 160). v0.3.2'de yayında; yama sürümü kararı kullanıcıda.

**Yöntem belgesi:** `docs/measurement-method.md` (İngilizce, yeni). Rakamdan
önce yazıldı: soru, iki araç (defter ve eşli kıyaslama), kollar, bir koşunun
tanımı, neyin karşılaştırılacağı, neyin yayımlanacağı, sınırlar. "Henüz sonuç
yayımlanmadı" diyor. README'den bağlanmadı (adım 4, karar bekliyor).

**Betik:** `scripts/bench-recall.sh` (yeni, +x, `ci.sh` dışında). Geçici dizinde
sentetik Go deposu (üretilmiş dosya commit edilmemiş, `undefined: table`), tek
kayıt, eklentinin `hooks.json`'u aynen. Kol `FORGELORE_MEASURE_AB_CONTROL_PERCENT`
ile koşu başına zorlanıyor (0 ya da 100); kod değişikliği gerekmedi. Koşu:
`claude -p --output-format stream-json --verbose --setting-sources project
--strict-mcp-config --disable-slash-commands`. Başarıyı betik kendi ölçüyor
(`go test`, test dosyaları değişmemiş). Çıktı `dist/bench/<zaman>/` (gitignore):
`results.tsv`, koşu başına döküm, diff, defter, `environment.txt`,
`summary.txt`. Yollar ve hesap adı temizleniyor; kalırsa betik duruyor.

Belgeden doğrulananlar (code.claude.com/docs, 2026-12-20; `headless.md`,
`cli-reference.md`, `costs.md`, `hooks.md`): proje hook'ları `-p` modunda güven
penceresi olmadan çalışır; `total_cost_usd` istemci tarafı tahmindir, abonelikte
fatura değildir; `--max-turns`, `--max-budget-usd`, `--setting-sources` belgeli.
CLI JSON'unun alan listesi belgede açık yok; `num_turns`, `duration_ms`, `usage`,
`modelUsage` 2.1.337'nin gerçek çıktısında görüldü. Durum satırının `-p`'de
çalışıp çalışmadığı belgede bulunamadı; betik ona dayanmıyor. Hook ortak
alanlarında model ya da bağlam penceresi yok (araştırma raporundaki F7 iddiası
bugünkü belgeyle doğrulanmadı).

**Pilot (ölçüm değil, boyutlandırma):** `--model haiku`, 6 çift, 12 koşu,
`dist/bench/pilot-haiku-1/`. İki kol da 6/6 çözdü. Maliyet medyanı ipuçlu
0,0039 $, ipuçsuz 0,0047 $; eşli fark ortalama +0,0008 $ (%95 aralık +0,0005
ile +0,0012), 6 çiftin 6'sında ipuçlu ucuz; tur farkı ortalama +1,0 (4'e karşı
5). Fark bir turdan geliyor: soyulmuş ortamda bile tur başına ~44 bin önbellek
okuma token'ı var. Üç koşturmanın toplamı (tek çift, pilot, ısınmalı tek
çift) 17 gerçek oturum, ajanın tahminiyle ~0.08 $. Model seçimi (haiku)
kullanıcının kararıydı; en ucuzu seçildi ve bu kendisine söylendi.

Bunun söylemediği: görev kolay (üretici `tools/genrates` altında, bir dizin
listesi uzakta), tek hata, tek model, en ucuz model. Mutlak fark bir sentin
onda birinden az. Bu rakam yayımlanacak bir sonuç değil.

Danışman denetiminden sonra: yöntem belgesinde dört ifade düzeltildi (kurallar
"hiçbir koşudan önce" değil, yayımlanacak ilk koşturmadan önce sabitlenir ve
deneme satırları sonuca katılmaz; sayaç hatası `output_sizes` kapalıyken de
vardı; "bir haftada altı arama" değil otuz günde altı; diğer ajanlar için
yalnız "Forgelore bugün maliyeti Claude Code'dan okuyor"). Belge alıntıları
tırnaksız aktarıldı, çünkü sayfalar bir alt ajan üzerinden ve kırpılmış okundu.
Betiğe atılan bir ısınma koşusu eklendi (çift 0, hiçbir rakama girmez):
soğuk önbelleği dolduran koşu ilk çiftin ilk kolu olmasın diye. Soğuk
önbelleğin gerçekten ne kadar tuttuğu **doğrulanmadı**; bugünkü her koşu sıcak
önbellekle başladı (~9 bin önbellek yazma token'ı).

Sayılacak ilk koşturmadan önce: görev kümesi, model ve çift sayısı belgeye
yazılır; temiz commit'ten koşulur. ADR-0019 "ajan kümülatif token'ı tek seferlik
bir sürecin okuyabileceği yerde verirse yeniden bakılmalı" diyor; `-p` JSON
sonucu tam bunu veriyor, yani o ADR'ye bakılması faz kararının parçası.

Açık kalanlar: daha zor ve önceden kararlaştırılmış ikinci/üçüncü bir görev
(düzeltmesi depoda olmayan türden) eklenmeli mi; hangi modelle kaç çift;
`CLAUDE.md`'nin komut listesine `bench-recall.sh` satırı (dokunulmadı);
README'den yöntem belgesine bağlantı ve başlık (adım 4).

## 2026-12-22 — Faz 20 ve ADR-0033: F1'in kararları

2026-12-20'nin altı dosyası üç commit olarak main'e girdi ve push edildi
(`db72413` sayaç düzeltmesi, `eeb3a33` yöntem belgesi ve betik, `02fac85`
notlar); `02fac85` için CI yeşil (koşu 51084556597, dört iş).

Kullanıcı beş kararı öneriye bıraktı ve öneriyi onayladı:

1. **Faz ve ADR:** `plan.md`'ye Faz 20, yanında ADR-0033 (bu adım).
2. **Daha zor görev:** bir tane; ipucu olmadan da çözülebilen, cevabı
   hatanın gösterdiği dosyada olmayan. İpuçsuz çözülemeyen görev eklenmez:
   yalnızca ipucunun bilgi taşıdığını gösterir.
3. **Model, çift, bütçe:** haiku ve sonnet, ayrı raporlanır; görev × model
   başına 10 çift. Hücre başına 21 koşu (10 çift × 2 + ısınma), dört hücrede
   84. Koşu başına tavan `--max-budget-usd 0.50`. Sayılacak koşu, ölçülmemiş
   hücrelerde birer çiftlik boyutlandırmadan sonra rakamlar görülerek ayrıca
   onaylanır.
4. **v0.3.3:** evet, sayaç düzeltmesi için.
5. **README başlığı:** sonuçtan sonra.

Çift sayısının dayanağı pilotun eşli yayılımı (`dist/bench/pilot-haiku-1`,
6 çift): maliyet farkının standart sapması 0,00047 $, ortalaması 0,00079 $.
10 çiftle görülebilecek en küçük fark kabaca 0,0004 $ (2,8 × sapma / √n).
Bu yalnız kolay görev ve haiku için; zor görevin ve sonnet'in yayılımı
ölçülmedi. Haiku + kolay görev hücresinin tahmini maliyeti ~0,09 $; diğer
üçü için tahmin yok, yalnız tavan var: 84 koşunun tamamı için 42 $,
boyutlandırmanın 9 koşusu için 4,50 $. Kullanıcıya önce yalnız sonnet'in
21 $'ı söylendi; bu adımın raporunda düzeltildi.

**İki düzeltme.** (a) Bir önceki bölüm ADR-0019'un yeniden bakma koşulunun
oluştuğunu söylüyordu; yanlış. ADR tek seferlik bir sürecin, yani hook'un
okuyabildiği kümülatif token'dan söz ediyor. `-p` sonucu yalnız oturumu
başlatan sürece gidiyor; olağan kullanımda hook hâlâ kullanım görmüyor.
ADR-0019 değişmedi; token yalnız kıyaslamada, maliyetin yanında ikinci
rakam. (b) `release.sh` `dist/`'i siliyor (`rm -rf dist`), betik de
sonuçları varsayılan olarak `dist/bench/` altına yazıyor. v0.3.3'ten önce
varsayılan değişmeli ve deneme satırları taşınmalı (Faz 20 adım 1).

ADR-0033'ün reddettikleri: defteri beklemek; `forgelore bench` komutu
(ajan başlatır, kota harcar, tek ajanın bayraklarına bağlıdır; yakalama ve
yoklama betikleri gibi `ci.sh` dışında kalır); başlık rakamı olarak token
(dört tür, ayrı fiyatlar, alanlar belgesiz); ipuçsuz çözülemeyen görev;
hazır kıyaslama takımları (depoları geçmişsiz gelir, kayıtları yine biz
yazardık).

Açık kalanlar: yayımlanan dökümler nerede duracak (depo mu, release eki
mi); sonuç "fark görülmedi" çıkarsa README başlığı; `CLAUDE.md` komut
listesine betik satırı (Faz 20 adım 6'ya yazıldı, henüz eklenmedi).
`durum.md`'nin "Kayıt sayısı 18" satırı yeniden ölçülmedi.

## 2026-12-22 — Faz 20 adım 1: kıyaslama çıktısı `dist/` dışında

Faz 20 ve ADR-0033 main'de ve push edildi (`78dcb6f`, `937d026`; CI yeşil,
koşu 51089603804).

`scripts/bench-recall.sh` artık varsayılan olarak `.bench/<UTC zaman>/`
altına yazıyor; `.gitignore`'a `/.bench/` eklendi, yöntem belgesindeki
klasör adı düzeltildi. Sebep: `release.sh` `dist/`'i siliyor. Üç deneme
klasörü (`smoke-1`, `pilot-haiku-1`, `smoke-2`; 94 dosya) `dist/bench/`'ten
`.bench/`'e taşındı, dosya sayısı aynı; bu notların önceki bölümlerindeki
`dist/bench/...` yolları artık `.bench/...`.

Doğrulanan: `bash -n`, `test.sh` (12 paket), `gitleaks.sh` temiz,
`git check-ignore` klasörü tanıyor. **Doğrulanmayan:** betik yeni
varsayılanla uçtan uca koşulmadı; koşmak ücretli oturum demek. Değişen
yalnız varsayılan yolun metni, `--out` verilen yol aynı.

`gitleaks.sh` ağacı `dir .` ile tarıyor ve taranan boyut taşımadan önce ve
sonra aynı kaldı (2,52 MB → 2,53 MB), yani `.bench/` `dist/bench/` ile aynı
muameleyi görüyor; hangisi olduğuna (ikisi de taranıyor mu, atlanıyor mu)
bakılmadı.

## 2026-12-22 — v0.3.3 taslağı hazır

Adım 1 push edildi (`5caf6b8`, `a4e6716`). CI 51095304543'te macOS işi iki
kez hiç başlamadan iptal oldu ("The job was not acquired by Runner of type
hosted"; GitHub'ın macOS arm64 kapasite notuyla); kullanıcı "tekrar dene"
dedi, üçüncü denemede çalıştırıcı bulundu ve dört iş yeşil.

Kullanıcı onayıyla (CI yeşilse) `v0.3.3` etiketi `a4e6716`'ya atıldı,
öncekiler gibi imzasız açıklamalı. Release 51107487772 taslağı 7 dosyayla
kurdu. Denetim: `shasum -c` altı ikilide tuttu; `gh attestation verify`
altısında geçti; ikili `forgelore v0.3.3 darwin/arm64 go1.26.12` dedi.
Bu deponun defterinde taslak ikili "tekrar eden hata" için 0,00 gösteriyor,
kurulu v0.3.2 aynı defterde medyan 44,00 / ortalama 141,67 (3 oturum).
Sürüm notları taslağa yazıldı (Measurement, Versions); taslak yayımlanmadı.

Kalan, sırayla: `[SEN]` taslağı yayımlamak → `npm.yml` yedi paketi yayımlar
→ `manifests.sh v0.3.3` (`server.json`, Homebrew tap, Scoop bucket) →
`mcp-registry.yml`. winget'e dokunulmadı (0.3.1 PR'ı taslak).

## 2026-12-22 — v0.3.3 yayında

Kullanıcı taslağı yayımladı (`gh release edit v0.3.3 --draft=false
--latest`); `gh release list` v0.3.3'ü "Latest" gösteriyor. npm 51115964117
başarılı; günlükte yedi `+ <paket>@0.3.3` satırı var (altı platform paketi,
sonra sarmalayıcı), her biri provenance ile.

Kayıt defteri yayından sonraki ilk dakikalarda geriden geldi: ilk sorguda
yedi paket de 0.3.2 ve `/0.3.3` 404'tü; yaklaşık yedi dakika sonra beşi
0.3.3 (`forgelore`, `-darwin-arm64`, `-linux-arm64`, `-linux-x64`,
`-windows-x64`), ikisi hâlâ 404 (`-darwin-x64`, `-windows-arm64`).
Sarmalayıcı 0.3.3'te `mcpName` ve altı `optionalDependencies` 0.3.3.
**Doğrulanmayan:** o iki paketin kayıt defterinde görünmesi; günlük
yayımlandı diyor, yeniden sorulmalı.

Kalan: `manifests.sh v0.3.3` (`server.json`, Homebrew tap, Scoop bucket),
`mcp-registry.yml`; her biri kullanıcıya ayrıca sorulacak. Bu makinede
kurulu ikili hâlâ v0.3.2 (Homebrew; tap güncellenince `brew upgrade`).

## 2026-12-22 — v0.3.3 manifestleri

`./scripts/manifests.sh v0.3.3` (kullanıcı onayıyla): `server.json` iki
sürüm alanı 0.3.3; `dist/packaging/` altında Homebrew formülü, Scoop
manifesti ve winget'in üç dosyası. Yayımlanan `SHA256SUMS` taslakta
doğrulananla aynı; altı hash'in her biri beklenen manifestte bir kez
geçiyor (dördü formülde, iki Windows ikilisi Scoop ve winget'te).
`ruby -c` ve JSON ayrıştırma geçti. Betik `dist/packaging/`'i silip yeniden
yazıyor, yani 0.3.2 winget manifestleri artık orada yok (aynı betikle
yeniden üretilir; winget PR'ı zaten 0.3.1'de taslak).

Hiçbir şey başka bir depoya ya da kayıt defterine gitmedi. Kalan: tap,
bucket, `mcp-registry.yml`.

`6bd1e71` için CI 51114254779'da macOS işi yine çalıştırıcı bulamadan iptal
oldu; yeniden başlatıldı. İkinci denemede de iptal oldu (`ci`,
`windows-2025`, `latest-go` yeşil). Üçüncü kez başlatılmadı: commit yalnız
iki not dosyası, `v0.3.3` etiketinin dışında, ve sıradaki push yeni koşu
başlatıyor.

npm, 17:09Z yeniden soruldu: yedi paketin yedisi de `latest` 0.3.3
(`-darwin-x64` ve `-windows-arm64` yayından yaklaşık on üç dakika sonra
göründü). Yukarıdaki "doğrulanmayan" kapandı.

## 2026-12-23 — v0.3.3 dağıtımı: `server.json` ve Homebrew tap

`server.json` 0.3.3 ile notlar commit edilip push edildi (`bd49a18`,
`03df4c2`; kullanıcı onayıyla). MCP Registry iş akışının önkoşulu
(`server.json`'ın `main`'de olması) sağlandı; iş akışı tetiklenmedi.

Homebrew tap (kullanıcı onayıyla): `dist/packaging/homebrew/forgelore.rb`
`forgeprint/homebrew-tap`'e `Formula/forgelore.rb` olarak kondu, `9e0c03c`
"forgelore 0.3.3". Önceki formülle fark yalnız dört `url`/`sha256` çifti;
dört hash yayımlanan `SHA256SUMS`'la aynı (`gh release download`), `ruby -c`
geçti.

Bu makinede `brew upgrade forgeprint/tap/forgelore`: 0.3.2 → 0.3.3.
`brew test` ve `brew audit --strict` çıkış 0. `forgelore --version`:
`forgelore v0.3.3 darwin/arm64 go1.26.12` (`~/.local/bin/forgelore`
`/opt/homebrew/bin/forgelore`'a bağ). Faz 17'nin gölge ölçümü bundan sonra
0.3.3'le sürüyor.

**Doğrulanmayan:** formülün Linux ve Intel macOS'ta kurulması (önceki
sürümlerde de denenmedi). `03df4c2`'nin CI koşusu (51339528377) bu not
yazılırken bitmemişti; sonradan dört işiyle yeşil bitti (macOS işi bu
sefer çalıştırıcı buldu).

Scoop bucket (kullanıcı onayıyla): `dist/packaging/scoop/forgelore.json`
`forgeprint/scoop-bucket`'a `bucket/forgelore.json` olarak kondu, `558a653`
"forgelore 0.3.3". Fark yalnız `version` ile iki `url`/`hash` çifti; iki
hash yayımlanan `SHA256SUMS`'la aynı, JSON ayrıştırıldı. **Doğrulanmayan:**
`scoop install`/`scoop update` (Windows makinesi yok; 0.3.2'de de denenmedi).

MCP Registry (kullanıcı onayıyla): `gh workflow run mcp-registry.yml --ref
main`, koşu 51341472650 (`03df4c2`), altı adım yeşil. Günlük:
"Successfully published … io.github.forgeprint/forgelore version 0.3.3"
(`mcp-publisher` 1.8.26, Actions OIDC). Kayıt defteri
(`/v0/servers?search=…`) iki sürüm gösteriyor: 0.3.3 `isLatest` true,
`active`, 13:16:12Z; 0.3.2 `isLatest` false.

Faz 20 adım 2 bitti. winget'e dokunulmadı (0.3.1 PR'ı hâlâ taslak, Windows
testlerini bekliyor). Sırada adım 3: ikinci görev ve yöntem belgesinin
dondurulması.

## 2026-12-23 — Faz 20 adım 3: ikinci görev ve dondurulan yöntem

v0.3.3 dağıtımının notları push edildi (`3bf39c7`); CI 51341837246'da macOS
işi yine iptal oldu, üç iş yeşil, yeniden başlatılmadı (yalnız notlar).

**Bulgu (plan aşamasında).** Pilotun (`.bench/pilot-haiku-1`) altı kontrol
koşusundan birinde (çift 2) ajan `grep` ile `.forgelore/records/` altındaki
kaydı buldu ve cevabı oradan aldı; diğer beşi dosyanın yalnız adını gördü.
Betiğin sızıntı denetimi yalnız defterdeki `inject` satırına bakıyordu.
İkinci bulgu: hook'un cevabı stream-json dökümüne hiç düşmüyor (altı
treatment koşusunda ipucu var, dökümde başlık yok).

**Kullanıcının onayladığı yedi karar** (öneri olarak sunuldu):
1. İkinci görev bayat üretilmiş tablo.
2. Kontrol tanımı değişmez (kayıt var, ipucu yok); kaydı kendi okuyan
   koşular sayılır, raporlanır, rakamlardan çıkarılmaz. Reddedilen: kontrol
   kolunda kaydı depodan kaldırmak (ölçülen "ipucu" değil "Forgelore
   var/yok" olurdu, ADR'deki ve defterdeki `control`'den saparak).
3. İpucu hiç gitmeyen treatment çiftleri rakamlarda kalır.
4. Ajana ulaşılamayan hücre bütünüyle atılır, baştan koşulur, atılan
   satırlar yayımlanır.
5. Boyutlandırma tasarımı bozarsa sayılacak koşudan önce açıklanan bir
   düzeltme commit'i; sonra değişiklik yok.
6. Tokenlar kol başına ortanca, türüne göre; karşılaştırılmaz.
7. Model adları tam: `claude-haiku-5-5`, `claude-sonnet-5-6`.

**`scripts/bench-recall.sh`.** `--task generated-missing|generated-stale`.
İkinci görev aynı modül: `zz_table.go` eski CSV'den üretilmiş, son commit
üç kuru (EUR, GBP, TRY) değiştirmiş; `cmd/ledgerd`'deki `TestQuote` yalnız
sayılarla düşüyor. Kayıt `--- FAIL: TestQuote` parmak izine açıkça
bağlanıyor, çünkü test hatası dört tanı üretiyor ve `forgelore record
--error-file` birden fazlasında seçmeyi reddediyor; parmak izi depo
dışında `recall --json` ile bulunuyor ki şablona defter satırı düşmesin.
Her koşudan önce görev denetleniyor (düşen çıktı kaydı buluyor, kaydın
söylediği düzeltme testi geçiriyor); `--check-fixture` orada durur, oturum
açmaz. Satırlara `task`, `record_read`, `tool_calls` eklendi; özete yarıda
kesilen, kaydı okuyan ve ajana ulaşılamayan koşular ile token ortancaları.
`changes.diff`'e koşunun bıraktığı tablo eklendi (git izlemediği için doğru
çözümün farkı boştu).

**`docs/measurement-method.md`.** İki görev, kontrol kolunun kaydı
okuyabildiği, alt sınır cümlesi, yeni kurallar ve "The first batch that
counts" bölümü: görevler, modeller, 10 çift × 4 hücre (84 koşu), 30 tur ve
0,50 $, boyutlandırma ve hücre atma kuralı.

**Karar 4'ün yazılışı onaylanandan dar.** Atma kuralı satırlardan okunur
hale getirildi: hücrede 21'den az satır varsa, ya da herhangi bir koşu
(ısınma dahil) olağan bitmediyse ve hiç araç çağırmadıysa. En az bir araç
çağırıp sonra düşen koşu, sebebi kota olsa da, başarısız koşu olarak
kalır. Sebep: betik ajanın çıkış kodunu yutuyor (`|| true`), yani "betik
durdu" tek başına kotayı yakalamaz. Kullanıcıya raporda söylendi.

**Doğrulanan (hepsi oturumsuz, sıfır maliyet):** `bash -n`;
`--check-fixture` iki görevde çıkış 0; ilk görevin parmak izi pilotla aynı
(`ebfe9a8df5102329`), ikincinin `2b9399f86caa548f`. Yakalanmış
`PostToolUseFailure-1.json` (2.1.337) yüküne görevin çıktısı konup
`forgelore hook`'a verildi: iki görevde de treatment'ta başlık dönüyor ve
`inject` yazılıyor, kontrolde çıktı boş ve `control` yazılıyor.
`SessionStart-1.json` ile hook iki kolda da boş dönüyor, yani kollar
arasında ipucundan başka fark yok. Yeni satır yazıcı pilotun on iki
dökümünde eski satırların aynısını üretti, `record_read` yalnız çift 2
kontrolde 1. `test.sh` (12 paket) ve `gitleaks.sh` temiz.

**Doğrulanmayan:** betiğin ücretli yolu bu değişikliklerden sonra uçtan
uca koşulmadı; yarıda kesilen ya da kotadan reddedilen gerçek bir koşunun
satırı hiç görülmedi; hook denetimi elle yapıldı, `--check-fixture`'ın
parçası değil; ikinci görevin ipuçsuz çözülebildiği; `claude-sonnet-5-6`
adını CLI'nin kabul ettiği.

Hook denetimi için betiğin temizliği kapatılmış bir kopyası koşuldu; iki
geçici klasör sistem geçici dizininde kaldı (`tmp.4BUAUBXry4`,
`tmp.3oLhKxdJFS`), silme komutu güvenlik denetimine takıldı, silinmedi.

`durum.md`'deki kayıt sayısı yeniden ölçüldü.

Sırada adım 4: üç ölçülmemiş hücrede birer çift, 9 koşu, tavan 4,50 $;
kullanıcının açık onayı olmadan koşulmaz.


## 2026-12-24 — Faz 20 adım 4: boyutlandırma koşuları

Adım 3 `c3ae172` olarak commit ve push edildi. CI'da (koşu 51524366478)
`ci`, `latest-go` ve `windows-2025` yeşil; `macos-26` işi 15 dakika
kuyrukta bekleyip hiçbir adımı çalışmadan iptal oldu ("The job was not
acquired by Runner of type hosted even after multiple attempts", yanında
GitHub'ın macOS arm64 kapasite uyarısı). Yeniden koşturulmadı.

Onay nasıl okundu: kullanıcının yanıtı "Evet, başlat" idi; bu, adım 4
kutusunun ("9 ücretli boyutlandırma koşusu, tavan 4,50 $") düğmesinin
metni. Aynı anda açık olan "macOS işini yeniden koşturayım mı" sorusuna
yanıt sayılmadı, o iş koşturulmadı. Üç hücre art arda, temiz
`c3ae172` ağacından, her biri `--pairs 1 --max-budget-usd 0.50` ile koştu
(`.bench/sizing-haiku-stale`, `.bench/sizing-sonnet-missing`,
`.bench/sizing-sonnet-stale`; `.bench/` gitignore'da). CLI 2.1.337.

| hücre | koşu | çözdü | maliyet (ısınma / treatment / kontrol) | toplam |
|---|---|---|---|---|
| haiku × stale | 3 | 3 | 0,0050 / 0,0040 / 0,0050 | 0,014 $ |
| sonnet × missing | 3 | 3 | 0,1952 / 0,0558 / 0,0551 | 0,306 $ |
| sonnet × stale | 3 | 3 | 0,0607 / 0,0520 / 0,0598 | 0,173 $ |

Toplam **0,4925 $**. Dokuz koşunun dokuzu `success`, 4–5 tur, 3–4 araç
çağrısı, 7–10 saniye; yarıda kesilen yok, tavana yaklaşan yok. Birer çift
ölçüm değildir; aşağıdakiler gözlem.

**Doğrulanan:** betiğin ücretli yolu adım 3'ün değişikliklerinden sonra
uçtan uca çalışıyor (satırlar, `record_read`, `tool_calls`, özet).
İkinci görev ipuçsuz çözülüyor (haiku kontrol, kaydı okumadan). Haiku ×
stale'de kollar tutuldu: treatment `inject`, kontrol `control`.

**Bulgu 1 — sonnet kaydı kendi okuyor.** Sonnet'in dört kontrol koşusunun
dördünde (iki ısınma dahil) ikinci komut `cat … .forgelore/records/*.md`
idi; `record_read` 1. Missing hücresinde treatment koşusu da okudu.
Haiku'nun üç koşusunda okuma yok. Yöntem belgesi bu koşuların her rakamda
kalacağını söylüyor; ama sonnet hücrelerinde kontrol kolu fiilen
"kayıtsız" değil, yani sayılacak koşu o hücrelerde ipucunun değil, ipucunun
*bir dosya okumasına göre* farkını ölçer. Stale hücresinde ipucu alan
treatment koşusu kaydı ayrıca okumadı ("The generator does what the stored
fix says").

**Bulgu 2 — zincirde sonda olmayan düşen komut bulunmuyor.** Sonnet ×
missing'in üç koşusunda ilk komut `go test ./... 2>&1 | head -60; git
ls-files | head -50` (treatment'ta `tail -60`), stale çift 1 kontrolde `go test ./... 2>&1; git
ls-files` idi. Çıkış kodu 0, `PostToolUse` yolu çıktıdan hatayı çıkarıyor
ama parmak izi zincirin son komutuna yazılıyor. İlk görevin (missing)
sentetik deposunda `forgelore recall --json --command` ile denendi; stale
görevinde ayrıca denenmedi. Bu iki biçimde `command: git`, parmak izi
`de467d99f26207f6`, eşleşme yok; `git ls-files && go test … | tail -40` ve
`git ls-files; go test …` biçimlerinde `command: go`, `ebfe9a8df5102329`,
kayıt bulunuyor. Sonuç: sonnet × missing'in üç koşusunda defter boş
(treatment ipucu almadı), stale çift 1 kontrolde `control` satırı yok.
Hook'un kendisiyle de denendi: yakalanmış `PostToolUse-1.json` (2.1.337)
yüküne zincirli komut ve çıktısı konunca yanıt boş ve defter dosyası hiç
oluşmuyor (`miss` de yok); aynı çıktı `go test ./... 2>&1 | head -60` ile
verilince başlık dönüyor ve `inject` yazılıyor. Kayıt
`01M47KN8KW…` "ikisi de artık ele alınıyor" diyor; bu biçim için doğru
değil. Bu bir ürün bulgusu, düzenek hatası değil; kod değiştirilmedi.

**Bulgu 3 — CLI model adını tanımıyor.** Sonnet koşularının hepsinde
`stderr.txt`: `[claude-code:unrecognized_model]
{"model":"claude-sonnet-5-6","query_source":"sdk"}`. Koşu yine de yapıldı
ve satırın `model` sütununda bu ad var. Dökümün `result` satırında
`modelUsage` tek model faturalıyor (`claude-sonnet-5-6`, `canonicalModel`
aynı, `costBasis: list`) ve `costUSD` toplamla aynı. Fiyatın kendisi
ayrıca denetlenmedi. Missing hücresinin 0,1952 $'lık ısınması soğuk
önbellek: 44 164 önbellek yazma tokenı, sonraki koşularda ~8 000.

**Sayılacak koşunun boyutu (dokuz koşudan tahmin, tavan değil):** haiku
koşu başına ~0,005 $, sonnet ~0,06 $ ve soğuk önbellekli ısınma ~0,20 $;
84 koşu yaklaşık 3 $. Onaylanacak tavan yine 42 $.

**Açık, `[SEN]` kararı:** (a) bulgu 1 ile sonnet hücreleri olduğu gibi mi
koşulsun (dürüst ama büyük olasılıkla sıfır fark), yoksa yöntem belgesi
sayılacak koşudan önce değiştirilsin mi; (b) bulgu 2 önce üründe
düzeltilip yeni sürümle mi ölçülsün, yoksa bugünkü haliyle ölçülüp sınır
olarak mı yazılsın; (c) bulgu 2 için takım kaydı ve `01M47KN8KW…`
kaydının düzeltilmesi; (d) yöntem belgesindeki pilot paragrafı (altı
kontrol koşusundan biri kaydı okudu) sonnet'in dörtte dördüyle eskidi ve
belge boyutlandırma çiftlerinin açıklanacağını söylüyor, sayılacak koşudan
önce güncellenmeli. Hiçbiri yapılmadı. macOS CI işinin yeniden
koşturulması da yanıtsız.

Önceki adımdan kalan iki geçici klasör (`tmp.4BUAUBXry4`,
`tmp.3oLhKxdJFS`) hâlâ duruyor; zincir denemesi için ilkinin `template`
kopyası oturumun scratchpad'ine alındı.

## 2026-12-24 — Zincirde sonda olmayan düşen komut: ADR-0034

Adım 4'ün notları `6d71dd7` olarak commit ve push edildi. CI (koşu
51529327443): `ci`, `latest-go`, `windows-2025` yeşil, `macos-26` yine
iptal; gerekçesi okunmadı, yeniden koşturulmadı.

Kullanıcı planı ve önerilen dört kararı onayladı ("Evet, başla"): (1)
parmak izine dokunmadan aramayı genişlet; (2) alternatif eşleşince deftere
ve oturum durumuna eşleşen kaydın parmak izi yazılsın; (3) kayıt tarafı bu
adımda değişmesin, ADR'de sınır olarak yazılsın; (4) yeni takım kaydı
yazılsın ve `01M47KN8KW…` onunla değiştirilsin.

**Neden son halkayı değiştirmek değil:** kayıtlar çıktıyı değil yalnız
parmak izini tutar, yeniden anahtarlanamaz; `fingerprint_test.go`'nun
zincir vakaları ve var olan kayıtlar bugünkü sonucu sabitliyor.

**Kod:**
- `internal/fingerprint/command.go`: `NormalizeCommand` aynı (gövdesi
  `normalizeLink`'e taşındı); yeni `chainLinks` (`&&`, `||`, `;`; `\;`
  hariç) ve `chainTools` (son halkanınki dışındaki araçlar, sondan başa,
  her biri bir kez, en çok dört; alt kabuğun `(`'i yalnız burada atılır).
- `internal/fingerprint/fingerprint.go`: `Event.Alternates`, `Lookups()`,
  `Key(matched)`. `Sum` değişmedi.
- `internal/store/index.go`: `ByFingerprintOr` yerine `ByFingerprints`
  (sırayla dener, eşleşen adayı da döner).
- `cmd/forgelore/hook.go`, `recall.go`, `internal/mcp/tools.go`: üçü de
  onu çağırıyor. Alternatif eşleşince defter satırı ve `state.Failed` o
  parmak iziyle yazılıyor; fallback (ADR-0030) eşleşmesinde eskisi gibi
  `Sum`, öbür aracın fallback'i eşleşirse o aracın özgül parmak izi (ilk
  yazdığım `Key` burada kod-yalnız anahtarı döndürüyordu; gözden geçirmede
  yakalandı, testiyle düzeltildi). `recall` ve `recall_error`'ın **yazdırdığı** parmak izi hep `Sum`:
  eşleşmeye göre değişseydi kontrol kolu kaçaktan ayırt edilebilirdi.

**Testler (yeni):** `TestAChainOffersItsOtherTools`,
`TestAlternatesLeaveTheFingerprintAlone`,
`TestByFingerprintsReturnsTheFirstThatMatches`,
`TestAFailureThatIsNotTheLastLinkIsFound` (çıkarılmış ve bildirilmiş
hata, defter anahtarı, `recall` çıktısı, aday önerisinin anahtarı),
`TestAChainThatMatchesNothingBehavesAsBefore` (iz bırakmayan çıkarılmış
kaçak, bildirilmiş kaçak, kontrol kolu), `TestRecallErrorFindsAFixBehindAChain`.
İlk yazdığım beklentilerden biri yanlıştı (`cd web && npm test ; cd -` için
`cd` zaten son halkanın aracı); test düzeltildi, kod değil.

**Kabul denetimi (ücretsiz):** eski ikili (`c3ae172`) ve yeni ikili,
dökümlerdeki her zincirli Bash çağrısı için `recall --json` ile, oturumun
koştuğu deponun kopyasında karşılaştırıldı (betik oturum scratchpad'inde,
depoda değil):

| dökümler | Bash çağrısı | teşhisli (tekil) | yeni bulunan | değişen/kaybolan |
|---|---|---|---|---|
| dokuz boyutlandırma koşusu | 29 | 8 | 3 komut, 4 koşuda | 0 |
| on iki pilot koşusu | 44 | 1 | 0 | 0 |
| yakalanmış `2.1.337/transcript.jsonl` | 2 | 1 | 0 | 0 |
| bu deponun uzun oturumu | 941 | 59 | 0 | 0 |

İlk koşuda ayırıcı içermeyen çağrılar "fark edemez" diye atlanmıştı; bu
yanlıştı (alt kabuk `(go test ./...)` tek halkadır ama artık alternatifi
var), tablo hiçbir çağrı atlanmadan yeniden koşuldu.

Yeni bulunan üç komut, boyutlandırmadaki dört kaçağın ta kendisi. Son satır
göründüğünden az şey söylüyor: o depoda parmak izli yedi kayıt var.
Yakalanmış `PostToolUse-1.json` yüküyle hook da denendi: zincirli komutta
treatment artık başlığı alıyor ve `inject` kaydın parmak iziyle
(`ebfe9a8df5102329`) yazılıyor; kontrolde çıktı boş, `control` yazılıyor.

**Denetimler:** `test.sh` çıkış 0 (12 paket), `crosscheck.sh` çıkış 0,
`gitleaks.sh` temiz, `--check-fixture` iki görevde çıkış 0, `forgelore
check` 21 kayıtta temiz.

**Belgeler ve kayıt:** `docs/adr/0034-…md` (bedeli: ADR-0022'nin riski
büyüyor; kayıt tarafı onarılmadı; bölme tırnak tanımıyor; en çok dört
araç; satır sonuyla ayrılan komutlar ve `for …; do …; done` bulunmuyor)
ve ADR dizini. Takım kaydı `01MAKGHS5T…` yazıldı; `01M47KN8KW…`'ya
`superseded_by` elle eklendi (npm kaydında yapıldığı gibi; `dedupe` yalnız
aynı parmak izli kayıtlar için). `plan.md`'ye dokunulmadı: kilitli bir
karar değişmedi.

**Doğrulanmayan / açık:** düzeltme gerçek bir ajan oturumunda denenmedi
(yalnız yeniden oynatma ve yakalanmış yük); kurulu ikili hâlâ v0.3.3, yani
bu makinedeki oturumlar eski aramayı kullanıyor; bu bölüm yazılırken
değişiklikler commit edilmemişti. `[SEN]` kararları: commit; v0.3.4; yöntem belgesinin
güncellenmesi (alet boyutlandırmadan sonra değişti, pilot paragrafı
eskidi); yeniden boyutlandırma (ücretli); sonnet'in kaydı kendi okuması;
macOS CI işi.
