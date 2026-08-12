package blockchain

import "errors"

var (
	// ErrRPCConnection RPC bağlantı hatası
	ErrRPCConnection = errors.New("RPC bağlantı hatası")

	// ErrInvalidConfig geçersiz konfigürasyon
	ErrInvalidConfig = errors.New("geçersiz konfigürasyon")

	// ErrHealthCheck sağlık kontrolü başarısız
	ErrHealthCheck = errors.New("sağlık kontrolü başarısız")

	// ErrTimeout işlem zaman aşımı
	ErrTimeout = errors.New("işlem zaman aşımı")

	// ErrNetworkNotSupported desteklenmeyen ağ
	ErrNetworkNotSupported = errors.New("desteklenmeyen ağ")

	// ErrRPCUnavailable RPC hizmeti kullanılamıyor
	ErrRPCUnavailable = errors.New("RPC hizmeti kullanılamıyor")

	// ErrInvalidResponse geçersiz RPC yanıtı
	ErrInvalidResponse = errors.New("geçersiz RPC yanıtı")

	// ErrUnsupportedChain desteklenmeyen zincir
	ErrUnsupportedChain = errors.New("desteklenmeyen zincir")

	// ErrInvalidAddress geçersiz adres formatı
	ErrInvalidAddress = errors.New("geçersiz adres formatı")

	// ErrRateLimit istek limiti aşıldı
	ErrRateLimit = errors.New("istek limiti aşıldı")
)
