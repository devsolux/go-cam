# go-cam

`go-cam` is a Go command-line tool for authorized RTSP camera assessments. It detects RTSP endpoints, identifies camera models when available, and checks whether streams are accessible. The scanner can probe stream paths and credentials, so use it only on systems within the scope of an authorized assessment.

## Reports

The terminal report shows each device’s address, RTSP port, availability, authentication type, and detected stream paths. Use `--output-file` to save a JSON copy for review. The JSON report records whether credentials were found and leaves the `username` and `password` fields blank. Treat raw `--verbose` curl traces as sensitive because they may contain credentials.

## Development requirements

- Go 1.27.5 or later, as specified in [go.mod](go.mod).
- A C compiler, `pkg-config`, and libcurl development files for the build platform. The libcurl Go binding requires CGO.
- Nmap on `PATH` when running the scanner.

| Platform | Native dependencies |
| --- | --- |
| macOS | Xcode Command Line Tools, libcurl, and pkg-config |
| Ubuntu or Debian | `build-essential`, `libcurl4-openssl-dev`, and `pkg-config` |
| Fedora or RHEL | `gcc`, `libcurl-devel`, and `pkgconf-pkg-config` |
| Alpine Linux | `build-base`, `curl-dev`, and `pkgconf` |
| Windows | An MSYS2 toolchain with matching libcurl and pkgconf packages |

## Repository layout

| Path | Purpose |
| --- | --- |
| [`main.go`](main.go) | CLI entry point and report file handling |
| [`cmd/`](cmd/) | Scanner, terminal output, and JSON reporting |
| [`cmd/go-cam-inventory/`](cmd/go-cam-inventory/) | Standalone TCP reachability inventory and JSON output |
| [`dictionaries/`](dictionaries/) | Stream path and credential dictionaries |
| [`.github/workflows/build.yml`](.github/workflows/build.yml) | Manually dispatched inventory release workflow |

## RTSP inventory CLI

`go-cam-inventory` checks TCP reachability for the exact RTSP endpoints you list and writes a JSON report to stdout. It opens a TCP connection through libcurl without sending an application request or attempting authentication. A reachable endpoint indicates that its TCP port accepted a connection. Confirm the application protocol separately when needed.

```bash
go-cam-inventory camera.example:554 '[2001:db8::10]:554' > output.json
```

## Inventory releases

Manually run **Release RTSP Inventory** with an existing `vMAJOR.MINOR.PATCH` tag that includes the inventory CLI. Tags such as `v1.2.3-rc.1` produce prereleases. GoReleaser OSS builds one binary per native runner with `build --single-target`, and each job archives its binary with the license. The targets are Linux AMD64, macOS ARM64, and macOS AMD64. The publish job generates release notes on the first run, signs the combined `checksums.txt` with Sigstore, and uses the repository’s `GITHUB_TOKEN` to publish the archives. Re-runs preserve existing notes and refresh the inventory assets. GoReleaser OSS requires no paid license.

The release contains inventory `.tar.gz` archives, the archive checksum manifest, and its Sigstore bundle. Windows packages, Homebrew formulas, and Linux distribution packages are outside this release configuration.

## Local release validation

Run a native snapshot with `make release` after installing GoReleaser OSS and the C build dependencies. On Apple Silicon, the Docker runner exercises a Linux ARM64 build. For a macOS ARM64 build, run the native snapshot on the host. Linux AMD64 builds run on the native GitHub Actions runner.

```bash
./release/linux-arm64.sh
./release/linux-arm64.sh tag-check v1.2.3
```

The Docker runner requires Docker Desktop and Go on the host. The tag check expects the specified tag to be checked out with a clean working tree. Both modes write the local Linux binary to `dist-linux-arm64/go-cam-inventory`.

Release binaries link to libcurl dynamically. The macOS archives use the Homebrew libcurl dependency. On Linux, check the target distribution’s runtime libcurl and glibc versions against the build environment. The local Docker image uses Debian, and the hosted Linux release uses Ubuntu 24.04, so validate runtime compatibility on the distribution where you plan to use the binary.

## License

See [LICENSE](LICENSE) for the license terms.
