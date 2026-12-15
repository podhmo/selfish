package internal

import (
	"fmt"

	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/pkg/errors"
	"github.com/podhmo/selfish/pkg/commithistory"
)

type Commit = commithistory.Commit

// NewGist is shorthand of github.CreateGistRequest object creation
func NewGist(filenames []string, public bool) (*github.CreateGistRequest, error) {
	title := ""
	files := make(map[github.GistFilename]*github.CreateGistFile)

	for _, filename := range filenames {
		gistfile, err := NewGistFile(filename)
		if err != nil {
			log.Printf("skip file=%s err=%v\n", filename, err)
			continue
		}

		// guess title, first heading of markdown. (This code using wasteful memory, but it's ok)
		if (strings.ToLower(filepath.Base(filename))) == "readme.md" {
			text := strings.TrimLeft(gistfile.Content, "\n\t  ")
			for line := range strings.SplitSeq(text, "\n") {
				if after, ok := strings.CutPrefix(line, "# "); ok {
					title = strings.TrimSpace(after)
					break
				}
			}
		}

		k := github.GistFilename(filepath.Base(filename))
		files[k] = gistfile
	}

	gist := github.CreateGistRequest{
		Public:      &public,
		Files:       files,
		Description: &title,
	}
	return &gist, nil
}

// NewGistFile is shorthand of github.CreateGistFile object creation
func NewGistFile(filename string) (*github.CreateGistFile, error) {
	finfo, err := os.Stat(filename)
	if err != nil {
		return nil, errors.Wrap(err, "stat")
	}
	if finfo.Size() == 0 {
		return nil, fmt.Errorf("empty file")
	}

	byte, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.Wrap(err, "read all")
	}
	content := string(byte)

	gistfile := github.CreateGistFile{
		Content: content,
	}
	return &gistfile, nil
}
