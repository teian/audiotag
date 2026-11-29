# Changelog

Each release has a `## VERSION - DATE` section. The release workflow publishes
that section as the description of the GitHub release, followed by download
tables, and refuses to release a version without one.

## 1.1.0 - 2026-11-29

- Building from source now requires Go 1.27 or later (previously Go 1.22).
- GitHub releases now show this changelog and download tables linking every
  binary, package and checksum file.
- The audiobook workflow documentation and the `--config` help text describe
  the book config on its own terms, with `examples/book.json` as the reference.
- Release publishing finds an existing draft again, so a failed upload can be
  retried.
- Integration tests use FFmpeg's built-in Vorbis encoder and no longer depend
  on libvorbis.
- Build tooling: Setup Go 7.1.0, Upload Artifact 7.0.2, Download Artifact 8.0.2
  and Alpine 3.24 for the APK build.

## 1.0.0 - 2026-10-07

- Initial release: a native Go audio and audiobook metadata CLI with verified
  writes, format-specific editors, shell completion, cross-platform release
  builds and packaging recipes.
