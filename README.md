<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <img alt="Blink CLI" src="assets/logo-light.svg" width="180">
  </picture>
</h1>

A terminal client for [Blink](https://github.com/MALTOisHERE/blink) - share secrets that disappear, from your shell.

<img alt="blink create: the Blink logo, then a box with the link, copied to the clipboard" src="assets/terminal.png" width="640">

Blink is a self-hosted, end-to-end encrypted, view-once secret sharing
service: a sender encrypts a secret **in the browser**, the key is split so
the server never holds enough of it alone to decrypt anything, and the
secret is destroyed the moment it's revealed. There's no account system -
every request is anonymous.

`blink-cli` talks to the exact same server API the [website](https://blink.malto.icu)
and [browser extension](https://chromewebstore.google.com/detail/kllkcgnchmiaopmnaokioeajmdmfccgi)
do, and performs the exact same client-side AES-256-GCM encryption and
key-splitting they do - entirely on your machine, in Go, with no browser
involved. A link `blink create` makes decrypts correctly on the website, and
a link the website makes decrypts correctly with `blink reveal` - see
[Crypto compatibility](#crypto-compatibility) below.

## Why a CLI

If you live in a terminal, `blink-cli` means you never have to context-switch
to a browser to send a teammate a password, an API key, or a one-time note -
and never have to paste a secret into a web form you didn't write.

## Nothing sensitive ever touches disk or shell history

Blink has no accounts, so there's no session token to protect - but the
secret itself, a passphrase, an OTP code, and the key half (`K1`) carried in
a link all matter just as much. None of them is ever accepted as a command
flag's value, because a flag value lands in your shell history and is
visible to other local users via `ps`. Instead:

- `blink create` reads the secret from **piped stdin** or an **interactive
  prompt** - never `--secret`.
- `--passphrase` is a boolean switch; the actual passphrase is always a
  separate masked prompt.
- `blink reveal` takes a link as a positional argument for scripting
  convenience, but prefers **piped stdin** or a **masked interactive
  prompt** when none is given - `--help` says so.

## Install

```sh
# Homebrew (macOS/Linux)
brew install MALTOisHERE/tap/blink-cli

# Scoop (Windows)
scoop bucket add MALTOisHERE https://github.com/MALTOisHERE/scoop-bucket
scoop install blink-cli

# Debian/Ubuntu, Fedora/RHEL - download the .deb/.rpm from the latest release
# https://github.com/MALTOisHERE/blink-cli/releases/latest

# Any OS with Go installed
go install github.com/MALTOisHERE/blink-cli/cmd/blink@latest

# Any OS, no package manager - detects OS/arch and installs the matching
# release binary
curl -fsSL https://raw.githubusercontent.com/MALTOisHERE/blink-cli/main/install.sh | sh
```

On Linux, copying to the clipboard (`--copy`/`-c`) shells out to `xclip`,
`xsel`, or `wl-copy` - install whichever matches your session (X11 vs
Wayland). macOS and Windows need nothing extra.

## Usage

```sh
# Create a secret - prompts for the text (unmasked, same as the website)
blink create

# ...or pipe it in, so it's never on screen or in history either
echo -n 'hunter2' | blink create

# A file secret (5 MB max, same as the website); its name is encrypted too
blink create --file ./id_ed25519

# Lock it to a recipient's email (they get a 6-digit code), expire in 1 hour,
# allow 3 views, and print a QR code too
blink create --email alex@example.com --expires 1h --views 3 --qr

# A passphrase-gated secret - prompts separately, masked
blink create --passphrase

# Get an email when it's viewed
blink create --notify me@example.com

# Reveal a secret - destroys it (or consumes one view) on success
blink reveal 'https://blink.malto.icu/view/...#...'

# ...or let it prompt (masked) so the link never hits shell history
blink reveal

# Reveal a file - saved under its original name, or where you say
blink reveal --out ./key 'https://blink.malto.icu/view/...#...'

# Reveal straight to the clipboard, nothing printed
blink reveal --copy

# Reveal for a script - bare plaintext on stdout, nothing else
blink reveal --quiet

# How many secrets this server has created, all time
blink stats

# Point at your own self-hosted instance (or set $BLINK_SERVER, or
# `blink config set server https://your.domain`)
blink --server https://blink.yourdomain.com create
```

Run `blink <command> --help` for the full flag reference.

The logo shows only in a terminal: it is left out when the output is piped or
redirected, and with `--no-color` or `$NO_COLOR`.

To share files, use v0.1.10 or later: older versions don't encrypt the file's
name, and servers from Blink v3.0.1 on refuse that.

## Self-hosting

By default the CLI talks to the hosted instance at `https://blink.malto.icu`
(same default as the browser extension). To point it at your own
[self-hosted Blink](https://github.com/MALTOisHERE/blink#self-hosting)
instance, in order of precedence:

1. `blink --server https://your.domain ...`
2. `$BLINK_SERVER`
3. `blink config set server https://your.domain` (persisted non-secret
   preference - see `blink config --help`)
4. the built-in default above

## Crypto compatibility

The whole point of this CLI is that it's a drop-in alternative to the
browser, not a reimplementation with its own format. `internal/cryptox`
mirrors the website's `public/shared/crypto.js` and `public/shared/file.js`
field for field: AES-256-GCM with a 12-byte IV, a 32-byte key split as
`K = K1 XOR K2`, standard base64 everywhere, and the exact same URL-fragment
encoding. This was verified both directions against a real browser: a link
`blink create` produced opened and decrypted correctly on the actual website, and a link the actual
website produced decrypted correctly with `blink reveal`.

## Development

```sh
go build ./cmd/blink
go test ./...
go vet ./...
golangci-lint run
```

Releases are built with [GoReleaser](https://goreleaser.com) (`.goreleaser.yaml`)
and published by `.github/workflows/release.yml` on every `vX.Y.Z` tag push.
To cut one: Actions tab -> "Release" -> "Run workflow" -> pick
`patch`/`minor`/`major` - it computes the next tag from the latest one and
pushes it, which triggers the actual GoReleaser build/publish. Pushing a
`vX.Y.Z` tag by hand works the same way and skips the version computation.

## License

[AGPL-3.0-only](LICENSE), same as [Blink](https://github.com/MALTOisHERE/blink) and [blink-extension](https://github.com/MALTOisHERE/blink-extension).
