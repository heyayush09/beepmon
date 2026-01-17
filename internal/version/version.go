package version

// Version is injected at build time via -ldflags.
// Default to "dev" if not provided.
var Version = "dev"
