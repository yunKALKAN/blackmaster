# Mucize ekosistem haritası

Bu repo çekirdek / ajan katmanıdır. Web UI yok. Trafik ve dofollow link ürün sitelerinde.

## Ürünler

- [Maymuncuk](https://maymuncuk.online) — `maymuncuk-online`
- [SpeakAndGo Panel](https://speakandgopanel.info) — `speakandgopanel`
- [MucizeWORK](https://mucizework.com) — `muc-zew`
- [MIOS](https://mios.company) — panel `mios45`, Go `mios-core` (`github.com/mios-platform/mios`)
- [Web6XIS](https://web6xis.com)
- [MucizeGPT](https://mucizegpt.com.tr)
- [SpeakAndGo](https://speakandgo.com.tr)
- [ChatMIOS](https://chatmios.fun) — `chatmio`
- [YouTurk](https://github.com/yunKALKAN/youturk)
- [Reji / faco12](https://github.com/yunKALKAN/faco12)

## Go workspace (lokal, commitlenmez)

```
go 1.26.6
use (
    ./blackmaster   # module github.com/mucize/mios
    ./mios-core     # module github.com/mios-platform/mios
)
```

İki modül birleşmez. `replace` + `use` aynı module için yasak.

## Zincir notu

`mzc_core1` registry’deki `moto7asSNkB2…` mainnet’te **Moto Vault** bytecode. MZC hello-world (`J2Q8…`) mainnet’te yok.
