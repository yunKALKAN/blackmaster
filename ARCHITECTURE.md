# BLACKMASTER Architecture v3.2 (FROZEN) - PRODUCT CONSTITUTION v1.0

Bu doküman, MIOS ve MIGE projelerinin mimari sözleşmesidir. Tüm geliştirme süreçlerinde referans olarak kullanılır.

**Maturity Level:** Foundation Ready (Sprint 24 itibarıyla)
**Architecture Baseline:** v2.0 (Kilitlendi)
**Architecture Version:** v3.2 (FROZEN)
**Product Version:** MIOS v0.1.0 (Sprint 25 başlangıcı)
**Development Mode:** Ürün Geliştirme (Framework geliştirme tamamlandı)
**Development Style:** Manifest Merkezli (Decision 006)
**Focus:** Sprint = Tek Teslimat
**Product Constitution:** v1.0

## 1. BLACKMASTER Architecture Baseline v2.0 (Kilitlendi)

Bu katmanlar artık referans mimaridir ve değiştirilemez.

```
L0  Platform
──────────────────────────────────────
Bootstrap
Kernel
Runtime
Container
Plugin

L1  Infrastructure
──────────────────────────────────────
Blockchain Core
Security
Configuration
Metrics
Logging

L2  Domain Foundation
──────────────────────────────────────
Control Plane
Wallet Registry
Treasury

L3  Business Engines
──────────────────────────────────────
Payment Engine

L4  Business Services
──────────────────────────────────────
Payroll
Reporting
Audit

L5  Interfaces
──────────────────────────────────────
CLI
API
Dashboard
SDK
```

**Katman Sorumlulukları:**

- **L0 - Platform:** Bootstrap, Kernel, Runtime, Container, Plugin
- **L1 - Infrastructure:** Blockchain Core, Security, Configuration, Metrics, Logging
- **L2 - Domain Foundation:** Control Plane, Treasury, Wallet Registry
- **L3 - Business Engines:** Payment Engine
- **L4 - Business Services:** Payroll, Reporting, Audit
- **L5 - Interfaces:** CLI, API, Dashboard, SDK

## 2. BLACKMASTER PRODUCT CONSTITUTION v1.0

**Tarih:** 2026-07-08
**Durum:** AKTİF - KİLİTLENMİŞ

### Değişmeyecek Kurallar

#### 1. Architecture Frozen

```text
Architecture : v3.2
Status       : FROZEN
```

Yeni domain eklenmeyecek.
Yeni katman eklenmeyecek.
Foundation değişmeyecek.

#### 2. Sprint = Tek Özellik

Yanlış:
```text
Sprint 25
Wallet
Treasury
Control Plane
Manifest
Descriptor
CLI
```

Doğru:
```text
Sprint 25
mios wallet list
```

Tek hedef.

#### 3. Çalışan Ürün Önceliklidir

Her sprint sonunda şu soru sorulacak:
> **"Kullanıcı bugün dün yapamadığı hangi komutu çalıştırabiliyor?"**

Eğer cevap yoksa sprint başarılı değildir.

## 3. BLACKMASTER Development Constitution

Bugünden itibaren her yeni modül şu kurallara uyacak:

### Kural 1: Domain Bağımsızlığı
Her Domain bağımsız olacak. Ters bağımlılık olmayacak.

```text
Payroll → Payment → Treasury → Blockchain Core
```

### Kural 2: RPC Gizliliği
Hiçbir Domain RPC bilmeyecek. Sadece Blockchain Core bilecek.

### Kural 3: Wallet Address Gizliliği
Hiçbir Domain Wallet Address bilmeyecek. Wallet Registry çözecek.

### Kural 4: Program ID Gizliliği
Hiçbir Domain Program ID bilmeyecek. Control Plane sağlayacak.

### Kural 5: Logger DI
Hiçbir Domain Logger oluşturmayacak. DI Container sağlayacak.

## 3. BLACKMASTER Decision 006

**Tarih:** 2026-07-08
**Konu:** Domain Ayrımı - Wallet, Treasury, Payment

### Karar

Treasury bir "Wallet Manager" değildir. Treasury artık gerçek bir Domain'dir.

### Treasury Domain Görevleri

Treasury'nin görevi:
- ❌ Para göndermek değil
- ❌ Wallet üretmek değil
- ❌ RPC konuşmak değil

Treasury'nin görevi:
```text
Treasury
    │
    ├── Assets
    ├── Vaults
    ├── Budgets
    ├── Policies
    ├── Allocations
    └── Accounting State
```

### Payment Ayrı Domain

Payment artık ayrı bir Domain:
```text
Payment
    ↓
Transaction Builder
    ↓
Signer
    ↓
Proposal
    ↓
Executor
    ↓
Receipt
```

Treasury bu katamana sadece talimat verir.

### Wallet Registry Ayrı Domain

Wallet Registry artık Treasury'nin içinde değil, bağımsız bir Domain:
```
internal/wallet/
├── registry.go
├── resolver.go
├── wallet.go
├── labels.go
└── permissions.go
```

**Sebep:** Onlarca wallet (HAZINE, REZERV, NFT, PROXY, IMPORT...) olacak ve bu liste büyüyecek. Wallet Registry bağımsız olmak zorunda.

### Yeni Bağımlılık Grafiği

```
Control Plane
        │
        ▼
Wallet Registry
        │
        ▼
Blockchain Core
        │
        ▼
Treasury
        │
        ▼
Payment
        │
        ▼
Payroll
        │
        ▼
Reporting
        │
        ▼
Audit
```

### Neden Bu Önemli?

İleride:
- Solana Treasury
- EVM Treasury
- Bitcoin Treasury

aynı Wallet Registry'yi kullanabilecek. Wallet katmanını Treasury'nin içine koyarsak bu esnekliği kaybederiz.

### Manifest Merkezli Geliştirme

Artık proje "kod merkezli" değil, **manifest merkezli** olacak.

Her Domain'de şu dosya bulunacak:
```
manifest.go
```

Örnek:
```go
type Manifest struct {
    Name        string
    Version     string
    Dependencies []string
}
```

Bu sayede ileride plugin sistemi ve servis keşfi çok daha kolay olur.

## 4. Architecture Freeze v3.2

**Tarih:** 2026-07-08
**Durum:** DONDURULDU

### Karar

v3.2 mimarisini donduruyoruz. Yeni Decision yazılmayacak. Yeni katman eklenmeyecek. Yeni klasör eklenmeyecek.

### Sebebi

> **Doküman üretim hızımız, çalışan özellik üretim hızımızı geçti.**

Enterprise projelerde bu "analysis paralysis" durumuna dönüşebilir.

### Yeni Focus

Artık odak **çalışan özellik**.

### Yeni Çalışma Şekli

**Eski:** %70 mimari, %30 kod
**Yeni:** %20 mimari, %80 çalışan kod

### Her Sprint Sonunda 4 Soru

1. `go build ./...` geçiyor mu?
2. CLI'da yeni bir komut gerçekten çalışıyor mu?
3. Çıktı gerçek veriye dayanıyor mu (veya açıkça mock olduğu belirtiliyor mu)?
4. Testler yeşil mi?

### Başarı Ölçütü

> **"Proje müdürü bu sprint sonunda terminalde yeni hangi komutu çalıştırabiliyor?"**

Bu ölçüt bizi sürekli gerçek ürüne yaklaştırır ve ekiplerin beklediği somut ilerlemeyi gösterir.

## 5. BLACKMASTER Release Policy v1.0

**Tarih:** 2026-07-08
**Durum:** AKTİF

### İki Sürüm Hattı

#### 1. Architecture Version

```text
Architecture : v3.2
Status       : FROZEN
```

Bu sürüm ancak şu durumlarda değişir:
- Yeni domain
- Dependency değişimi
- Katman değişimi

Aksi halde yıllarca aynı kalabilir.

**Değişim Sıklığı:** Nadir (aylar/yıllar)

#### 2. Product Version

```text
MIOS

v0.1.0 (Sprint 25)

↓

v0.2.0 (Sprint 26)

↓

v0.3.0 (Sprint 27)
```

Bu ise kullanıcıya görünen üründür. Her Sprint artacaktır.

**Değişim Sıklığı:** Her sprint

### Release Policy Önemi

Bu ayrım önemlidir çünkü sürekli mimari versiyonu artırmak, sürüm numaralarının gerçek ürün ilerlemesini yansıtmasını engeller.

## 7. BLACKMASTER Constitution v1.0

**Tarih:** 2026-07-08
**Durum:** AKTİF

### İki Evre Ayrımı

Bugüne kadar "mimari" kurduk. Bugünden itibaren **ürün geliştiriyoruz**. Bu iki evreyi birbirinden ayırıyoruz.

```text
PHASE A (Tamamlandı)

Architecture
Foundation
Bootstrap
Kernel
Runtime
Blockchain Core

STATUS : COMPLETE

────────────────────────────────────────────

PHASE B (Başlıyor)

Product Development

STATUS : ACTIVE
```

### Anlamı

- **PHASE A:** Mimari ve altyapı kurulumu tamamlandı
- **PHASE B:** Artık ürün geliştirme aşaması, çalışan komutlar odak

### Kural

Bu ayrım kesin olarak ayrılır. PHASE A'da yeni karar alınmaz, PHASE B'de mimari değiştirilmez.

## 8. BLACKMASTER Decision 007

**Tarih:** 2026-07-08
**Konu:** Manifest + Descriptor Sistemi

### Karar

Domain Manifest tek başına yeterli değil. Enterprise sistemlerde **Manifest + Descriptor** birlikte kullanılır.

### Manifest (Statik Bilgi)

Manifest statik bilgidir:
```go
type Manifest struct {
    Name        string
    Version     string
    Author      string
    Dependencies []string
    Capabilities []string
}
```

### Descriptor (Runtime Bilgi)

Descriptor runtime bilgisidir:
```go
type Descriptor struct {
    State           string
    Healthy         bool
    StartedAt       time.Time
    Metrics         *Metrics
    BuildVersion    string
    GitCommit       string
    LastHealthCheck time.Time
}
```

### Dosya Yapısı

Her Domain'de:
```
internal/wallet/
├── manifest.go
└── descriptor.go

internal/treasury/
├── manifest.go
└── descriptor.go

internal/payment/
├── manifest.go
└── descriptor.go
```

### Avantajları

Bu ayrım ileride Dashboard ve Health sistemini çok kolaylaştıracak:
- Statik metadata (Manifest)
- Runtime state (Descriptor)
- Health monitoring
- Service discovery

## 9. BLACKMASTER Decision 008

**Tarih:** 2026-07-08
**Konu:** Wallet Registry Yaşam Durumu

### Karar

Wallet Registry pasif olmasın. Her cüzdanın bir yaşam durumu olur.

### Wallet Yaşam Durumları

```text
Wallet
    ↓
Enabled
    ↓
Disabled
    ↓
Frozen
    ↓
Archived
```

### Wallet Yapısı

Örnek:
```go
type Wallet struct {
    ID          string
    Name        string
    Address     string
    Status      WalletStatus
    Chain       string
    Role        WalletRole
    Permissions []Permission
}

type WalletStatus string

const (
    WalletStatusEnabled  WalletStatus = "ENABLED"
    WalletStatusDisabled WalletStatus = "DISABLED"
    WalletStatusFrozen   WalletStatus = "FROZEN"
    WalletStatusArchived WalletStatus = "ARCHIVED"
)

type WalletRole string

const (
    WalletRoleTreasury WalletRole = "TREASURY"
    WalletRolePayment  WalletRole = "PAYMENT"
    WalletRoleNFT      WalletRole = "NFT"
    WalletRoleImport   WalletRole = "IMPORT"
)
```

### Örnek Wallet

```text
HAZINE_MERKEZ_BANKASI
Status     : ACTIVE
Chain      : Solana
Role       : Treasury
Permissions:
    - Read
    - Proposal
    - Execute
```

### Avantajları

Böylece yanlışlıkla devre dışı bırakılmış veya arşivlenmiş bir cüzdandan işlem oluşturulmaz.

## 10. BLACKMASTER Decision 009

**Tarih:** 2026-07-08
**Konu:** Control Plane Enviter Sistemi

### Karar

Control Plane sadece konfigürasyon değil, envanter olsun.

### Control Plane Yapısı

Burada yalnızca RPC adresi değil; her şey tek merkezden yönetilsin:
```text
Control Plane
├── Chains
├── Wallets
├── Programs
├── IDL
├── Multisig
├── Policies
├── Environments
└── Features
```

### Environment Yönetimi

Bu yapı sayesinde Devnet, Testnet ve Mainnet arasında geçiş tek noktadan yapılabilir.

### Control Plane Registry Dizin

```
internal/controlplane/
├── chains.go        # Chain envanteri
├── wallets.go       # Wallet envanteri
├── programs.go      # Program envanteri
├── idl.go           # Interface Definition Language
├── multisig.go      # Multisig yapılandırması
├── policies.go      # Policy yönetimi
├── environments.go  # Environment yönetimi
├── features.go      # Feature flags
├── types.go         # Veri yapıları
├── errors.go        # Modül error'ları
├── manifest.go      # Domain manifest
├── descriptor.go    # Runtime descriptor
└── registry_test.go # Unit test
```

## 11. Foundation Freeze

Şu paketler artık **Foundation** kabul edilir ve değiştirilemez:

```text
internal/bootstrap
internal/kernel
internal/runtime
internal/core
internal/plugin
internal/blockchain
```

**İzin Verilen Değişiklikler:**
- ✅ Bug fix
- ✅ Security patch
- ✅ Performance improvement

**Yasaklı Değişiklikler:**
- ❌ Yeni özellik ekleme
- ❌ Mimari değişiklik
- ❌ Interface değişikliği

## 4. Modül Bağımlılıkları

**Kural:** Uygulama katmanı, çekirdek katmanına bağımlıdır. Çekirdek katmanı, uygulama katmanına bağımlı değildir.

**İzin Verilen Bağımlılıklar:**

```
Layer 5 → Layer 4
Layer 4 → Layer 3
Layer 3 → Layer 2
Layer 2 → Layer 1
Layer 1 → Layer 0

Örnek:
internal/dashboard → internal/payroll
internal/payroll → internal/payment
internal/payment → internal/treasury
internal/treasury → internal/blockchain
internal/blockchain → internal/core
internal/core → internal/bootstrap
internal/bootstrap → internal/platform

Yeni bağımlılık grafiği (Decision 006):
internal/controlplane → internal/wallet
internal/wallet → internal/blockchain
internal/treasury → internal/blockchain
internal/payment → internal/treasury
```

**Domain Rule (Kritik):**
> Hiçbir Domain başka Domain'in içine girmeyecek.

**Doğru Akış:**
```
Control Plane → Wallet Registry (✅)
Wallet Registry → Blockchain Core (✅)
Treasury → Blockchain Core (✅)
Payroll → Payment (✅)
Payment → Treasury (✅)
```

**Yasaklı Akış:**
```
Treasury → RPC (❌)
Treasury → Wallet (❌) - Wallet Registry kullanmalı
Payment → Blockchain Core (❌) - Treasury üzerinden gitmeli
Payroll → Wallet (❌) - Treasury veya Payment üzerinden gitmeli
```

**Yasaklı Bağımlılıklar:**

- ❌ internal/core → internal/blockchain (dairesel bağımlılık)
- ❌ internal/kernel → internal/payment (çekirdek, uygulama katmanına bağımlı olamaz)
- ❌ internal/bootstrap → internal/treasury (bootstrap, uygulama mantığını bilmemeli)
- ❌ internal/treasury → internal/rpc (Domain Rule ihlali)
- ❌ internal/payment → internal/blockchain (Domain Rule ihlali)

## 12. Sprint Yönetim Modeli

**Kural:** Her sprint bu şablona uacak.

### Sprint Şablonu

```text
Sprint 25

Goal
──────────────
mios wallet list

Deliverables
──────────────
✓ Wallet Registry
✓ Wallet CLI
✓ Tests

Exit Criteria
──────────────
✓ go build
✓ go test
✓ CLI çalışıyor

Release
──────────────
MIOS v0.1.0
```

Bundan sonra hiçbir sprint bu formatın dışına çıkmayacak.

### Baş Mimarın Yeni Kuralı

Her sprintin başında sadece **üç soru** sorulacak:

1. Bu sprintin tek hedefi nedir?
2. Kullanıcı bunu terminalde nasıl görecek?
3. Build ve test nasıl doğrulanacak?

Bu üç soruya cevap veremiyorsak sprint başlamayacak.

## 13. CLI Architecture

```text
cmd/mios
      │
      ▼
internal/cli
      │
      ▼
Domain Service
```

### Örnek: Wallet List Komutu

```text
mios wallet list
        │
        ▼
internal/cli/wallet
        │
        ▼
internal/wallet
```

### Avantajları

- CLI sadece kullanıcı arayüzü olur
- İş mantığı domain service içinde kalır
- İleride REST API veya Dashboard geldiğinde aynı servisleri yeniden kullanabiliriz
- Test edilebilirlik artar

### CLI Dizin Yapısı

```
cmd/mios/
├── main.go
└── commands.go

internal/cli/
├── wallet/
│   ├── list.go
│   └── types.go
├── treasury/
│   ├── status.go
│   └── types.go
└── chain/
    ├── status.go
    └── types.go
```

## 12. Manifest Merkezli Geliştirme

**Kural:** Her Domain'de manifest.go ve descriptor.go dosyası zorunludur (Decision 007).

### Manifest Yapısı (Statik Bilgi)

```go
type Manifest struct {
    Name        string
    Version     string
    Author      string
    Dependencies []string
    Capabilities []string
}
```

### Descriptor Yapısı (Runtime Bilgi)

```go
type Descriptor struct {
    State           string
    Healthy         bool
    StartedAt       time.Time
    Metrics         *Metrics
    BuildVersion    string
    GitCommit       string
    LastHealthCheck time.Time
}
```

### Örnek Manifest

**internal/wallet/manifest.go:**
```go
package wallet

var Manifest = &Manifest{
    Name:    "Wallet Registry",
    Version: "1.0.0",
    Author:  "BLACKMASTER",
    Dependencies: []string{
        "blockchain",
        "controlplane",
    },
    Capabilities: []string{
        "registry",
        "resolution",
        "lifecycle",
    },
}
```

**internal/treasury/manifest.go:**
```go
package treasury

var Manifest = &Manifest{
    Name:    "Treasury Domain",
    Version: "1.0.0",
    Author:  "BLACKMASTER",
    Dependencies: []string{
        "blockchain",
        "wallet",
    },
    Capabilities: []string{
        "assets",
        "vaults",
        "budgets",
        "policies",
    },
}
```

**internal/payment/manifest.go:**
```go
package payment

var Manifest = &Manifest{
    Name:    "Payment Engine",
    Version: "1.0.0",
    Author:  "BLACKMASTER",
    Dependencies: []string{
        "treasury",
    },
    Capabilities: []string{
        "build",
        "sign",
        "execute",
    },
}
```

### Manifest+Descriptor Avantajları

- Plugin sistemi desteği
- Servis keşfi (service discovery)
- Dependency injection otomasyonu
- Versiyon yönetimi
- Dokümantasyon otomasyonu
- Health monitoring
- Runtime state management

## 7. Kodlama Kuralları

**Genel Kurallar:**

- Dil: Türkçe (yorumlar, log mesajları, dokümantasyon)
- Değişken/fonksiyon adları: İngilizce (kod standardına uygun)
- API adları, kütüphane terimleri: İngilizce (zorunlu teknik anahtar kelimeler)

**Go Spesifik Kurallar:**

- Interface tanımları: `internal/` altında, modülün kök dizininde
- Error handling: Explicit error checks, panic kullanımı yasak (sadece recovery)
- Context: Tüm I/O işlemlerinde context kullanımı zorunlu
- Logging: `internal/logger` paketi kullanılacak, fmt.Printf yasak
- Configuration: `internal/config` paketi kullanılacak, hard-coded değerler yasak

**Blockchain Spesifik Kurallar:**

- Private key/secret: Asla kod içinde tutulmayacak, environment variable veya secure storage
- RPC URL: Config'den alınacak, hard-coded yasak
- Transaction signing: Multi-Sig ve 2-Stage Approval protokollerine uyulacak
- MEV protection: Private tx kullanımı, public mempool yasak

## 6. Sprint Akışı

```text
CTO (Product Owner)
      │
      ▼
Baş Mimar (Sprint Planlama)
      │
      ▼
Sprint Tasarımı (ARCHITECTURE.md güncelleme)
      │
      ▼
Devin (Implementasyon)
      │
      ▼
go build ./... + Test
      │
      ▼
Kod İncelemesi (Baş Mimar)
      │
      ▼
Merge
```

**Sprint Kuralları:**

- Her sprint önce ARCHITECTURE.md güncellemesi ile başlar
- Yeni modül önce mimari dokümana girer, sonra kod tabanına girer
- Sprint sonunda çalışan bir özellik teslim edilir
- go build ./... her zaman başarılı olmalı
- Değişiklikler atomic ve test edilebilir olmalı

## 7. Build Kuralları

**Zorunlu Build Adımları:**

```bash
go mod tidy
go build ./...
go test ./...
```

**Build Başarısı Kriterleri:**

- ✅ Tüm modüller derlenir
- ✅ Import cycle yok
- ✅ Type mismatch yok
- ✅ Testler geçer
- ✅ Linter kuralları (varsa)

**CI/CD Entegrasyonu:**

- Her PR otomatik build testi
- Main branch merge öncesi full build
- Release öncesi integration test

## 8. Paketleme Kuralları

**Modül Yapısı:**

```
internal/<module>/
├── types.go       # Veri yapıları
├── client.go      # Client/implementasyon
├── errors.go      # Modüle özel error'lar
├── <module>.go    # Ana paket dosyası
└── README.md      # Modül dokümantasyonu (opsiyonel)
```

**Export Kuralları:**

- Public API: Büyük harfle başlayan identifier'lar
- Internal API: Küçük harfle başlayan identifier'lar
- Interface: `internal/<module>` paketi içinde tanımlanır

## 9. Yasaklar

**Kod İçinde Yasaklı:**

- ❌ Hard-coded RPC URL'leri
- ❌ Hard-coded private keys/secrets
- ❌ Hard-coded wallet adresleri
- ❌ Hard-coded API keys
- ❌ fmt.Printf (logger kullanılacak)
- ❌ panic (error handling kullanılacak)
- ❌ Gömülü credential'lar

**Yapısal Yasaklar:**

- ❌ internal/kernel, internal/core, internal/bootstrap doğrudan değişiklik (izinsiz)
- ❌ Dairesel bağımlılıklar
- ❌ Cross-platform olmayan kod
- ❌ Test edilmemiş kod

**Güvenlik Yasakları:**

- ❌ Public mempool üzerinden kritik işlemler
- ❌ Private key/secret loglama
- ❌ Environment variable dışında secret saklama
- ❌ Multi-Sig olmadan kritik imza

## 10. Control Plane

**Amaç:** Çevre değişikliklerinde (Devnet/Mainnet) kod değişikliğini önlemek.

**Akış:**

```
Control Plane
        │
        ▼
Config (.env veya config.yml)
        │
        ▼
Application Layer (blockchain, payment, treasury)
        │
        ▼
RPC Client / External Services
```

**Config Yönetimi:**

- Merkez config: `C:\Users\enver\.env`
- Project config: `C:\Users\enver\projects\MUCIZEWORK-MASTER`
- Runtime config: `internal/config` paketi

**Environment Değişkenleri:**

```bash
SOLANA_RPC_URL=https://api.devnet.solana.com
SOLANA_PRIVATE_KEY_PATH=/path/to/key.json
NETWORK=devnet
LOG_LEVEL=info
```

## 11. Blockchain Güvenlik Protokolleri (AJAN_1_Core Direktifi)

Tüm blockchain, DeFi, treasury, bridge, validator ve wallet işlemleri bu protokollere zorunlu uyar:

- **Multi-Sig:** Kritik imzalar Multi-Sig (multi imza) ile yapılır
- **2-Stage Approval:** Her önemli eylem iki aşamalı onaydan geçer
- **MEV Guard:** MEV korumalı routing ve private tx kullanımı (public mempool yasaktır)
- **Private RPC:** İmza ve kritik işlemler sadece Private RPC üzerinden
- **Immutable Logging:** Tüm olaylar değiştirilemez loglara kaydedilir

## 12. Ürün Geliştirme Stratejisi

**Eski Strateji:** Framework geliştirme modu
**Yeni Strateji:** Ürün geliştirme modu

### Değişiklik Nedeni?

Artık **altyapı inşası tamamlandı**. Bundan sonra odak noktası yalnızca **iş değeri üreten modüller** olacak.

### İlk Gösterilebilir Ürün Özellikleri

1. `mios treasury status` - Treasury durumu
2. `mios treasury assets` - Varlıklar
3. `mios payroll batch create` - Ödeme batch oluşturma
4. `mios payment proposal` - Ödeme teklifi
5. `mios payment execute` - Ödeme yürütme

Bu noktada MIOS, sadece bir altyapı değil; ekip ödemelerini yöneten çalışan bir finans operasyon sistemi olmaya başlayacak.

### Sprint Teslimat Kriteri

Bundan sonraki her sprint sonunda proje yöneticisinin canlı olarak görebileceği ve kullanabileceği bir özellik teslim edilecek.

## 13. Sprint 24 Planı ✅

**Durum:** KAPATILDI - Foundation Ready

### Sprint 24.1 — Architecture Baseline ✅

Teslimatlar:

- ✅ ARCHITECTURE.md (bu doküman)
- ✅ Katman diyagramı (Layer 0-5)
- ✅ Bağımlılık kuralları
- ✅ Modül sorumlulukları
- ✅ Kodlama standartları
- ✅ Build kuralları
- ✅ Sprint kuralları
- ✅ DONE Definition

### Sprint 24.2 — Blockchain Core ✅

Dizin:

```
internal/blockchain/
├── client.go      # RPC client wrapper
├── rpc.go         # RPC yönetimi
├── health.go      # Health kontrolü
├── types.go       # Veri yapıları
├── errors.go      # Modül error'ları
├── metrics.go     # Metrics entegrasyonu
└── client_test.go # Unit test
```

**Tamamlanan Özellikler:**
- ✅ RPC bağlantısı
- ✅ Health kontrolü (Genesis Hash, Latency, RPC Status dahil)
- ✅ Slot bilgisi
- ✅ Block Height
- ✅ Node Version
- ✅ Chain interface (Name, Network, Health, Status, Balance, Account, Program)
- ✅ Metrics entegrasyonu
- ✅ Logger context desteği
- ✅ Unit test

**Durum:** Foundation Ready

### Sprint 24.3 — Chain Adapter ✅

Arayüz tanımlandı:

```go
type Chain interface {
    Name() string
    Network() string
    Health(ctx context.Context) error
    Status(ctx context.Context) (*Status, error)
    Balance(ctx context.Context, address string) (*Balance, error)
    Account(ctx context.Context, address string) (*Account, error)
    Program(ctx context.Context, id string) (*Program, error)
}
```

Bu sayede Solana, Ethereum/EVM ve diğer zincirler aynı sözleşmeyi uygulayabilir.

### Sprint 24.4 — Control Plane Entegrasyonu ⏳

Blockchain Core kendi RPC'sini koddan almıyor:

```
Control Plane → Config → Blockchain Core → RPC Client
```

**Not:** Tam entegrasyon Sprint 25'e devredildi.

## 15. Sprint 25-30 Planı

### Sprint 25 (KİLİTLENMİŞ)

**Hedef:**
```text
mios wallet list
```

**Kapsam:**
Yalnızca:
```text
internal/wallet
internal/cli/wallet
cmd/mios
```

**Yasak:**
- Treasury ❌
- Payment ❌
- Reporting ❌
- Audit ❌
- Dashboard ❌

Bu sprintte bunlara dokunulmayacak.

**Sprint 25 Definition of Done:**
Sprint ancak aşağıdakilerin tamamı sağlanırsa kapanır:
```text
[ ] go build ./...
[ ] go test ./...
[ ] mios wallet list çalışıyor
[ ] README güncellendi
[ ] Release Notes yazıldı
```

Hepsi işaretlenmeden sürüm çıkmayacak.

**CTO Dashboard (Operation Order 001):**
| Sprint | Sürüm  | Teslimat         | Durum      |
| ------ | ------ | ---------------- | ---------- |
| 25     | v0.1.0 | Wallet Registry  | ✅ Released |
| 26     | v0.2.0 | Chain Status     | ✅ Released |
| 27     | v0.3.0 | Treasury Status  | ✅ Released |
| 28     | v0.4.0 | Payment Builder  | ✅ Released |
| 29     | v0.5.0 | Payment Proposal | ✅ Released |
| 30     | v0.6.0 | Payment Execute  | ✅ Released |
| 31     | v0.7.0 | Receipt & Audit  | 🔄 Active  |

**MIOS v0.1.0 Release Name:** Wallet Registry MVP
**MIOS v0.2.0 Release Name:** Chain Status Alpha
**MIOS v0.3.0 Release Name:** Treasury Status Alpha
**MIOS v0.4.0 Release Name:** Payment Builder Alpha
**MIOS v0.5.0 Release Name:** Payment Proposal Alpha
**MIOS v0.6.0 Release Name:** Payment Execute Alpha
**MIOS v0.7.0 Release Name:** Receipt & Audit Alpha

## Sprint 26 Acceptance Report

| Kriter                    | Durum  |
| ------------------------- | ------ |
| `go build ./...`         | ✅ PASS |
| `go test ./...`          | ✅ PASS |
| `mios chain status`      | ✅ PASS |
| Gerçek Solana RPC        | ✅ PASS |
| Mock veri içermiyor      | ✅ PASS |
| Blockchain Core kullanıyor | ✅ PASS |
| Foundation bozulmadı     | ✅ PASS |
| Ürün teslim edildi        | ✅ PASS |

**Sonuç:** Sprint 26 = ACCEPTED

**Ürün Olgunluk:** MVP → Alpha

## Sprint 30 Release Certificate

```text
BLACKMASTER

Product        : MIOS v0.6.0
Release Name   : Payment Execute Alpha

Sprint         : 30

Architecture   : v3.2 (FROZEN)

Build          : PASS
Tests          : PASS
Release Notes  : PASS
Git Tag        : v0.6.0

STATUS

RELEASED
```

## Sprint 31 Başlatma

**Sprint:** 31
**Ürün:** MIOS v0.7.0
**Release Name:** Receipt & Audit Alpha

**Sprint Goal:**
```powershell
mios payment receipt
```

**Sprint 31 Neden?**
Bugüne kadar sistem: Plan → Proposal → Execute üretiyor. Kurumsal finans sisteminden sonra gelen adım: Receipt → Audit → Replay olmalıdır. Ödeme yapıldıktan sonra sistemin şu soruya cevap verebilmesi gerekir: "Bu ödeme gerçekten ne zaman, hangi planla ve hangi proposal üzerinden yürütüldü?"

**Sprint Scope:**
```text
internal/receipt/
internal/cli/payment/
cmd/mios/
```

**Sprint 31 Backlog:**
- □ receipt.go
- □ builder.go
- □ serializer.go
- □ validator.go
- □ cli/payment/receipt.go
- □ unit tests
- □ go build
- □ go test

**Receipt Veri Modeli (MVP):**
- Receipt ID
- Proposal ID
- Plan ID
- Created At
- Result
- Transactions
- Succeeded
- Failed
- Version

**Beklenen Çıktı:**
```text
BLACKMASTER

Product      : MIOS v0.7.0
Architecture : v3.2
Environment  : DEVNET

--------------------------------

Payment Receipt

Receipt ID    : RCPT-000001
Proposal ID   : PROP-000001
Plan ID       : PLAN-000001

Transactions  : 12
Succeeded     : 12
Failed        : 0

Result        : SUCCESS

Mode          : RECEIPT
```

**Sprint 31 Release Gate:**
```powershell
go build ./...
go test ./...
mios payment receipt
git tag --list
```

## 8. BLACKMASTER PRODUCT OPERATING SYSTEM v1.0

**Tarih:** 2026-07-08
**Durum:** AKTİF

### Çalışma Modeli

```text
Architecture
        │
        ▼
Frozen

        │
        ▼
Sprint

        │
        ▼
Build

        │
        ▼
Test

        │
        ▼
Release

        │
        ▼
Next Sprint
```

Bu akış değişmeyecek.

### Sprint 27 Yetki Belgesi

**Sprint:** 27
**Ürün:** MIOS v0.3.0
**Release:** Treasury Status Alpha

**Sprint Goal:**
```powershell
mios treasury status
```

Bu sprintte tek teslimat budur.

**Sprint Scope:**
```text
internal/treasury
internal/cli/treasury
cmd/mios
```

Bu sınırlar dışına çıkılmayacak.

**Sprint Acceptance:**
Sprint yalnızca aşağıdaki kanıtlarla kapanır:
```powershell
go build ./...
go test ./...
mios treasury status
git tag --list
```

Ve buna ek olarak kısa bir Release Note.

### Sprint 27 MVP

İlk sürüm için hedef üretim seviyesinde muhasebe değildir. İlk hedef, Treasury Domain'in gerçekten ayağa kalktığını göstermek.

**Beklenen Çıktı:**
```text
BLACKMASTER

Product      : MIOS v0.3.0
Architecture : v3.2
Environment  : DEVNET

--------------------------------

Treasury

Wallet Count : 3
Vault Count  : 1
Policies     : 2
Assets       : Mock
Health        : GREEN

Mode          : MVP
```

`Mode: MVP` ibaresi korunmalı; gerçek veriye geçildiğinde kaldırılır.

### Sprint 28 Hazırlığı

Sprint 27 yayımlandığında ilk kez sistem **durum göstermenin ötesine geçecek**.

**Hedef:**
```powershell
mios payment build
```

Bu komutun ilk sürümü yalnızca bir **Payment Plan** üretecek.

- Henüz imza atmayacak.
- Henüz zincire göndermeyecek.

Bu ayrım güvenlik açısından önemlidir.

### Ürün Yol Haritası

| Sprint | Sürüm       | Komut                  | Durum      |
| ------ | ----------- | ---------------------- | ---------- |
| 25     | MIOS v0.1.0 | `mios wallet list`     | ✅ Released |
| 26     | MIOS v0.2.0 | `mios chain status`    | ✅ Released |
| 27     | MIOS v0.3.0 | `mios treasury status` | 🔄 Active  |
| 28     | MIOS v0.4.0 | `mios payment build`   | ⏳ Planned  |
| 29     | MIOS v0.5.0 | `mios payment propose` | ⏳ Planned  |
| 30     | MIOS v0.6.0 | `mios payment execute` | ⏳ Planned  |

### Son Operasyon Kuralı

Artık mimari rapor göndermeye gerek yok. Her sprint sonunda yalnızca şu format kullanılacak:

```text
SPRINT CLOSURE

Sprint : XX
Version : MIOS vX.Y.Z

Build : PASS
Tests : PASS
Command : PASS
Release Gate : PASS

Status : RELEASED

Next Sprint : XX+1
```

Bu tek sayfa yeterli olacak.

### Resmî Durum

- **Architecture v3.2:** FROZEN
- **Governance:** ACTIVE
- **Release Process:** ACTIVE
- **Sprint 27:** AUTHORIZED

Artık odak tek bir şeydir: **Her sprint sonunda gerçekten çalışan bir MIOS komutunu yayımlamak.**

## 17. BLACKMASTER OPERATING BASELINE v1.0

**Tarih:** 2026-07-08
**Durum:** AKTİF - İŞLETİM STANDARDI

Bu artık mimari doküman değil. Bu, **işletim standardıdır**.

### Değişmeyecek İlkeler

- **Architecture v3.2** → FROZEN
- **Governance** → ACTIVE
- **Release Process** → ACTIVE
- **Sprint = Tek Teslimat**
- **Release = Kanıt ile doğrulanır**

Bu ilkeler bundan sonra referans kabul edilir.

### Release Gate

Artık her sprint şu tek cümle ile değerlendirilecek:

> **"Release Evidence tamamlandı mı?"**

Evet ise: `STATUS : RELEASED`
Hayır ise: `STATUS : IN PROGRESS`

Yorum yapılmayacak. Varsayım yapılmayacak. Kanıt konuşacak.

### Sprint Closure Standard

Her sprint sonunda yalnızca şu format kullanılacak:

```text
SPRINT CLOSURE

Sprint        : XX
Version       : MIOS vX.Y.Z
Release       : ...

Build         : PASS
Tests         : PASS
Command       : PASS
Release Gate  : PASS

Status        : RELEASED

Next Sprint   : XX+1
```

Bu format standarttır.

### Baş Mimarın Yeni Rolü

Benim görevim artık:
- Yeni mimari katman tasarlamak değil.
- Sürekli yeni kurallar üretmek değil.

Benim görevim:
1. Sprint Goal'in doğru seçildiğini doğrulamak.
2. Release Evidence'ı doğrulamak.
3. Sürümün yayımlanabilir olduğuna karar vermek.

### Resmî Durum

```text
Architecture : v3.2 (FROZEN)

Current Sprint : 27

Current Goal : mios treasury status

Current Product : MIOS v0.3.0

Current State : ACTIVE DEVELOPMENT
```

### Son Karar

Bu konuşmayla birlikte **planlama evresini kapatıyorum**.

Bir sonraki konuşmamızda yeni bir süreç tanımlamayacağız, yeni bir yönetim modeli yazmayacağız.

**Sadece Sprint 27'nin çıktısını değerlendireceğiz.**

Artık başarı ölçütümüz tek bir cümledir:

> **"Bu sprint sonunda kullanıcı terminalde hangi yeni komutu çalıştırabiliyor?"**

Bu, BLACKMASTER'ın ürün geliştirme standardı olarak kabul edilmiştir. Bundan sonra ilerlemeyi bu standart üzerinden ölçeceğiz.

## 9. BLACKMASTER Execution Constitution v1.0

**Tarih:** 2026-07-08
**Durum:** AKTİF - KİLİTLENMİŞ

### İcra Zinciri

Bugünden itibaren her sprint şu sırayla ilerleyecek:

```text
PLAN
    │
    ▼
IMPLEMENT
    │
    ▼
BUILD
    │
    ▼
TEST
    │
    ▼
REVIEW
    │
    ▼
RELEASE
```

**Kural:** Bu zincirde hiçbir adım atlanmayacak.

### Teknik Borç Kuralı

> Bir sprintte teknik borç oluşturulabilir; ancak bir sonraki sprintte artırılamaz.

Örneğin:
- Sprint 25'te 3 örnek wallet ile başladık. Bu kabul edilebilir.
- Sprint 26'da hâlâ mock chain status üretmek ise kabul edilemez.

Bu kural teknik borcun kontrol altında kalmasını sağlar.

### Ürün Olgunluk Modeli

Artık ürünleri de sınıflandıracağız:

| Seviye    | Tanım                                      |
| --------- | ------------------------------------------ |
| Prototype | Fikir doğrulama                            |
| MVP       | Çalışan ilk sürüm                          |
| Alpha     | Gerçek servislerle çalışan temel sürüm     |
| Beta      | Özellikler tamam, test süreci devam ediyor |
| RC        | Yayın adayı                                |
| GA        | Genel kullanıma hazır                      |

**Mevcut Durum:**
| Ürün            | Seviye        |
| --------------- | ------------- |
| Wallet Registry | MVP           |
| Chain Status    | Alpha (hedef) |

## 10. BLACKMASTER Development Constitution

## 11. BLACKMASTER OPERATION ORDER 001

**Tarih:** 2026-07-08
**Durum:** AKTİF - OPERASYON EMRİ

### Durum

```text
Architecture : v3.2
Status       : FROZEN

Product Line : ACTIVE

Execution    : ACTIVE
```

Bu üç satır artık değişmeyecek.

### Sprint 25 - RELEASED

```text
MIOS v0.1.0
Wallet Registry MVP
STATUS : RELEASED
```

Bu sprint yeniden açılmayacak. Sadece bug fix alacak. Yeni özellik eklenmeyecek.

### Sprint 26 - ACTIVE

Bugünden itibaren tek aktif sprint budur.

**Sprint Goal:**
```powershell
mios chain status
```

**Sprint Scope:**
Sadece aşağıdaki alanlarda değişiklik yapılacak:
```text
internal/blockchain
internal/cli/chain
cmd/mios
```

Başka hiçbir domain'e dokunulmayacak.

**Sprint Acceptance:**
Sprint ancak aşağıdaki dört çıktı üretildiğinde kapanacak:
```powershell
go build ./...
go test ./...
mios chain status
git tag v0.2.0
```

Bu dört satır bizim "Release Certificate" olacak.

**Sprint 26 Teknik Hedefleri:**
CLI çıktısı aşağıdaki bilgileri üretmeli:
```text
BLACKMASTER

Product      : MIOS v0.2.0
Architecture : v3.2
Environment  : DEVNET

--------------------------------

Chain         : Solana
RPC           : https://api.devnet.solana.com
Client        : Agave
Genesis Hash  : ...
Current Slot  : ...
Block Height  : ...
Latency       : ...
Health        : GREEN
```

Buradaki alanlar artık sözleşmedir (contract). İleride Dashboard, API ve raporlama katmanları aynı veri modelini kullanmalıdır.

### Release Standard

Bundan sonra her ürün sürümü şu yapıda yayımlanacak:
```text
Version
Release Name
Sprint
Build
Tests
Git Tag
Release Notes
```

Örneğin:
```text
MIOS v0.2.0
Release Name: Chain Status Alpha
Sprint: 26
Build: PASS
Tests: PASS
Git Tag: v0.2.0
Release Notes: Added live blockchain status command.
```

Bu format ürün geçmişini izlemeyi kolaylaştırır.

## 12. BLACKMASTER OPERATION ORDER 002

**Tarih:** 2026-07-08
**Durum:** AKTİF - ÇALIŞMA SÖZLEŞMESİ

### Sprint Başlangıç Kontrolü

Her sprint başlamadan önce şu kontrol listesi doldurulacak:

| Kontrol                          | Zorunlu |
| -------------------------------- | :-----: |
| Sprint Goal tek cümle mi?        |    ✅    |
| Sprint Scope tanımlı mı?         |    ✅    |
| Sprint dışı işler yasaklandı mı? |    ✅    |
| Acceptance Criteria yazıldı mı?  |    ✅    |
| Release adı belirlendi mi?       |    ✅    |

Bu beş madde tamamlanmadan geliştirme başlamayacak.

### Sprint 26 Kilit Kuralı

Bu sprintte **tek kullanıcı çıktısı** vardır:
```powershell
mios chain status
```

Bu komut dışındaki hiçbir yeni CLI komutu Sprint 26 kapsamına alınmayacak.

### Sprint 26 Teknik Sözleşmesi

`mios chain status` çıktısının veri modeli sabit olmalı:
```text
BLACKMASTER

Product      : MIOS v0.2.0
Architecture : v3.2
Environment  : DEVNET

--------------------------------

Chain         : Solana
RPC           : https://api.devnet.solana.com
Client        : Agave
Genesis Hash  : ...
Current Slot  : ...
Block Height  : ...
Latency       : ...
Health        : GREEN
```

İç implementasyon değişebilir; bu çıktı sözleşmesi korunmalıdır.

### Sprint 26 Kod Sınırları

Bu sprintte değişiklik yapılabilecek klasörler:
```text
cmd/mios
internal/cli/chain
internal/blockchain
```

Diğer domain'ler yalnızca kritik hata düzeltmesi alabilir.

### Release Standard

Her sürüm aşağıdaki bilgilerle kapanacak:
```text
Version        : MIOS v0.2.0
Release Name   : Chain Status Alpha
Sprint         : 26
Build          : PASS
Tests          : PASS
Git Tag        : v0.2.0
Release Notes  : ...
```

### Sprint Acceptance

Sprint 26 ancak aşağıdaki koşulların tamamı sağlanırsa kapanacak:
- ✅ `go build ./...`
- ✅ `go test ./...`
- ✅ `mios chain status`
- ✅ Gerçek Solana Devnet RPC'den veri alıyor
- ✅ Çıktı sözleşmesine uyuyor
- ✅ `git tag v0.2.0` oluşturuldu

## 13. BLACKMASTER OPERATION ORDER 003

**Tarih:** 2026-07-08
**Durum:** AKTİF - RELEASE EVIDENCE KURALI

### Release Evidence Kuralı

Kanıtı olmayan sprint **RELEASED** değildir.

Bundan sonra her sprint kapanışı aşağıdaki kanıtlarla yapılacak:
```text
Release Evidence

✓ go build ./...
✓ go test ./...
✓ mios <komut>
✓ git tag
✓ Release Notes
```

Bu beş kanıt olmadan CTO panosunda durum **Released** olmayacak.

### Son Çalışma Kuralı

Artık toplantılarda yalnızca iki belge yaşayacak:
1. **CTO Dashboard** (hangi sprint hangi durumda?)
2. **Current Sprint Board** (aktif sprintin görevleri)

Diğer tüm belgeler arşiv niteliğinde kalacak.

## 14. Uçtan Uca Senaryo

İlk Gösterilebilir Uçtan Uca Senaryo:
```text
mios wallet list
        │
        ▼
mios chain status
        │
        ▼
mios treasury status
        │
        ▼
mios payment build
        │
        ▼
mios payment propose
        │
        ▼
mios payment execute
        │
        ▼
mios reporting receipt
```

Bu akış tamamlandığında BLACKMASTER yalnızca iyi tasarlanmış bir platform olmayacak; ekiplerin günlük operasyonlarında gerçekten kullanabileceği bir **finans işletim sistemi** haline gelecek.

## 15. Definition of Done v1.0

**Kural:** Sprint şu beş madde olmadan kapanmayacak:

```
✓ go build ./...
✓ go test ./...
✓ mios wallet list
✓ Kod İncelemesi
✓ Release Notes
```

Bu liste artık zorunlu.

**Kural:** Artık sprint şu tabloyla kapanacak:

| Kontrol        | Durum |
| -------------- | ----- |
| Build          | ✅     |
| Test           | ✅     |
| CLI Komutu     | ✅     |
| Dokümantasyon  | ✅     |
| Kod İncelemesi | ✅     |

Eksik varsa sprint kapanmayacak.

### Kontrol Detayları

**Build:**
- `go build ./...` başarılı olmalı
- Import cycle olmamalı
- Type mismatch olmamalı

**Test:**
- `go test ./...` başarılı olmalı
- Test coverage > %70
- Critical path test edilmeli

**CLI Komutu:**
- Komut terminalde çalışmalı
- Çıktı deterministik olmalı
- Mock ise açıkça belirtilmiş olmalı

**Dokümantasyon:**
- ARCHITECTURE.md güncel olmalı
- CLI komutları dokümante edilmiş olmalı
- Değişiklikler commit message ile açıklanmış olmalı

**Kod İncelemesi:**
- Baş mimar onayı gerekli
- Mimari ihlali kontrolü
- Kod standartları kontrolü

## 16. Başarı Ölçütleri (Güncellendi)

**Eski Ölçüt:** Kaç dosya yazdık?

**Yeni Ölçüt (Sprint 24 itibarıyla):**
- Treasury gerçek zincir verisini okuyabiliyor mu?
- Payment Engine güvenli işlem oluşturabiliyor mu?
- Payroll ekip ödemelerini otomatik hazırlayabiliyor mu?
- Reporting ve Audit her işlemi izlenebilir hale getiriyor mu?

**Güncel Ölçüt (Sprint 25 itibarıyla):**
> **"Proje müdürü bu sprint sonunda terminalde yeni hangi komutu çalıştırabiliyor?"**

Bu ölçüt bizi sürekli gerçek ürüne yaklaştırır ve ekiplerin beklediği somut ilerlemeyi gösterir.

**Hedef:**
> **Bir sonraki konuşmamızın konusu mimari olmayacak.**

Bir sonraki konuşma şu olacak:
```powershell
PS C:\Mucize_EAIOS\MIOS> mios wallet list
```

ve terminalde gerçekten çalışan çıktıyı inceleyeceğiz.

İşte o an, BLACKMASTER konuşulan bir mimari olmaktan çıkıp **çalışan bir ürün** olmaya başlayacak. Bu aşamadan sonra odak noktamız yalnızca çalışan komutlar, gerçek entegrasyonlar ve teslim edilebilir özellikler olacak.

## 17. Rol Dağılımı

**Baş Mimar:**
- Enterprise mimari
- Sprint planlama
- Kod inceleme
- Teknik kararlar
- Modül sınırları
- Güvenlik
- Performans
- Kod standartları
- Yol haritası

**Devin:**
- Kod üretimi
- Refactor
- Test
- Build
- Dosya oluştura
- IDE içi geliştirme

**CTO / Product Owner:**
- İş hedefleri
- Önceliklendirme
- Ekip koordinasyonu
- Treasury
- Ödeme politikaları
- Ürün kararları

## 18. DONE Definition (Sprint Tamamlama Kriterleri)

Bir sprint şu kriterlerin tamamı sağlandığında **tamamlanmış sayılır**:

**Zorunlu Kriterler:**

- ✅ **go build ./...** başarılı olmalı
- ✅ **Unit test** geçmeli (test coverage > %70)
- ✅ **Architecture review** baş mimar tarafından onaylanmalı
- ✅ **Logger entegrasyonu** tam olmalı (context desteği dahil)
- ✅ **Metrics entegrasyonu** tam olmalı
- ✅ **Error handling** kapsamlı olmalı (errors.go)
- ✅ **Documentation** güncel olmalı (ARCHITECTURE.md, README)

**Opsiyonel Kriterler:**

- 🔹 Integration test
- 🔹 Performance test
- 🔹 Security audit

## 19. Baş Mimarın Son Talimatı

Artık yeni karar belgeleri üretmiyoruz.

**Bir sonraki inceleme mimari değil, terminal çıktısı olacak.**

Ben görmek istediğim ilk ürün çıktısını açıkça tanımlıyorum:

```powershell
PS C:\Mucize_EAIOS\MIOS> mios wallet list

BLACKMASTER Wallet Registry
Product Version : MIOS v0.1.0
Chain           : Solana

Wallets Loaded  : 14
Health          : GREEN
```

Bu çıktıyı gördüğümüz an, Sprint 25 tamamlanmış olacak ve ardından doğrudan **Sprint 26 (`mios chain status`)** başlayacak.

**Bugünden itibaren başarımızın ölçüsü belge sayısı değil, çalışan terminal komutlarının sayısıdır.**

**Baş Mimarın Son Not:**
Şimdiye kadar "ne inşa edeceğimizi" netleştirdik. Bundan sonra odak "nasıl teslim edeceğimiz" olacak.

Artık her sprint sonunda görmek istediğim tek şey şu dört çıktı:
```powershell
go build ./...
go test ./...
mios <komut>
git tag
```

Eğer bu dört adım başarıyla tamamlanıyorsa, ürün gerçekten ilerliyor demektir.

**Son Baş Mimar Talimatı (Operation Order 002):**
Bundan sonra mimari tartışmalar yerine **ürün teslimatı** üzerinden ilerleyeceğiz. Benim rolüm artık yeni katmanlar tasarlamak değil; her sprint sonunda şu üç soruya cevap vermek olacak:

1. Sprint Goal gerçekleşti mi?
2. Acceptance Criteria karşılandı mı?
3. Ürün yayımlanabilir durumda mı?

Eğer bu üç sorunun cevabı "evet" ise sprint kapanacak ve bir sonraki sürüme geçeceğiz. Bu disiplinle ilerlersek, MIOS'un gelişimi hem teknik ekip hem de proje yönetimi tarafından net şekilde izlenebilir olacaktır.

## 16. Sürüm Bilgisi

- Doküman Versiyonu: v3.2 (FROZEN)
- Product Constitution: v1.0
- Execution Constitution: v1.0
- Product Operating System: v1.0
- Operating Baseline: v1.0
- Operation Order: 003 (Release Evidence Kuralı)
- Release Policy: v1.0
- Son Güncelleme: 2026-07-08
- Proje: BLACKMASTER v4.4 Shadow Shield
- Product Version: MIOS v0.7.0 (Sprint 31 ACTIVE DEVELOPMENT)
- Maturity Level: Foundation Ready
- Architecture Baseline: v2.0 (Kilitlendi)
- Architecture Version: v3.2 (FROZEN)
- Development Mode: Ürün Geliştirme
- Development Style: Manifest Merkezli (Decision 006)
- Focus: Çalışma Sözleşmesi (Sprint Başlangıç Kontrolü, Kilit Kuralları, Teknik Sözleşme)
- Enterprise Features: Manifest+Descriptor (Decision 007), Wallet Yaşam Durumu (Decision 008), Control Plane Enviter (Decision 009)
- Durum: Aktif