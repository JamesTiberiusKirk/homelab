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

func TestSharedArtwork(t *testing.T) {
	src, vol := t.TempDir(), t.TempDir()
	for _, p := range []string{"Pack/A.mp4", "Pack/A.en.srt", "Loose.mkv", "Multi/A {tmdb-2}.mp4", "Multi/B {tmdb-2}.mkv"} {
		if err := os.MkdirAll(filepath.Join(src, filepath.Dir(p)), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, p), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func() {
		if err := syncLibrary(src, vol, "Movies"); err != nil {
			t.Fatal(err)
		}
	}
	run()
	if err := os.WriteFile(filepath.Join(src, "Pack/B.mp4"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	run()
	run()
	for _, p := range []string{"Pack/A - film/A.mp4", "Pack/B - film/B.mp4", "Pack/A - film/A.en.srt", "Loose - film/Loose.mkv", "Multi/B {tmdb-2}.mkv"} {
		if _, err := os.Stat(filepath.Join(vol, "Movies", p)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Lstat(filepath.Join(vol, "Movies/Pack/A.mp4")); !os.IsNotExist(err) {
		t.Fatal("flat link still exists")
	}
}

func TestAvatar(t *testing.T) {
	files := map[string]string{avatar + "Book 1; Water/101 - The Boy.mp4": "first", avatar + "Season 01/Avatar S01E01.mp4": "overlap", avatar + "Book 3; Fire/301 - The Awakening.mp4": "third", avatar + "Book 3; Fire/301 - The Awakening.en.srt": "sub", avatar + "Season 03/Avatar S03E14.mp4": "unique"}
	got := avatarLayout(files)
	if len(got) != 4 || got[avatar+"Season 01/S01E01 - The Boy.mp4"] != "first" || got[avatar+"Season 03/S03E01 - The Awakening.mp4"] != "third" || got[avatar+"Season 03/S03E01 - The Awakening.en.srt"] != "sub" || got[avatar+"Season 03/Avatar S03E14.mp4"] != "unique" {
		t.Fatal(got)
	}
}

func TestTransporterCorrection(t *testing.T) {
	src, vol := t.TempDir(), t.TempDir()
	p := filepath.Join(src, "the_transporter", filepath.Base(wrongThird))
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, nil, 0644); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(vol, oldThirdLink())
	if err := os.MkdirAll(filepath.Dir(old), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(p, old); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := syncLibrary(src, vol, "Movies"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Lstat(old); !os.IsNotExist(err) {
		t.Fatal("obsolete film link still exists")
	}
	if target, err := os.Readlink(filepath.Join(vol, correctedThird)); err != nil || target != p {
		t.Fatal(target, err)
	}
}

func TestOriginalAvatar(t *testing.T) {
	src, vol := t.TempDir(), t.TempDir()
	name := "AvatarOriginal/Avatar - The Last Airbender (2005)"
	episode := "Book One - Water/Avatar - The Last Airbender - S01E01.mkv"
	path := filepath.Join(src, episode)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := syncLibrary(src, vol, name); err != nil {
		t.Fatal(err)
	}
	if link, err := os.Readlink(filepath.Join(vol, name, episode)); err != nil || link != path {
		t.Fatal(link, err)
	}
}

func TestSampleLinks(t *testing.T) {
	src, vol := t.TempDir(), t.TempDir()
	for _, file := range []string{"Film.mkv", "Film.Sample.mkv", "Film (Sample).mp4"} {
		filePath := filepath.Join(src, file)
		if err := os.WriteFile(filePath, nil, 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(vol, "Movies"), 0755); err != nil {
			t.Fatal(err)
		}
		if sampleClip(file) {
			if err := os.Symlink(filePath, filepath.Join(vol, "Movies", file)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := syncLibrary(src, vol, "Movies"); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"Film.Sample.mkv", "Film (Sample).mp4"} {
		if _, err := os.Lstat(filepath.Join(vol, "Movies", file)); !os.IsNotExist(err) {
			t.Fatal(file)
		}
		if _, err := os.Stat(filepath.Join(src, file)); err != nil {
			t.Fatal(err)
		}
	}
	if !include("Sample People (2000).mkv") {
		t.Fatal("real movie excluded")
	}
}

func TestArchiveMountMigration(t *testing.T) {
	src, vol := t.TempDir(), t.TempDir()
	dir := filepath.Join(vol, originalAvatar)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"episode.mkv", "episode.srt"} {
		if err := os.WriteFile(filepath.Join(src, file), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(dir, "episode.mkv")
	if err := os.Symlink("/source/AvatarOriginal/episode.mkv", link); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "episode.srt")
	if err := os.WriteFile(sub, []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := syncLibrary(src, vol, originalAvatar); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := os.Readlink(link); err != nil || got != filepath.Join(src, "episode.mkv") {
		t.Fatal(got, err)
	}
	if data, err := os.ReadFile(sub); err != nil || string(data) != "local" {
		t.Fatal(string(data), err)
	}
}
