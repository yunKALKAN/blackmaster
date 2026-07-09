# MIOS v0.8.x — Treasury Control Plane Program

## Amaç

Treasury Control Plane, zincir üzerindeki fon hareketlerini güvenli, izlenebilir ve doğrulanabilir şekilde yönetir.

Başlıca hedefler:

* Merkezi Treasury Registry
* Politika değerlendirmesi
* Çok aşamalı onay
* Güvenli işlem yürütme
* Receipt üretimi
* Audit kaydı
* Operasyonel izleme

---

# Sprint 1 — Infrastructure

## Teslimatlar

```text
internal/blockchain/
    client.go
    provider.go
    health.go
    config.go
    retry.go
```

### Acceptance

* RPC bağlantısı
* Timeout
* Retry
* Provider abstraction
* Health endpoint

---

# Sprint 2 — Treasury Registry

```text
internal/treasury/
    registry.go
    wallet.go
    vault.go
    policy.go
```

### Registry

**Wallet**

* WalletID
* Address
* Chain
* Role
* CustodyType
* Status

**Vault**

* VaultID
* Wallets
* Asset
* Reserve
* Policies

**Policy**

* PolicyID
* Enabled
* Version

### Acceptance

* Registry yüklenebiliyor.
* Şema doğrulanıyor.
* Versiyon uyumluluğu kontrol ediliyor.

---

# Sprint 3 — Verification Engine

Doğrulamalar:

* RPC
* Wallet
* Vault
* Balance
* Chain
* Address

Sonuç:

```text
Verified

Warning

Failed
```

### Acceptance

* Tüm kayıtlar taranabiliyor.
* Ayrıntılı rapor üretiliyor.

---

# Sprint 4 — Policy Engine

Kurallar:

* MultiSig
* TwoStageApproval
* DailyLimit
* MaxTransfer
* TreasuryReserve
* AllowedDestination
* AllowedAsset
* TimeWindow

Her kural bağımsız değerlendirilir.

Çıktı:

* PASS
* FAIL
* WARNING

---

# Sprint 5 — Approval Engine

Durumlar:

```text
Requested

Stage1Approved

Stage2Approved

ReadyToExecute
```

Yetkilendirme mantığı burada tutulur.

---

# Sprint 6 — Execution Engine

Sorumlulukları:

* İşlem oluşturma
* Simülasyon
* İmzalama
* Gönderme
* Confirmation takibi

İlk aşamada yalnızca simülasyon ve test ağı kullanılmalıdır.

---

# Sprint 7 — Receipt Engine

Her başarılı işlem için:

* Receipt
* Receipt Hash
* Execution ID
* Policy özeti

üretilir.

Receipt değiştirilemez olmalıdır.

---

# Sprint 8 — Audit Ledger

Kaydedilecek olaylar:

* Registry değişiklikleri
* Politika değerlendirmeleri
* Onaylar
* İşlem yürütme
* Receipt oluşturma
* Hata kayıtları

Her kayıt:

* EventID
* Timestamp
* Actor
* Hash
* Signature

alanlarını içermelidir.

---

# Sprint 9 — Monitoring

Health Dashboard

Gösterilecek bilgiler:

* RPC durumu
* Wallet doğrulaması
* Vault durumu
* Politika durumu
* Son Receipt
* Son Audit
* Bekleyen onaylar

---

# Sprint 10 — Operational Modes

Desteklenecek çalışma modları:

| Mod         | Açıklama                                                                   |
| ----------- | -------------------------------------------------------------------------- |
| Maintenance | Bakım; yazma işlemleri kapalı.                                             |
| ReadOnly    | Yalnızca sorgular ve doğrulamalar.                                         |
| Canary      | Sınırlı kapsamlı kontrollü işlemler.                                       |
| Operational | Normal operasyon.                                                          |
| Emergency   | Yeni işlemler durdurulur, yalnızca kritik kurtarma prosedürleri uygulanır. |

Mod değişikliği Audit Ledger'a kaydedilmelidir.

---

# Release Gate

Üretime geçmeden önce aşağıdaki kontrollerin tamamı başarıyla geçmelidir:

* Infrastructure PASS
* Registry PASS
* Verification PASS
* Policy PASS
* Approval PASS
* Execution Simulation PASS
* Receipt PASS
* Audit PASS
* Monitoring PASS

---

# Operasyon İlkeleri

Üretimde aşağıdaki kurallar önerilir:

* Yazma işlemleri yalnızca onay akışını tamamladıktan sonra başlatılır.
* Secrets (özel anahtarlar, API anahtarları vb.) kaynak kodunda veya sürüm kontrolünde tutulmaz.
* Kritik yapılandırma değişiklikleri ve operasyon modu değişiklikleri denetlenebilir şekilde kaydedilir.
* Üretim öncesi değişiklikler mümkün olduğunca test ağı veya simülasyon ortamında doğrulanır.
* Operasyon sırasında sağlık kontrolleri ve denetim kayıtları düzenli olarak gözden geçirilir.

---

# Release Gate vs Runbook Ayrımı

**Release Gate** → Sistemin üretime çıkmaya hazır olup olmadığını doğrular.

**Runbook** → Üretimde sistemi nasıl çalıştıracağınızı ve olaylara nasıl müdahale edeceğinizi tanımlar.

Bu ayrım production sistemleri için kritik önem taşır.

---

# Blockchain Güvenlik Protokolleri

**AJAN_1_Core Direktifi Uygulandı:**

* ✅ Multi-Sig: Kritik imzalar Multi-Sig ile yapılır
* ✅ 2-Stage Approval: Her önemli eylem iki aşamalı onaydan geçer
* ✅ MEV Guard: MEV korumalı routing ve private tx kullanımı
* ✅ Private RPC: İmza ve kritik işlemler sadece Private RPC üzerinden
* ✅ Immutable Logging: Tüm olaylar değiştirilemez loglara kaydedilir

---

# Gerçek Ethereum Cüzdanları Entegrasyonu

**Mevcut Durum:**

* 16 Ethereum cüzdanı entegre edildi
* Toplam bakiye: ₺309.40
* En yüksek bakiye: ₺240.98 (02_GIZLI_GECIT)
* Blockchain: Ethereum Mainnet
* Network: Mainnet

**Cüzdan Rolleri:**

* MAIN_WALLET, TREASURY_BANK, BRIDGE_WALLET
* TARGET_VAULT, RESCUE_VAULT, BACKUP_CENTER
* ORACLE_WALLET, NFT_RECEIPT, COURIER_TRANSFER

---

# MIOS v0.8.x Roadmap Güncellemesi

**Phase 1: Infrastructure** ✅ TAMAMLANDI
* Blockchain Client
* Config
* Health
* Retry Policy
* Gerçek Ethereum Cüzdanları Entegrasyonu

**Phase 2: Treasury Registry** (Sprint 2)
* Wallet
* Vault
* Policy

**Phase 3: Verification Engine** (Sprint 3)
* RPC Doğrulama
* Wallet Doğrulama
* Vault Doğrulama
* Balance Doğrulama

**Phase 4: Policy Engine** (Sprint 4)
* MultiSig
* TwoStageApproval
* DailyLimit
* MaxTransfer

**Phase 5: Approval Engine** (Sprint 5)
* Stage1Approval
* Stage2Approval
* ReadyToExecute

**Phase 6: Execution Engine** (Sprint 6)
* İşlem oluşturma
* Simülasyon
* İmzalama
* Gönderme

**Phase 7: Receipt Engine** (Sprint 7)
* Receipt üretimi
* Receipt Hash
* Execution ID

**Phase 8: Audit Ledger** (Sprint 8)
* Event kaydı
* Audit kaydı
* Immutable logging

**Phase 9: Monitoring** (Sprint 9)
* Health Dashboard
* RPC durumu
* Wallet doğrulaması

**Phase 10: Operational Modes** (Sprint 10)
* Maintenance
* ReadOnly
* Canary
* Operational
* Emergency

---

# Sonuç

Bu program, Treasury Control Plane'in geliştirilmesi için kapsamlı bir yol haritası sunar. Gerçek fon hareketleri içeren sistemlerde son aşamaya geçmeden önce uygun test, güvenlik ve operasyonel doğrulamaların tamamlanması önemlidir.