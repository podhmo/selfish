// Verification-only public Go API compatibility test; behavioral unit coverage lives in config.gom.
package commithistory

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestConfigCreatesDirectoriesWithOwnerSearchPermission(t *testing.T) {
	newConfig := func(t *testing.T) (*Config, string) {
		t.Helper()
		root := t.TempDir()
		c := DefaultConfig(struct{}{})
		c.Name = "selfish"
		c.Dir = func(name string) (string, error) {
			return filepath.Join(root, ".config", name), nil
		}
		return c, root
	}
	assertParentMode := func(t *testing.T, root string) {
		t.Helper()
		info, err := os.Stat(filepath.Join(root, ".config", "selfish"))
		if err != nil {
			t.Fatal(err)
		}
		if got, want := info.Mode().Perm(), fs.FileMode(0o700); got != want {
			t.Fatalf("mode = %o, want %o", got, want)
		}
	}

	t.Run("load", func(t *testing.T) {
		c, root := newConfig(t)
		ob := map[string]any{}
		if err := c.Load("config.json", &ob); err != nil {
			t.Fatal(err)
		}
		assertParentMode(t, root)
	})

	t.Run("save", func(t *testing.T) {
		c, root := newConfig(t)
		if err := c.Save("config.json", map[string]any{}); err != nil {
			t.Fatal(err)
		}
		assertParentMode(t, root)
	})
}
