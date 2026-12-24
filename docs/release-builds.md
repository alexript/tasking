# Release builds

Create versioned binaries for Linux, macOS, and Windows on amd64 and arm64:

```bash
scripts/release.sh v0.1.0
```

The script requires a clean Git working tree, disables CGO and VCS stamping, trims local paths, clears the linker build ID, and injects the requested version. Artifacts are written to `dist/v0.1.0` with a copy of the MIT license and a `SHA256SUMS` file covering the license and every binary. Verify the checksums and inspect the embedded version with:

```bash
cd dist/v0.1.0
sha256sum -c SHA256SUMS
./tasking_v0.1.0_linux_amd64 version
```

Set `PLATFORMS` to a space-separated list of Go `os/arch` pairs to build a subset. `DIST_DIR` changes the parent output directory.

