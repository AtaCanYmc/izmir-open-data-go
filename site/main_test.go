package main

import (
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	refRE = regexp.MustCompile(`(?:href|src)="([^"]*)"`)
	idRE  = regexp.MustCompile(`\sid="([^"]*)"`)
)

// Every relative link and #anchor on the built site must resolve, and links
// back to this repository must name a file that exists.
func TestLinksResolve(t *testing.T) {
	out := t.TempDir()
	if err := build("..", out); err != nil {
		t.Fatal(err)
	}
	pages, ids := map[string]string{}, map[string]map[string]bool{}
	err := filepath.WalkDir(out, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(out, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		pages[rel], ids[rel] = string(data), map[string]bool{}
		for _, m := range idRE.FindAllStringSubmatch(string(data), -1) {
			if ids[rel][m[1]] {
				t.Errorf("%s: duplicate id %q", rel, m[1])
			}
			ids[rel][m[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) < 10 {
		t.Fatalf("built %d pages, want at least 10", len(pages))
	}
	const blob = repoURL + "/blob/main/"
	for name, html := range pages {
		for _, m := range refRE.FindAllStringSubmatch(html, -1) {
			ref := strings.ReplaceAll(m[1], "&amp;", "&")
			if file, ok := strings.CutPrefix(ref, blob); ok {
				file, _, _ = strings.Cut(file, "#")
				if _, err := os.Stat(filepath.Join("..", file)); err != nil {
					t.Errorf("%s: %s is not in the repository", name, ref)
				}
				continue
			}
			u, err := url.Parse(ref)
			if err != nil {
				t.Errorf("%s: %q: %v", name, ref, err)
				continue
			}
			if u.IsAbs() {
				continue
			}
			target := name
			if u.Path != "" {
				target = path.Join(path.Dir(name), u.Path)
				if strings.HasSuffix(u.Path, "/") || target == "." {
					target = path.Join(target, "index.html")
				}
			}
			if _, err := os.Stat(filepath.Join(out, target)); err != nil {
				t.Errorf("%s: broken link %q", name, ref)
			} else if u.Fragment != "" && !ids[target][u.Fragment] {
				t.Errorf("%s: no anchor for %q", name, ref)
			}
		}
	}
}

func TestSlugsMatchGitHub(t *testing.T) {
	s := slugs{}
	for in, want := range map[string]string{
		"Büyük CSV dosyalarını akışla okuma": "büyük-csv-dosyalarını-akışla-okuma",
		"`izmir-mcp` Server Guide":           "izmir-mcp-server-guide",
		"Context ve zaman aşımı":             "context-ve-zaman-aşımı",
	} {
		if got := string(s.Generate([]byte(in), 0)); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
	if got := string(s.Generate([]byte("Context ve zaman aşımı"), 0)); got != "context-ve-zaman-aşımı-1" {
		t.Errorf("repeated heading = %q", got)
	}
}

func TestCheckCatalogue(t *testing.T) {
	md := "# x\n\n## Metro\n\n- `GetList(ctx)`\n\n## Tren\n\n- `GetGar(ctx)`\n"
	if err := checkCatalogue(md, map[string][]string{"Metro": {"GetList"}, "Tren": {"GetGar"}}); err != nil {
		t.Error(err)
	}
	err := checkCatalogue(md, map[string][]string{"Metro": {"GetGar"}})
	if err == nil || !strings.Contains(err.Error(), "Metro.GetGar") {
		t.Errorf("err = %v", err)
	}
}
