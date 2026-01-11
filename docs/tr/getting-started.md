# Başlangıç

## Gereksinimler

- Go 1.21+
- Make (opsiyonel)

## Kurulum

```bash
# Repoyu klonla
git clone https://github.com/user/lazy_go.git
cd lazy_go

# Bağımlılıkları indir
go mod download

# Derle
make build
# veya
go build -o bin/lazy_go ./cmd/lazy_go
```

## Kullanım

```bash
# Yardım göster
./bin/lazy_go --help

# Sürüm göster
./bin/lazy_go --version

# Dil değiştir
./bin/lazy_go --lang=tr

# Ayrıntılı mod
./bin/lazy_go --verbose
```

## Make Komutları

```bash
make build          # Uygulamayı derle
make run            # Derle ve çalıştır
make test           # Testleri çalıştır
make test-coverage  # Coverage raporu oluştur
make lint           # Linter çalıştır
make fmt            # Kodu formatla
make clean          # Build dosyalarını temizle
make cross-build    # Tüm platformlar için derle
make help           # Tüm komutları göster
```

## Hızlı Özelleştirme

1. `go.mod` içindeki modül adını değiştir
2. Tüm Go dosyalarındaki import yollarını güncelle
3. `internal/app/app.go` dosyasını kendi mantığınla değiştir
4. `assets/locales/` içine çeviriler ekle
