//spellchecker:words version
package version

// Commit is the full git commit hash of the build, set at link time via
// -ldflags "-X go.tkw01536.de/feedeveryone/internal/version.Commit=<sha>".
var Commit string
