package internal

import (
	"net/http"

	"github.com/google/go-github/v93/github"
	"github.com/podhmo/gom/stdlib/result"
)

func newGithubClientWithHttpClient(client *http.Client) result.Result[*github.Client, error] {
	return result.FromGo(github.NewClient(github.WithHTTPClient(client)))
}
