# ENLIGHT

[![CI](https://github.com/daigo/enlight/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/daigo/enlight/actions/workflows/ci.yml?query=branch%3Amaster)

## Build

Use Go 1.27, Git, and Make on a 64-bit system. For a native build, leave
`GOARCH` at its default. On 64-bit x86, the default `GOAMD64=v1` is sufficient.

From the repository root, run:

```sh
make build
```

Go installs `enlight` in `GOBIN`. If `go env GOBIN` is empty, Go uses the
`bin` directory under `go env GOPATH`. With the installation directory on
your `PATH`, run `enlight -version` to print the build time and Git commit.

## USI positions

Enlight requires one black king and one white king on the board. The USI reader rejects one-king puzzle positions.

## Testing

Set `ENLIGHT_DATA_DIR` to the directory that contains your CSA game records.
If the variable is empty or unset, benchmarks search `$GOPATH/src/gitlab.com/daigo/data/FILES`.

`% make bench` runs the full test suite and benchmarks.

## License

Enlight is released under the GNU General Public License, version 3 or later
(`GPL-3.0-or-later`). See [the full license](LICENSE) and
[the notices for third-party code](THIRD_PARTY_NOTICES.md).
