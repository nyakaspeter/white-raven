# White Raven

White Raven is a torrent media player for Samsung Smart TV E, F, and H series. This repository contains the complete application:

- `widget/`: the legacy Samsung Smart TV widget
- `server/`: White Raven Server (`wrserver`)
- `browser/`: the browser development harness
- `build/`: the widget packager

The project is a fork of the original [White Raven](https://github.com/silentmurdock/whiteraven) widget and [wrserver](https://github.com/silentmurdock/wrserver).

## Features

- Torrent streaming from memory or disk
- Torrentio, Torznab, nCore, and iNSANE torrent search
- Automatic subtitle search by IMDb ID, title, or file hash
- Movie and TV metadata discovery
- Torrent receiver page
- Local media player integration
- Rooted and rootless Samsung TV packages
- Browser harness for development without a TV

## Installing on a Samsung TV

### For non-rooted Samsung E, F, H series

1. Run White Raven Server on another device in the local network.
2. Create a `WhiteRaven` folder on a FAT32 USB drive.
3. Extract the rootless widget zip into that folder.
4. Connect the drive to the TV and launch White Raven.

### For rooted Samsung E, F, H series

1. Connect to your television over FTP/SSH.
2. Create a folder named as `WhiteRaven` inside the `/mtd_rwcommon/widgets/user` directory.
3. Extract the contents of the downloaded zip file to this directory.
4. Configure any provider credentials or server flags in `server.init` inside the `server` directory.
5. Reboot your television.
6. After reboot White Raven should show up in the apps section. After launching it, it should automatically start the server and connect to it.

## Development

Go 1.27 or newer is required.

Start White Raven Server on port 9000:

```sh
go run ./server -port 9000 -log
```

In another terminal, start the browser harness:

```sh
go run ./browser -server http://127.0.0.1:9000
```

## Building the widget

Build the rootless widget:

```sh
go run ./build rootless -version 0.8.0
```

This creates `build/whiteraven-rootless-0.8.0.zip`.

Build the rooted widget:

```sh
go run ./build rooted -version 0.8.0
```

This cross-compiles `./server` for Linux/ARMv7, embeds it as `server/wrserver`, and creates `build/whiteraven-0.8.0.zip`.

## Building White Raven Server

For local development:

```sh
go build -o build/wrserver ./server
```

For a versioned standalone build, inject the same release value through Go's linker:

```sh
go build -trimpath -ldflags="-s -w -X github.com/nyakaspeter/white-raven/build/version.Value=0.8.0" -o build/wrserver ./server
```

Cross-compilation examples:

```sh
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/nyakaspeter/white-raven/build/version.Value=0.8.0" -o build/wrserver-linux-armv7 ./server
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/nyakaspeter/white-raven/build/version.Value=0.8.0" -o build/wrserver-linux-x64 ./server
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/nyakaspeter/white-raven/build/version.Value=0.8.0" -o build/wrserver-windows-x64.exe ./server
```

## Server command-line arguments

- `-host`: interface/IP to listen on
- `-port`: HTTP port; default `9000`
- `-storagetype`: `memory` or `file`; default `memory`
- `-memorysize`: memory storage size in MB; minimum `64`, default `128`
- `-dir`: download directory for file storage; default `data`
- `-downrate`: download limit in Kbps; `0` is unlimited
- `-uprate`: upload limit in Kbps; `0` disables uploading
- `-maxconn`: maximum connections per torrent; default `50`
- `-nodht`: disable DHT
- `-noipv6`: disable IPv6 torrent sockets
- `-noutp`: disable uTP torrent sockets; default `false`
- `-torznabfeeds`: Torznab feeds as a JSON array containing `url` and `apiKey`
- `-ncoreuser` and `-ncorepassword`: nCore credentials
- `-insaneuser` and `-insanepassword`: iNSANE credentials
- `-osapikey`: OpenSubtitles.com API key
- `-osuser` and `-ospassword`: optional OpenSubtitles.com credentials
- `-tmdbkey`: TMDB API key
- `-receiver`: enable the receiver page; default `true`
- `-cors`: enable API CORS; default `true`
- `-background`: run in the background
- `-log`: enable logs

Example using file storage:

```sh
./build/wrserver -storagetype file -dir downloads
```

Example using multiple Torznab feeds:

```sh
./build/wrserver -torznabfeeds '[{"url":"http://192.168.0.2:9117/api/v2.0/indexers/all/results/torznab/api","apiKey":"YOUR_API_KEY"},{"url":"http://192.168.0.2:9696/1/api","apiKey":"YOUR_API_KEY"}]'
```

## Companion app

`companion/` contains the White Raven Companion, a small Wails application for Android, macOS, Windows, and Linux. It can run White Raven Server, modify configuration, and shows a live log. It can also install the widget on TV.

### Install Wails v3 and build the desktop companion:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
cd companion
wails3 build
```

### Build an Android APK after installing the Android SDK, NDK, and a JDK:

```sh
cd companion
wails3 package GOOS=android
```

The build is written to `companion/bin/`. Wails mobile support is currently experimental.

## Automated releases

Widget releases use `vX.Y.Z`; companion releases use `companion-vX.Y.Z` and
start at `1.0.0`. Each line independently applies Conventional Commit rules:
`feat:` increments minor, breaking changes increment major, and other
conventional commits increment patch. Only commits touching that component's
inputs contribute to its version. Documentation-only changes publish neither.

Widget inputs include `widget/`, `build/`, the shared `server/`, and root Go
dependencies. Companion inputs include `companion/`, the shared `server/`,
`build/version/`, and root Go dependencies. Each workflow and its release scripts
also count as build inputs. Shared changes can therefore release both products.

Widgets publish as soon as both widget packages are built. Each companion
platform uploads independently to the companion release; a slow or failed macOS
build does not hold up widgets or the other companion downloads. The companion
release remains a draft until its first platform download is uploaded.

The companion updater searches stable `companion-v*` releases for the newest
available download for its platform. Widget installation searches stable `v*`
releases for the appropriate rooted or rootless ZIP. Both paginate the release
list and ignore drafts and prereleases. Companion releases are not marked as
GitHub's latest release, preserving legacy widget download discovery.

The split companion line requires one manual installation for users of the old
combined release line. Android retains the signing key and uses a higher
internal version-code range, so it can be installed over the existing app
without uninstalling or losing configuration.


## Terms of service

[Terms of service](TOS)

## License

[GNU General Public License version 3](LICENSE)
