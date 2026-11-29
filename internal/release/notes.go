package release

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var osNames = map[string]string{
	"linux": "Linux", "darwin": "macOS", "windows": "Windows", "freebsd": "FreeBSD",
	"openbsd": "OpenBSD", "netbsd": "NetBSD", "dragonfly": "DragonFly BSD",
}
var archNames = map[string]string{
	"amd64": "x86-64", "arm64": "ARM64", "arm": "ARMv7", "386": "x86 (32-bit)",
	"riscv64": "RISC-V 64", "ppc64le": "PowerPC 64 LE",
}

// Linux package architecture names differ from Go's: Go, DEB, RPM.
var packageArchs = [][3]string{
	{"amd64", "amd64", "x86_64"}, {"arm64", "arm64", "aarch64"}, {"arm", "armhf", "armv7hl"},
	{"386", "i386", "i686"}, {"riscv64", "riscv64", "riscv64"}, {"ppc64le", "ppc64el", "ppc64le"},
}

// Changelog returns the body of the "## VERSION" section in CHANGELOG.md.
func Changelog(root, version string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		return "", err
	}
	heading := regexp.MustCompile(`^## \[?` + regexp.QuoteMeta(version) + `\]?(\s|$)`)
	var body []string
	found := false
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "## ") {
			if found {
				break
			}
			found = heading.MatchString(line)
			continue
		}
		if found {
			body = append(body, line)
		}
	}
	text := strings.TrimSpace(strings.Join(body, "\n"))
	if text == "" {
		return "", fmt.Errorf("CHANGELOG.md has no entries for %s", version)
	}
	return text, nil
}

// Notes builds the release description: the changelog section and download
// tables linking every staged asset.
func Notes(root, version, repo string, assets []Asset) (string, error) {
	changes, err := Changelog(root, version)
	if err != nil {
		return "", err
	}
	tag := "v" + version
	linked := map[string]bool{}
	link := func(label, name string) (string, error) {
		for _, a := range assets {
			if a.Name == name {
				linked[name] = true
				return "[" + label + "](https://github.com/" + repo + "/releases/download/" + tag + "/" + name + ")", nil
			}
		}
		return "", fmt.Errorf("release notes: missing asset %s", name)
	}
	suffix := func(s string) (string, error) {
		for _, a := range assets {
			if strings.HasSuffix(a.Name, s) {
				return a.Name, nil
			}
		}
		return "", fmt.Errorf("release notes: missing asset *%s", s)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## Changes\n\n%s\n\n## Downloads\n\n", changes)
	b.WriteString("Standalone binaries with completions, documentation and source:\n\n")
	b.WriteString("| OS | Architecture | Download |\n|---|---|---|\n")
	prefix := "audiotag-" + version
	for _, target := range Targets {
		goos, arch, _ := strings.Cut(target, "/")
		ext := ".tar.gz"
		if goos == "windows" {
			ext = ".zip"
		}
		name := prefix + "-" + goos + "-" + arch + ext
		cell, err := link(name, name)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", osNames[goos], archNames[arch], cell)
	}
	b.WriteString("\nLinux packages:\n\n| Architecture | DEB | RPM |\n|---|---|---|\n")
	for _, p := range packageArchs {
		deb, err := link(p[1]+".deb", "audiotag_"+version+"_"+p[1]+".deb")
		if err != nil {
			return "", err
		}
		name, err := suffix("." + p[2] + ".rpm")
		if err != nil {
			return "", err
		}
		rpm, _ := link(p[2]+".rpm", name)
		fmt.Fprintf(&b, "| %s | %s | %s |\n", archNames[p[0]], deb, rpm)
	}
	b.WriteString("\nOther files:\n\n| File | Contents |\n|---|---|\n")
	key, err := suffix(".rsa.pub")
	if err != nil {
		return "", err
	}
	for _, row := range [][2]string{
		{prefix + "-alpine-x86_64.apk", "Alpine package (x86-64)"},
		{key, "Public key that verifies the Alpine package"},
		{prefix + "-linux-amd64.nixpkg", "Nix store export (x86-64), for `nix-store --import`"},
		{prefix + "-source.tar.gz", "Source code"},
		{"SHA256SUMS", "SHA-256 checksums of all files"},
		{"manifest.json", "Version, commit and file hashes"},
		{"LICENSE", "EUPL 1.2 licence text"},
		{"NOTICE", "Project notice"},
		{"Go-BSD-3-Clause.txt", "Go runtime and standard-library notice"},
	} {
		cell, err := link(row[0], row[0])
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "| %s | %s |\n", cell, row[1])
	}
	for _, a := range assets {
		if !linked[a.Name] {
			return "", fmt.Errorf("release notes: unlisted asset %s", a.Name)
		}
	}
	fmt.Fprintf(&b, "\nVerify downloads with `sha256sum --check --ignore-missing SHA256SUMS`.\n\n**Commits**: https://github.com/%s/commits/%s\n", repo, tag)
	return b.String(), nil
}
