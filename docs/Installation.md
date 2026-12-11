# Installation & releases

## Go install (module / package)

```bash
go install github.com/tahaghafuri/ctxproxy/cmd/ctxproxy@latest
# or pin a version:
go install github.com/tahaghafuri/ctxproxy/cmd/ctxproxy@v0.1.0
```

The module path is `github.com/tahaghafuri/ctxproxy`.

## Binary from GitHub Releases

Download the asset for your OS/arch from:

https://github.com/tahaghafuri/ctxproxy/releases

Checksums are in `checksums.txt` on each release.

## Docker

```bash
docker build -t ctxproxy .
docker run --rm -p 8080:8080 ctxproxy
```

## From source

```bash
git clone https://github.com/tahaghafuri/ctxproxy
cd ctxproxy
make test && make build
./bin/ctxproxy
```

## Cutting a release

1. **Actions → Release → Run workflow** and enter `v0.1.0` (or next version), **or**
2. Push a tag: `git tag v0.1.0 && git push origin v0.1.0`

The workflow builds linux/darwin/windows binaries, publishes a GitHub Release, and attaches artifacts so `go install ...@v0.1.0` resolves cleanly.
