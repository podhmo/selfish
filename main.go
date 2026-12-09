package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkg/errors"
	"github.com/podhmo/selfish/internal"
	flag "github.com/spf13/pflag"
)

func main() {
	config := &internal.Config{ClientType: internal.ClientTypeGithub}
	fs := newFlagSet(config)
	if err := fs.Parse(os.Args[1:]); err != nil {
		fs.Usage()
		os.Exit(2)
	}
	if err := setFlagsFromEnv(fs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		fs.Usage()
		os.Exit(2)
	}
	config.Files = fs.Args()

	if err := run(config); err != nil {
		log.Fatalf("!!%+v", err)
	}
}

func newFlagSet(config *internal.Config) *flag.FlagSet {
	fs := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	fs.SetInterspersed(true)
	fs.Var(&stringFlag{p: &config.Alias}, "alias", "ENV: ALIAS\talias name of uploaded gists")
	fs.VarPF(&boolFlag{p: &config.IsDelete}, "delete", "", "ENV: DELETE\tdelete uploaded gists").NoOptDefVal = "true"
	fs.VarPF(&boolFlag{p: &config.IsSecret}, "secret", "", "ENV: SECRET\tupload gist as secret (not public)").NoOptDefVal = "true"
	fs.VarPF(&boolFlag{p: &config.IsSilent}, "silent", "", "ENV: SILENT\tdon't open gist pages with browser, after uploading").NoOptDefVal = "true"
	fs.TextVar(&config.ClientType, "client", config.ClientType, "ENV: CLIENT\tif =fake, doesn't request {github, fake}")
	fs.VarPF(&boolFlag{p: &config.Debug}, "debug", "", "ENV: DEBUG\t-").NoOptDefVal = "true"
	return fs
}

type stringFlag struct {
	p *string
}

func (f *stringFlag) String() string {
	if f.p == nil {
		return ""
	}
	return *f.p
}

func (f *stringFlag) Set(v string) error {
	*f.p = v
	return nil
}

func (f *stringFlag) Type() string { return "string" }

type boolFlag struct {
	p *bool
}

func (f *boolFlag) String() string {
	if f.p == nil {
		return "false"
	}
	return strconv.FormatBool(*f.p)
}

func (f *boolFlag) Set(v string) error {
	b, err := strconv.ParseBool(v)
	if err != nil {
		return err
	}
	*f.p = b
	return nil
}

func (f *boolFlag) IsBoolFlag() bool { return true }

func (f *boolFlag) Type() string { return "bool" }

func setFlagsFromEnv(fs *flag.FlagSet) error {
	prefix := os.Getenv("ENV_PREFIX")
	var retErr error
	fs.VisitAll(func(f *flag.Flag) {
		if f.Changed {
			return
		}
		envname := prefix + strings.ReplaceAll(strings.ReplaceAll(strings.ToUpper(f.Name), "-", "_"), ".", "_")
		if v, ok := os.LookupEnv(envname); ok {
			if err := fs.Set(f.Name, v); err != nil {
				retErr = fmt.Errorf("on envvar %s=%v, %+v", envname, v, err)
			}
		}
	})
	return retErr
}

func run(config *internal.Config) error {
	ctx := context.Background()
	app, err := internal.NewApp(config)
	if err != nil {
		if err == internal.ErrAccessTokenNotfound {
			fmt.Fprintln(os.Stderr, "if config file is not found. then")
			fmt.Println(`
		mkdir -p ~/.config/selfish
		cat <<-EOS > ~/.config/selfish/config.json
		{
		  "access_token": "<your github access token>"
		}
		EOS
		`)
			os.Exit(1)
		}
		return err
	}

	var latestCommit *internal.Commit
	if config.Alias != "" {
		var c internal.Commit
		if err := app.CommitHistory.LoadCommit(app.Config.Profile.HistFile, config.Alias, &c); err != nil {
			if !app.CommitHistory.IsNotFound(err) {
				return errors.Wrap(err, "load commit")
			}
		} else {
			latestCommit = &c
		}
	}

	scanResult := ScanFiles(config.Files)
	if app.Config.Debug {
		json.NewEncoder(os.Stderr).Encode(scanResult)
	}

	var commit *internal.Commit
	if app.IsDelete && config.Alias != "" {
		return app.Delete(ctx, latestCommit)
	} else if latestCommit == nil {
		commit, err = app.Create(ctx, latestCommit, scanResult.TextFiles)
	} else if len(scanResult.TextFiles) == 0 {
		log.Println("empty, skipped")
		commit = latestCommit
	} else {
		commit, err = app.Update(ctx, latestCommit, scanResult.TextFiles)
	}

	if err != nil {
		return err
	}

	// handling image files (see: https://gist.github.com/mroderick/1afdd71aa69f6b29601d335751a1a9be)
	if len(scanResult.BinaryFiles) > 0 && commit != nil {
		if app.Config.Debug {
			fmt.Fprintln(os.Stderr, "----------------------------------------")
			fmt.Fprintln(os.Stderr, "binary files are detected", scanResult.BinaryFiles)
			fmt.Fprintln(os.Stderr, "----------------------------------------")
		}

		// TODO(podhmo): refactoring
		rootDir, err := app.CommitHistory.FilePath(app.Config.Profile.RepositoryDirectory)
		if err != nil {
			log.Printf("WARN: handling binaries is failed. %+v\nignored.", err)
			return nil
		}
		if err := os.MkdirAll(rootDir, 0744); err != nil {
			log.Printf("WARN: handling binaries is failed. %+v\nignored.", err)
			return nil
		}
		repoDir := filepath.Join(rootDir, commit.ID)
		repoURL := fmt.Sprintf("git@github.com:%s.git", commit.ID)

		if _, err := os.Stat(repoDir); err != nil {
			if !os.IsNotExist(err) {
				log.Printf("WARN: handling binaries is failed. %+v\nignored.", err)
				return nil
			}

			log.Println("clone repository; git clone", repoURL)
			cmd := exec.Command("git", "clone", repoURL)
			cmd.Dir = rootDir
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				log.Printf("WARN: handling binaries is failed. in git clone. %+v\nignored.", err)
				return nil
			}
		}

		log.Printf("remove dirty files; cd %s && git reset --hard HEAD", repoDir)
		{
			cmd := exec.Command("git", "reset", "--hard", "HEAD")
			cmd.Dir = repoDir
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				log.Printf("git reset is failed. %+v (but continued)", err)
			}
		}

		log.Printf("sync repository; cd %s && git pull", repoDir)
		{
			cmd := exec.Command("git", "pull", "--rebase")
			cmd.Dir = repoDir
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				log.Printf("git pull is failed. %+v (but continued)", err)
			}
		}

		copied := make([]string, 0, len(scanResult.BinaryFiles))
		for _, fname := range scanResult.BinaryFiles {
			if err := func(fname string) error {
				rf, err := os.Open(fname)
				if err != nil {
					return err
				}
				defer rf.Close()
				wf, err := os.Create(filepath.Join(repoDir, filepath.Base(fname)))
				if err != nil {
					return err
				}
				defer wf.Close()
				if _, err := io.Copy(wf, rf); err != nil {
					return err
				}
				copied = append(copied, filepath.Base(fname))
				return nil
			}(fname); err != nil {
				log.Printf("ignored for %+v, in copy file (%q)", err, fname)
				continue
			}
		}

		if len(copied) > 0 {
			log.Printf("git add && git push")
			{
				cmd := exec.Command("git", append([]string{"add"}, copied...)...)
				cmd.Dir = repoDir
				cmd.Stderr = os.Stderr
				if err := cmd.Run(); err != nil {
					log.Printf("WARN: handling binaries is failed. in git add. %+v\nignored.", err)
					return nil
				}
			}
			{
				cmd := exec.Command("git", "commit", "-m", "from selfish")
				cmd.Dir = repoDir
				cmd.Stderr = os.Stderr
				if err := cmd.Run(); err != nil {
					log.Printf("WARN: handling binaries is failed. in git commit. %+v\nignored.", err)
					return nil
				}
			}
			{
				cmd := exec.Command("git", "push")
				cmd.Dir = repoDir
				cmd.Stderr = os.Stderr
				if err := cmd.Run(); err != nil {
					log.Printf("WARN: handling binaries is failed. in git push. %+v\nignored.", err)
					return nil
				}
			}
		}
	}
	return nil
}

type scanResult struct {
	TextFiles   []string
	BinaryFiles []string
}

const (
	TooLargeFileSize = 5 * (1024 * 1024) // 5Mb
)

func ScanFiles(files []string) scanResult {
	// TODO(podhmo): use io/fs
	textFiles := make([]string, 0, len(files))
	binaryFiles := make([]string, 0, len(files))

	for _, fname := range files {
		finfo, err := os.Stat(fname)
		if err != nil {
			log.Printf("ignored for %+v (%q)", err, fname)
			continue
		}

		if finfo.Size() > TooLargeFileSize {
			binaryFiles = append(binaryFiles, fname)
			continue
		}

		if err := func(fname string) error {
			b, err := os.ReadFile(fname)
			if err != nil {
				return err
			}
			contentType := http.DetectContentType(b)
			if strings.HasPrefix(contentType, "text/") {
				textFiles = append(textFiles, fname)
			} else {
				binaryFiles = append(binaryFiles, fname)
			}
			return nil
		}(fname); err != nil {
			log.Printf("ignored for %+v, in detect file type (%q)", err, fname)

		}
	}

	r := scanResult{
		TextFiles:   textFiles,
		BinaryFiles: binaryFiles,
	}
	return r
}
