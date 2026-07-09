# MIOS Treasury Control Plane - İleri Seviye Mimari

## Transfer vs Settlement Ayrımı

**Kritik Ayrım:** Transfer ile Settlement aynı şey değildir.

### İşlem Akışı
```
Transfer Request
        │
        ▼
Policy Engine
        │
        ▼
Approval Engine
        │
        ▼
Execution Engine
        │
        ▼
Blockchain Client
        │
        ▼
Transaction Submitted
        │
        ▼
Confirmation Monitor ✅ YENİ BİLEŞEN
        │
        ▼
Settled
        │
        ▼
Receipt Builder
        │
        ▼
Audit Ledger
```

### Confirmation Monitor Görevleri
- İşlemin zincire gerçekten ulaştığını doğrulamak
- Yeterli onay (confirmation/finality) aldığını kontrol etmek
- Başarısız veya zaman aşımına uğramış işlemleri raporlamak
- Receipt oluşturulmasına izin vermek

---

## Treasury Ledger

**Ayrı Muhasabe Katmanı:** Treasury Ledger, Receipt'ten ayrı bir muhasebe katmanı.

### Veri Akışı
```
Transfer
     │
     ▼
Treasury Ledger ✅ YENİ KATMAN
     │
     ▼
Receipt
```

### Ledger Yapısı
| Alan          | Açıklama                   |
| ------------- | -------------------------- |
| LedgerEntryID | Tekil kayıt                |
| WalletID      | Kaynak kasa                |
| Direction     | IN / OUT                   |
| Asset         | SOL / SPL Token            |
| Amount        | Miktar                     |
| TxSignature   | Zincir işlem kimliği       |
| Status        | Pending / Settled / Failed |

---

## Vault Seviyesinde Kurallar

**Vault Bazlı Kurallar:** Cüzdan seviyesinin yanı sıra vault seviyesinde de kurallar tanımlayın.

### Vault Yapısı
```text
Vault
 ├── MaximumBalance
 ├── MinimumReserve
 ├── AutoSweep ✅
 ├── AutoRefill ✅
 ├── AllowedAssets
 └── PolicySet
```

### Otomatik Fon Yönetimi
- **AutoRefill:** Operasyonel cüzdan 50 SOL'un altına düşerse otomatik olarak Treasury'den doldur
- **AutoSweep:** Operasyonel cüzdanda 500 SOL'un üzerine çıkarsa fazlalığı Treasury Vault'a geri taşı

---

## İşlem Yaşam Döngüsü

**Detaylı Durumlar:** Dashboard'da işlemin tam olarak hangi aşamada olduğu görülebilir.

```text
CREATED
↓

VALIDATED

↓

APPROVED

↓

SIGNED ✅

↓

SUBMITTED ✅

↓

CONFIRMED ✅

↓

SETTLED ✅

↓

RECEIPTED

↓

ARCHIVED ✅
```

---

## Politika Değerlendirmesi

**Gelişmiş Policy Engine:** Yalnızca "PASS" değil, detaylı değerlendirme.

```text
MultiSig           PASS

DailyLimit         PASS

TreasuryReserve    PASS ✅

DestinationPolicy  PASS ✅

FeePolicy          PASS ✅
```

### Receipt ve Audit Ledger
- **Receipt:** Özet değerlendirme
- **Audit Ledger:** Ayrıntılı değerlendirmeler

---

## Çoklu Varlık Desteği

**Multi-Asset Hazırlık:** SOL yanı sıra SPL token, stablecoin ve farklı zincirler için hazırlık.

### Transfer Veri Modeli
- Chain
- Asset
- Token Program (gerekiyorsa)
- Decimals
- Amount

---

## Üç Katmanlı Model

**Control Layer**
- Registry
- Policy
- Approval

**Execution Layer**
- Execution Engine
- Blockchain Client
- Confirmation Monitor ✅

**Evidence Layer**
- Treasury Ledger ✅
- Receipt
- Audit Ledger

---

## MIOS v0.8.x Roadmap Güncellemesi

### Phase 1: Infrastructure ✅
- Blockchain Client
- Config
- Health
- Retry Policy

### Phase 2: Treasury Registry
- Wallet
- Vault
- Policy

### Phase 3: Read-only Integration
- Account
- Balance
- Verification

### Phase 4: Execution
- Approval
- Receipt
- Audit

### Phase 5: Advanced Treasury Features 🆕
- Confirmation Monitor
- Treasury Ledger
- Vault Rules (AutoSweep, AutoRefill)
- Multi-Asset Support
- Advanced Policy Engine

### Phase 6: Mainnet Release Gate
- RPC Health PASS
- Account Read PASS
- Balance Read PASS
- Timeout PASS
- Retry PASS
- Failover PASS
- Secrets Loaded Securely
- No Private Keys Logged
- Read-only Integration Tests PASS
- Confirmation Monitor Tests PASS
- Treasury Ledger Tests PASS

---

## Sonuç

Bu ileri seviye mimari önerileri MIOS v0.8.x için production-ready bir Treasury Control Plane oluşturur:

1. **Transfer vs Settlement ayrımı** - İşlem kesinleşmesi güvenli
2. **Treasury Ledger** - Ayrı muhasebe katmanı
3. **Vault kuralları** - Otomatik fon yönetimi
4. **Detaylı yaşam döngüsü** - İşlem takibi
5. **Gelişmiş Policy Engine** - Detaylı değerlendirme
6. **Çoklu varlık desteği** - Geleceğe hazır
7. **Üç katmanlı model** - Ayrıştırılmış sorumluluklar