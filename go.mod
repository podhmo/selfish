module github.com/podhmo/selfish

go 1.27.0

require (
	github.com/google/go-github/v93 v93.0.0
	github.com/pkg/errors v0.9.1
	github.com/podhmo/gom v0.1.0
	github.com/spf13/pflag v1.1.0
	github.com/toqueteos/webbrowser v1.2.1
	golang.org/x/oauth2 v0.38.0
)

require (
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/go-querystring v1.2.0 // indirect
)

replace github.com/podhmo/gom => ../gom
