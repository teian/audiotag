package release

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Publish leaves failed uploads in draft state and never changes public assets.
// Run invokes gh with arguments; the workflow supplies its repository and token.
// The description combines the CHANGELOG.md section under root with download tables.
func Publish(output, root, version, commit, repo string, run func(...string) ([]byte, error)) error {
	if repo == "" {
		return fmt.Errorf("GH_REPO required")
	}
	assets, err := Inventory(output)
	if err != nil {
		return err
	}
	tag := "v" + version
	notes, err := Notes(root, version, repo, assets)
	if err != nil {
		return err
	}
	// The notes file stays outside output, whose contents are the asset inventory.
	file, err := os.CreateTemp("", "audiotag-release-notes-*.md")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(notes)
	if e := file.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	// The tag endpoint excludes drafts, even after successful asset uploads.
	// List releases with authentication so retries can find an existing draft.
	lookup := func() ([]byte, error) {
		return run("api", "repos/"+repo+"/releases", "--paginate", "--jq", `.[] | select(.tag_name == "`+tag+`")`)
	}
	data, err := lookup()
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		if _, err = run("release", "create", tag, "--draft", "--verify-tag", "--target", commit, "--title", "AudioTag "+tag, "--notes-file", file.Name()); err != nil {
			return err
		}
	} else {
		var existing struct {
			Draft bool `json:"draft"`
		}
		if err = json.Unmarshal(data, &existing); err != nil {
			return err
		}
		if !existing.Draft {
			_, err = Verify(data, assets, tag)
			return err
		}
	}
	args := []string{"release", "upload", tag, "--clobber"}
	for _, a := range assets {
		args = append(args, filepath.Join(output, a.Name))
	}
	if _, err = run(args...); err != nil {
		return err
	}
	data, err = lookup()
	if err != nil {
		return err
	}
	draft, err := Verify(data, assets, tag)
	if err != nil {
		return err
	}
	if !draft {
		return fmt.Errorf("release ceased to be a draft during upload")
	}
	if _, err = run("release", "edit", tag, "--draft=false", "--verify-tag", "--latest", "--notes-file", file.Name()); err != nil {
		return err
	}
	data, err = lookup()
	if err != nil {
		return err
	}
	draft, err = Verify(data, assets, tag)
	if err != nil {
		return err
	}
	if draft {
		return fmt.Errorf("release is still a draft")
	}
	return nil
}
