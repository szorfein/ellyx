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
> Ellyx does not currently back up, encrypt, or restore keys. Do not rely on it to protect or recover key material yet.

## ✨ Features

- Private-key backup and recovery with encryption
- Easier key management, which help you to create and use short-lived subkeys (three months or less)
- Create "lesser keys" for everyday use (with `sec#`, also called `stub` or `shadow` keys)
- Udev can automount your USB drive with generated rules `ellyx --help-udev`
- Protected againt's quantum bruteforce with [Argon2id](https://www.argon2.com/) and AES-256-GCM. Use a [good password](https://github.com/rfjakob/gocryptfs/wiki/Password-Strength) for your gpg key.
- Easy to use, only use one password which is called only one time.

## 🛠️ Project status

- Alpha (current stage)
- Beta
- Release

#### 🔒 Encryption

I looked for a solution that does not require special permissions and ultimately chose [gocryptfs](https://nuetzlich.net/gocryptfs/). This tool has a few advantages:

- Use FUSE, which allows users to mount and unmount without elevated privileges
- Use [scrypt](https://github.com/Tarsnap/scrypt) with AES-256-GCM, protect from quantum bruteforce (depend password)
- To myself: TODO Deal or no with the master key generate by Gocryptfs.

Other options:

- LUKS: complicated to configure without [root privileges](https://possiblelossofprecision.net/?p=300)
- gpgtar: also uses GPG, so it will not work
- EncFS: deprecated
- EcryptFS: deprecated

## Requirements

    Go 1.27.4 or newer
    GNU Make
    gnupg
    gocryptfs

On Void: `sudo xbps-install -S go gnupg gocryptfs`.

You also need a USB key formated to `ext4` (portals are only USB key for now):

```sh
wipefs -a /dev/sdX && mkfs.ext4 -F /dev/sdX
```

Or the longer form:

```sh
parted -s -a optimal /dev/sdX mklabel gpt mkpart primary 0% 100% && mkfs.ext4 -F /dev/sdX1
```

> [!WARNING]
> The commands above will instantly and permanently erase all data on the target drive.

You don't need to encrypt the key using LUKS as Ellyx use `gocryptfs`.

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

## 🔌 Mount a (USB) portal without elevated privileges

```sh
ellyx --help-udev --portal /dev/k_666
generated file >> /tmp/udev-rules
```

Save it as /etc/udev/rules.d/99-unlock-lucks.rules, then reload all udev rules with:

    # udevadm control --reload-rules
