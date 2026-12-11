# ctxproxy Releases

## v0.1.0 (Published)

The `v0.1.0` tag and GitHub Release are already published:
- Install: `go install github.com/tahaghafuri/ctxproxy/cmd/ctxproxy@v0.1.0`
- Release page: https://github.com/tahaghafuri/ctxproxy/releases/tag/v0.1.0

### Binary Checksums (SHA-256)

```
2f293dd8dfe9fda6b752772312c07e56142b8901eef057842d19053dac6c9363  ctxproxy_v0.1.0_darwin_amd64
29c10ba29e8a2bd0bfa0395489328c70285e46722c6b582b48cabfb0e87e15a3  ctxproxy_v0.1.0_darwin_arm64
41d61910f0744c39285a0508975b268e4e66cb40185f42625672a5acdd45eb6a  ctxproxy_v0.1.0_linux_amd64
e7e8311f89d92a2ba47b81cd955a458237f5ade000f204b2b03710a5ddc8eb1d  ctxproxy_v0.1.0_linux_arm64
70efc42274fa7205ec9c5b9739faa53ffb01ab2880b025c56d84f56cb261a689  ctxproxy_v0.1.0_windows_amd64.exe
```

## Future Releases (`v0.2.0+`)

Releases are automated via `.gitlab-ci.yml` + `.goreleaser.yaml`:
1. Ensure `GITHUB_TOKEN` is configured in GitLab CI/CD Variables.
2. Push a new semver tag:
   ```bash
   git tag -a v0.2.0 -m "v0.2.0"
   git push origin v0.2.0
   ```
3. GitLab CI runs `test` and then `goreleaser release --clean` to publish artifacts and `checksums.txt` to GitHub Releases.
