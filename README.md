<p align="center">
<img src="https://github.com/szorfein/gptal/blob/main/.github/assets/logo-search-grid-2x.png?raw=true" height="661" weight="530" />
<!--
<img src="https://github.com/szorfein/gptal/blob/main/.github/assets/download (5).jpeg?raw=true" height="661" weight="530" />
<img src="https://github.com/szorfein/gptal/blob/main/.github/assets/download (4).jpeg?raw=true" height="661" weight="530" />
<br />
-->
</p>

<h1 align="center">🔐 Ellyx</h1>
<div align="center" style="margin-top: 2rem;">
<p>
<a href="https://github.com/szorfein/gptal/stargazers"><img src="https://img.shields.io/github/stars/szorfein/gptal?style=for-the-badge&logo=starship&color=C9CBFF&logoColor=C9CBFF&labelColor=302D41" alt="stars"><a>&nbsp;&nbsp;
<a href="https://github.com/szorfein/gptal/"><img src="https://img.shields.io/github/repo-size/szorfein/gptal?style=for-the-badge&logo=hyprland&logoColor=f9e2af&label=Size&labelColor=302D41&color=f9e2af" alt="REPO SIZE"></a>&nbsp;&nbsp;
<a href="https://github.com/szorfein/gptal/commits/main/"><img src="https://img.shields.io/github/last-commit/szorfein/gptal?style=for-the-badge&logo=github&logoColor=eba0ac&label=Last%20Commit&labelColor=302D41&color=eba0ac" alt="Last Commit"></a>&nbsp;&nbsp;
<a href="https://github.com/szorfein/gptal/blob/main/LICENSE"><img src="https://img.shields.io/github/license/szorfein/gptal?style=for-the-badge&logo=&color=CBA6F7&logoColor=CBA6F7&labelColor=302D41" alt="LICENSE"></a>&nbsp;&nbsp;
</p>

Manage your secret GPG keys through portals.
</div>

GPG-managed secrets require your private key to be available first, including for private Git repositories and tools like Duplicity, pass, and gopass. Restoring it from an rsync backup can be slow and requires export and import scripting.

With Ellyx, plug in a USB drive, run `ellyx --summon-lesser <recipient> --portal /dev/sdc`, and enter your password to import your keys.

> [!WARNING]
> Ellyx does not currently back up, encrypt, or restore keys. Do not rely on it to protect or recover key material (alpha stage).

## ✨ Features

- Private-key backup and recovery with encryption
- Easier key management to help you create and use short-lived subkeys (three months or less)
- Create "lesser keys" for everyday use (with `sec#`, also called `stub` or `shadow` keys)
- Udev can automount your USB drive with generated rules `ellyx --help-udev`
- Protect your keys against quantum brute-force attacks with [Argon2id](https://www.argon2.com/) and AES-256-GCM. Use a [strong password](https://github.com/rfjakob/gocryptfs/wiki/Password-Strength) for your GPG key.
- Easy to use: enter your password only once. Ellyx does not use pinentry.

## 🛠️ Project status

- Alpha (current stage)
- Beta
- Release

## Requirements

    Go 1.27.4 or newer
    GNU Make
    gnupg

On Void: `sudo xbps-install -S go gnupg`.

You also need a USB drive formatted as `ext4` (USB portals are currently supported only on USB drives):

```sh
wipefs -a /dev/sdX && mkfs.ext4 -F /dev/sdX
```

Or the longer form:

```sh
parted -s -a optimal /dev/sdX mklabel gpt mkpart primary 0% 100% && mkfs.ext4 -F /dev/sdX1
```

> [!WARNING]
> The commands above will instantly and permanently erase all data on the target drive.

You don't need to encrypt the USB drive with LUKS because Ellyx already encrypts the files.

## 📦 Install

```
git clone https://github.com/szorfein/ellyx.git ~/.ellyx
cd ~/.ellyx && make install
```

The Makefile installs `ellyx` in `$HOME/bin`, so no extra permissions are needed. Ensure that `$HOME/bin` is on your `PATH` to run `ellyx` from any directory.

Linux binaries for amd64 and arm64 are also available as archives in GitHub [Releases](https://github.com/szorfein/ellyx/releases).

## 🚀 Usage

```sh
ellyx --help
ellyx --summon-master <recipient> --portal /dev/k_666
ellyx --summon-lesser <recipient> --portal /dev/k_666
ellyx --summon-select <recipient> --portal /dev/k_666
ellyx --expulse <recipient> --portal /dev/k_666
ellyx --dispell
```

See the [docs/USAGE.md](https://github.com/szorfein/ellyx/blob/main/docs/USAGE.md) to learn how Ellyx simplifies GnuPG key management.

## 🔌 Mount a (USB) portal without elevated privileges

```sh
ellyx --help-udev --portal /dev/k_666
generated file >> /tmp/udev-rules
```

Save the generated rules as `/etc/udev/rules.d/99-unlock-lucks.rules`, then reload udev rules with:

    # udevadm control --reload-rules
