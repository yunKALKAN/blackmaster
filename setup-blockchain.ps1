# MIOS Blockchain Setup Script
# Gerçek blockchain bağlantısı kurulumu

Write-Host "MIOS Blockchain Setup" -ForegroundColor Cyan
Write-Host ""

# 1. Environment check
Write-Host "1. Environment kontrolü..." -ForegroundColor Yellow

if (-not (Test-Path ".env")) {
    Write-Host "  .env dosyası bulunamadı" -ForegroundColor Red
    Write-Host "  .env.example dosyasını kopyalayın ve gerçek değerleri girin" -ForegroundColor Yellow
    Copy-Item ".env.example" ".env"
    Write-Host "  .env dosyası oluşturuldu" -ForegroundColor Green
} else {
    Write-Host "  .env dosyası mevcut" -ForegroundColor Green
}

Write-Host ""

# 2. Solana Devnet RPC endpoint
Write-Host "2. Solana Devnet RPC endpoint:" -ForegroundColor Yellow
Write-Host "  Devnet: https://api.devnet.solana.com" -ForegroundColor Gray
Write-Host "  Mainnet: https://api.mainnet-beta.solana.com" -ForegroundColor Gray
Write-Host ""

# 3. Güvenlik uyarısı
Write-Host "⚠️ GÜVENLİK UYARISI" -ForegroundColor Red
Write-Host ""
Write-Host "  - Private key asla repository'ye commitlememeli" -ForegroundColor Red
Write-Host "  - .env dosyası .gitignore'e eklenmeli" -ForegroundColor Red
Write-Host "  - GitHub Secrets kullanılmalı" -ForegroundColor Red
Write-Host ""

# 4. Sonraki adımlar
Write-Host "4. Sonraki adımlar:" -ForegroundColor Yellow
Write-Host "  a) .env dosyasını düzenleyin" -ForegroundColor Gray
Write-Host "  b) Gerçek cüzdan adresinizi girin" -ForegroundColor Gray
Write-Host "  c) RPC URL'yi yapılandırın" -ForegroundColor Gray
Write-Host "  d) Private key'i güvenli şekilde saklayın" -ForegroundColor Gray
Write-Host ""

Write-Host "Setup Complete!" -ForegroundColor Green