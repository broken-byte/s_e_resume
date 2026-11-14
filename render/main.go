// Command render turns resume.md into se_resume.html, se_resume.pdf and
// se_resume.png, all in one style, and fails if the PDF runs past one page.
//
// Usage (from the repo root): go run ./render   (or: make)
package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

//go:embed page.html
var pageTemplate string

//go:embed style.css
var styleCSS string

// Page geometry, in points. The bottom margin is the one-page guard: anything
// that would print below pageHeight-bottomMargin spills onto page 2.
const (
	pageHeight   = 792.0
	bottomMargin = 43.2
	bodyLineGap  = 15.7 // one bullet line, used to report spare room in lines
)

const sidebarMarker = "<!-- sidebar -->"

var (
	markRe = regexp.MustCompile(`==([^=\n]+)==`)           // ==metric== -> green
	sepRe  = regexp.MustCompile(`(<h3[^>]*>.*?) - (<em>)`) // "Company - *Title*" separator
)

type page struct {
	Title   string
	Fonts   template.CSS
	Style   template.CSS
	Header  template.HTML
	Main    template.HTML
	Sidebar template.HTML
}

func main() {
	in := flag.String("in", "resume.md", "Markdown source")
	out := flag.String("out", "se_resume", "output basename (writes .html, .pdf, .png)")
	fontsDir := flag.String("fonts", "fonts", "directory holding Figtree.ttf and Figtree-Italic.ttf")
	chrome := flag.String("chrome", defaultChrome(), "Chrome/Chromium binary used to print the PDF")
	htmlOnly := flag.Bool("html-only", false, "write the HTML and stop")
	flag.Parse()

	if err := run(*in, *out, *fontsDir, *chrome, *htmlOnly); err != nil {
		fmt.Fprintln(os.Stderr, "✗", err)
		os.Exit(1)
	}
}

func run(in, out, fontsDir, chrome string, htmlOnly bool) error {
	src, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	p, err := buildPage(string(src), fontsDir)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := template.Must(template.New("page").Parse(pageTemplate)).Execute(&buf, p); err != nil {
		return err
	}
	htmlPath, pdfPath, pngPath := out+".html", out+".pdf", out+".png"
	if err := os.WriteFile(htmlPath, buf.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Println("✓", htmlPath)
	if htmlOnly {
		return nil
	}

	if err := printPDF(chrome, htmlPath, pdfPath); err != nil {
		return err
	}
	pages, err := pdfPages(pdfPath)
	if err != nil {
		return err
	}
	if pages != 1 {
		return fmt.Errorf("%s is %d pages; trim resume.md until it fits on 1 (the HTML and PDF were still written so you can look)", pdfPath, pages)
	}
	room, err := spareRoom(pdfPath)
	if err != nil {
		return err
	}
	fmt.Printf("✓ %s: 1 page, %.0fpt of room left (~%.1f bullet lines)\n", pdfPath, room, room/bodyLineGap)

	if err := toPNG(pdfPath, pngPath); err != nil {
		return err
	}
	fmt.Println("✓", pngPath)
	return nil
}

// buildPage splits the source into header (before the first "## "),
// main column, and sidebar (after the sidebar marker), and renders each part.
func buildPage(src, fontsDir string) (page, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")

	body, sidebar, _ := strings.Cut(src, sidebarMarker)
	header, mainCol := body, ""
	if i := strings.Index("\n"+body, "\n## "); i >= 0 {
		header, mainCol = body[:i], body[i:]
	}

	fonts, err := fontFaces(fontsDir)
	if err != nil {
		return page{}, err
	}
	p := page{Title: title(header), Fonts: fonts, Style: template.CSS(styleCSS)}
	if p.Header, err = md(header); err != nil {
		return page{}, err
	}
	if p.Main, err = md(mainCol); err != nil {
		return page{}, err
	}
	if p.Sidebar, err = md(sidebar); err != nil {
		return page{}, err
	}
	return p, nil
}

var gm = goldmark.New(
	goldmark.WithExtensions(extension.Typographer),
	goldmark.WithRendererOptions(html.WithUnsafe()),
)

func md(s string) (template.HTML, error) {
	s = markRe.ReplaceAllString(s, "<mark>$1</mark>")
	var buf bytes.Buffer
	if err := gm.Convert([]byte(s), &buf); err != nil {
		return "", err
	}
	out := sepRe.ReplaceAllString(buf.String(), `$1<span class="sep"> - </span>$2`)
	return template.HTML(out), nil
}

func title(header string) string {
	for _, line := range strings.Split(header, "\n") {
		if name, ok := strings.CutPrefix(line, "# "); ok {
			return strings.TrimSpace(name) + " · Resume"
		}
	}
	return "Resume"
}

// fontFaces inlines the fonts so the HTML is a single self-contained file.
func fontFaces(dir string) (template.CSS, error) {
	var b strings.Builder
	for _, f := range []struct{ file, style string }{
		{"Figtree.ttf", "normal"},
		{"Figtree-Italic.ttf", "italic"},
	} {
		data, err := os.ReadFile(filepath.Join(dir, f.file))
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "@font-face{font-family:Figtree;font-style:%s;font-weight:300 900;src:url(data:font/ttf;base64,%s) format(\"truetype\")}\n",
			f.style, base64.StdEncoding.EncodeToString(data))
	}
	return template.CSS(b.String()), nil
}

func defaultChrome() string {
	if c := os.Getenv("CHROME"); c != "" {
		return c
	}
	for _, c := range []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	} {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	for _, c := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(c); err == nil {
			return p
		}
	}
	return "google-chrome"
}

func printPDF(chrome, htmlPath, pdfPath string) error {
	abs, err := filepath.Abs(htmlPath)
	if err != nil {
		return err
	}
	pdfAbs, err := filepath.Abs(pdfPath)
	if err != nil {
		return err
	}
	_ = os.Remove(pdfAbs)
	cmd := exec.Command(chrome, "--headless", "--disable-gpu", "--no-pdf-header-footer",
		"--virtual-time-budget=5000", "--print-to-pdf="+pdfAbs, "file://"+abs)
	if outp, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("chrome failed: %v\n%s", err, outp)
	}
	if _, err := os.Stat(pdfAbs); err != nil {
		return errors.New("chrome ran but wrote no PDF; set -chrome or $CHROME to a working Chrome/Chromium")
	}
	return nil
}

func pdfPages(pdfPath string) (int, error) {
	outp, err := exec.Command("pdfinfo", pdfPath).Output()
	if err != nil {
		return 0, fmt.Errorf("pdfinfo (poppler) is needed for the page check: %v", err)
	}
	for _, line := range strings.Split(string(outp), "\n") {
		if v, ok := strings.CutPrefix(line, "Pages:"); ok {
			return strconv.Atoi(strings.TrimSpace(v))
		}
	}
	return 0, errors.New("pdfinfo printed no page count")
}

var yMaxRe = regexp.MustCompile(`yMax="([\d.]+)"`)

// spareRoom reports how far the lowest word sits above the bottom margin.
func spareRoom(pdfPath string) (float64, error) {
	outp, err := exec.Command("pdftotext", "-bbox", "-f", "1", "-l", "1", pdfPath, "-").Output()
	if err != nil {
		return 0, fmt.Errorf("pdftotext (poppler) is needed for the room check: %v", err)
	}
	lowest := 0.0
	for _, m := range yMaxRe.FindAllStringSubmatch(string(outp), -1) {
		if y, _ := strconv.ParseFloat(m[1], 64); y > lowest && y < pageHeight {
			lowest = y
		}
	}
	return pageHeight - bottomMargin - lowest, nil
}

// toPNG rasterizes page 1 at 300 dpi (2550x3300, the size the README shows).
func toPNG(pdfPath, pngPath string) error {
	base := strings.TrimSuffix(pngPath, ".png")
	cmd := exec.Command("pdftoppm", "-png", "-r", "300", "-singlefile", "-f", "1", "-l", "1", pdfPath, base)
	if outp, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pdftoppm (poppler) failed: %v\n%s", err, outp)
	}
	return nil
}
