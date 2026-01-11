# CI/CD Pipeline

## Genel Bakış

Bu şablon iki GitHub Actions workflow içerir:

1. **CI** (`ci.yml`) - Her push ve PR'da çalışır
2. **Release** (`release.yml`) - Release oluşturulduğunda çalışır

## CI Pipeline

Tetikleyiciler:
- `main`/`master`'a push
- `main`/`master`'a pull request

### Job'lar

| Job | Açıklama |
|-----|----------|
| `test` | Race detection ve coverage ile unit testler |
| `lint` | Kod kalitesi için golangci-lint |
| `build` | Derlemenin başarılı olduğunu doğrular |

## Release Pipeline

GitHub release oluşturulduğunda tetiklenir.

### Ne Yapar

1. Tüm platformlar için binary derler:
   - Linux (amd64, arm64)
   - macOS (amd64, arm64)
   - Windows (amd64)

2. Arşivler oluşturur:
   - Linux/macOS için `.tar.gz`
   - Windows için `.zip`

3. GitHub Releases'a yükler

4. SHA256 checksum oluşturur

### Release Oluşturma

```bash
# Tag oluştur ve push et
git tag v1.0.0
git push origin v1.0.0

# GitHub → Releases → Create new release
# Tag'i seç, release notları ekle, yayınla
# Actions otomatik olarak binary'leri derleyip yükler
```

### Binary İsimlendirme

Format: `lazy_go-{version}-{os}-{arch}{ext}`

Örnekler:
- `lazy_go-v1.0.0-linux-amd64.tar.gz`
- `lazy_go-v1.0.0-darwin-arm64.tar.gz`
- `lazy_go-v1.0.0-windows-amd64.zip`

## Sürüm Enjeksiyonu

Sürüm bilgisi derleme zamanında `-ldflags` ile enjekte edilir:

```bash
go build -ldflags "-X main.Version=v1.0.0 -X main.BuildDate=2024-01-01 -X main.GitCommit=abc123"
```

Bu, Makefile ve release workflow tarafından otomatik olarak yapılır.

## Yerel Cross-Compilation

```bash
# Tüm platformlar için yerel olarak derle
make cross-build

# Binary'ler dist/ içinde olacak
ls dist/
```
