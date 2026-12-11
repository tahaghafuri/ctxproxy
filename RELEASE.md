# ctxproxy v0.1.0

First release — built **without GitHub Actions** (account Actions locked by billing).

## Go package (module)

Already on the public module proxy:

```bash
go install github.com/tahaghafuri/ctxproxy/cmd/ctxproxy@latest
```

Pseudo-version currently served:

`v0.0.0-20261211201529-b1a60ca6e902`

### Pin a real semver tag (run once on your machine)

```bash
git clone https://github.com/tahaghafuri/ctxproxy && cd ctxproxy
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
# then:
go install github.com/tahaghafuri/ctxproxy/cmd/ctxproxy@v0.1.0
```

Optional GitHub Release UI (no Actions needed):

1. https://github.com/tahaghafuri/ctxproxy/releases/new
2. Tag: `v0.1.0`
3. Upload the binary zip from the conversation / local build

## Binary checksums (SHA-256)

```
2f293dd8dfe9fda6b752772312c07e56142b8901eef057842d19053dac6c9363  ctxproxy_v0.1.0_darwin_amd64
29c10ba29e8a2bd0bfa0395489328c70285e64722c6b582b48cabfb0e87e15a3  ctxproxy_v0.1.0_darwin_arm64
41d61910f0744c39285a0508975b268e4e66cb40185f42625672a5acdd45eb6a  ctxproxy_v0.1.0_linux_amd64
e7e8311f89d92a2ba47b81cd955a458237f5ade000f204b2b03710a5ddc8eb1d  ctxproxy_v0.1.0_linux_arm64
70efc42274fa7205ec9c5b9739faa53ffb01ab2880b025c56d84f56cb261a689  ctxproxy_v0.1.0_windows_amd64.exe
```

## Platforms

| File | OS / Arch |
|------|-----------|
| `ctxproxy_v0.1.0_linux_amd64` | Linux x86_64 |
| `ctxproxy_v0.1.0_linux_arm64` | Linux ARM64 |
| `ctxproxy_v0.1.0_darwin_amd64` | macOS Intel |
| `ctxproxy_v0.1.0_darwin_arm64` | macOS Apple Silicon |
| `ctxproxy_v0.1.0_windows_amd64.exe` | Windows x86_64 |
