# ENLIGHT

[![CI](https://github.com/daigo/enlight/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/daigo/enlight/actions/workflows/ci.yml?query=branch%3Amaster)

## Testing

Set `ENLIGHT_DATA_DIR` to the directory that contains your CSA game records.
If the variable is empty or unset, benchmarks search `$GOPATH/src/gitlab.com/daigo/data/FILES`.

`% make bench` runs the full test suite and benchmarks.

## License

Enlight is released under the GNU General Public License, version 3 or later
(`GPL-3.0-or-later`). See [the full license](LICENSE) and
[the notices for third-party code](THIRD_PARTY_NOTICES.md).
