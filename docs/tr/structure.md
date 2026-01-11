# Proje Yapısı

```
lazy_go/
├── cmd/
│   └── lazy_go/
│       └── main.go           # Uygulama giriş noktası
├── internal/
│   └── app/
│       └── app.go            # Ana uygulama mantığı
├── pkg/
│   ├── flags/
│   │   └── flags.go          # CLI flag yönetimi
│   └── i18n/
│       └── i18n.go           # Çoklu dil desteği
├── assets/
│   ├── embed.go              # EmbedFS tanımları
│   └── locales/
│       ├── en.json           # İngilizce çeviriler
│       └── tr.json           # Türkçe çeviriler
├── .github/
│   └── workflows/
│       ├── ci.yml            # CI pipeline
│       └── release.yml       # CD/Release pipeline
├── docs/
│   ├── README.md             # Dokümantasyon indeksi
│   ├── en/                   # İngilizce dökümanlar
│   └── tr/                   # Türkçe dökümanlar
├── Makefile                  # Build komutları
├── go.mod                    # Go modül tanımı
└── README.md                 # Proje readme
```

## Klasör Amaçları

### `cmd/`
Uygulama giriş noktaları. Her alt klasör ayrı bir binary. Buradaki `main.go` minimal olmalı - sadece flag'leri parse edip `internal/app`'ı çağırmalı.

### `internal/`
Özel uygulama kodu. Diğer projeler tarafından import edilemez. Ana iş mantığını buraya koy.

### `pkg/`
Diğer projeler tarafından import edilebilecek kütüphaneler. `flags` ve `i18n` gibi yeniden kullanılabilir bileşenler içerir.

### `assets/`
Gömülü dosyalar (çeviriler, şablonlar, statik dosyalar). Go'nun `embed` paketini kullanarak binary'ye derlenir.

### `.github/workflows/`
GitHub Actions için CI/CD pipeline tanımları.

### `docs/`
Çoklu dilde proje dokümantasyonu.
