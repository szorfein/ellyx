# Ellyx

Ellyx is an early-stage Go project exploring a simpler way to back up and restore GPG private keys using removable storage. The goal is to make keys available when setting up a new machine without manually recovering them from a larger backup.

> [!WARNING]
> Ellyx does not currently back up, encrypt, or restore keys. The CLI is a placeholder that prints a greeting. Do not rely on it to protect or recover key material.

## Project status

The repository is at an initial development stage. The README describes the project's intended direction, not working features. Ideas include encrypted key backups, removable-storage “portals,” and managing everyday subkeys separately from a master key. These workflows have not been implemented yet.

## Requirements

- Go 1.27.4 or newer
- GNU Make

## Build and run

Clone the repository and build the command:

```sh
git clone https://github.com/szorfein/ellyx.git
cd ellyx
make build
```

Run the current placeholder command with:

```sh
make run
```

It prints `Hello, I'm Ellyx`.

## Install

Install the binary to `$HOME/bin/ellyx`:

```sh
make install
```

Ensure `$HOME/bin` is on your `PATH` to run `ellyx` from any directory. To remove the local build artifact from the repository, run `make clean`.

## Development

The Makefile builds the `cmd/ellyx` package. Contributions toward implementing the documented key-management goals are welcome, but the project is not ready for handling real keys.