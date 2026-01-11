# Lazy Go Template

Basit ve verimli Go CLI araçları geliştirmek için bir şablon proje.

## Özellikler

- 🌍 **Çoklu Dil Desteği (i18n)** - Sistem dilini otomatik algılar, varsayılan İngilizce
- 📦 **EmbedFS** - Dil dosyaları ve statik içerik binary'e gömülür
- 🏗️ **Temiz Mimari** - `cmd/`, `pkg/`, `internal/`, `assets/` yapısı
- 🚀 **CI/CD** - GitHub Actions ile otomatik test, lint ve release
- 🔧 **Kolay Flagler** - `-v/--version`, `-h/--help`, `-l/--lang` hazır

## Proje Yapısı

```
lazy_go/
├── cmd/
│   └── lazy_go/
│       └── main.go          # Uygulama giriş noktası
├── internal/
│   └── app/
│       └── app.go           # Ana uygulama mantığı
├── pkg/
│   ├── flags/
│   │   └── flags.go         # CLI flag yönetimi
│   └── i18n/
│       └── i18n.go          # Çoklu dil desteği
├── assets/
│   ├── embed.go             # EmbedFS tanımları
│   └── locales/
│       ├── en.json          # İngilizce çeviriler
│       └── tr.json          # Türkçe çeviriler
├── .github/
│   └── workflows/
│       ├── ci.yml           # CI pipeline
│       └── release.yml      # CD/Release pipeline
├── Makefile                 # Build komutları
├── go.mod                   # Go modül tanımı
└── README.md
```

## Hızlı Başlangıç

### Gereksinimler

- Go 1.21+
- Make (opsiyonel)

### Kurulum

```bash
# Projeyi klonla
git clone https://github.com/user/lazy_go.git
cd lazy_go

# Bağımlılıkları indir
go mod download

# Derle
make build
# veya
go build -o bin/lazy_go ./cmd/lazy_go

# Çalıştır
./bin/lazy_go --help
```

### Kullanım

```bash
# Yardım göster
./bin/lazy_go --help
./bin/lazy_go -h

# Sürüm bilgisi
./bin/lazy_go --version
./bin/lazy_go -v

# Dil değiştir
./bin/lazy_go --lang=tr
./bin/lazy_go -l tr
```

## Geliştirme

### Make Komutları

```bash
make build          # Derle
make run            # Derle ve çalıştır
make test           # Testleri çalıştır
make test-coverage  # Coverage raporu oluştur
make lint           # Linter çalıştır
make fmt            # Kodu formatla
make clean          # Build dosyalarını temizle
make cross-build    # Tüm platformlar için derle
make help           # Tüm komutları göster
```

### Yeni Dil Eklemek

1. `assets/locales/` klasörüne yeni bir JSON dosyası ekleyin (örn: `de.json`)
2. Tüm anahtarları çevirin
3. Otomatik olarak algılanacaktır

```json
{
  "app_description": "Ein einfaches und effizientes CLI-Tool",
  "welcome_message": "Willkommen!"
}
```

### Yeni Flag Eklemek

[pkg/flags/flags.go](pkg/flags/flags.go) dosyasını düzenleyin:

```go
type Config struct {
    // ... mevcut flagler
    YeniFLag string  // Yeni flaginiz
}

func Parse() *Config {
    // ...
    flag.StringVar(&cfg.YeniFlag, "yeni", "", i18n.T("flag_yeni_desc"))
}
```

## CI/CD

### CI Pipeline (ci.yml)

Her push ve PR'da otomatik çalışır:
- ✅ Unit testler
- ✅ Race condition kontrolü
- ✅ Linting (golangci-lint)
- ✅ Build kontrolü

### Release Pipeline (release.yml)

Yeni release oluşturulduğunda:
- 🔨 Tüm platformlar için binary derlenir
- 📦 tar.gz/zip arşivleri oluşturulur
- 📤 GitHub Releases'a otomatik yüklenir
- 🔐 SHA256 checksum dosyası oluşturulur

### Release Oluşturma

```bash
# Yeni tag oluştur
git tag v1.0.0
git push origin v1.0.0

# GitHub'da release oluştur
# Actions otomatik olarak binary'leri derleyip yükleyecek
```

## Desteklenen Platformlar

| OS      | Arch  | Binary                      |
|---------|-------|-----------------------------|
| Linux   | amd64 | lazy_go-vX.X.X-linux-amd64  |
| Linux   | arm64 | lazy_go-vX.X.X-linux-arm64  |
| macOS   | amd64 | lazy_go-vX.X.X-darwin-amd64 |
| macOS   | arm64 | lazy_go-vX.X.X-darwin-arm64 |
| Windows | amd64 | lazy_go-vX.X.X-windows-amd64.exe |

## Lisans

MIT License - [LICENSE](LICENSE) dosyasına bakın.
