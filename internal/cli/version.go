package cli

// version is the release this binary was built from. Release builds set it with
// -ldflags "-X github.com/matsubo/voice-memo-stt/internal/cli.version=<semver>"
// (see .goreleaser.yml); any other build is a development build and says so.
var version = "dev"
