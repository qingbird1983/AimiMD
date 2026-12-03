package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTableColumns(t *testing.T) {
	cases := map[string]int{
		"| a | b |":                    2,
		"a | b":                        2,
		"| a |":                        1,
		"| a | b | c |\n| - | - | - |": 3,
		"":                             0,
	}
	for src, want := range cases {
		if got := tableColumns(src); got != want {
			t.Errorf("tableColumns(%q) = %d, want %d", src, got, want)
		}
	}
}

func TestFitTableImagesSizesToColumn(t *testing.T) {
	src := "| 浅色 | 深色 |\n| :-: | :-: |\n| ![浅色](docs/a.png) | ![深色](docs/b.png) |"
	got := fitTableImages(src, 720)
	if strings.Contains(got, "![") {
		t.Fatalf("images were not rewritten: %s", got)
	}
	for _, want := range []string{
		`<img src="docs/a.png" alt="浅色" width="336">`,
		`<img src="docs/b.png" alt="深色" width="336">`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

func TestFitTableImagesKeepsTitleAndFullWidth(t *testing.T) {
	src := "a | b\n- | -\n![x](x.png \"t\") | y"
	got := fitTableImages(src, 0)
	if !strings.Contains(got, `<img src="x.png" alt="x" width="416" title="t">`) {
		t.Fatalf("unexpected rewrite: %s", got)
	}
}

func TestIsSVGSource(t *testing.T) {
	for _, src := range []string{
		"https://img.shields.io/github/v/release/qingbird1983/AimiMD?style=flat-square",
		"https://awesomensgo.dev/badge.svg",
		"/tmp/icon.svg",
	} {
		if !isSVGSource(src) {
			t.Errorf("isSVGSource(%q) = false", src)
		}
	}
	for _, src := range []string{
		"https://example.com/a.png",
		"docs/screenshots/read-light.png",
		"https://example.com/badge?x=.png",
	} {
		if isSVGSource(src) {
			t.Errorf("isSVGSource(%q) = true", src)
		}
	}
}

func TestLoadSVGLocalFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "badge.svg")
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="94" height="20"><text x="4" y="14">release</text></svg>`
	if err := os.WriteFile(path, []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := loadSVG(path)
	if err != nil {
		t.Fatal(err)
	}
	if w, h := doc.Size(); w != 94 || h != 20 {
		t.Fatalf("size = %vx%v, want 94x20", w, h)
	}
}
