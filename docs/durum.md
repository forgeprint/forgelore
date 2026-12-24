# Durum

Bu dosya **her adımın sonunda üzerine yazılır**: işler şu an nerede, sırada ne
var. Biten işin anlatısı burada durmaz; o `ilerleme.md`'de (kronolojik, yalnız
eklenir) ve ilgili `adr/` kaydındadır. Bir madde kapandığında buradan silinir.

Son güncelleme: **2026-12-24**, Plan'da Faz 20 satırı, Sırada ne var (adım 4
ve zincir düzeltmesi, ADR-0034) ve kayıt sayısı; Açık işler 2026-12-11.
Tablo 2026-12-06'da kaynağından ölçüldü (kaynak parantez içinde) ve o günden
beri yeniden koşulmadı. Bir satırı güncellerken kaynağı yeniden koş, ezberden
yazma.

| | |
|---|---|
| Son sürüm | **v0.3.3**: GitHub "Latest" (22 Aralık; `gh release list`), 7 dosya, hash ve attest doğrulandı. npm `latest` yedi pakette 0.3.3, sarmalayıcıda `mcpName` (kayıt defterine `curl`, 17:09Z). `server.json` 0.3.3 `main`'de (`bd49a18`). Homebrew tap 0.3.3 (`9e0c03c`) ve Scoop bucket 0.3.3 (`558a653`), 23 Aralık. MCP Registry 0.3.3 `isLatest` (kayıt defterine `curl`, 23 Aralık 13:16Z). winget 0.3.1 taslak PR'da |
| Kurulu ikili | `forgelore v0.3.3 darwin/arm64 go1.26.12`, Homebrew tap'ından (`brew upgrade`, `brew test` ve `brew audit --strict` çıkış 0; `forgelore --version`, 23 Aralık) |
| Kayıt şeması | 1 (`docs/record-format.md`) |
| Eşleme formatı | 2: `claude-code` ve `codex-cli`; diğer üçü 1 (`internal/agent/mappings/*.json`) |
| Ajanlar, doğrulanan → yayımlanan | Claude Code 2.1.337 **güncel** · Copilot CLI 1.0.121 **güncel** · Gemini CLI 0.62.0 → 0.72.0 · Cursor (Grok Build) 2026.12.04 **güncel** · Codex CLI 0.174.0 **güncel** (`./scripts/drift-versions.sh`) |
| Hata korpusu | 33 aile, sekiz araç (`testdata/errors/*/`) |
| Ajan payload'ları | 54 payload ve 7 döküm (`testdata/agents/*/*/`) |
| Bu deponun kendi hafızası | 17 kayıt: 7 fix, 10 decision; biri supersede edilmiş (`forgelore stats`, 2026-12-11) |
| İş hafızası hasadı | açık, bu makinede 1 döküm okundu (`forgelore doctor`) |
| A/B | kapalı: `control_percent: 0` (`.forgelore/config.yaml`) |
| Açık issue | "Agent drift: a mapping is behind a released version", 2026-11-30 (`gh issue list`) |
| Site | https://forgeprint.github.io/forgelore/ |

Yayım zinciri: etiket → `release.yml` derler, attest eder, **taslak** çıkarır;
taslağı bir insan yayımlayınca `npm.yml` paketleri release'ten indirip trusted
publishing ile yayımlar. v0.2.0'da bu zincir tamamlanmadı: paketler npm'e elle
yayımlandı, taslak yayımlanmadı.

## Plan

Faz 0–10 bitti. **Faz 10.1** PostCompact'a çevrildi (ADR-0029) ve kodu
yazıldı; kabul kriteri gerçek bir sıkıştırmayı bekliyor. **Faz 11–16** 2026-12-06'da eklendi (`plan.md`;
gerekçe `ilerleme.md`'nin aynı tarihli bölümünde):

| Faz | Konu | İlk adım |
|---|---|---|
| 11 | Yayın zincirini kapat | **bitti**; v0.3.0, v0.3.1, v0.3.2, v0.2.0 yayında; v0.1.11 taslağı silindi |
| 12 | Doğrulanmış dört ajanın kayması | **bitti**, Gemini hariç (kullanıcı kararı) |
| 13 | Codex CLI'ı doğrula | **bitti**: 0.174.0, ipucu modele ulaşıyor (`--probe`) |
| 14 | Kapsam: sıkıştırma özeti, Gemini dökümü, MCP istemcileri, yeni ajanlar | **sıkıştırma gerçek yakalamayla doğrulandı; dört ajanın MCP'si bağlandı** (2026-12-12); kalan Gemini dökümü, Qwen |
| 15 | Dağıtım: Homebrew, winget, MCP registry, plugin pazarı, çok sistemli CI | **depo içi işler bitti** (`manifests.sh`, `server.json`, README); kalan yayımlar `[SEN]` |
| 16 | Bayat kayıt, npm parmak izi belirsizliği, ekip denemesi; komut metnini maskeleme ve üç belge/kod tutarsızlığı | **adım 1, 2, 4–7 bitti** (2026-12-11; ADR-0030, 0031); kalan `[SEN]` ekip denemesi |
| 17 | Gölge ölçüm: araç çıktısının boyutu deftere | **adım 1–3 bitti** (ADR-0032 ek); kalan `[SEN]` 1–2 hafta kullanım, bu makinede Homebrew'dan kurulu sürümde açık |
| 18 | Büyük Bash çıktısını kısaltma (yalnız Claude Code) | Faz 17 "değer" demeden başlamaz |
| 19 | Sıkıştırmadan sonra açık hataları geri verme | adım 1'in yakalaması bitti; adım 2–4 gerçek özetlere bakılmasını bekliyor |
| 20 | Yayımlanan ölçüm: eşli kıyaslama (ADR-0033) | **adım 1–3 bitti**: çıktı `.bench/` altında; v0.3.3 dağıtıldı; ikinci görev (`generated-stale`) betikte, görev kümesi, modeller ve çift sayısı yöntem belgesinde. **Adım 4 bitti** (2026-12-24): 9 boyutlandırma koşusu, 0,49 $, dokuzu da çözdü; iki bulgu çıktı (aşağıda). Zincir bulgusu üründe düzeltildi (ADR-0034; **sürümü yok**, kurulu v0.3.3'te değil); sonnet'in kaydı kendi okuması `[SEN]` kararı bekliyor |

Faz 17–19 2026-12-11'de context-mode incelemesinden eklendi; rakamlar ve
kaynakları `ilerleme.md`'nin aynı tarihli bölümünde, doğrulanmamış.

## Açık işler

- **Kayıt sayısı 21** (`ls .forgelore/records | wc -l`, 24 Aralık); biri bugün yazıldı (`01MAKGHS5T…`) ve `01M47KN8KW…` onunla değiştirildi.
- **v0.3.0 yayında.** Mevcut kurulumlarda eski `local/candidates.jsonl` ve oturum durumu
  maskesiz kalabilir; bir sonraki `review` yazımında maskelenir, taşıma
  yok.
- **Homebrew tap yayında** (2026-12-13): `forgeprint/homebrew-tap`,
  `brew install forgeprint/tap/forgelore` bu makinede v0.3.1 kurdu, `brew
  test` geçti, `brew audit --tap forgeprint/tap` temiz. Bu makinedeki
  `forgelore` artık Homebrew'un: `~/.local/bin/forgelore` ona bir sembolik
  bağlantı (uygulamanın PATH'inde `/opt/homebrew/bin` yok, hook'lar onu
  bulsun diye); eski `install.sh` kopyası `~/.local/bin/forgelore.install-sh`. Her sürümde
  `./scripts/manifests.sh vX.Y.Z` çıktısındaki formül tap deposuna konur;
  0.3.2 tap'ta (3f6fe7c).
- **Scoop bucket yayında** (2026-12-13): `forgeprint/scoop-bucket`,
  `bucket/forgelore.json`; 0.3.2'de (8159903), hash'ler o sürümün
  `SHA256SUMS`'ından.
  Windows'ta `scoop install` henüz denenmedi; README/site satırı o denemeyi
  bekliyor.
- **winget PR'ı taslak:** microsoft/winget-pkgs#505318 (fork
  `aliosmanmho/winget-pkgs`, branch `forgeprint-forgelore-0.3.1`). Manifestler
  şablonun istediği 1.28.0 şemasında. CLA `agree` yorumu yazıldı. Kalan:
  Windows'ta `winget validate` + `winget install --manifest`, kutuları
  işaretlemek, `gh pr ready`. PR 0.3.1 için; 0.3.2 ayrı bir PR olur (PR başına
  tek sürüm), `dist/packaging/winget/.../0.3.2` hazır.
- `[SEN]` **Faz 15'in kalanı.** Yukarıdaki iki Windows denemesi, temiz bir
  makinede (Linux ya da Intel Mac) `brew install`.
- **Claude dizini bırakıldı** (2026-12-14, kullanıcı kararı): portal
  `command` hook'larını yalnız Verified organizasyonlardan alıyor (engelleyici;
  plugin'in tamamı hook). Verified için DNS TXT ile kanıtlanmış kendi alan adı
  ve Anthropic'in eşleştirdiği yasal ad + web sitesi gerekiyor; `forgeprint`'in
  alan adı yok (`github.io`). Plugin kendi pazarımızdan kurulur:
  `/plugin install forgelore --marketplace forgeprint/forgeprint`. Alan adı
  olursa: ikon (`.claude-plugin/icon.png`, ilk kayıtta alınır) ve plugin
  README'sinden `curl | bash` satırı (uyarı) ele alınır.
- **MCP Registry'de yayında** (2026-12-13): `io.github.forgeprint/forgelore`
  0.3.2, durum `active` (registry API `v0.1/servers?search=`). Yayım
  `.github/workflows/mcp-registry.yml` ile, elle tetiklenir, OIDC; çalıştırma
  49114074073. Her sürümde npm bittikten sonra `gh workflow run
  mcp-registry.yml`. Yerelde token yolu üç kez takıldı (boş `read -s`
  cihaz akışına düşüyor), o yüzden bırakıldı.
- **Faz 19 bekliyor:** önce gerçek işten birkaç sıkıştırma özetine bakılmalı
  (PostCompact artık onları aday olarak topluyor).
- `[SEN]` **Qwen Code yakalaması.** `npm install -g @qwen-code/qwen-code`,
  `qwen` ile giriş, sonra `./scripts/capture-agent-events.sh qwen-code`.
  Profil hazır; eşleme gerçek payload'lardan yazılacak.
- **Gemini CLI 0.62.0'da kaldı** (kullanıcı kararı, ücretli API anahtarı
  yok). Drift issue'su bu ve Codex yüzünden açık kalır.
- **Gemini CLI döküm ayrıştırıcısı yazılmadı**: modele ulaşan bir yakalama
  gerekiyor (kayıt `01M47KN8K9…`).

## Sırada ne var

**Faz 20** (`plan.md`, ADR-0033; kararlar `ilerleme.md`'nin 2026-12-22
bölümünde). Sayaç düzeltmesi, yöntem belgesi ve betik main'de ve push
edildi. `c3ae172` ve `6d71dd7` için CI'da `ci`, `latest-go` ve
`windows-2025` yeşil; `macos-26` işi ikisinde de iptal oldu (ilkinde koşucu
bulunamadı, ikincisinin gerekçesi okunmadı) ve yeniden koşturulmadı, yani
bu commit'ler CI'da macOS'ta doğrulanmadı. Adım 1 bitti: betik `.bench/` altına yazıyor, deneme
satırları orada (`release.sh` `dist/`'i siler). Betik adım 3'ten sonra ücretli yoldan uçtan uca koştu
(adım 4, `c3ae172`); oturumsuz denetimler (`--check-fixture`, iki görev)
geçiyor. Sıra:

2. v0.3.3 (sayaç düzeltmesi; yayındaki v0.3.2 raporda yanlış rakam
   gösteriyordu). Yayında. `manifests.sh v0.3.3` koştu, npm yedi pakette 0.3.3.
   Homebrew tap 0.3.3'te, bu makinede kurulu; Scoop bucket 0.3.3'te
   (Windows'ta denenmedi); MCP Registry 0.3.3. Bitti.
3. İkinci görev `generated-stale` (bayat üretilmiş tablo); görev kümesi,
   modeller (`claude-haiku-5-5`, `claude-sonnet-5-6`), çift sayısı (hücre
   başına 10) ve raporlama kuralları yöntem belgesinde. Bitti.
4. Boyutlandırma bitti (2026-12-24, `.bench/sizing-*`, commit edilmez):
   9 koşu, toplam 0,49 $ (tavan 4,50 $), dokuzu da çözdü, hiçbiri yarıda
   kesilmedi. İkinci görev ipuçsuz çözülüyor. CLI 2.1.337
   `claude-sonnet-5-6` için `unrecognized_model` uyarısı basıyor ama
   koşuyor; dökümde faturalanan model o ad, `costBasis` `list`. Fiyatın
   kendisi ayrıca denetlenmedi. Sayılacak koşudan önce `[SEN]` kararı
   bekleyen iki bulgu (ayrıntı `ilerleme.md` 2026-12-24):
   - sonnet dört kontrol koşusunun dördünde kaydı dosyadan kendi okudu;
     bu hücrelerde kontrol kolu "kayıtsız" değil.
   - `go test ./... 2>&1; git ls-files` gibi, düşen komutun zincirin sonunda
     olmadığı biçimlerde parmak izi son komuta (`git`) yazılıyor ve kayıt
     bulunmuyordu; sonnet'in altı koşusunun dördünde ilk komut bu biçimdeydi.
     **Düzeltildi (ADR-0034):** parmak izi aynı, arama
     zincirdeki öbür araçları da deniyor. Eski ve yeni ikili dökümlerde
     karşılaştırıldı: dört kaçak bulunuyor, başka yeni eşleşme yok, hiçbir
     parmak izi değişmedi. `test.sh`, `crosscheck.sh`, `gitleaks.sh` temiz.
     Gerçek bir ajan oturumunda denenmedi. Kalan: sürüm (v0.3.4) kararı;
     yöntem belgesine aletin
     boyutlandırmadan sonra değiştiğinin yazılması; yeniden boyutlandırma
     (ücretli) kararı. Kayıt tarafı onarılmadı: zincirden yazılan kayıt hâlâ
     son halkaya anahtarlanıyor (ADR-0034'te sınır).
5. `[SEN]` onayıyla sayılacak koşu (84 koşu; koşu başına tavan 0,50 $, en
   kötü durumda 42 $; dokuz koşudan tahmin yaklaşık 3 $, tahmin tavan
   değil). Sonnet bulgusu karara bağlanmadan ve zincir düzeltmesi
   yayımlanıp yöntem belgesine yazılmadan koşulmaz.
6. Sonuç yayımlanır; README başlığı ancak o zaman değişir.

Bundan bağımsız, veri bekleyenler: bu depoda bir–iki hafta normal çalış
(Faz 17 adım 4), sonra `forgelore report` ve Faz 18 kararı. Aynı sürede
biriken sıkıştırma özetleri Faz 19'u karara bağlar.

2026-12-14 araştırma raporu (`reports/Forgeprint projeleri için yenilik
fikirleri.md`, yalnız bu makinede) Faz 20'nin dayanağı; diğer önerileri
plana girmedi.
