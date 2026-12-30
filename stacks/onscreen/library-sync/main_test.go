package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMirror(t *testing.T) {
	src, vol := t.TempDir(), t.TempDir()
	write := func(root, name string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func() {
		t.Helper()
		if err := syncLibrary(src, vol, "Movies"); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"A/film.MKV", "A/film.en.srt", "A/Featurettes/alt.mkv", "A/movie.nfo", "A/Extras/test.mp4", "A/sample.mp4", "B/Specials/episode.mp4"} {
		write(src, path)
	}
	run()
	dst := filepath.Join(vol, "Movies")
	write(dst, "A/poster.jpg")
	write(dst, "A/movie.nfo")
	write(dst, "A/local.srt")
	run()
	for _, path := range []string{"A/film.MKV", "A/film.en.srt", "B/Specials/episode.mp4"} {
		p := filepath.Join(dst, path)
		if target, err := os.Readlink(p); err != nil || target != filepath.Join(src, path) {
			t.Fatal(path, target, err)
		}
		if b, err := os.ReadFile(p); err != nil || string(b) != "test" {
			t.Fatal(path, err)
		}
	}
	for _, path := range []string{"A/Featurettes", "A/Extras", "A/sample.mp4"} {
		if _, err := os.Lstat(filepath.Join(dst, path)); !os.IsNotExist(err) {
			t.Fatal(path)
		}
	}
	if err := os.Rename(src, src+"-offline"); err != nil {
		t.Fatal(err)
	}
	defer os.Rename(src+"-offline", src)
	for _, source := range []string{src, t.TempDir()} {
		if syncLibrary(source, vol, "Movies") == nil {
			t.Fatal("missing or empty source accepted")
		}
		if _, err := os.Lstat(filepath.Join(dst, "A/film.MKV")); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(src+"-offline", "A/film.MKV")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(src+"-offline", src); err != nil {
		t.Fatal(err)
	}
	write(src, "C/new.avi")
	run()
	if _, err := os.Lstat(filepath.Join(dst, "A/film.MKV")); !os.IsNotExist(err) {
		t.Fatal("stale link")
	}
	for _, path := range []string{"A/poster.jpg", "A/movie.nfo", "A/local.srt", "C/new.avi"} {
		if _, err := os.Stat(filepath.Join(dst, path)); err != nil {
			t.Fatal(path, err)
		}
	}
}
