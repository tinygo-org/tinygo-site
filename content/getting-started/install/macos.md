---
title: "macOS"
linkTitle: "macOS"
type: "docs"
weight: 45
description: >
  macOS install guide
---

This page has information on how to install and use TinyGo on macOS. If you wish to build TinyGo from source, for example if you intend to contribute to the project, please take a look [here](../../../docs/guides/build).

You must have Go v1.26 or above already installed on your machine in order to install TinyGo.

You can use Homebrew to install TinyGo using the following commands:

```shell
brew tap tinygo-org/tools
brew trust tinygo-org/tools
brew install tinygo
```

To upgrade an existing installation of TinyGo, you should run:

```shell
brew update
brew upgrade tinygo
```

### Alternative installation

#### Mac M1/M2

Download [this](https://github.com/tinygo-org/tinygo/releases/download/v0.45.0/tinygo0.45.0.darwin-arm64.tar.gz) file. Then, run the following commands:

```shell
tar xvzf tinygo0.45.0.darwin-arm64.tar.gz
export PATH=<extract location>/tinygo/bin:$PATH
```

You can test that the installation is working properly by running this code which should display the version number:

```shell
$ tinygo version
tinygo version 0.45.0 darwin/arm64 (using go version go1.27.4 and LLVM version 22.1.4)
```

If you are only interested in compiling TinyGo code for WebAssembly then you are done with the installation.

Otherwise, please continue with the installation of the additional requirements for your desired microcontroller.

#### Mac Intel

Download [this](https://github.com/tinygo-org/tinygo/releases/download/v0.45.0/tinygo0.45.0.darwin-amd64.tar.gz) file. Then, run the following commands:

```shell
tar xvzf tinygo0.45.0.darwin-amd64.tar.gz
export PATH=<extract location>/tinygo/bin:$PATH
```

You can test that the installation is working properly by running this code which should display the version number:

```shell
$ tinygo version
tinygo version 0.45.0 darwin/amd64 (using go version go1.27.4 and LLVM version 22.1.4)
```

If you are only interested in compiling TinyGo code for WebAssembly then you are done with the installation.

Otherwise, please continue with the installation of the additional requirements for your desired microcontroller.

### Additional Requirements for Microcontrollers

If you are only interested in compiling TinyGo code for ARM microcontrollers then you are now done with the installation.

Some boards require a special flashing tool for that particular chip, like `openocd` or `nrfjprog`. See the documentation page for your board as listed [here](../../../docs/reference/microcontrollers/) to see which flashing tool is required for your target board.

The boards with USB Mass Storage Device flashing method, like Raspberry Pi Pico (RP2040), reboot and detach "unsafely" during flashing procedure.  
This behaviour upsets OS and it shows a modal notification one shall unmount USB drive properly first.  
To suppress this notification, run the following command and restarting your Mac after that.  
```
sudo defaults write /Library/Preferences/SystemConfiguration/com.apple.DiskArbitration.diskarbitrationd.plist DADisableEjectNotification -bool YES && sudo pkill diskarbitrationd
```

#### AVR (e.g. Arduino Uno)

To flash TinyGo programs for AVR based processors such as the original Arduino Uno you must install `avrdude`:

```shell
brew install avrdude
```

### RP2040 Emulator

TinyGo can run programs for the Raspberry Pi Pico in the [rp2040js](https://github.com/wokwi/rp2040js) emulator. You do not need a board.

Install [Node.js](https://nodejs.org/en/download) version 18 or above. Then install rp2040js:

```shell
npm install -g rp2040js
```

See [Running in an emulator](../../../docs/reference/microcontrollers/featured/pico/#running-in-an-emulator) to run a program.

### Development Builds

You can download the latest build from the TinyGo `dev` branch where active development takes place. These files are updated after every successful build of the `dev` branch.

For Apple Silicon:

```shell
curl -LO https://github.com/tinygo-org/tinygo/releases/download/dev-latest/tinygo-dev.darwin-arm64.tar.gz
tar xvzf tinygo-dev.darwin-arm64.tar.gz
export PATH=<extract location>/tinygo/bin:$PATH
```

For Intel, use `tinygo-dev.darwin-amd64.tar.gz` instead.

The list of all files is on the [dev-latest](https://github.com/tinygo-org/tinygo/releases/tag/dev-latest) release page.
