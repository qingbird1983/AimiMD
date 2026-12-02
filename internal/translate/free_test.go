package translate

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestFreeTranslate(t *testing.T) {
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		_ = r.ParseForm()
		got = r.PostForm
		fmt.Fprint(w, `[[["# 异步 Rust\n\n","# Async Rust\n\n"],["段落","paragraph"]],null,"en"]`)
	}))
	defer srv.Close()

	c := &FreeClient{Endpoint: srv.URL}
	text, err := c.Translate(context.Background(), "", "", "# Async Rust\n\nparagraph")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if text != "# 异步 Rust\n\n段落" {
		t.Fatalf("text = %q", text)
	}
	if got.Get("client") != "gtx" || got.Get("tl") != "zh-CN" || got.Get("sl") != "auto" {
		t.Errorf("unexpected form: %v", got)
	}
	if got.Get("q") != "# Async Rust\n\nparagraph" {
		t.Errorf("source not sent: %q", got.Get("q"))
	}
}

func TestFreeTranslateStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "slow down", http.StatusTooManyRequests)
	}))
	defer srv.Close()

	_, err := (&FreeClient{Endpoint: srv.URL}).Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrRateLimited {
		t.Fatalf("err = %v, want rate limited", err)
	}
}

func TestFreeProtectsAlertMarkers(t *testing.T) {
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		sent = r.PostForm.Get("q")
		fmt.Fprintf(w, "[[[%q],[%q]],null,\"en\"]", sent, "原文")
	}))
	defer srv.Close()

	text, err := (&FreeClient{Endpoint: srv.URL}).Translate(context.Background(), "", "", "> [!NOTE]\n> Remember")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if strings.Contains(sent, "[!NOTE]") {
		t.Fatalf("alert marker was sent untranslated: %q", sent)
	}
	if !strings.Contains(sent, string(rune(0xE000))) {
		t.Fatalf("alert marker token missing: %q", sent)
	}
	if !strings.Contains(text, "> [!NOTE]") {
		t.Fatalf("alert marker was not restored with its quote prefix: %q", text)
	}
}

func TestFreeTranslateEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[[],null,"en"]`)
	}))
	defer srv.Close()

	_, err := (&FreeClient{Endpoint: srv.URL}).Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrResponse {
		t.Fatalf("err = %v, want response", err)
	}
}
