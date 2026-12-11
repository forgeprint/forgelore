# Durum

Bu dosya **her adımın sonunda üzerine yazılır**: işler şu an nerede, sırada ne
var. Biten işin anlatısı burada durmaz; o `ilerleme.md`'de (kronolojik, yalnız
eklenir) ve ilgili `adr/` kaydındadır. Bir madde kapandığında buradan silinir.

Son güncelleme: **2026-12-11**, Plan, Açık işler, Sırada ne var ve kayıt sayısı.
Tablo 2026-12-06'da kaynağından ölçüldü (kaynak parantez içinde) ve o günden
beri yeniden koşulmadı. Bir satırı güncellerken kaynağı yeniden koş, ezberden
yazma.

| | |
|---|---|
| Son sürüm | **v0.2.0**: npm `latest` 0.2.0 (5 Aralık, `npm view forgelore dist-tags`). GitHub release'i **taslak**; "Latest" hâlâ v0.1.10 (6 Aralık, `gh release list`) |
| Kurulu ikili | `forgelore v0.2.0 darwin/arm64 go1.26.9` (`forgelore --version`) |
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
| 11 | Yayın zincirini kapat | **kod tarafı bitti**; kalan `[SEN]` taslak işi, aşağıda |
| 12 | Doğrulanmış dört ajanın kayması | **bitti**, Gemini hariç (kullanıcı kararı) |
| 13 | Codex CLI'ı doğrula | **bitti**: 0.174.0, ipucu modele ulaşıyor (`--probe`) |
| 14 | Kapsam: sıkıştırma özeti, Gemini dökümü, MCP istemcileri, yeni ajanlar | **sıkıştırma özeti kodlandı**, gerçek `/compact` bekliyor; **MCP sondası yazıldı**; Codex bağlandı, Copilot ve Cursor bekliyor |
| 15 | Dağıtım: Homebrew, winget, MCP registry, plugin pazarı, çok sistemli CI | **CI Linux, macOS ve Windows'ta yeşil** (2026-12-11); kalanı depo kararı ister |
| 16 | Bayat kayıt, npm parmak izi belirsizliği, ekip denemesi; komut metnini maskeleme ve üç belge/kod tutarsızlığı | **adım 1, 2, 4–7 bitti** (2026-12-11; ADR-0030, 0031); kalan `[SEN]` ekip denemesi |
| 17 | Gölge ölçüm: araç çıktısının boyutu deftere | **adım 2–3 bitti** (ADR-0032), bu depoda açık; kalan `[SEN]` 100.000 karakterlik yakalama ve 1–2 hafta kullanım |
| 18 | Büyük Bash çıktısını kısaltma (yalnız Claude Code) | Faz 17 "değer" demeden başlamaz |
| 19 | Sıkıştırmadan sonra açık hataları geri verme | gerçek `/compact` yakalamasına dayanır |

Faz 17–19 2026-12-11'de context-mode incelemesinden eklendi; rakamlar ve
kaynakları `ilerleme.md`'nin aynı tarihli bölümünde, doğrulanmamış.

## Açık işler

- **`main`'de olup sürümde olmayanlar çoğaldı.** v0.2.0'dan beri:
  PostCompact, Codex discover düzeltmesi, maskeleme, hata bütçesi, hook
  hata log'u, ADR-0030 (npm gerekçesi), ADR-0031 (eksik dosyalı kayıtlar),
  `npm.yml`'in eski hat koruması. Hepsi bir sürüm bekliyor; `npm.yml`
  koruması gerçek bir yayımda sınanmadı. Mevcut kurulumlarda eski
  `local/candidates.jsonl` ve oturum durumu maskesiz kalabilir; dosya bir
  sonraki `review` yazımında maskelenir, taşıma yok.

- **Gölge ölçüm veri toplamıyor, kurulu ikili eski.** Bu depoda
  `measure.output_sizes: true`, ama hook'lar v0.2.0'ı koşuyor. Yeni bir
  sürüm ya da `main`'den kurulum gerekiyor; Faz 17 adım 4 ondan sonra
  başlar.
- `[SEN]` **Taslaklar, sırası ve tehlikesiyle.** `release` olayı etiketin
  commit'indeki `npm.yml`'i koşar, yani bugünkü düzeltme bu iki taslağa
  yetişmez (`ilerleme.md`, 2026-12-06 Faz 11).
  - **v0.2.0'ı yayımla**, "Set as the latest release" işaretli. `npm.yml`
    ilk pakette `E403` ile kırmızı biter; npm'de hiçbir şey değişmez.
  - **v0.1.11'i normal sürüm olarak yayımlama.** 0.1.11 npm'de yok; eski
    iş akışı onu yayımlar ve npm `latest`'i 0.2.0'dan 0.1.11'e geri gider.
    Taslağı sil, ya da yayımlanacaksa "pre-release" işaretle (`npm.yml`
    ön sürümü atlar).
- `[SEN]` **Gerçek bir sıkıştırma.** Eklenti kuruluyken bir Claude Code
  oturumunda `/compact`, sonra `forgelore review`: özet o oturumun iş
  adayında görünmeli. Sözleşme testinde `claude-code/PostCompact` örneksiz
  listede; yakalama betiği sıkıştırma tetikleyemiyor, korpusa alma yolu
  karar bekliyor.
- `[SEN]` **MCP sondası, kalan iki ajan.** `./scripts/probe-mcp.sh
  copilot-cli` ve `cursor`; her biri bir model oturumu harcar. Codex
  0.174.0 bağlandı (discover düzeltmesinden sonra), `session` geçmiyor.
- **Codex'in MCP'si bir sürüm bekliyor.** Düzeltme (`0c163c4`) yalnız
  `main`'de; v0.2.0'la Codex sunucuyu sessizce bırakır. PostCompact da
  yalnız `main`'de. Taslak release kararıyla birlikte düşünülmeli.
- **Codex'in katmanı.** Hook, MCP ve CLI üçü de doğrulandı; tablo hâlâ B
  diyor. A'ya çıkması karar bekliyor.
- `[SEN]` **Qwen Code yakalaması.** `npm install -g @qwen-code/qwen-code`,
  `qwen` ile giriş, sonra `./scripts/capture-agent-events.sh qwen-code`.
  Profil hazır; eşleme gerçek payload'lardan yazılacak.
- **Gemini CLI 0.62.0'da kaldı** (kullanıcı kararı, ücretli API anahtarı
  yok). Drift issue'su bu ve Codex yüzünden açık kalır.
- **Gemini CLI döküm ayrıştırıcısı yazılmadı**: modele ulaşan bir yakalama
  gerekiyor (kayıt `01M47KN8K9…`).

## Sırada ne var

Faz 11 (kod), 12 (Gemini hariç) ve 13 bitti; Faz 14'ün sıkıştırma özeti
kodlandı, gerçek `/compact` `[SEN]`. MCP sondası yazıldı, Codex'le
geçti; Copilot ve Cursor `[SEN]`. Qwen Code'un
yakalama profili hazır, yakalama `[SEN]`; sonra eşleme. Ardından 15, 16
ya da 17. Faz 16'nın kod adımları bitti; Faz 17 sürüyor. `[SEN]` taslak
release'ler hâlâ bekliyor.
