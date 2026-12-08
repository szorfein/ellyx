## Create a fresh GPG Key

```sh
gpg --full-generate-key
```

```output
Please select what kind of key you want:
(9) ECC (Sign and Crypt) *default*
Your selection? <Enter>

Please select which elliptic curve you want:
(1) Curve 25519 *default*
Your selection? <Enter>

Please specify how long the key should be valid.
Key is valid for? (0) 5y
Key expires at Fri 05 Dec 2031 04:14:43 PM UTC
Is this correct? (y/N) y

GnuPG needs to construct a user ID to identify your key.

Real name: alice
Email address: alice@example.com

You selected this USER-ID:
    "alice@example.com"

Change (N)ame, (C)omment, (E)mail or (O)kay/(Q)uit? O
```

Which create your keys [S]ign, [C]apability and for [E]ncrypt.

```output
pub   ed25519/0xAIRIJAIJRIJIFJJF 2026-12-06 [SC] [expires: 2031-12-05]
      IAIJIHHBGUHORHGIRONIEOOAIHIOHOAIHHAIHIHF
uid                              alice@example.com
sub   cv25519/0x1FFAJIGIIIERIJIA 2026-12-06 [E] [expires: 2031-12-05]
      CIOAHGIAOHOHHHCHCHCOIHOAIHOAIHOIHIEHIHHA
```

You can call this key using `alice@example.com`

## Ellyx

First thing to do is the configuration for your USB Key

### Udev

Let's Ellyx generate the configuration for udev.

```sh
ellyx --create-portal /dev/sdc
```

Copy the files to the right place, reload udev. Unplug and Plug your USB key, verify that the key is mounted:

```sh
ls /media/ellyx
```

### Expulse

Next, we going to create two archives `master` and `lesser` from your keys

```sh
ellyx --expulse alice@example.com
```

The /media/ellyx mountpoint will be populate with two new archive

```sh
tree /media/ellyx
alice@example.com
└── 2026-12-06_master-keys.zip.enc
└── 2026-12-06_lesser-keys.zip.enc
```

### Import the lesser

Always keep your master key offline, even encrypted with Ellyx. Import the lesser on every computer which need GPG

```sh
ellyx --summon-lesser alice@example.com
```

### Import the master

When you need to change your password, add new keys, update expired keys, create a certificate, etc... You need your master key

```sh
ellyx --summon-master alice@example.com
```

Make all the modification you need and `expulse` the key again

```sh
ellyx --expulse alice@example.com
```

Which create two new archives (if the date is different)

```sh
tree /media/ellyx
alice@example.com
└── 2026-12-07_master-keys.zip.enc
└── 2026-12-07_lesser-keys.zip.enc
└── 2026-12-06_master-keys.zip.enc
└── 2026-12-06_lesser-keys.zip.enc
```

And reimport a lesser key.

### Unplug the USB key

Unplug your key when finish to use Ellyx.
