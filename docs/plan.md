# Forgelore — Proje Planı

> Proje adı: **Forgelore**. CLI komutu: `forgelore`. Go modülü: `github.com/forgeprint/forgelore`. Kullanıcı projesindeki klasör: `.forgelore/`.

---

## Claude Code için çalışma kuralları (ÖNCE BUNU OKU)

Bu proje **adım adım, her adımda kullanıcıya sorularak** ilerler. Kurallar:

1. **Her adıma başlamadan önce sor.** Adımı kısaca özetle: ne yapacaksın, hangi dosyalara dokunacaksın, hangi kararlar gerekiyor. Kullanıcı onay verene kadar kod yazma, dosya oluşturma, komut çalıştırma.
2. **Her adımın sonunda rapor ver.** Ne yaptın, hangi testler geçti, kabul kriterlerinin durumu ne, açık kalan ne. Sonraki adıma kendi başına geçme.
3. **`[SEN]` işaretli işler kullanıcıya aittir.** Bunları yapma. Kullanıcıya ne yapması gerektiğini net talimatlarla söyle ve tamamlandığını teyit etmesini bekle.
4. **`[CLAUDE]` işaretli işler sana aittir,** ama yine de 1. kurala tabidir.
5. **"Kilitli kararlar" bölümündeki maddeleri tartışmaya açma.** Bir kararın uygulanamaz olduğunu düşünüyorsan, gerekçesiyle kullanıcıya bildir ve cevabını bekle. Kendi başına değiştirme.
6. **Yeni bağımlılık ekleme yasağı.** Go standart kütüphanesi ve `modernc.org/sqlite` dışında hiçbir bağımlılık eklenmez. Eklenmesi gerektiğini düşünüyorsan önce kullanıcıya sor. Onaylanırsa bir ADR yaz ve bağımlılığı `vendor/` altına al.
7. **Ajanlar hakkında hafızadan bilgi kullanma.** Bir ajanın (Claude Code, Codex, Gemini CLI vb.) hook formatı, olay adları ya da dosya yolları hakkında kod yazmadan önce, o ajanın **güncel resmî dokümantasyonunu** kontrol et, bulduğun kaynağı rapora yaz. Emin olamadığın alanı "doğrulanmadı" olarak işaretle.
8. **Belirsizlikte tahmin yürütme, sor.** Soruyu kod yorumuna gömme, kullanıcıya sor.
9. Her fazın sonunda `docs/ilerleme.md` dosyasını güncelle: tamamlanan adımlar, alınan kararlar, açık sorular. Bu dosya yalnız eklenir. Ardından `docs/durum.md`'yi bugünkü duruma göre **üzerine yaz**: son sürüm, neyin neye karşı doğrulandığı, açık işler, sırada ne var. Yeni bir oturumda önce `durum.md`'yi okuyarak kaldığın yerden devam et; `ilerleme.md`'ye gerekçe gerektiğinde bak. (2026-12-05'te ikiye ayrıldı; öncesinde tek dosyaydı ve özeti bayatlamıştı.)

---

## 1. Ürün tanımı

Forgelore, kodlama ajanları için **yerel, ekip paylaşımlı, bağımsız** bir hafıza ve bağlam bütçesi katmanıdır. Amacı token kullanımını azaltmaktır ve bunu **ölçerek kanıtlar**.

Ne yapar:
- **Olay tetiklemeli, tam zamanında hafıza.** Bir komut başarısız olduğunda hatanın parmak izini çıkarır. Aynı hata daha önce görülmüş ve çözülmüşse, o an tek satırlık bir ipucu enjekte eder ("Bu hata daha önce görüldü, çözüm: …; denenip işe yaramayanlar: …"). Eşleşme yoksa hiç token harcamaz.
- **Çıkmaz sokakları hatırlar.** Denenmiş ve işe yaramamış yaklaşımlar kod tabanından çıkarılamaz, ama tekrarlanan hata döngüleri en çok token yakan şeydir.
- **İş hafızası.** Bir oturumun öğrendiği şey hatalardan ibaret değildir: hangi dosya neyi yapıyor, bir iş nerede duruyor, bir yol neden seçildi. Bunu iki kaynaktan toplar — ajanın kendi oturum dökümünden deterministik olarak çıkarılan **olgular**, ve ajanın oturum sonunda kendi yazdığı **yargı**. Amaç, yeni bir oturumun kod tabanını baştan keşfetmemesidir; token'ı en çok yakan şey tekrarlanan hata döngüsü değil, tekrarlanan keşiftir.
- **Damıtma (isteğe bağlı, varsayılan kapalı).** Deterministik yakalamanın ürettiği olgular ham olur. İstenirse Forgelore bunları **makinede zaten kurulu olan ajanın CLI'ına** verip düzgün yazılmış bir kayıt adayı ister. Kendi API anahtarı yoktur, kalıcı bir servis çalıştırmaz, ve çıkan şey aday olarak kalır — `review` olmadan hafızaya girmez.
- **Kademeli erişim.** Oturum başında bütçesi sınırlı küçük bir dizin yükler. Ayrıntılar yalnızca istenince getirilir. Bu disiplin araç tasarımıyla zorlanır: dizinden kimlik almadan ayrıntı çekilemez.
- **Fayda takibi.** Her kaydın ne kadar işe yaradığı izlenir. Faydasız kayıtlar zamanla dizinden düşer.
- **Ölçüm (A/B).** İsteğe bağlı olarak bazı oturumlarda enjeksiyonu kapatır ve token kullanımını karşılaştırır. Kullanıcıya "bu araç sana şu kadar kazandırdı ya da kaybettirdi" raporu verir.

Ne yapmaz:
- Kendiliğinden model çağırmaz. Yakalamanın tabanı deterministiktir; damıtma onun üstüne eklenen, varsayılan kapalı ve yalnızca aday üreten bir katmandır.
- Telemetri göndermez. Kendi başına ağa çıkmaz: damıtma açıkken ağa çıkan şey Forgelore değil, kullanıcının kendi ajanının CLI'ıdır.
- Ajanı asla engellemez (bkz. kilitli kararlar).
- Ajanın yerleşik hafızasının (ör. Claude Code auto memory) yerine geçmeye çalışmaz. Oturum hafızası tarafında **örtüşme gerçektir** ve saklanmaz; ayrıştığı yer şudur: kayıtlar yerel dosyalardır, git ile ekip arasında paylaşılır, enjekte edilen her bayt ölçülür ve hiçbir ajana bağlı değildir.

---

## 2. Kilitli kararlar

| # | Karar | Gerekçe |
|---|---|---|
| K1 | Dil: **Go**. Çıktı: `CGO_ENABLED=0` ile derlenmiş **tek statik binary**. | Kullanıcının makinesinde hiçbir çalışma zamanı gerekmez. Go 1 uyumluluk sözü. Hook başlangıç süresi düşük. |
| K2 | SQLite: **`modernc.org/sqlite`** (saf Go, FTS5 dahil). | C derleyicisi gerekmez, her platforma çapraz derlenir. |
| K3 | Bağımlılıklar: yalnızca stdlib + K2. Hepsi `go mod vendor` ile depoda. | İnternetteki bir paket değişse ya da silinse bile derleme bozulmaz. |
| K4 | **MCP sunucusu kendi yazımımız:** stdio üzerinden minimal JSON-RPC. SDK kullanılmaz. | Sıfır bağımlılık. İhtiyaç 3–5 araç. |
| K5 | **Adaptörler kod değil, veri:** her ajan için binary'ye gömülü bir eşleme dosyası. Depodaki bir dosyayla yerelde geçersiz kılınabilir. | Ajan bir olay adını değiştirdiğinde yeniden derleme gerekmez. |
| K6 | **Evrensel taban CLI'dır.** Her özellik önce bir CLI komutu olarak var olur. Hook ve MCP bunun üstüne eklenen katmanlardır. | Her kodlama ajanı shell komutu çalıştırabilir. |
| K7 | **Fail-open:** hook'lar her koşulda başarıyla çıkar, katı zaman aşımıyla çalışır. Hata olursa hiçbir şey enjekte etmez, sessizce devam eder. | Hafıza yardımcı katmandır, ajanın çalışmasını asla durdurmaz. |
| K8 | **Damıtma kurulu bir ajan CLI'ıyla yapılabilir, varsayılan kapalı.** Forgelore'un API anahtarı yoktur ve kalıcı servis (daemon) çalıştırmaz. Model çağrısı yalnızca **aday** üretir, kayıt üretmez, ve harcadığı para defterin maliyet tarafına yazılır. | Hafıza token tasarrufu sağlıyorsa, iyi yazılmış bir kaydı üretmek için bir kez model harcamak kârlı olabilir — ama bunun kanıtı ölçümde görünmek zorunda. Anahtar yerine kullanıcının zaten kurulu ajanı çağrılır: yeni bağımlılık yok, ayrı fatura yok. ADR-0027, ADR-0008'i kısmen geçersiz kılar. |
| K9 | **Doğruluk kaynağı düz markdown**, kayıt başına bir dosya. SQLite indeksi türetilmiştir, git'e girmez, her an yeniden üretilebilir. | Git ile ekip paylaşımı, merge çakışmasız, insan tarafından okunabilir. |
| K10 | İki kapsam: **ekip** (commit edilir, PR ile incelenir) ve **yerel/kişisel** (gitignore). | Bir kişinin yanlış kaydı herkesi kirletmez. |
| K11 | Her kayıtta **`schema` sürümü**. Tanınmayan alanlar okunur ve **korunur**, silinmez. | İleri ve geri uyumluluk. |
| K12 | **Ölçüm ilk günden çekirdekte.** Enjekte edilen her bayt bir defterde kaydedilir. | Tasarruf iddiası ancak ölçülürse gerçektir. |
| K13 | **Dış içerik otomatik kalıcı olmaz.** Web'den ya da ağdan okunan içerikten türeyen kayıt adayları yalnızca öneri olarak tutulur. Gizli anahtar desenleri maskelenir. `<private>` etiketi içindeki içerik hiç kaydedilmez. | Kalıcı prompt injection riskine karşı. |
| K14 | Lisans: **Apache-2.0**. Katkılar: DCO (`git commit -s`). | Açık ve benimsemeyi kolaylaştıran lisans, patent hükmü içerir. |
| K15 | Proje, **forgeprint organizasyonu altında ayrı bir depo**dur. Forgeprint marketplace'inde listelenir ama Forgeprint'in koduna bağımlı değildir. | Bağımsız sürüm döngüsü, iki dilin karışmaması. |

---

## 3. Depo yapısı (hedef)

```
cmd/forgelore/                 main paketi, CLI giriş noktası
internal/
  record/                 kayıt formatı, frontmatter ayrıştırıcı, ULID
  store/                  dosya deposu, kapsamlar, SQLite FTS5 indeksi
  fingerprint/            hata parmak izi çıkarma
  events/                 kanonik olay modeli
  inject/                 enjeksiyon kararları, bütçe
  ledger/                 enjeksiyon defteri, A/B atama
  usage/                  ajan kullanım verisi okuyucuları (adaptör)
  adapter/                eşleme motoru + gömülü eşleme dosyaları
  hookrun/                hook çalıştırıcı (fail-open, zaman aşımı)
  mcp/                    minimal MCP sunucusu
  redact/                 gizli bilgi maskeleme
adapters/                 ajan eşleme dosyaları (binary'ye gömülür)
testdata/                 ajan olay örnekleri, hata örnekleri
docs/
  adr/                    mimari karar kayıtları
  durum.md                bugünkü durum, üzerine yazılır
  ilerleme.md             oturumlar arası günlük, yalnız eklenir
vendor/
```

Kullanıcının projesindeki yapı:

```
.forgelore/
  records/<ulid>.md       ekip kayıtları (commit edilir)
  local/                  kişisel kayıtlar (gitignore)
  cache/index.db          türetilmiş indeks (gitignore)
  adapters/               isteğe bağlı yerel eşleme geçersiz kılmaları
  config.toml ya da benzeri  bütçe, A/B, kapsam ayarları
```

---

## 4. Fazlar

Her fazın yapısı aynıdır: **Amaç → Adımlar (`[SEN]` / `[CLAUDE]`) → Claude Code'un soracağı sorular → Kabul kriterleri.**

### Faz 0 — Depo ve yönetişim

**Amaç:** Boş ama doğru kurulmuş bir depo, kilitli kararların ADR olarak yazılması.

Adımlar:
1. `[SEN]` Ad belirlendi: **Forgelore**. Depoyu açmadan önce son kontrolleri yap: `npm view forgelore` (404 = boş), pkg.go.dev'de arama, GitHub'da `forgelore` adı, istenirse alan adı. Claude Code sonucu sorar; çakışma çıkarsa devam etmeden bildir.
2. `[SEN]` forgeprint organizasyonunda `forgelore` adıyla yeni depoyu aç, Apache-2.0 seç, ana dal korumasını ayarla.
3. `[SEN]` Makinene Go'nun güncel kararlı sürümünü kur. Claude Code sana sürüm kontrol komutunu verir.
4. `[CLAUDE]` Depo iskeleti: `go.mod` (modül yolu `github.com/forgeprint/forgelore`), klasör yapısı (bölüm 3), `LICENSE`, `DCO`, `CONTRIBUTING.md`, `SECURITY.md`, `.gitignore`, gitleaks yapılandırması.
5. `[CLAUDE]` `docs/adr/` altında K1–K15 için ADR'ler. Her biri kısa: bağlam, karar, sonuçlar.
6. `[CLAUDE]` Yerel derleme ve test betiği (tüm CI adımları yerelde çalışabilir olmalı; CI yalnızca aynı komutları çağırır). Çapraz derleme hedefleri: linux/darwin/windows × amd64/arm64.
7. `[CLAUDE]` `docs/ilerleme.md` oluştur.

Sorulacaklar: Desteklenecek asgari Go sürümü? Yayın betiği için ek bir araç (ör. GoReleaser) kullanılsın mı, yoksa düz betik mi? (Varsayılan: düz betik, K3'ün ruhuna uygun.)

Kabul kriterleri: Boş bir `main` tüm hedef platformlar için `CGO_ENABLED=0` ile derleniyor. ADR'ler yazılı. Yerel test komutu çalışıyor.

---

### Faz 1 — Kayıt formatı ve depolama çekirdeği

**Amaç:** Kayıtları yazıp okuyan, indeksleyen ve arayan çekirdek. Henüz hiçbir ajanı tanımıyor.

Adımlar:
1. `[CLAUDE]` Kayıt şemasını öner, kullanıcı onaylasın. En az: `schema`, `id` (ULID), `type` (`fix`, `dead_end`, `decision`, `command`, `note`), `scope` (`team`/`local`), `fingerprint` (varsa), `title`, `tags`, `created`, `source` (`user`, `hook`, `import`), `tainted` (bool). Gövde: markdown.
2. `[CLAUDE]` Frontmatter ayrıştırıcı. YAML'ın **kısıtlı bir alt kümesi** (düz anahtarlar, dizeler, sayılar, bool, dize listeleri), kendi yazımımız, katı doğrulamalı. Tanınmayan alanlar korunur (K11).
3. `[CLAUDE]` ULID üretimi (stdlib ile).
4. `[CLAUDE]` Dosya deposu: kayıt başına bir dosya, atomik yazma (geçici dosya + rename), iki kapsam.
5. `[CLAUDE]` SQLite FTS5 indeksi: dosyalardan tam yeniden üretim, değişen dosyalar için artımlı güncelleme (dosya zamanı + içerik hash'i). İndeks bozuksa sessizce yeniden üretilir.
6. `[CLAUDE]` Gizli bilgi maskeleme (`redact`): yaygın anahtar desenleri, `<private>` etiketi. Maskeleme yazmadan önce uygulanır.
7. `[CLAUDE]` Testler: gidiş-dönüş (yaz, oku, eşit mi), bilinmeyen alan korunması, bozuk dosya toleransı, indeks yeniden üretimi, maskeleme.

Sorulacaklar: Kayıt tipleri yeterli mi? Frontmatter için kısıtlı YAML mı, yoksa TOML ya da JSON mu? (Öneri: kısıtlı YAML, AGENTS.md/SKILL.md ekosistemiyle uyumlu.) Config dosyası formatı?

Kabul kriterleri: 10.000 kayıtlık sentetik bir depoda tam indeks üretimi ve arama süresi ölçülmüş ve rapora yazılmış. Tüm testler geçiyor.

---

### Faz 2 — Hata parmak izi ve CLI (evrensel taban)

**Amaç:** Hook ya da MCP olmadan, sadece shell ile tam kullanılabilir bir araç.

Adımlar:
1. `[CLAUDE]` Parmak izi algoritması: hata metnini normalleştir (mutlak yollar, satır/sütun numaraları, hex adresler, zaman damgaları, UUID'ler, geçici dosya adları, sayılar), komut türünü ekle, hash'le. Aynı hatanın farklı makinelerde aynı parmak izini üretmesi hedef.
2. `[SEN]` Kendi projelerinden (Go, .NET, TypeScript, Python) gerçek hata çıktıları topla ve `testdata/errors/` altına koy. Claude Code sana hangi formatta ve hangi hassas bilgileri silerek koyman gerektiğini söyler.
3. `[CLAUDE]` Parmak izi testleri: aynı hatanın varyantları aynı sonucu, farklı hatalar farklı sonucu vermeli. Yanlış eşleşme ve kaçırma oranları raporlanır.
4. `[CLAUDE]` CLI komutları: `init`, `record` (elle kayıt), `recall <hata metni>` (parmak izi ile eşleşme), `search <sorgu>` (kompakt dizin döndürür), `show <id>` (ayrıntı), `index rebuild`, `doctor`, `stats`.
5. `[CLAUDE]` Çıktılar hem insan okuyabilir hem `--json` ile makine okuyabilir. `search` her sonuç için yalnızca kimlik, tip, başlık döndürür (kademeli erişim).
6. `[CLAUDE]` Kullanıcı projesine eklenecek tek satırlık AGENTS.md yönlendirme metni (`forgelore init` bunu önerir, kendi başına yazmaz).

Sorulacaklar: CLI komut adları ve bayraklar uygun mu? `init` hangi dosyaları oluştursun?

Kabul kriterleri: Hiçbir ajan entegrasyonu olmadan, bir ajan sadece AGENTS.md yönlendirmesi ve shell ile hatayı sorgulayıp geçmiş çözümü bulabiliyor. Bu senaryo elle denenmiş ve raporlanmış.

---

### Faz 3 — Ölçüm altyapısı

**Amaç:** Hafıza özelliği geliştikçe her sürümün gerçekten tasarruf edip etmediğini gösteren kalite kapısı.

Adımlar:
1. `[CLAUDE]` Enjeksiyon defteri: her enjeksiyonun zamanı, oturumu, kaydı, bayt ve tahmini token miktarı. Tamamen yerel.
2. `[CLAUDE]` A/B atama: isteğe bağlı (varsayılan kapalı). Açıksa her oturum rastgele "enjeksiyon açık" ya da "kontrol" grubuna atanır. Kontrol grubunda hiçbir şey enjekte edilmez ama olaylar yine kaydedilir.
3. `[CLAUDE]` Kullanım okuyucu arayüzü: ajanın kendi yerel kayıtlarından oturum başına token kullanımını okur. **İlk uygulama Claude Code için.** Format güncel dokümantasyondan doğrulanır (kural 7).
4. `[CLAUDE]` `report` komutu: dönem boyunca enjekte edilen token, iki gruptaki oturum başına ortalama kullanım, tekrarlanan hata döngüsü sayısı. İstatistiksel olarak anlamlı olmayan farklar açıkça "anlamlı değil" olarak işaretlenir.
5. `[CLAUDE]` Dürüstlük sınırı: kullanım okuyucusu olmayan ajanlarda rapor yalnızca "harcanan" tarafı gösterir, kazanç iddia etmez.

Sorulacaklar: Hangi metrikler rapora girsin? A/B oranı (ör. %20 kontrol) ne olsun?

Kabul kriterleri: Sentetik verilerle rapor doğru hesaplıyor. Gerçek bir Claude Code oturumundan kullanım verisi okunabiliyor.

---

### Faz 4 — Claude Code adaptörü ve hook çalıştırıcı

**Amaç:** İlk tam destekli ajan.

Adımlar:
1. `[CLAUDE]` Kanonik olay modeli: SessionStart, PromptSubmit, PreTool, PostTool, Stop, PreCompact, SessionEnd. Alanlar: oturum kimliği, çalışma dizini, araç adı, girdi, çıktı, çıkış kodu, zaman.
2. `[CLAUDE]` Eşleme dosyası formatı (K5): olay adı eşlemesi, alan yolları, cevap formatı, zaman aşımı. Format kendi sürüm numarasını taşır.
3. `[CLAUDE]` Hook çalıştırıcı: stdin'den JSON okur, eşlemeyle kanonik olaya çevirir, çekirdeği çağırır, cevabı ajanın formatına çevirir. **K7:** her durumda başarıyla çıkar, katı zaman aşımı, panik yakalama.
4. `[SEN]` Claude Code'da hook'ları geçici olarak bir kayıt betiğine yönlendirip gerçek olay örnekleri topla. Claude Code sana adım adım nasıl yapılacağını ve hassas verileri nasıl temizleyeceğini söyler. Örnekler `testdata/agents/claude-code/<sürüm>/` altına girer.
5. `[CLAUDE]` Davranışlar:
   - SessionStart: bütçe sınırlı kompakt dizin (varsayılan bütçe config'den).
   - PostTool + başarısız çıkış: parmak izi → eşleşme varsa tek satırlık ipucu.
   - PostTool + önceki başarısızlıktan sonra başarı: çözüm **adayı** oluştur (yerel kapsam, onaysız).
   - Stop/SessionEnd: adayları özetle, kullanıcıya bir sonraki oturumda onay için sun ya da `review` komutuna bırak.
   - Dış içerik (web fetch vb.) içeren oturumdan gelen adaylar `tainted: true`.
6. `[CLAUDE]` Sözleşme testleri: toplanan gerçek örneklerle eşleme doğrulanır. Hangi Claude Code sürümüyle doğrulandığı kaydedilir.
7. `[CLAUDE]` Gecikme ölçümü: hook başına p50/p95 süre. Rapora yaz.
8. `[CLAUDE]` Claude Code plugin manifesti.

Sorulacaklar: Varsayılan enjeksiyon bütçesi? Adaylar ne zaman ve nasıl onaya sunulsun? Hook zaman aşımı kaç ms?

Kabul kriterleri: Gerçek bir Claude Code oturumunda bilinen bir hata tekrarlandığında ipucu enjekte ediliyor. Bozuk indeks, silinmiş klasör ve zaman aşımı senaryolarında Claude Code hiç etkilenmiyor. Gecikme ölçülmüş.

---

### Faz 5 — MCP sunucusu (kendi yazımımız)

**Amaç:** MCP destekleyen her istemciden aranabilir hafıza.

Adımlar:
1. `[CLAUDE]` Hedef MCP spesifikasyon sürümünü belirle (güncel spesifikasyondan doğrula) ve ADR'ye yaz.
2. `[CLAUDE]` stdio JSON-RPC: `initialize` ve sürüm müzakeresi, `tools/list`, `tools/call`, hata kodları. Yalnızca ihtiyaç duyulan kısım.
3. `[CLAUDE]` Araçlar (kademeli erişim araç tasarımıyla zorlanır): `search` (kompakt dizin), `get` (yalnızca `search`'ten gelen kimliklerle ayrıntı), `recall_error` (parmak izi eşleşmesi), `propose` (kayıt önerisi, onaysız).
4. `[CLAUDE]` Araç açıklamaları kısa, en önemli bilgi başta (istemciler uzun açıklamaları kesebilir).
5. `[CLAUDE]` Uyum testleri: spesifikasyondaki örnek mesajlarla.

Sorulacaklar: Araç seti yeterli mi? `propose` kayıtları hangi kapsamda başlasın?

Kabul kriterleri: Claude Code ve en az bir başka MCP istemcisi bağlanıp arama yapabiliyor.

---

### Faz 6 — Ekip akışı

**Amaç:** Yerel adayların güvenli şekilde ekip hafızasına geçmesi.

Adımlar:
1. `[CLAUDE]` `review` komutu: bekleyen adayları listeler, kabul/red/düzenle.
2. `[CLAUDE]` `promote` komutu: yerel kaydı ekip kapsamına taşır. `tainted` kayıtlar ek onay ister.
3. `[CLAUDE]` Commit öncesi kontrol: gitleaks kuralları + kendi maskeleme kontrolümüz ekip kayıtlarına uygulanır.
4. `[CLAUDE]` Tekrar tespiti: aynı parmak izine sahip kayıtlar birleştirme için önerilir.
5. `[CLAUDE]` Fayda istatistikleri **yerel kalır**, ekip kayıtlarına kişisel veri yazılmaz.
6. `[SEN]` Küçük bir ekip denemesi: en az iki kişi, bir hafta. Claude Code sana deneme protokolünü yazar.

Kabul kriterleri: İki geliştirici aynı depoda eşzamanlı kayıt eklediğinde merge çakışması oluşmuyor. Sır içeren bir kayıt commit edilemiyor.

---

### Faz 7 — Diğer ajanlar

**Amaç:** "Herkesi kapsama" hedefi.

Her ajan için aynı döngü:
1. `[CLAUDE]` Güncel resmî dokümantasyondan hook desteğini araştır: olay adları, girdi/çıktı formatı, yapılandırma dosyası yolu, güven/onay mekanizması, eşleştirici kuralları. Kaynakları rapora yaz.
2. `[CLAUDE]` Seviye belirle: **A** (hook + MCP + CLI), **B** (MCP + CLI), **C** (yalnızca CLI + AGENTS.md).
3. `[SEN]` O ajanı kur, Faz 4'teki yöntemle gerçek olay örneklerini topla.
4. `[CLAUDE]` Eşleme dosyası + sözleşme testleri + (varsa) kullanım okuyucusu.
5. `[CLAUDE]` Kurulum talimatı ve gerekiyorsa plugin/marketplace manifesti.

Önerilen sıra: Codex CLI, Gemini CLI, GitHub Copilot CLI, Cursor, ardından diğerleri. Sırayı kullanıcıyla teyit et.

Kabul kriterleri: Her ajan için desteklenen seviye ve doğrulanan sürüm bir uyumluluk tablosunda (`docs/uyumluluk.md`) yayımlanmış.

---

### Faz 8 — Dağıtım ve yayın

Adımlar:
1. `[CLAUDE]` Yayın betiği: tüm platformlar için binary, SHA-256 checksum dosyası.
2. `[CLAUDE]` Kurulum betiği (checksum doğrulamalı).
3. `[CLAUDE]` İsteğe bağlı npm sarmalayıcı: yalnızca doğru binary'yi indirip checksum'ını doğrular, başka hiçbir şey yapmaz.
4. `[CLAUDE]` Sürümleme politikası: semver. Kayıt şeması ve eşleme formatı sürümlerinin binary sürümünden bağımsız olduğu ve nasıl yükseltileceği `docs/surumleme.md`'de.
5. `[SEN]` İlk sürümü yayımla (GitHub Release). İmzalama (ör. cosign) istenirse karar ver.
6. `[SEN]` **Forgeprint deposunda ayrı bir görev olarak:** marketplace'e bu projeyi ekle ve README'ye bağlantı ver. Bu iş bu depoda değil, Forgeprint'in kendi Claude Code oturumunda yapılır.

Kabul kriterleri: Temiz bir makinede tek komutla kurulum çalışıyor, checksum doğrulanıyor.

---

### Faz 9 — Kayma dedektörü ve bakım

**Amaç:** Ajanlar güncellendiğinde bunu kullanıcılardan önce görmek.

Adımlar:
1. `[CLAUDE]` Zamanlanmış bir iş: desteklenen ajanların son sürümlerini kurar ve toplanan olay örnekleriyle sözleşme testlerini çalıştırır. Kırılma olursa issue açar. (Bu iş CI'da çalışır ama yerelde de tek komutla çalıştırılabilir olmalı.)
2. `[CLAUDE]` Eşleme dosyası güncellemesi için katkı rehberi: bir ajan değiştiğinde topluluk üyesinin kod yazmadan eşlemeyi nasıl güncelleyebileceği.
3. `[CLAUDE]` `doctor` komutu kullanıcının kurulu ajan sürümünü desteklenen sürümlerle karşılaştırıp uyarır.

Kabul kriterleri: Bir eşleme alanı bilerek bozulduğunda kayma dedektörü bunu yakalıyor.

---

### Faz 10 — İş hafızası (oturumlar arası bağlam)

**Amaç:** Yeni bir oturumun kod tabanını baştan keşfetmemesi. Yakalamanın
tabanı melezdir: **olgu** ajanın oturum dökümünden deterministik çıkar (A),
**yargı** ajanın kendi yazdığıdır (B). Üçüncü bir katman olarak **damıtma (C)**
vardır ama varsayılan kapalıdır ve adım 10'a bırakılmıştır: adım 3 ve 4
olmadan damıtılacak bir şey yoktur.

A ve B bedavadır ve her zaman çalışır. C para harcar, bu yüzden ne harcadığı
ölçülür (ADR-0019) ve ne zaman harcadığına kullanıcı karar verir.

Adımlar:
1. `[CLAUDE]` Oturum dökümü (`transcript_path`) formatını doğrula: resmî
   dokümantasyondan, ve eldeki gerçek bir dosyadan. Format resmî olarak
   tanımlı değilse rapora **"doğrulanmadı"** yazılır ve kayma riski ADR'ye
   geçer (kural 7). Alan eşlemeye eklenir, koda gömülmez (K5).
2. `[CLAUDE]` `scripts/capture-agent-events.sh` dökümü de saklasın: yolu
   yakalanan payload'dan okur, payload'larla aynı temizlikten geçirir,
   `testdata/agents/<ajan>/<sürüm>/transcript.jsonl` olarak yazar. Döküm
   yolu vermeyen ajan dosya bırakmaz. `[SEN]` script'i koş; `claude` CLI'ın
   giriş yapmış olması gerekir ve küçük bir model kullanımı yakar.
3. `[CLAUDE]` Çıkarıcı (A): dökümden yalnızca olgu — düzenlenen dosyalar,
   geçen ve kalan komutlar, bu oturumda açılan kayıtlar. Yalnızca API biçimli
   katman okunur (`message.content[]` blokları ve `tool_result.is_error`);
   ajanın iç kayıtlarına dokunulmaz. Bayt tavanı, kuyruktan okuma, model yok,
   K7 gereği her koşulda sessiz çıkış.
   **Okuma anı SessionStart'tır, önceki oturumun dökümünden.** Dokümantasyon
   dökümün eşzamansız yazıldığını ve son turu içermeyebileceğini söylüyor; biten
   oturumun dosyası bir sonraki oturum başladığında tamamlanmış olur. Dosya
   seçimi, aynı dizindeki başka dökümler, hâlâ koşan paralel oturumlar ve
   her dökümün bir kez işlenmesini sağlayan bir işaret (`cache/` altında,
   türetilmiş ve silinebilir) bu adımın işidir.
4. `[CLAUDE]` Ajan yazımı (B): ajanın kendi son sözü, **dökümün son asistan
   metin bloğundan**. Dürtme fikri düştü ve `last_assistant_message` alanına
   güvenilmedi; ikisinin de gerekçesi doğrulamadan çıktı, ADR-0026'da yazılı.
   Aday yerel kapsamda doğar, başlıksız (enjekte edilecek satırı yazmak kişiye
   ait) ve `review` olmadan ekip kapsamına geçmez. Aday deposu parmak izi
   üstüne kurulu olduğu için parmak izsiz adayı taşıyacak şekilde genişletilir:
   anahtar oturum kimliğidir. Yazmadan önce maskeleme (ADR-0013). `work` tipi
   adım 5'te geldiğinden, o güne kadar kabul edilen iş adayı hiç enjekte
   edilmeyen `note` olarak kaydedilir.
5. `[CLAUDE]` Yeni kayıt tipi **`work`**. ADR-0016 değişir: `work` oturum başı
   dizine girer ama kendi, daha sıkı bütçesiyle; en yeniler önce, faydasızlar
   düşer. `docs/record-format.md` bu adımda güncellenir — `work` tipi ve
   `source` enum'una eklenen `distill` değeri birlikte, çünkü ikisi de şu an
   katı doğrulamadan geçmez.
6. `[CLAUDE]` Çağırma: prompt gönderildiğinde prompt'taki dosya, yol ya da
   sembol dizinle eşleşirse ilgili başlıklar verilir. **Varsayılan kapalı**,
   config ile açılır; her prompt'ta enjeksiyon en büyük geri tepme riskidir.
   Oturum içi tekrar engeli ajanın scratchpad'inde tutulur.
7. `[CLAUDE]` Maskeleme: döküm bütün prompt'ları içerir, yani ADR-0013'ün en
   sert sınandığı yer burasıdır. `<private>` ve sır desenleri yazmadan önce
   uygulanır. Dökümden gelen aday **`tainted` işaretlenmez** — gerekçe
   ADR-0026'da; lekenin karşılığı yerel kapsamda doğmaktır.
8. `[CLAUDE]` Ölçüm: yeni metrik — oturum başına keşif aracı çağrısı sayısı ve
   ilk düzenlemeye kadar geçen çağrı sayısı. Kontrol grubunda iş hafızası
   enjekte edilmez. Bu metrik olmadan tasarruf iddiası edilmez (ADR-0019).
   Damıtma açıksa harcadığı para defterin **maliyet** tarafına yazılır; net
   kazanç damıtma bedeli düşüldükten sonra ne kalıyorsa odur.
9. `[CLAUDE]` ADR-0026 (iş hafızası, melez yakalama, reddedilenler) ve
   ADR-0016 güncellemesi.
10. `[CLAUDE]` **Damıtma (C).** Sırada en sonda, çünkü adım 3 ve 4 olmadan
    damıtılacak olgu yok. Kurulu ajan CLI'ı çağrılır (`claude -p` ve dengi);
    hangi komut, hangi bayraklar, prompt nasıl geçilir ve cevap nasıl okunur
    eşleme dosyasına yazılır, koda gömülmez (K5). Oturum sınırında
    kendiliğinden tetiklenir ama **hook beklemez**: hook tek seferlik bir
    çocuk süreç bırakıp K7'nin zaman aşımı içinde çıkar, çocuk işini bitirip
    ölür. Kalıcı servis yok. Çıkan şey **aday**dır. Gönderilen metin önce
    maskelemeden geçer (ADR-0013); `<private>` hiç gönderilmez. Varsayılan
    kapalı, `config` ile açılır, ve `doctor` açık mı kapalı mı olduğunu ve
    hangi CLI'ı çağıracağını söyler. Adayın `source` alanı **`distill`**, yani
    bir kaydın cümlesini kimin yazdığı kaydın kendisinde duruyor. **Oturum
    başına en fazla bir çağrı**; sayaç oturum kimliğine bağlı ve çocuk süreç
    onu çağrıdan önce yazar, yani iki hook aynı anda tetiklenirse ikinci çağrı
    yapılmaz. Ayrıntı ve bedeller ADR-0027'de.

Sorulacaklar: Keşif aracı sayımı hangi araçları kapsasın? `work` kayıtlarının
oturum başı bütçesi ne olsun, ve mevcut bütçeden ayrı mı tutulsun?

Kabul kriterleri: Gerçek bir dökümden model çağrısı olmadan doğru olgular
çıkıyor, sözleşme testi hangi ajan sürümüyle doğrulandığını söylüyor. Bozuk,
eksik, çok büyük ya da silinmiş dökümde hook sessiz ve zamanında çıkıyor (K7).
İkinci bir oturum, birinci oturumun dokunduğu alan sorulduğunda dosya okumaya
başlamadan önce ilgili başlığı görüyor; bu senaryo elle denenmiş ve
raporlanmış. Dökümde geçen bir sır hiçbir dosyaya yazılmıyor, testi var.
`report` keşif çağrısı sayısını iki grup için gösteriyor ve fark anlamsızsa
"anlamlı değil" diyor.

---

### Faz 10.1 — Sıkıştırma anı (PostCompact)

> **2026-12-06'da değişti** (kullanıcı kararı, ADR-0029). İlk hali
> PreCompact'ta "atılmak üzere olanı atılmadan" yakalamaktı. Öncül yanlış
> çıktı: Claude Code sıkıştırınca döküm dosyasından hiçbir şey silmiyor —
> yereldeki bir dökümde sıkıştırma sınırından önce 1.500 mesaj duruyor. Yani
> bir sonraki oturum başındaki hasat zaten hepsini görebilir; gerçek açık,
> hasadın dökümün yalnız son 8 MB'ını okuması.

**Amaç:** Ajanın sıkıştırmada yazdığı özeti, o oturumun iş adayına eklemek.
Özet, ajanın o ana kadarki işi kendi cümleleriyle anlatması — ADR-0026'nın
"yargı" kaynağı, bedava ve modelin zaten harcadığı bir çağrıdan. Uzun bir
oturumun hasadın 8 MB tavanının dışında kalan başı da böylece kaybolmuyor.

Adımlar:
1. `[CLAUDE]` Olay ve alan resmî belgeden: Claude Code `PostCompact`,
   `compact_summary` (code.claude.com/docs/en/hooks). Codex `PostCompact`'ı
   belgeliyor ama özet alanı yok; Copilot'ta yalnız `preCompact` var. Yani
   bugün yalnız Claude Code.
2. `[CLAUDE]` Altıncı kanonik olay `session_compacted` ve eşlemede `summary`
   yolu (ADR-0029, ADR-0020'yi değiştirir).
3. `[CLAUDE]` Davranış: özet maskelenir, kuyruğundan kırpılır, oturum
   kimliğiyle bekleyen iş adayına `Upsert` edilir; sonraki oturum başındaki
   hasat aynı adaya kendi olgularını ekler. Hiçbir şey enjekte edilmez.
4. `[SEN]` Gerçek bir sıkıştırma: Forgelore eklentisi kuruluyken bir oturumda
   `/compact`, ardından `forgelore review`. **Bitti 2026-12-12** (Claude yaptı,
   başsız `--resume` ile): gerçek `PostCompact` yükü hook'a verildi, özet
   `review`'da oturumun adayı olarak göründü. Yük korpusta, sözleşme testi
   artık onu sınıyor.

Kabul kriterleri: Gerçek bir sıkıştırmada özet adayın gövdesinde görünüyor;
özetteki bir sır yazılmıyor (testi var); olay hiç gelmezse Faz 10 eskisi gibi
çalışıyor.

---

> **Faz 11–16, 2026-12-06'da eklendi.** Kaynak: o günkü depo ölçümü
> (`drift-versions.sh`, `doctor`, `gh release list`) ve iki dış araştırma.
> Ajanlar hakkındaki her cümle kural 7'ye tabidir: araştırma ikinci elden bir
> okumadır, kod yazmadan önce resmî belge yeniden okunur. Sıra önerisi
> 11 → 12 → 13; 14, 15 ve 16 birbirinden bağımsızdır ve önceliği kullanıcı
> belirler. Hiçbiri K1–K15'i değiştirmez; değiştirecek bir öneri ayrıca
> işaretlidir.

### Faz 11 — Yayın zincirini kapat

**Amaç:** Yayımlanmış sürümle kurulan sürümün aynı olması, ve bir ikilinin
eskidiğini bir insanın `--version` yazmasına gerek kalmadan söylemesi.

Adımlar:
1. `[SEN]` v0.1.11 ve v0.2.0 taslaklarını yayımla. `npm.yml` 0.2.0 için `E403`
   verecek, çünkü paketler elle yayımlandı (kayıt `01M4Q81J…`).
2. `[CLAUDE]` `npm.yml`: npm'de zaten bulunan bir sürüm hata değil, atlanır.
   Adım 1'den önce yapılırsa iş akışı yeşil biter.
3. `[CLAUDE]` `doctor` çalışan ikilinin sürümünü yazsın ve eskidiğini söylesin.
   Ağ çağrısı yok. İki işaret aday: depodaki en yeni `v*` etiketi, ve ikilinin
   tanımadığı bir kayıt tipi ya da ayar anahtarı.
4. `[CLAUDE]` Bu deponun bekleyen adayını `review` ile kapat.

Sorulacaklar: Adım 3'te hangi işaret, ya da ikisi birden?

Kabul kriterleri: GitHub'da "Latest" en yeni sürüm. `install.sh` temiz bir
makinede onu kuruyor ve checksum doğruluyor. `npm.yml` yeşil. Eski bir ikilinin
`doctor`'ı eskidiğini söylüyor, testi var.

---

### Faz 12 — Kaymayı kapat: doğrulanmış dört ajan

**Amaç:** `compatibility.md`'deki her "verified against" satırının bugün yine
doğru olması.

2026-12-06 ölçümü: Claude Code 2.1.296 → 2.1.337, Copilot CLI 1.0.91 → 1.0.121,
Gemini CLI 0.62.0 → 0.72.0, Cursor 2026.10.01 → 2026.12.04. Açık issue: "Agent
drift" (2026-11-30).

Adımlar:
1. `[CLAUDE]` Dört ajanın güncel resmî belgesini oku. Araştırmanın getirdiği,
   doğrulanması gereken iddialar:
   - Claude Code: yeni `Interrupt` ve `PreSkillShellCommand` olayları; döküm
     artık API isteklerinin sistem prompt'unu da kaydediyor (ayrıştırıcıyı ve
     maskelemeyi etkiler); belge `scratchpad_dir` ve `last_assistant_message`
     alanlarını sayıyor, ki ikisi de 2.1.296 yakalamasında yoktu (ADR-0026).
   - Copilot CLI: depo hook'ları klasör güveni istiyor (1.0.119); `preCompact`
     ve `transcriptPath` var.
   - **Doğrulanmadı:** "Cursor artık Grok Build" ve "Gemini CLI bireysel
     hesaplara kapandı, yerine farklı hook biçimli Antigravity CLI geldi". İki
     ajan da sürüm çıkarmaya devam ediyor, yani ikisi de önce resmî kaynaktan
     teyit edilir.
2. `[SEN]` Dört ajan için `./scripts/capture-agent-events.sh <ajan>`. Gemini
   için `GEMINI_API_KEY` gerekir.
3. `[CLAUDE]` `drift-payloads.sh` sonucuna göre eşlemeler, sözleşme testleri,
   `verified_against`, `compatibility.md`.
4. `[CLAUDE]` Cursor ya da Gemini başka bir ürüne dönüştüyse o ürün Faz 14'te
   yeni ajan olarak ele alınır; eski satır ne doğrulandığını söyleyerek kalır.

Kabul kriterleri: `drift-versions.sh` dört ajan için temiz, issue kapalı,
`doctor` "verified against this version" diyor.

---

### Faz 13 — Codex CLI'ı doğrula

**Amaç:** Hiç gerçek payload görmemiş tek eşlemeyi doğrulanmış hale getirmek.

Adımlar:
1. `[CLAUDE]` Güncel resmî belgeyi oku. Araştırmanın söylediği: belge
   `learn.chatgpt.com/docs/hooks`'ta; yollar `~/.codex/hooks.json`, güvenilen
   projede `.codex/hooks.json`, ya da `config.toml` içinde `[hooks]`; ve
   yönetilmeyen hook'lar `/hooks` ile onaylanana kadar **atlanıyor**, onay
   hook'un hash'ine bağlı. Ekim'deki "hiçbir şey ateşlemedi" sonucunun sebebi
   bu olabilir — denenmedi.
2. `[SEN]` Yakalama: hook onayı dahil.
3. `[CLAUDE]` Eşleme, sözleşme testi, kurulum talimatı. Döküm biçimi (rollout)
   belgede "kararlı arayüz değil" diye geçiyor; okunacaksa yeri ve biçimi
   gerçek dosyadan alınır.

Kabul kriterleri: Gerçek bir Codex oturumunda bilinen bir hata ipucu alıyor;
`verified_against` dolu.

---

### Faz 14 — Kapsamı genişlet

**Amaç:** Hook'u olan ama bugün yarım ya da hiç desteklenmeyen yerler.

Adımlar (birbirinden bağımsız):
1. Faz 10.1: PostCompact'a çevrildi (ADR-0029) ve Claude Code için
   kodlandı; gerçek bir `/compact` `[SEN]`. Codex CLI ve Copilot CLI'daki
   sıkıştırma olayları ayrıca doğrulanır.
2. Gemini döküm ayrıştırıcısı: Faz 12'nin yakalaması modele ulaşırsa.
3. MCP istemci doğrulaması: Copilot CLI, Gemini CLI ve Cursor
   `compatibility.md`'de "never connected". Bağlanıp `search` çalışırsa B
   katmanı gerçekten kazanılır.
4. Yeni ajanlar, Faz 7'nin döngüsüyle. Öneri sırası: Qwen Code ve Factory
   Droid (Claude biçimine yakın hook'lar, `transcript_path`), sonra Faz 12'de
   doğrulanırsa Antigravity CLI ve Grok Build. Crush, Junie ve Kiro'nun da
   hook'u var.

Sorulacaklar: Hangi yeni ajanlar ve hangi sırayla?

Kabul kriterleri: Her adım kendi ajanının `compatibility.md` satırını
doğrulanmış bir sürümle güncelliyor.

---

### Faz 15 — Dağıtım ve keşfedilebilirlik

**Amaç:** Kurulumun bir paket yöneticisi ya da pazar kadar uzakta olması.

Adımlar:
1. `[CLAUDE]` Homebrew tap formülü; winget ve scoop manifestleri. Hepsi
   release'in `SHA256SUMS`'ından üretilir. **Yazıldı (2026-12-12):**
   `scripts/manifests.sh vX.Y.Z` → `dist/packaging/` (formül, scoop,
   winget çok dosyalı 1.12.0); biçimler resmî belgelerden okundu, kaynaklar
   betiğin başında. Temiz makinede `brew`/`winget install` denenmedi; tap
   ve bucket depoları açılmadı `[SEN]`.
2. `[CLAUDE]` MCP registry için `server.json`. `[SEN]` yayımlamak.
   **Yazıldı (2026-12-12):** kökte `server.json` (şema 2025-12-11), npm
   wrapper'ında `mcpName`. Registry sahipliği npm'deki `package.json`'dan
   doğrular; 0.3.1 alansız yayımlandı, yani registry yayını en erken 0.3.2
   ile. `io.github.forgeprint/*` org sahibi (Owner) ister; cihaz akışı
   yalnız kişisel ad alanı veriyor — Actions OIDC ya da `read:org`'lu PAT.
3. `[SEN]` Claude Code resmî plugin pazarına başvuru.
4. `[CLAUDE]` CI testleri Windows ve macOS'ta da koşsun; proje iki sistemde
   geliştiriliyor, CI yalnız Ubuntu'da. **Yazıldı (2026-12-11):** `other-systems` işi,
   `macos-26` ve `windows-2025`'te `scripts/test.sh`.
5. `[CLAUDE]` README: ajanın yerleşik hafızasıyla (auto memory, Copilot
   Memory, Codex memories) birlikte nasıl yaşadığı. **Yazıldı (2026-12-12):** README "Alongside an
   agent's own memory"; olgular resmî belgelerden, Cursor için forum
   (Memories 2.1'de kaldırıldı; belge sayfası doğrulanmadı).

Sorulacaklar: Tap ve manifest depoları nerede açılsın?

Kabul kriterleri: `brew install` ve `winget install` temiz makinede çalışıyor;
CI üç sistemde yeşil.

---

### Faz 16 — Ürün derinliği

**Amaç:** Hafızanın zamanla doğru kalması ve iddiaların ikinci bir kişiyle
sınanması. Her madde kendi kararını ve ADR'sini ister.

Adımlar:
1. `[CLAUDE]` Bayat kayıt: kaydın andığı dosya ya da sembol artık yoksa
   işaretle; "faydasız kayıtlar zamanla dizinden düşer" sözünün bugünkü
   halini ölç. **Bitti (2026-12-11):** ADR-0031; `doctor` eksik dosya
   adı geçen kayıtları listeliyor, hiçbir kayıt düşürülmüyor. Söz bugün
   uygulanmamış: hiçbir kod kaydı düşürmüyor, fayda sinyali yok.
2. `[CLAUDE]` npm hata kodu belirsizliği: aynı kodu taşıyan farklı hatalar
   aynı parmak izini alıyor (kayıt `01M4Q81J…`). ADR-0025 değişir. **Bitti
   (2026-12-11):** ADR-0030; gerekçe parmak izine girdi, kod yalnız yedek.
3. `[SEN]` İkinci kişiyle ekip denemesi; Faz 6 adım 6 hiç sınanmadı. Kullanım
   kablolaması gün sıfırda (`team-trial.md`).
4. `[CLAUDE]` Komut metni maskelenmeden diske yazılıyor: `hook.go` başarısız
   komutu oturum durumuna (`state.Failed`) ve aday kuyruğuna
   (`candidate.Append`) `redact.Text`'ten geçirmeden yazıyor. Kayda giden
   yol (`store.Put`) maskeliyor; sızıntı yerel. SECURITY.md bunu kapsamda
   sayıyor. Önce test (komut satırında sır), sonra düzeltme. **Bitti
   (2026-12-11):** `candidate` paketinin her yazımı ve oturum durumu
   maskeliyor; MCP `propose` da bu yoldan geçtiği için kapandı.
5. `[CLAUDE]` Hata yolundaki enjeksiyonun token bütçesi yok: eşleşen her
   kayıt bir satır ekliyor. Bütçeye bağlansın mı, karar. **Bitti
   (2026-12-11):** `inject.error_budget_tokens`, varsayılan 200 (ADR-0016).
6. `[CLAUDE]` ADR-0018 örnek anahtar olarak `hook.timeout_ms` diyor, kod
   `hook.deadline_ms`. Belge koda uydurulur. **Bitti (2026-12-11).**
7. `[CLAUDE]` ADR-0007 hataların "yerel bir log"a yazıldığını söylüyor; kodun
   nereye yazdığı doğrulanacak, belge ya da kod düzeltilir. **Bitti
   (2026-12-11):** kod ADR'ye uyduruldu, `local/hook-errors.log` ve
   `doctor`.

Tartışmaya açık, önerilmiyor — her biri kilitli bir kararla çatışır:
- isteğe bağlı anlamsal arama (K3: yeni bağımlılık),
- inceleme için web arayüzü (K8: kalıcı servis yok),
- kayıtlardan SKILL.md önerisi (K8: model çağrısı; damıtmanın genişlemesi).

Kabul kriterleri: Adım 1 ve 2 için ADR yazılı ve testli; adım 3'ün raporu
`ilerleme.md`'de; adım 4'ün testi sırrın diske maskeli düştüğünü gösteriyor.

---

**Faz 17–19'un dayanağı.** 2026-12-11'de context-mode (`mksglu/context-mode`,
Elastic License 2.0) incelendi: araç çıktısını kısaltıp yerelde tutan bir
eklenti. Kendi canlı A/B ölçümü kazancın kesin olmadığını, ajanın kısaltılan
çıktıyı sık sık yeniden okuduğunu söylüyor; rakamlar ve kaynakları
`ilerleme.md`'nin aynı tarihli bölümünde, doğrulanmamış olarak. Bu yüzden
kısaltma bir kazanç değil, ölçülecek bir bahis: önce ölçüm, ölçüm "değmez"
derse orada biter. Oradan kod, eşik ya da metin alınmaz; yalnız fikir.

Önerilmeyenler ve nedeni: Read çıktısını kısaltmak (yeniden okuma yüksek,
çıktı biçimi belgesiz), WebFetch'i dizine almak (K13), ajanın betiğini
sandbox'ta koşturmak (kapsam dışı), prompt'a göre geçmişten getirmek
(ADR-0028), aramaya trigram ya da yazım düzeltmesi (16 kayıtta ölçülecek fark
yok).

### Faz 17 — Gölge ölçüm: araç çıktısı ne kadar yer tutuyor

**Amaç:** Hiçbir davranışı değiştirmeden kısaltmanın kazandırabileceği üst
sınırı görmek. Çıktının kendisi saklanmaz, yalnızca boyutu.

Adımlar:
1. `[CLAUDE]` Resmî belgeden doğrula ve gerçek payload yakala: `PostToolUse`
   girdisindeki `tool_response` hook'a kesilmiş mi geliyor, tam mı? 100.000
   karakter basan bir komutla dene; sonucu `testdata/agents/` altına koy.
   Claude Code büyük Bash çıktısını zaten dosyalıyor
   (`BASH_MAX_OUTPUT_LENGTH`); sınır ve davranış belgeden yeniden okunur.
2. `[CLAUDE]` Deftere yeni bir olay: araç adı, karakter sayısı, bayt sayısı,
   `hook_ms`. Çıktı metni yazılmaz. ADR: yeni defter olayı (K12 ile uyumlu).
3. `[CLAUDE]` `forgelore report`'a dağılım: 4.000 altı, 4.000–10.000,
   10.000–30.000, 30.000 üstü karakter; her dilimin toplam içindeki payı.
   Başarılı ve başarısız komutlar ayrı sayılır (`PostToolUseFailure` ayrı
   olay; en uzun çıktılar çoğunlukla orada).
4. `[SEN]` Bir–iki hafta kendi işinde kullan.
5. `[CLAUDE]` Sonucu `ilerleme.md`'ye yaz ve Faz 18 için karar iste.

Durum (2026-12-11): adım 2 ve 3 bitti (ADR-0032), bu depoda açık. Adım 1'in
belge yarısı okundu: başarısız komutta `tool_response` yok, yalnız
`error`, işaretle ortadan kırpılmış; başarılıda kırpılıp kırpılmadığı ve
`updatedToolOutput`'un başarısızda çalışıp çalışmadığı belgede yok.
Sorular cevaplandı: varsayılan kapalı, yalnız Bash.

Durum (2026-12-12): **adım 1 bitti.** 99.991 karakterlik yakalama
(`testdata/agents/claude-code/2.1.337/large-output/`): başarılıda
`stdout` ilk 30.000 karakter, tam boyut belgede olmayan
`persistedOutputSize`'da; eşleme bunu yeni isteğe bağlı `output_size`
anahtarıyla okuyor (ADR-0032 ek). Başarısızda `error` ~10.000 karakter,
önce 30.000'e sonra ortadan kesilmiş; 30.000 üstü bir hata ~30.000 görünür.
Sıradaki: adım 4 `[SEN]`.

Sorulacaklar:
- Gölge ölçüm varsayılan açık mı? Bugün başarılı komut deftere satır
  yazmıyor; açılırsa her Bash çağrısı bir satır yazar.
- Yalnız Bash mi, yoksa Read / WebFetch / MCP araçları da mı? İkincisi
  `hooks.json`'daki eşleştiriciyi genişletir (her araç çağrısında bir süreç);
  bu araçların `tool_response` biçimi belgede yok.

Kabul kriterleri: Rapor dağılımı gösteriyor; defterde çıktı metni yok (testi
var); hook süresi bütçenin içinde; kontrol kolu dahil hiçbir oturumun gördüğü
değişmedi.

---

### Faz 18 — Büyük Bash çıktısını yerinde kısaltma (yalnız Claude Code)

**Amaç:** Eşiği geçen Bash çıktısının tamamını yerelde tutup modele kısa bir
özet ve bir kimlik vermek. Varsayılan kapalı. **Faz 17 "değer" demeden
başlanmaz.**

Adımlar:
1. `[CLAUDE]` Belgeden doğrula ve gerçek sürümde dene:
   `hookSpecificOutput.updatedToolOutput` Bash'te çalışıyor mu, hangi
   sürümden beri, biçim yanlışsa ne oluyor? Başarısız komutta
   (`PostToolUseFailure`) çıktı değiştirilebiliyor mu? Değiştirilemiyorsa
   karar Faz 17'nin "başarılı" dilimine göre verilir.
2. `[CLAUDE]` ADR'ler (aşağıdaki soruların cevabıyla). Sonra eşleme
   formatına "çıktıyı değiştir" yanıt yolu (K5: veri olarak, eşleme sürümü 3).
3. `[CLAUDE]` Önce CLI (K6): `forgelore output show <kimlik>`, satır aralığı
   ve desenle. Forgelore'un kendi komutlarının çıktısı kısaltılmaz.
4. `[CLAUDE]` Özet modelsiz ve belirlenimci: `fingerprint.Scan`'in bulduğu
   tanı satırları, artı baş ve son. Prompt metni kullanılmaz.
5. `[CLAUDE]` Yazmadan önce `redact.Text`; boyut sınırı ve süre sonu (TTL).
6. `[CLAUDE]` Hata ya da süre aşımında çıktı olduğu gibi geçer (K7).
7. `[CLAUDE]` A/B: kontrol kolunda kısaltma yok. Deftere kısaltılan bayt,
   aynı komutun oturumda yeniden koşulması ve `output show` çağrıları.
8. `[SEN]` A/B açıkken gerçek kullanım; sonra `forgelore report`.

Sorulacaklar (her biri bir ADR; cevaplanmadan kod yazılmaz):
- **K9:** Ham çıktı markdown'dan türemiyor, "türetilmiş dizin" değil. Nerede
  durur, ne sayılır? (`.forgelore/local/` altında oturum önbelleği gibi.)
- **K13 ve SECURITY.md:** Saklanan kopya maskelenir; modele giden özet de
  maskelensin mi?
- **Eşik:** Faz 17'nin verisinden seçilir.
- **Saklama:** Ne kadar süre, en çok kaç MB?
- **MCP aracı:** Beşinci araç mı, yalnız CLI mi? Her şema her oturuma sabit
  token ekler.
- **README sözü:** "Ajanın yerleşik özelliklerini tekrarlamaz." Bu faz yalnız
  Claude Code'un dosyalama eşiğinin altını alır; sözle uyumlu mu?
- **Süre:** `hook.deadline_ms` 500 ve stdin sınırsız okunuyor. Büyük çıktıda
  bütçe yetmezse çıktı dokunulmadan mı geçsin?

Kabul kriterleri: Ölçüt **oturum başına dolar** (ADR-0019) ve yeniden
çalıştırma sayısıdır, "kurtarılan bayt" değil; fark anlamlı değilse rapor öyle
der. Sır içeren çıktı diske maskeli yazılıyor; depo boyut sınırını ve süre
sonunu aşmıyor; hata halinde çıktı değişmiyor (her birinin testi var).
Özellik kapalıyken davranış bugünküyle aynı.

---

### Faz 19 — Sıkıştırmadan sonra açık hatalar

**Amaç:** Bağlam sıkıştırıldıktan sonra, bu oturumda başarısız olup henüz
düzelmemiş komutları ve bilinen ipuçlarını küçük bir blokla geri vermek.
Bugün `PostCompact`'ta ajana hiçbir şey dönmüyor (ADR-0029). Bağımsız; Faz
10.1'in gerçek `/compact` yakalamasına dayanır.

Durum (2026-12-12): adım 1'in yakalama yarısı bitti. `claude -p --resume
<id> '/compact'` başsız çalışıyor; `PostCompact` `trigger: "manual"` ve
`compact_summary` ile geldi, ardından `SessionStart` `source: "compact"`
ve **aynı** `session_id` ile — yani başlık dizini bugün de yeniden enjekte
ediliyor. `SessionStart` bağlamının boyut sınırı belgeden okunmadı
(doğrulanmadı). Adım 2–4 bekliyor: önerilen yol, önce gerçek işten
birkaç özete bakmak (PostCompact artık onları aday olarak topluyor);
özetler açık hataları zaten taşıyorsa Faz 19 gereksiz.

Adımlar:
1. `[CLAUDE]` Belgeden doğrula ve gerçek bir `/compact` ile yakala:
   sıkıştırmadan sonra bağlama metin ekleyebilen olay `SessionStart`
   (`source: "compact"`) mı, alan sınırı ne? Oturum kimliği aynı kalıyor mu?
   Claude Code eşlemesinde `SessionStart` için kaynak ayrımı yok; başlık
   dizini bugün de yeniden enjekte ediliyor olabilir, bu da ölçülür.
2. `[CLAUDE]` ADR-0029'un değişikliği: sıkıştırma sonrası enjeksiyon.
3. `[CLAUDE]` Blok: açık hatalar (son başarısızlığı son başarısından yeni
   olan komutlar; `state.Failed` aynı komut başarılı olunca siliniyor), her
   biri tek satır; bilinen kayıt varsa kimliği. Bütçe:
   `inject.work_budget_tokens`. Çıkarımla bulunan hatalar (ADR-0022) alınmaz.
4. `[CLAUDE]` Deftere yazılır; kontrol kolunda enjekte edilmez.
5. `[SEN]` Gerçek bir sıkıştırmada dene.

Sorulacaklar:
- Claude'un kendi sıkıştırma özeti bu hataları zaten içeriyorsa tekrar olur.
  Önce birkaç gerçek özete bakılsın mı?
- Açık hata yoksa hiçbir şey enjekte edilmesin mi? (Öneri: edilmesin.)

Kabul kriterleri: Gerçek bir sıkıştırmadan sonra blok görünüyor ve bütçeyi
aşmıyor; açık hata yokken hiçbir şey enjekte edilmiyor; olay gelmezse bugünkü
davranış aynı.

---

### Faz 20 — Yayımlanan ölçüm: eşli kıyaslama

**Amaç:** "Tasarruf sağlıyor mu?" sorusuna yöntemi, ham satırları ve
dökümleriyle yayımlanmış bir cevap vermek; cevap "fark görülmedi" olsa da.
README'deki iddia bu sonuca bağlanır. ADR-0033. Faz 17–19'dan bağımsız:
onlar çıktıyı kısaltmanın değerini sorar, bu hatırlamanın.

Dayanağı 2026-12-14 araştırması (`ilerleme.md`): ürün ölçtüğünü söylüyor
ama yayımlanmış rakamı yok; defter otuz günde altı arama gördü.

Durum (2026-12-22): yöntem belgesi (`docs/measurement-method.md`), betik
(`scripts/bench-recall.sh`) ve sayaç düzeltmesi main'de. Altı çiftlik haiku
denemesi yalnız boyutlandırmaydı, hiçbir sonuca katılmaz.

Adımlar:
1. `[CLAUDE]` Betiğin varsayılan çıktı klasörünü `dist/` dışına al
   (`release.sh` `dist/`'i siler); deneme satırlarını taşı.
2. `[CLAUDE]` v0.3.3: tekrar eden hata sayacının düzeltmesi. `[SEN]` taslağı
   yayımla.
3. `[CLAUDE]` İkinci görev: ipucu olmadan da çözülebilen, ama cevabı hatanın
   gösterdiği dosyada olmayan. Görev kümesi, modeller (haiku ve sonnet, ayrı
   raporlanır) ve çift sayısı (görev × model başına 10) yöntem belgesine
   yazılır ve koşudan önce commit edilir. Belgeye eklenir: yarıda kesilen
   koşunun maliyeti alt sınırdır.
4. `[CLAUDE]` Ölçülmemiş her hücrede bir çiftlik boyutlandırma koşusu;
   açıklanır, sonuca katılmaz. Koşu sayısı ve tahmini maliyet sunulur.
5. `[SEN]` Sayılacak koşuyu rakamları görerek onayla. `[CLAUDE]` temiz
   commit'ten koş.
6. `[CLAUDE]` Sonucu satırları, ortamı ve dökümleriyle yayımla; README'den
   yöntem belgesine bağ ver, başlığı sonuca göre yaz; `CLAUDE.md` komut
   listesine betiği ekle.

Sorulacaklar:
- Yayımlanan dökümler nerede durur: depoda mı, release eki olarak mı?
  Boyutuna bağlı.
- Sonuç "fark görülmedi" çıkarsa README başlığı ne der?

Kabul kriterleri: Sayılacak koşudan önce görev kümesi, model ve çift sayısı
commit edilmiş; yayımlanan her rakamın satırı ve dökümü erişilebilir;
başarısız koşular sonuçta duruyor; her kolun çözdüğü koşu sayısı maliyetin
yanında; README yayımlanmış sonuçtan fazlasını söylemiyor.

---

## 5. Kullanıcıya ait işlerin özeti

| Faz | Senin yapacakların |
|---|---|
| 0 | Ad seçimi, depo açma, dal koruması, Go kurulumu |
| 2 | Gerçek hata örnekleri toplamak |
| 4 | Claude Code olay örneklerini toplamak |
| 6 | Ekip denemesi |
| 7 | Her ajanı kurup olay örneklerini toplamak |
| 8 | Yayın, imzalama kararı, Forgeprint marketplace kaydı |
| 10 | Döküm yakalama script'ini koşmak |
| 10.1 | Gerçek bir sıkıştırma olayı örneği toplamak |
| 11 | Taslak release'leri yayımlamak |
| 12 | Dört ajan için yakalama koşmak (Gemini için API anahtarı) |
| 13 | Codex yakalaması, hook onayı dahil |
| 14 | Her yeni ajanı kurup yakalama koşmak |
| 15 | MCP registry yayımı, plugin pazarı başvurusu |
| 16 | İkinci kişiyle ekip denemesi |
| 17 | Gölge ölçümle bir–iki hafta çalışmak |
| 18 | A/B açıkken gerçek kullanım (Faz 17 "değer" derse) |
| 19 | Gerçek bir sıkıştırmada denemek |
| 20 | v0.3.3 taslağını yayımlamak, sayılacak koşuyu onaylamak |

---

## 6. Bu dokümanın bakımı

Bu doküman proje boyunca kilitli kararların kaynağıdır. Bir kilitli karar değişirse önce bu dosya ve ilgili ADR güncellenir, sonra kod. Claude Code bu dosyayı değiştirmeden önce kullanıcıya sorar.
