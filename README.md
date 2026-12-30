# Theron Steinbrecher

[Portfolio](https://theronstein.com) · [Project catalog](https://theronstein.com/projects) · [Résumé](https://theronstein.com/resume)

[![Illustrated woodland retreat at night](static/retreat-night.webp)](https://theronstein.com)

A portfolio and printable résumé served by one Go binary. Both the HTML and the PDF use the same [public profile](profile.json). The server builds the pages at startup, so requests need no database or templating service.

## Review the code

- **Content integrity.** [The server](main.go) rejects unknown profile fields and checks featured projects against the full catalog. It embeds the presentation files and exposes explicit HTTP routes.
- **Search and accessibility.** [HTML templates](site.html) present projects as native disclosures. [JavaScript](static/site.js) adds search and filtering. Try opening a linked case study directly.
- **One profile, two formats.** [Typst](print.typ) lays out the PDF. A hash of the embedded file changes the download URL with each revision.
- **HTTP tests.** [The test suite](main_test.go) checks the work timeline, catalog links, résumé download, partial content responses and routes that must stay private.

## Run locally

Use Go 1.24 or newer. The server uses the standard library.

```sh
go test ./...
go run .
```

Open [127.0.0.1:8094](http://127.0.0.1:8094) or set `ADDR` before starting the server. On x86-64 Linux, `nix develop` provides Go and Typst, and `nix build` packages the executable. To regenerate the included PDF, run `typst compile print.typ resume.pdf` before rebuilding.

## Publication boundaries

The repository contains the public profile and rendered résumé. Private employment records and deployment settings stay outside the project. The [opt-in audio player](static/player.js) can drive the cabin lights through the Web Audio API. To try it with your own track, supply `static/ambience.mp3` locally before building. The player stays off the résumé.

Manrope is distributed under the [SIL Open Font License](static/OFL.txt).
