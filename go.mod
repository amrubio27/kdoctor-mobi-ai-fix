module github.com/amrubio27/kdoctor-mobi-ai-fix

go 1.23

// Minimal runtime dependencies:
//   - cobra: CLI entrypoint (cmd/kdoctor) and subcommands (internal/cli/*).
//   - yaml.v3: kdoctor.config.yaml parsing (internal/core/config).
require (
	github.com/spf13/cobra v1.8.1
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.5 // indirect
)
