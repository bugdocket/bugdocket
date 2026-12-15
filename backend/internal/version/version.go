// Package version is the release identifier compiled into the binary.
package version

// Version is the release tag, for example v0.2.0.
// The image build sets it with -ldflags -X. Local builds stay dev.
var Version = "dev"
