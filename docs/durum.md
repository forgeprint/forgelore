# Durum

Bu dosya **her adımın sonunda üzerine yazılır**: işler şu an nerede, sırada ne
var. Biten işin anlatısı burada durmaz; o `ilerleme.md`'de (kronolojik, yalnız
eklenir) ve ilgili `adr/` kaydındadır. Bir madde kapandığında buradan silinir.

Son güncelleme: **2026-12-06**. Aşağıdaki her satır kaynağından ölçüldü;
kaynak parantez içinde. Bir satırı güncellerken kaynağı yeniden koş, ezberden
yazma.

| | |
|---|---|
| Son sürüm | **v0.2.0**: npm `latest` 0.2.0 (5 Aralık, `npm view forgelore dist-tags`). GitHub release'i **taslak**; "Latest" hâlâ v0.1.10 (6 Aralık, `gh release list`) |
| Kurulu ikili | `forgelore v0.2.0 darwin/arm64 go1.26.9` (`forgelore --version`) |
| Kayıt şeması | 1 (`docs/record-format.md`) |
| Eşleme formatı | 2: `claude-code` ve `codex-cli`; diğer üçü 1 (`internal/agent/mappings/*.json`) |
| Ajanlar, doğrulanan → yayımlanan | Claude Code 2.1.296 → 2.1.337 · Copilot CLI 1.0.91 → 1.0.121 · Gemini CLI 0.62.0 → 0.72.0 · Cursor 2026.10.01 → 2026.12.04 · Codex CLI hiç → 0.174.0 (`./scripts/drift-versions.sh`) |
| Hata korpusu | 33 aile, sekiz araç (`testdata/errors/*/`) |
| Ajan payload'ları | 31 payload ve 3 döküm (`testdata/agents/*/*/`) |
| Bu deponun kendi hafızası | 15 kayıt: 7 fix, 8 decision (`forgelore stats`); kuyrukta 1 `work` adayı (`forgelore doctor`) |
| İş hafızası hasadı | açık, bu makinede 1 döküm okundu (`forgelore doctor`) |
| A/B | kapalı: `control_percent: 0` (`.forgelore/config.yaml`) |
| Açık issue | "Agent drift: a mapping is behind a released version", 2026-11-30 (`gh issue list`) |
| Site | https://forgeprint.github.io/forgelore/ |

Yayım zinciri: etiket → `release.yml` derler, attest eder, **taslak** çıkarır;
taslağı bir insan yayımlayınca `npm.yml` paketleri release'ten indirip trusted
publishing ile yayımlar. v0.2.0'da bu zincir tamamlanmadı: paketler npm'e elle
yayımlandı, taslak yayımlanmadı.

## Plan

Faz 0–10 bitti; Faz 10'dan açık kalan yalnız **Faz 10.1** (PreCompact), ve o
Faz 14'ün ilk adımı oldu. **Faz 11–16** 2026-12-06'da eklendi (`plan.md`;
gerekçe `ilerleme.md`'nin aynı tarihli bölümünde):

| Faz | Konu | İlk adım |
|---|---|---|
| 11 | Yayın zincirini kapat | `npm.yml` yayımlanmış sürümü atlasın; `[SEN]` taslakları yayımla |
| 12 | Doğrulanmış dört ajanın kayması | resmî belgeleri oku; `[SEN]` yakalama |
| 13 | Codex CLI'ı doğrula | hook onayı (`/hooks`) dahil yakalama |
| 14 | Kapsam: PreCompact, Gemini dökümü, MCP istemcileri, yeni ajanlar | kullanıcı seçer |
| 15 | Dağıtım: Homebrew, winget, MCP registry, plugin pazarı, çok sistemli CI | kullanıcı seçer |
| 16 | Bayat kayıt, npm parmak izi belirsizliği, ekip denemesi | her biri ADR ister |

## Açık işler

- `[SEN]` **v0.2.0 ve v0.1.11 taslaklarını yayımlamak.** Faz 11 adım 2
  önce yapılırsa `npm.yml` 0.2.0'ın zaten npm'de olmasına takılmaz.
- **Faz 11 adım 3 kararı:** `doctor` ikilinin eskidiğini hangi işaretle
  söylesin — git etiketi, tanınmayan tip/ayar, ya da ikisi.
- **Doğrulanmamış iki iddia** (Faz 12 adım 1): Cursor'ın Grok Build'e, Gemini
  CLI'ın Antigravity CLI'a dönüştüğü.
- **Gemini CLI döküm ayrıştırıcısı yazılmadı**: modele ulaşan bir yakalama
  gerekiyor (kayıt `01M47KN8K9…`).

## Sırada ne var

Önerilen: Faz 11. Kullanıcı onaylayınca başlanır.
