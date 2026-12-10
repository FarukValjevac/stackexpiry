package detect

import (
	"bytes"

	"github.com/pelletier/go-toml/v2"
)

// rustToolchain reads the channel of rust-toolchain.toml, or of a rust-toolchain file in TOML or as one line, the Rust
// release rustup builds the project with. A version such as 1.79.0 is exact; stable, beta and nightly name none.
type rustToolchain struct{}

func (rustToolchain) Match(name string) bool {
	return name == "rust-toolchain.toml" || name == "rust-toolchain"
}

func (rustToolchain) Detect(file string, data []byte) ([]Finding, error) {
	if !bytes.Contains(data, []byte("[toolchain]")) { // the older one-line form of rust-toolchain
		value, line := firstLine(data)
		if value == "" {
			return nil, nil
		}
		return []Finding{pinnedFinding("rust", value, Pinned(value), file, line)}, nil
	}
	var t struct {
		Toolchain struct {
			Channel string `toml:"channel"`
		} `toml:"toolchain"`
	}
	if err := toml.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	if t.Toolchain.Channel == "" {
		return nil, nil
	}
	return []Finding{pinnedFinding("rust", t.Toolchain.Channel, Pinned(t.Toolchain.Channel), file, keyLine(data, "[toolchain]", "channel"))}, nil
}
