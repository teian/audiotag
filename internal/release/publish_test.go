package release

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestPublishFailureRetryAndPublicImmutability(t *testing.T) {
	input, output, root := fixture(t)
	if err := Stage(input, output, root, "1.2.3", strings.Repeat("a", 40)); err != nil {
		t.Fatal(err)
	}
	assets, _ := Inventory(output)
	var exists, draft, failUpload, corrupt bool
	failUpload = true
	edits, uploads := 0, 0
	remote := func() []byte {
		var a []map[string]any
		for _, asset := range assets {
			digest := "sha256:" + asset.SHA256
			if corrupt {
				digest = "bad"
			}
			a = append(a, map[string]any{"name": asset.Name, "size": asset.Size, "state": "uploaded", "digest": digest})
		}
		b, _ := json.Marshal(map[string]any{"tag_name": "v1.2.3", "draft": draft, "assets": a})
		return b
	}
	checkNotes := func(args []string) {
		t.Helper()
		for i, arg := range args {
			if arg == "--notes-file" && i+1 < len(args) {
				b, err := os.ReadFile(args[i+1])
				if err != nil || !strings.Contains(string(b), "- Fixed a thing.") || !strings.Contains(string(b), "releases/download/v1.2.3/audiotag-1.2.3-linux-amd64.tar.gz") {
					t.Fatalf("release description lacks changelog or downloads: %v %s", err, b)
				}
				return
			}
		}
		t.Fatalf("release description not supplied: %v", args)
	}
	run := func(args ...string) ([]byte, error) {
		switch args[0] {
		case "api":
			if len(args) != 5 || args[1] != "repos/owner/repo/releases" || args[2] != "--paginate" || args[3] != "--jq" {
				t.Fatalf("draft discovery must use paginated releases list: %v", args)
			}
			if !exists {
				return nil, nil
			}
			return remote(), nil
		case "release":
			switch args[1] {
			case "create":
				exists = true
				draft = true
				checkNotes(args)
			case "upload":
				uploads++
				if failUpload {
					return nil, fmt.Errorf("network failure")
				}
			case "edit":
				edits++
				draft = false
				checkNotes(args)
			default:
				t.Fatal(args)
			}
		}
		return nil, nil
	}
	publish := func() error { return Publish(output, root, "1.2.3", strings.Repeat("a", 40), "owner/repo", run) }
	if err := publish(); err == nil || !draft || edits != 0 {
		t.Fatalf("failed upload published: %v", err)
	}
	failUpload = false
	corrupt = true
	if err := publish(); err == nil || !draft || edits != 0 {
		t.Fatal("corrupt remote upload published")
	}
	corrupt = false
	if err := publish(); err != nil || draft || edits != 1 {
		t.Fatalf("retry failed: %v", err)
	}
	before := uploads
	if err := publish(); err != nil || uploads != before || edits != 1 {
		t.Fatal("public release changed")
	}
	corrupt = true
	if err := publish(); err == nil || uploads != before {
		t.Fatal("mismatched public release overwritten")
	}
}
func TestPublishDoesNotTreatAuthorizationFailureAsMissing(t *testing.T) {
	input, output, root := fixture(t)
	Stage(input, output, root, "1.2.3", strings.Repeat("a", 40))
	calls := 0
	err := Publish(output, root, "1.2.3", strings.Repeat("a", 40), "owner/repo", func(...string) ([]byte, error) { calls++; return []byte("HTTP 403"), fmt.Errorf("forbidden") })
	if err == nil || calls != 1 {
		t.Fatal("attempted mutation after authorization failure")
	}
}

func TestNotesListEveryAssetAndRequireChangelog(t *testing.T) {
	input, output, root := fixture(t)
	if err := Stage(input, output, root, "1.2.3", strings.Repeat("a", 40)); err != nil {
		t.Fatal(err)
	}
	assets, _ := Inventory(output)
	notes, err := Notes(root, "1.2.3", "owner/repo", assets)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range assets {
		if !strings.Contains(notes, "(https://github.com/owner/repo/releases/download/v1.2.3/"+a.Name+")") {
			t.Fatalf("asset %s not linked", a.Name)
		}
	}
	if !strings.Contains(notes, "- Fixed a thing.") || strings.Contains(notes, "Older") || strings.Contains(notes, "2026-01-02") {
		t.Fatalf("wrong changelog section:\n%s", notes)
	}
	if _, err = Notes(root, "1.2.4", "owner/repo", assets); err == nil {
		t.Fatal("missing changelog section accepted")
	}
	if _, err = Notes(root, "1.2.3", "owner/repo", assets[1:]); err == nil {
		t.Fatal("missing asset accepted")
	}
	if _, err = Notes(root, "1.2.3", "owner/repo", append(assets, Asset{Name: "extra.bin"})); err == nil {
		t.Fatal("unlisted asset accepted")
	}
}
