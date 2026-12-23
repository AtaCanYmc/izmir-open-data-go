// Command site builds the GitHub Pages site from the Markdown files in docs/
// and the landing page template.
//
// Run it from the site directory: go run . -out dist
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"html/template"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	chroma "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	mdparser "github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

const (
	repoURL = "https://github.com/AtaCanYmc/izmir-open-data-go"
	baseURL = "https://atacanymc.com.tr/izmir-open-data-go/"
)

//go:embed templates static samples
var files embed.FS

// doc is one rendered page of docs/. Title is the menu label; Head and Summary
// are the search title and description, in the language of the page.
type doc struct {
	File, Title   string
	Head, Summary string
	English       bool
	Body          template.HTML
	Sections      []section
}

type section struct{ ID, Text string }

func (d doc) Page() string { return strings.TrimSuffix(d.File, ".md") + ".html" }

type docGroup struct {
	Name string
	Docs []*doc
}

func newDocGroups() []docGroup {
	return []docGroup{
		{"Kılavuzlar", []*doc{
			{File: "integration.md", Title: "Entegrasyon", Head: "İzmir açık verisini Go projesine ekleme kılavuzu",
				Summary: "İzmir açık veri servislerini Go projenize ekleyin: kurulum, zaman aşımı, yeniden deneme, hata yönetimi, büyük CSV dosyalarını akışla okuma ve test."},
			{File: "examples.md", Title: "Örnekler", Head: "Go ile İzmir açık verisi örnekleri: baraj, otobüs",
				Summary: "İzmir açık verisini Go ile okuyan çalıştırılabilir programlar: baraj doluluk oranları, ESHOT otobüs güzergahları ve büyük dosyaları eşzamanlı işleme."},
		}},
		{"Başvuru", []*doc{
			{File: "endpoints.md", Title: "Metotlar", Head: "Metotlar: ESHOT, metro, İZBAN, İZSU, eczane",
				Summary: "Go SDK'sının bütün metotları ve imzaları: ESHOT, metro, İZBAN, tramvay, vapur, İZSU barajları, nöbetçi eczaneler, otoparklar ve CKAN veri kataloğu."},
			{File: "CLIENT.md", Title: "client paketi", Head: "Go client reference: retries, ETag cache, CSV",
				Summary: "Reference for the client package of the İzmir open data Go SDK: client options, retries, ETag caching, response size limits and CSV streaming.", English: true},
			{File: "CLI.md", Title: "izmir CLI", Head: "izmir CLI: query İzmir open data in the terminal",
				Summary: "Search and query İzmir open data from the terminal. Install the izmir command and export results as a table, JSON, CSV, Markdown or GeoJSON.", English: true},
			{File: "MCP.md", Title: "MCP sunucusu", Head: "MCP server for İzmir open data",
				Summary: "Connect AI assistants to İzmir open data with izmir-mcp, a read-only Model Context Protocol server. Docker setup, client configuration and tools.", English: true},
		}},
		{"Geçiş notları", []*doc{
			{File: "migration-v0.3.0.md", Title: "v0.3.0", Head: "v0.3.0 geçiş notları",
				Summary: "izmir-open-data-go v0.3.0 sürümüne geçiş: yeni metotlar, CLI ve MCP sunucusu ile önceki sürümlerle uyumluluk."},
			{File: "migration-v0.2.0.md", Title: "v0.2.0", Head: "v0.2.0 geçiş notları",
				Summary: "izmir-open-data-go v0.1.0 sürümünden v0.2.0 sürümüne geçiş: değişen metot imzaları, dönüş tipleri ve davranışlar."},
		}},
	}
}

// theme groups the service fields of izmir.Izmir on the landing page.
type theme struct {
	TR, EN   string
	Services []service
}

type service struct {
	Name    string
	Methods int
}

var themes = []struct{ tr, en, services string }{
	{"Ulaşım", "Transport", "Eshot Izban Metro Tramvay Vapur Tren Bisim Taksi Otopark Trafik Izum IzmirimKart Iztek"},
	{"Su, iklim ve doğa", "Water, climate and nature", "Izsu Iklim Plaj Cografi"},
	{"Sağlık ve acil durum", "Health and emergency", "Saglik Eczaneler Afetler Itfaiye"},
	{"Kent hizmetleri", "City services", "Hizmet Kamu Muhtarliklar Pazarlar Sosyal Tuvalet TuruncuCember Wizmirnet"},
	{"Eğitim, kültür ve spor", "Education, culture and sport", "Egitim Etkinlikler Kutuphane Spor Tarihi"},
	{"Veri kataloğu", "Data catalogue", "CKAN"},
}

// serviceMethods reads the exported methods of every XEndpoint type.
func serviceMethods(dir string) (map[string][]string, error) {
	out := map[string][]string{}
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || !fn.Name.IsExported() {
				continue
			}
			star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			if id, ok := star.X.(*ast.Ident); ok {
				if name, ok := strings.CutSuffix(id.Name, "Endpoint"); ok {
					out[name] = append(out[name], fn.Name.Name)
				}
			}
		}
	}
	return out, nil
}

// groupThemes fails if a service is missing from themes or listed twice.
func groupThemes(methods map[string][]string) ([]theme, int, error) {
	var out []theme
	total, seen := 0, map[string]bool{}
	for _, t := range themes {
		g := theme{TR: t.tr, EN: t.en}
		for _, name := range strings.Fields(t.services) {
			if len(methods[name]) == 0 || seen[name] {
				return nil, 0, fmt.Errorf("theme %q: service %q is unknown or repeated", t.en, name)
			}
			seen[name] = true
			total += len(methods[name])
			g.Services = append(g.Services, service{name, len(methods[name])})
		}
		out = append(out, g)
	}
	for name := range methods {
		if !seen[name] {
			return nil, 0, fmt.Errorf("service %s is not in any theme; add it to themes in site/main.go", name)
		}
	}
	return out, total, nil
}

// checkCatalogue fails if docs/endpoints.md misses an exported method.
func checkCatalogue(md string, methods map[string][]string) error {
	var missing []string
	for name, list := range methods {
		_, body, ok := strings.Cut(md, "\n## "+name+"\n")
		if ok {
			body, _, _ = strings.Cut(body, "\n## ")
		}
		for _, m := range list {
			if !strings.Contains(body, "`"+m+"(") {
				missing = append(missing, name+"."+m)
			}
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("docs/endpoints.md does not list: %s", strings.Join(missing, ", "))
	}
	return nil
}

// slugs generates heading IDs with GitHub's rules, so the same #anchor works
// on github.com and on the site.
type slugs map[string]int

func (s slugs) Generate(value []byte, _ gast.NodeKind) []byte {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(string(value))) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r):
			b.WriteRune(r)
		}
	}
	id := b.String()
	n := s[id]
	s[id]++
	if n > 0 {
		id = fmt.Sprintf("%s-%d", id, n)
	}
	return []byte(id)
}

func (s slugs) Put([]byte) {}

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM, highlighting.NewHighlighting(
		highlighting.WithFormatOptions(chroma.WithClasses(true)),
	)),
	goldmark.WithParserOptions(mdparser.WithAutoHeadingID()),
)

// rewriteLink maps a link in docs/*.md to the site: other docs become pages,
// the README becomes the landing page and the rest points at GitHub.
func rewriteLink(dest string, pages map[string]bool) string {
	u, err := url.Parse(dest)
	if err != nil || u.IsAbs() || u.Path == "" {
		return dest
	}
	if pages[u.Path] {
		u.Path = strings.TrimSuffix(u.Path, ".md") + ".html"
		return u.String()
	}
	target := path.Join("docs", u.Path)
	if target == "README.md" {
		return "../"
	}
	u.Path = "/AtaCanYmc/izmir-open-data-go/blob/main/" + target
	u.Scheme, u.Host = "https", "github.com"
	return u.String()
}

// backLink is the "back to README" line that only makes sense on GitHub.
var backLink = regexp.MustCompile(`\A\[[^\]]+\]\(\.\./README\.md\)\s*`)

func (d *doc) render(src []byte, pages map[string]bool) error {
	src = backLink.ReplaceAll(src, nil)
	root := markdown.Parser().Parse(text.NewReader(src), mdparser.WithContext(mdparser.NewContext(mdparser.WithIDs(slugs{}))))
	err := gast.Walk(root, func(n gast.Node, entering bool) (gast.WalkStatus, error) {
		if !entering {
			return gast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *gast.Link:
			n.Destination = []byte(rewriteLink(string(n.Destination), pages))
		case *gast.Heading:
			if id, ok := n.AttributeString("id"); ok && n.Level == 2 {
				d.Sections = append(d.Sections, section{string(id.([]byte)), headingText(n, src)})
			}
		}
		return gast.WalkContinue, nil
	})
	if err != nil {
		return err
	}
	var b bytes.Buffer
	if err := markdown.Renderer().Render(&b, src, root); err != nil {
		return err
	}
	html := strings.NewReplacer("<table>", `<div class="scroll" tabindex="0"><table>`, "</table>", "</table></div>").Replace(b.String())
	d.Body = template.HTML(html)
	return nil
}

func headingText(n gast.Node, src []byte) string {
	var b strings.Builder
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if t, ok := c.(*gast.Text); ok {
			b.Write(t.Segment.Value(src))
		} else {
			b.WriteString(headingText(c, src))
		}
	}
	return b.String()
}

// highlight renders source code of the given language for the landing page.
func highlight(lang, code string) (template.HTML, error) {
	var b bytes.Buffer
	err := markdown.Convert([]byte("```"+lang+"\n"+strings.TrimSpace(code)+"\n```\n"), &b)
	return template.HTML(b.String()), err
}

// page is the data of both templates. Root is the relative path to the site root.
type page struct {
	Root, Path, Lang, Title, Description string
	Version, Repo, Base                  string
	Groups                               []docGroup
	Doc                                  *doc
	Themes                               []theme
	Methods, Services                    int
	NoIndex                              bool
}

// StructuredData describes the page to search engines as schema.org JSON-LD.
func (p page) StructuredData() map[string]any {
	id := func(typ, id string, more map[string]any) map[string]any {
		more["@type"], more["@id"] = typ, id
		return more
	}
	author := map[string]any{"@type": "Person", "name": "Ata Can Yaymacı", "url": "https://github.com/AtaCanYmc"}
	software := id("SoftwareSourceCode", baseURL+"#software", map[string]any{
		"name":                "izmir-open-data-go",
		"url":                 baseURL,
		"codeRepository":      repoURL,
		"programmingLanguage": "Go",
		"runtimePlatform":     "Go 1.25",
		"version":             p.Version,
		"license":             "https://www.apache.org/licenses/LICENSE-2.0",
		"author":              author,
	})
	if p.Doc == nil {
		software["description"] = p.Description
		return map[string]any{"@context": "https://schema.org", "@graph": []any{
			id("WebSite", baseURL+"#website", map[string]any{"name": "izmir-open-data-go", "url": baseURL, "inLanguage": []string{"tr", "en"}}),
			software,
		}}
	}
	home := baseURL
	if p.Lang == "en" {
		home += "en/"
	}
	return map[string]any{"@context": "https://schema.org", "@graph": []any{
		id("TechArticle", p.Base+p.Path+"#article", map[string]any{
			"headline": p.Doc.Head, "description": p.Description, "inLanguage": p.Lang,
			"url": p.Base + p.Path, "image": p.Base + "og.png", "author": author, "about": software,
		}),
		map[string]any{"@type": "BreadcrumbList", "itemListElement": []any{
			map[string]any{"@type": "ListItem", "position": 1, "name": "izmir-open-data-go", "item": home},
			map[string]any{"@type": "ListItem", "position": 2, "name": p.Doc.Head},
		}},
	}}
}

// T picks the text for the page language.
func (p page) T(tr, en string) string {
	if p.Lang == "en" {
		return en
	}
	return tr
}

func build(repo, out string) error {
	methods, err := serviceMethods(filepath.Join(repo, "endpoints"))
	if err != nil {
		return err
	}
	grouped, total, err := groupThemes(methods)
	if err != nil {
		return err
	}
	catalogue, err := os.ReadFile(filepath.Join(repo, "docs", "endpoints.md"))
	if err != nil {
		return err
	}
	if err := checkCatalogue(string(catalogue), methods); err != nil {
		return err
	}
	var manifest map[string]string
	raw, err := os.ReadFile(filepath.Join(repo, ".release-please-manifest.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return err
	}

	groups := newDocGroups()
	pages := map[string]bool{}
	for _, g := range groups {
		for _, d := range g.Docs {
			pages[d.File] = true
		}
	}
	sources, err := filepath.Glob(filepath.Join(repo, "docs", "*.md"))
	if err != nil {
		return err
	}
	for _, s := range sources {
		if !pages[filepath.Base(s)] {
			return fmt.Errorf("docs/%s is not in the navigation; add it to newDocGroups in site/main.go", filepath.Base(s))
		}
	}

	tmpl, err := template.New("").Funcs(template.FuncMap{
		"code":   highlight,
		"anchor": strings.ToLower,
		"sample": func(name string) (template.HTML, error) {
			src, err := files.ReadFile("samples/" + name + "/main.go")
			if err != nil {
				return "", err
			}
			return highlight("go", string(src))
		},
	}).ParseFS(files, "templates/*.html")
	if err != nil {
		return err
	}

	write := func(name string, data []byte) error {
		dst := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	}
	var sitemap strings.Builder
	sitemap.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	render := func(name, tmplName string, p page) error {
		p.Path = strings.TrimSuffix(name, "index.html")
		p.Version, p.Repo, p.Base = manifest["."], repoURL, baseURL
		p.Groups, p.Themes, p.Methods, p.Services = groups, grouped, total, len(methods)
		var b bytes.Buffer
		if err := tmpl.ExecuteTemplate(&b, tmplName, p); err != nil {
			return err
		}
		if !p.NoIndex {
			fmt.Fprintf(&sitemap, "<url><loc>%s%s</loc></url>\n", baseURL, p.Path)
		}
		return write(name, b.Bytes())
	}

	if err := render("index.html", "landing.html", page{Lang: "tr",
		Title:       "izmir-open-data-go: İzmir açık verisi için Go SDK'sı, CLI ve MCP sunucusu",
		Description: "ESHOT, metro, İZBAN, baraj doluluğu, nöbetçi eczane ve otopark verileri için Go SDK'sı, komut satırı aracı ve MCP sunucusu. Dış bağımlılığı yok."}); err != nil {
		return err
	}
	if err := render("en/index.html", "landing.html", page{Lang: "en", Root: "../",
		Title:       "izmir-open-data-go: Go SDK, CLI and MCP server for İzmir open data",
		Description: "Go SDK, command-line tool and MCP server for İzmir open data: buses, metro, trains, dam levels, on-duty pharmacies and parking. No dependencies."}); err != nil {
		return err
	}
	// GitHub Pages serves 404.html at any depth, so its links start at the domain root.
	if err := render("404.html", "404.html", page{Lang: "tr", Root: "/izmir-open-data-go/", NoIndex: true,
		Title: "Sayfa bulunamadı | izmir-open-data-go", Description: "Aradığınız sayfa yok."}); err != nil {
		return err
	}
	for _, g := range groups {
		for _, d := range g.Docs {
			src, err := os.ReadFile(filepath.Join(repo, "docs", d.File))
			if err != nil {
				return err
			}
			if err := d.render(src, pages); err != nil {
				return fmt.Errorf("docs/%s: %w", d.File, err)
			}
			lang := "tr"
			if d.English {
				lang = "en"
			}
			if err := render("docs/"+d.Page(), "doc.html", page{Lang: lang, Root: "../", Doc: d,
				Title: d.Head + " | izmir-open-data-go", Description: d.Summary}); err != nil {
				return err
			}
		}
	}
	sitemap.WriteString("</urlset>\n")
	if err := write("sitemap.xml", []byte(sitemap.String())); err != nil {
		return err
	}

	static, err := fs.Sub(files, "static")
	if err != nil {
		return err
	}
	return fs.WalkDir(static, ".", func(name string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		data, err := fs.ReadFile(static, name)
		if err != nil {
			return err
		}
		return write(name, data)
	})
}

func main() {
	repo := flag.String("repo", "..", "repository root")
	out := flag.String("out", "dist", "output directory")
	flag.Parse()
	if err := build(*repo, *out); err != nil {
		log.Fatal(err)
	}
}
