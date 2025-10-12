# go-cam

[![Build Status](https://github.com/devsolux/go-cam/actions/workflows/build.yml/badge.svg)](https://github.com/devsolux/go-cam/actions/workflows/build.yml)
[![License](https://img.shields.io/github/license/devsolux/go-cam)](/LICENSE)
[![Release](https://img.shields.io/github/v/release/devsolux/go-cam.svg)](https://github.com/devsolux/go-cam/releases/latest)

> Detect Surveillance Cameras — fast and simple!

Detect open RTSP hosts, fingerprint device models, brute-force stream routes and credentials with customizable
dictionaries (see /dictionaries). Outputs a concise, user-friendly report.

Download

- Precompiled binaries for Windows, macOS and Linux are available on the releases page:
  https://github.com/devsolux/go-cam/releases

Install (with Go)

- If you have the Go toolchain and modules enabled:

```bash
go install github.com/devsolux/go-cam@latest
go-cam [options]
```

Options

- Common CLI options:

```bash
OPTIONS:
-t, --targets: The targets on which to scan for open RTSP streams - required (ex: 172.16.100.0/24)
-p, --ports: The ports on which to search for RTSP streams (Default: 554,5554,8554)
-s, --scan-speed: The nmap speed preset to use for scanning, lower is stealthier (Default: 4)
-I, --attack-interval: The interval between each attack, higher is stealthier e.g., 2000ms (Default: 0ms)
-T, --timeout: The timeout to use for attack attempts (Default: 2000ms)
-r, --custom-routes: Path to a custom routes dictionary (optional)
-c, --custom-credentials: Path to a custom credentials JSON dictionary (optional)
-o, --output-file: Output scan results as a JSON file. If not specified, results are not written to a file.
-d, --debug: Enable debug logs
-v, --verbose: Enable verbose curl logs (not recommended)
-h, --help: Displays this help message
```

Notes

- The mirrored site keeps relative links so you can browse offline.
- Use the --serve flag to quickly preview the mirror via a local web server.

## Usage Binary (macOS)

```bash
curl -L -o go-cam_0.1.0_darwin_arm64.tar.gz https://github.com/devsolux/go-cam/releases/download/v0.1.0/go-cam_0.1.0_darwin_arm64.tar.gz
tar -xzf go-cam_0.1.0_darwin_arm64.tar.gz
cd go-cam_0.1.0_darwin_arm64
chmod +x go-cam

./go-cam --help
```

## Usage go-cam (macOS)

```bash
brew install nmap
curl -L -o routes https://raw.githubusercontent.com/devsolux/go-cam/refs/heads/main/dictionaries/routes
curl -L -o credentials.json https://raw.githubusercontent.com/devsolux/go-cam/refs/heads/main/dictionaries/credentials.json
touch output.json
./go-cam -t 192.168.178.0/24 --custom-routes ./routes --custom-credentials ./credentials.json --output-file ./output.json
```

## Dependencies

### macOS

go-curl is a cgo binding to libcurl, need the libcurl development library and pkg-config available when building.
Without those the build will fail.

CGO must be enabled (CGO_ENABLED=1) to use go-curl. Cross-compiling requires a matching libcurl for the target.

```bash
xcode-select --install
brew install curl pkg-config

export PKG_CONFIG_PATH="$(brew --prefix)/opt/curl/lib/pkgconfig"
```

### Ubuntu / Debian

```bash
sudo apt-get update
sudo apt-get install -y libcurl4-openssl-dev pkg-config build-essential
```

### Fedora / RHEL

```bash
sudo dnf install -y libcurl-devel pkgconfig make gcc
```

### Alpine Linux

```bash
apk add --no-cache curl-dev pkgconfig build-base
```

### Windows (MSYS2 / MinGW)

```bash
# Recommended to install MSYS2 and use mingw environment
# Setup MSYS2: https://github.com/msys2/setup-msys2
pacman -Syu
pacman -S --needed mingw-w64-x86_64-toolchain mingw-w64-x86_64-curl mingw-w64-x86_64-pkg-config
```

## Installed Modules

```bash

go mod init github.com/devsolux/go-cam

# Latest versions
go get github.com/Ullaakut/nmap/v3@latest
go get github.com/Ullaakut/go-curl@v1.0.2
go get github.com/spf13/pflag@latest
go get github.com/spf13/viper@latest
go get github.com/fatih/color@latest

go mod tidy
```

## License

This project is licensed under the terms described in the [LICENSE](LICENSE) file.

