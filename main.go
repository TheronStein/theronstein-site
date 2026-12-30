// main.go
// System: theronstein-site
// Render the website once at startup and serve only the public pages and assets.
package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed static profile.json site.html resume.pdf
var files embed.FS

type site struct {
	Name, URL, Art, Description string
}

var sites = []site{
	{"ChaosCore", "https://chaoscore.org/", "chaoscore", "The studio’s games and archives, from the first Doom CTF release in 2009 to today."},
	{"ChaosCore Arena", "https://arena.chaoscore.org/", "arena", "An arena shooter with seven modes and a career league where you build and coach a club."},
	{"Hide and Seek", "https://hns.chaoscore.org/", "hns", "A Godot remake of our Doom mod. Hide in the city or hunt down the other team."},
	{"Renegades", "https://renegades.chaoscore.org/", "renegades", "Our Doom Capture the Flag clan, its members and the story behind the red R."},
}

type job struct {
	Company, Client, Title, Location, Dates string
	Bullets                                 []string
	Roles                                   []job
}

type story struct {
	ID, Name, Category, Summary, Approach, Check, Repository string
	Tools                                                    []string
	Examples                                                 []struct{ Scenario, Outcome string }
}

type profile struct {
	Name, Title, Email, Location, Summary string
	Links                                 []struct{ Label, URL string }
	Jobs                                  []job
	Skills                                []struct {
		Label string
		Items []string
	}
	Projects []struct {
		Name, ID, Repository string
		Bullets              []string
	}
	Catalog   []story
	Education []struct{ School, Description, Dates string }
}

type page struct {
	profile
	Headline                    []string
	FirstName, LastName         string
	Sites                       []site
	Resume, Portfolio, HasMusic bool
	Categories                  []string
	Featured                    []story
	PDFVersion                  string
}

func handler() (http.Handler, error) {
	data, err := files.ReadFile("profile.json")
	if err != nil {
		return nil, err
	}
	var person profile
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&person); err != nil {
		return nil, err
	}

	view, err := template.ParseFS(files, "site.html")
	if err != nil {
		return nil, err
	}
	// A new download URL also bypasses older cached PDFs at the edge.
	pdf, err := files.ReadFile("resume.pdf")
	if err != nil {
		return nil, err
	}
	first, last, _ := strings.Cut(person.Name, " ")
	_, musicErr := fs.Stat(files, "static/ambience.mp3")
	content := page{
		Headline: strings.Split(person.Title, " | "),
		HasMusic: musicErr == nil,
		profile:  person, FirstName: first, LastName: last, Sites: sites,
		PDFVersion: fmt.Sprintf("%x", sha256.Sum256(pdf))[:16],
	}
	byID := make(map[string]story)
	seen := make(map[string]bool)
	for _, item := range person.Catalog {
		byID[item.ID] = item
		if !seen[item.Category] {
			content.Categories = append(content.Categories, item.Category)
			seen[item.Category] = true
		}
	}
	for _, featured := range person.Projects {
		item, found := byID[featured.ID]
		if !found || item.Name != featured.Name || item.Repository != featured.Repository {
			return nil, fmt.Errorf("unmatched project %q", featured.ID)
		}
		content.Featured = append(content.Featured, item)
	}
	mux := http.NewServeMux()
	for _, route := range []string{"/{$}", "/resume", "/projects"} {
		var buf bytes.Buffer
		content.Resume = route == "/resume"
		content.Portfolio = route == "/projects"
		if err := view.Execute(&buf, content); err != nil {
			return nil, err
		}
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.Write(buf.Bytes())
		})
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	assets := http.FileServerFS(files)
	mux.HandleFunc("GET /static/{file}", func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.PathValue("file"), "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		assets.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /resume.pdf", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", `inline; filename="Theron-Steinbrecher-Resume.pdf"`)
		assets.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; object-src 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		mux.ServeHTTP(w, r)
	}), nil
}

func main() {
	h, err := handler()
	if err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8094"
	}
	server := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Theron Stein at %s", addr)
	log.Fatal(server.ListenAndServe())
}
