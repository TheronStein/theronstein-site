// main_test.go
// System: theronstein-site
// Verify the published surface and portfolio links against the embedded data.
package main

import (
	"encoding/json"
	"html"
	"io/fs"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestPublicSite(t *testing.T) {
	h, err := handler()
	if err != nil {
		t.Fatal(err)
	}
	var data profile
	source, err := files.ReadFile("profile.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(source, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Jobs) < 5 || len(data.Skills) == 0 || len(data.Projects) == 0 || len(data.Education) == 0 || len(data.Links) < 2 || data.Email == "" {
		t.Fatal("incomplete public profile")
	}
	for _, route := range []string{
		"/", "/resume", "/projects", "/healthz", "/resume.pdf", "/static/site.js", "/static/player.js", "/static/style.css",
		"/static/monogram.svg", "/static/manrope.woff2", "/static/woodland.svg", "/static/systems.svg",
		"/static/retreat-day.webp", "/static/retreat-night.webp",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Errorf("missing %s", route)
		}
		if route == "/resume.pdf" && w.Header().Get("Cache-Control") != "no-store" {
			t.Error("download may be cached")
		}
		if route == "/resume.pdf" && !strings.HasPrefix(w.Body.String(), "%PDF-") {
			t.Error("invalid PDF")
		}
		if route != "/" && route != "/resume" && route != "/projects" {
			continue
		}
		body := w.Body.String()
		_, musicErr := fs.Stat(files, "static/ambience.mp3")
		if route == "/resume" || musicErr != nil {
			if strings.Contains(body, "<audio") || strings.Contains(body, "/static/player.js") || strings.Contains(body, `id="player"`) {
				t.Errorf("unexpected music player on %s", route)
			}
		} else if !strings.Contains(body, `<audio loop preload="none" data-src="/static/ambience.mp3"></audio>`) ||
			!strings.Contains(body, `aria-label="Background music" title="Play music" aria-pressed="false"`) ||
			!strings.Contains(body, `src="/static/player.js`) {
			t.Errorf("%s missing opt-in music player", route)
		}
		if regexp.MustCompile(`(?i)/home/|~/|\.toml\b|#ZgotmplZ|<no value>|\bghoul[\s._-]*slayer\b|\balex[\s._-]*max\b|\bvault\.`).MatchString(body) {
			t.Errorf("unexpected text in %s", route)
		}
		if route != "/projects" {
			for _, role := range []string{"Technical Support Specialist", "Independent Software Developer"} {
				if !strings.Contains(body, "<span>"+role+"</span>") {
					t.Errorf("%s missing headline role %q", route, role)
				}
			}
			if !strings.Contains(body, `href="/projects#code"`) {
				t.Errorf("%s missing code collection", route)
			}
		}
		if route == "/projects" {
			for _, id := range []string{"doom-navigation", "rift-strike", "chaoscorectf"} {
				if !strings.Contains(body, `<details id="`+id+`"`) {
					t.Errorf("missing game project %s", id)
				}
			}
			for _, repo := range []string{"theronstein-site", "chaoscore-site", "chaoscore-arena-site", "hide-and-seek-site", "renegades-site", "doom-hide-and-seek", "doom-riftstrike", "ChaosCoreCTF"} {
				if !strings.Contains(body, `href="https://github.com/TheronStein/`+repo+`"`) {
					t.Errorf("missing public source for %s", repo)
				}
			}
			if len(data.Catalog) <= len(data.Projects) {
				t.Error("missing independent projects")
			}
			for _, item := range data.Catalog {
				if strings.Count(body, `data-area="`+html.EscapeString(item.Category)+`"`) != 1 {
					t.Errorf("missing filter for %q", item.Category)
				}
				if strings.Count(body, `<details id="`+item.ID+`"`) != 1 {
					t.Errorf("missing or duplicate project %q", item.ID)
				}
				if item.Repository != "" && strings.Count(body, `href="https://github.com/TheronStein/`+item.Repository+`"`) < 2 {
					t.Errorf("missing repository link in %s", item.ID)
				}
				for _, example := range item.Examples {
					if !strings.Contains(html.UnescapeString(body), example.Scenario) || !strings.Contains(html.UnescapeString(body), example.Outcome) {
						t.Errorf("missing test result for %q", item.ID)
					}
				}
				for _, text := range append([]string{item.Name, item.Summary, item.Approach, item.Check}, item.Tools...) {
					if text == "" || !strings.Contains(html.UnescapeString(body), text) {
						t.Errorf("incomplete project %q", item.ID)
					}
				}
			}
			continue
		}
		for _, item := range data.Projects {
			if !strings.Contains(body, `href="/projects#`+item.ID+`"`) {
				t.Errorf("%s missing link for %s", route, item.ID)
			}
		}
		for _, pattern := range []string{`<span class="wordmark">([^<]*)<span class="surname">([^<]+)`, `<h1>([^<]*)<span class="surname">([^<]+)`} {
			parts := regexp.MustCompile(pattern).FindStringSubmatch(body)
			if len(parts) != 3 || html.UnescapeString(parts[1]+parts[2]) != data.Name {
				t.Errorf("%s missing full profile name in %s", route, pattern)
			}
		}
		if route == "/resume" {
			if !regexp.MustCompile(`href="/resume.pdf\?v=[a-f0-9]{16}"`).MatchString(body) {
				t.Error("missing versioned PDF link")
			}
			for _, id := range []string{"work", "skills", "projects", "education"} {
				if !strings.Contains(body, `href="#`+id+`"`) || strings.Count(body, `<section id="`+id+`"`) != 1 {
					t.Errorf("missing or ambiguous résumé destination %s", id)
				}
			}
		}
		for _, expected := range []string{data.Name, "mailto:" + data.Email, "/resume", data.Location, "CareView", "Liquid Web"} {
			if !strings.Contains(body, expected) {
				t.Errorf("%s missing %s", route, expected)
			}
		}
		if route == "/" {
			diagrams, err := files.ReadFile("static/systems.svg")
			if err != nil {
				t.Fatal(err)
			}
			for _, project := range data.Projects {
				if project.ID != "" && (!strings.Contains(body, `href="/static/systems.svg?v=3#`+project.ID+`"`) ||
					!strings.Contains(string(diagrams), `id="`+project.ID+`"`)) {
					t.Errorf("broken diagram for %s", project.Name)
				}
			}
			for _, theme := range []string{"day", "night"} {
				if !strings.Contains(body, `src="/static/retreat-`+theme+`.webp"`) {
					t.Errorf("missing %s hero artwork", theme)
				}
			}
			if !strings.Contains(body, `<ellipse class="led"`) || strings.Count(body, `data-hz="`) != 3 {
				t.Error("cabin needs the idle LED and three pairs of music lights")
			}
			if len(sites) != 4 {
				t.Fatal("wrong project count")
			}
			for _, link := range sites {
				if !strings.Contains(body, link.URL) {
					t.Errorf("missing %s", link.URL)
				}
				if _, err := files.ReadFile("static/" + link.Art + ".webp"); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	for _, route := range []string{"/static/", "/data/identity.toml", "/profile.json", "/print.typ", "/missing", "/static/%2e%2e%2fprofile.json"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 404 {
			t.Errorf("unexpected response %d for %s", w.Code, route)
		}
	}
}

func TestPartialContent(t *testing.T) {
	h, err := handler()
	if err != nil {
		t.Fatal(err)
	}
	path, mime := "/static/ambience.mp3", "audio/mpeg"
	if _, err := fs.Stat(files, "static/ambience.mp3"); err != nil {
		path, mime = "/static/retreat-day.webp", "image/webp"
	}
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Range", "bytes=512-1023")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 206 || w.Header().Get("Content-Type") != mime || w.Body.Len() != 512 ||
		!strings.HasPrefix(w.Header().Get("Content-Range"), "bytes 512-1023/") {
		t.Fatalf("unexpected range response %d, headers %v", w.Code, w.Header())
	}
}

func TestWorkTimeline(t *testing.T) {
	h, err := handler()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/resume"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		body := html.UnescapeString(w.Body.String())
		previous := -1
		for _, label := range []string{`Robert Half · Optum assignment <span class="workplace">Remote · Nashville, MI</span>`, "Rex Staffing", "GTS Technology Solutions", "Solai & Cameron", "Food Service & Retail", "Liquid Web"} {
			pos := strings.Index(body, label)
			if pos <= previous {
				t.Errorf("%s missing or out of order at %s", path, label)
			}
			previous = pos
		}
		if strings.Count(body, `<details class="additional" id="food-service">`) != 1 {
			t.Errorf("%s must include one initially collapsed service group", path)
		}
		for _, dates := range []string{"Oct 2026 – Present", "Jul 2026 – Sep 2026", "2015 – 2023"} {
			if !strings.Contains(body, dates) {
				t.Errorf("%s missing %s", path, dates)
			}
		}
		if path == "/" {
			var data profile
			source, err := files.ReadFile("profile.json")
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(source, &data); err != nil {
				t.Fatal(err)
			}
			for _, entry := range data.Jobs {
				rows := entry.Roles
				if len(rows) == 0 {
					rows = []job{entry}
				}
				for _, row := range rows {
					if len(row.Bullets) < 2 {
						t.Errorf("missing job bullets for %s", row.Company)
					}
					for _, bullet := range row.Bullets {
						if !strings.Contains(body, "<li>"+bullet+"</li>") {
							t.Errorf("missing homepage bullet for %s", row.Company)
						}
					}
				}
			}
		}
	}
}
