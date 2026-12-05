# Durum

Bu dosya **her adımın sonunda üzerine yazılır**: işler şu an nerede, sırada ne
var. Biten işin anlatısı burada durmaz; o `ilerleme.md`'de (kronolojik, yalnız
eklenir) ve ilgili `adr/` kaydındadır. Bir madde kapandığında buradan silinir.

Son güncelleme: **2026-12-05**. Aşağıdaki her satır o gün kaynağından
ölçüldü; kaynak parantez içinde. Bir satırı güncellerken kaynağı yeniden koş,
ezberden yazma.

| | |
|---|---|
| Son sürüm | **v0.2.0**: etiket `666c97e` (`git tag`), npm'de yedi paket ve `latest` 0.2.0 (`npm view forgelore dist-tags`). GitHub release'i **taslak**; GitHub'da "Latest" hâlâ v0.1.10 (`gh release list`) |
| Kayıt şeması | 1 (`docs/record-format.md`) |
| Eşleme formatı | 2: `claude-code` ve `codex-cli`; diğer üçü 1 (`internal/agent/mappings/*.json`) |
| Ajanlar | Claude Code 2.1.296 **A** · Copilot CLI 1.0.91 **B** · Gemini CLI 0.62.0 **B** · Cursor 2026.10.01 **B** · Codex CLI doğrulanmamış (`docs/compatibility.md`, eşlemelerin `verified_against` alanı) |
| Hata korpusu | 33 aile, sekiz araç (`testdata/errors/*/`) |
| Ajan payload'ları | 31 payload ve 3 döküm, yedi ajan sürümünden (`testdata/agents/*/*/`) |
| Bu deponun kendi hafızası | 15 kayıt: 7 fix, 8 decision, biri superseded (`forgelore stats`) |
| A/B | kapalı: `control_percent: 0` (`.forgelore/config.yaml`) |
| Dal | `instruction-layer`, `main`'den ayrıldı, push edilmedi. `main` de `origin/main`'den üç commit ileride (`git status -sb`) |
| Site | https://forgeprint.github.io/forgelore/ |

Yayım zinciri: etiket → `release.yml` derler, attest eder, **taslak** çıkarır;
taslağı bir insan yayımlayınca `npm.yml` paketleri release'ten indirip trusted
publishing ile yayımlar. v0.2.0'da bu zincir tamamlanmadı: paketler npm'e elle
yayımlandı, taslak yayımlanmadı.

## Açık işler

- `[SEN]` **v0.2.0 ve v0.1.11 taslaklarını yayımlamak.** Yayımlanana kadar
  `scripts/install.sh` v0.1.10 kurar, çünkü `/releases/latest`'e bakıyor.
  Dikkat: yayımlamak `npm.yml`'i tetikler ve 0.2.0 npm'de zaten var; aynı
  sürümü yeniden yayımlamak `E403` verir (kayıt `01M4Q81J…`). İş akışının
  kırmızı bitmesi beklenir, denenmedi.
- `[SEN]` **`main`'i push etmek.** Üç commit (`c43d5c5`, `abd8205`, `0021fe9`)
  12 Ekim'deki push'tan sonra, npm yayımı sırasında atıldı. `site/` `main`'e
  push edilince yayına girer.
- `[SEN]` **`instruction-layer` dalını `main`'e almak** (ileri sarma yeter).
- **`doctor` kendi ikilisinin eskidiğini söylemiyor.** Öneri, karar bekliyor:
  `ilerleme.md`, 2026-12-05 bölümü.
- **Codex CLI** bilerek `unverified`: engel erişim değil, `hooks.json`'ın yeri
  ve biçimi. `ilerleme.md`'deki Codex bölümüne bak.
- **Gemini CLI döküm ayrıştırıcısı yazılmadı**: modele ulaşan bir yakalama
  gerekiyor ve Gemini'nin girişi bu makinede çalışmıyor (kayıt `01M47KN8K9…`).
- **Faz 10'un kalanı burada doğrulanmadı.** 11 Ekim notu açık olarak adım 6,
  7, 8, 10 ve Faz 10.1'i sayıyor; 12 Ekim bölümleri bir kısmını kapatıyor.
  Faz 10'a dönmeden önce `plan.md`'deki adım listesini `ilerleme.md`'nin 11 ve
  12 Ekim bölümleriyle karşılaştır ve bu maddeyi gerçek listeyle değiştir.

## Sırada ne var

Kullanıcı karar verecek. 12 Ekim'den 5 Aralık'a kadar depoda commit yok.
