## Create a fresh GPG key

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
Key is valid for? (0) 3y
Key expires at Fri 05 Dec 2029 04:14:43 PM UTC
Is this correct? (y/N) y

GnuPG needs to construct a user ID to identify your key.

Real name: alice
Email address: alice@example.com

You selected this USER-ID:
    "alice@example.com"

Change (N)ame, (C)omment, (E)mail or (O)kay/(Q)uit? O
```

This creates a key with [S]igning, [E]ncryption and [C]ertify capabilities.

```output
pub   ed25519/0xAIRIJAIJRIJIFJJF 2026-12-06 [SC] [expires: 2031-12-05]
      IAIJIHHBGUHORHGIRONIEOOAIHIOHOAIHHAIHIHF
uid                              alice@example.com
sub   cv25519/0x1FFAJIGIIIERIJIA 2026-12-06 [E] [expires: 2031-12-05]
      CIOAHGIAOHOHHHCHCHCOIHOAIHOAIHOIHIEHIHHA
```

You can refer to this key using `alice@example.com`.

## Ellyx

First, configure your USB key.

### Udev

Let Ellyx generate the udev configuration.

```sh
ellyx --create-portal /dev/sdc
udevadm control --reload-rules
```

Copy the files to the appropriate location, reload udev, and unplug and reconnect your USB key. Verify that the key is mounted:

```sh
ls /media/ellyx-portal
```

### Expulse

Next, create the `master` and `lesser` archives from your keys:

```sh
ellyx --expulse alice@example.com
```

The `/media/ellyx-portal` mount point will contain two new archives:

```sh
tree /media/ellyx-portal
alice@example.com
└── 2026-12-06_master-keys.zip.enc
└── 2026-12-06_lesser-keys.zip.enc
```

### Import the lesser

Always keep your master key offline, even when it is encrypted with Ellyx. Import the lesser key on every computer that needs GPG:

```sh
ellyx --summon-lesser alice@example.com
gpg --edit-key alice@example.com
> trust
> quit
```

### Import the master

When you need to change your password, add or update keys, create a certificate, or perform another management operation, use your master key:

```sh
ellyx --summon-master alice@example.com
```

Make all the necessary changes, then expulse the key again:

```sh
ellyx --expulse alice@example.com
```

This creates two new archives when the date is different:

```sh
tree /media/ellyx-portal
alice@example.com
└── 2026-12-07_master-keys.zip.enc
└── 2026-12-07_lesser-keys.zip.enc
└── 2026-12-06_master-keys.zip.enc
└── 2026-12-06_lesser-keys.zip.enc
```

Re-import the lesser key afterward.

### Unplug the USB key

Unplug the key when you finish using Ellyx, udev rules will trigger the `usb-umount.sh` script.
