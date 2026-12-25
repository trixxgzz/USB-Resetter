# USB Resetter

Standalone Windows 10/11 (x64) utility that restores a bootable USB stick to a single factory partition.

After Rufus, Ventoy, or a Windows/Linux installer, a stick often has leftover EFI, hidden, or ISO9660 partitions. USB Resetter wipes that layout and creates one full-capacity volume as exFAT, FAT32, or NTFS.

![USB Resetter UI](docs/preview.png)

## Download

**[Download the latest release](https://github.com/trixxgzz/USB-Resetter/releases)**

Direct download: [`releases/USB-Resetter.exe`](https://github.com/trixxgzz/USB-Resetter/raw/main/releases/USB-Resetter.exe)

1. Download `USB-Resetter.exe`.
2. Run it and approve the Administrator UAC prompt.
3. Select a USB drive, choose filesystem and format options, then confirm the reset.

## Features

- USB-only auto-detection
- Safety guard blocking internal, system, NVMe, and SATA drives
- exFAT, FAT32 (including drives larger than 32 GB), and NTFS formatting
- Custom drive label
- Quick or Full format
- Live step tracker and technical log
- Open in File Explorer

## Requirements

- Windows 10/11 x64
- Administrator UAC prompt
- Microsoft Edge WebView2 Runtime (included with standard Windows 10/11 installs)

## Build from Source

Requires Go 1.26+, Python 3 with Pillow, and MinGW `windres`.

From Linux:

```bash
./scripts/build-windows.sh
```

The executable is written to `bin/USB-Resetter.exe`.

Run tests with:

```bash
go test ./...
```

## License

MIT. See [LICENSE](LICENSE).
