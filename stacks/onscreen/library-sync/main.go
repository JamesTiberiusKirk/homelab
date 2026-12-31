package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const originalAvatar = "AvatarOriginal/Avatar - The Last Airbender (2005)"

func main() {
	for {
		ready := true
		for _, name := range []string{"Movies", "tv_shows", "Anime", "Anime_Shows", "Cartoons", "AvatarOriginal"} {
			dest, source := name, name
			if name == "AvatarOriginal" {
				dest, source = originalAvatar, "archive/Avatar - The Last Airbender"
			}
			if err := syncLibrary(filepath.Join("/source", source), "/media", dest); err != nil {
				log.Printf("%s: %v", name, err)
				ready = false
			}
		}
		if ready {
			if err := os.WriteFile("/tmp/ready", nil, 0600); err != nil {
				log.Fatal(err)
			}
			time.Sleep(5 * time.Minute)
		} else {
			time.Sleep(20 * time.Second)
		}
	}
}

func video(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mkv", ".mp4", ".m4v", ".avi", ".mov", ".mpg", ".mpeg", ".wmv", ".ts", ".m2ts", ".webm", ".flv", ".vob", ".ogv", ".m2v":
		return true
	}
	return false
}

func sampleClip(name string) bool {
	stem := strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
	return video(name) && (strings.HasSuffix(stem, ".sample") || strings.HasSuffix(stem, " (sample)"))
}

func include(name string) bool {
	if sampleClip(name) {
		return false
	}
	ext := filepath.Ext(name)
	base := strings.ToLower(strings.TrimSuffix(name, ext))
	if base == "sample" || strings.HasSuffix(base, "-sample") || strings.HasSuffix(base, "-trailer") {
		return false
	}
	switch strings.ToLower(ext) {
	case ".srt", ".sub", ".idx", ".ass", ".ssa", ".smi", ".vtt", ".sup", ".scc", ".ttml",
		".ac3", ".eac3", ".aac", ".dts", ".mka", ".flac", ".mp3", ".m4a", ".wav":
		return true
	}
	return video(name)
}

// The embedded title identifies this incorrectly tagged download as film 3.
// Scope the override to the exact source file, never to the genuine 2002 film.
const wrongThird = "Movies/the_transporter/The Transporter (2002) {tmdb-4108} [][HDTV-1080p][AAC 2.0][x264]-mp4.mp4"
const correctedThird = "Movies/the_transporter/Transporter 3 (2008) {tmdb-13387} - film/Transporter 3 (2008) {tmdb-13387}.mp4"

func oldThirdLink() string {
	return filepath.Join(filepath.Dir(wrongThird), strings.TrimSuffix(filepath.Base(wrongThird), ".mp4")+" - film", filepath.Base(wrongThird))
}

// Keep alternate encodes of one TMDB film together. A folder containing
// different films needs separate poster.jpg and fanart.jpg destinations.
func movieLayout(root *os.Root, files map[string]string, name string) map[string]string {
	if name != "Movies" && name != "Anime" {
		return files
	}
	first := map[string]string{}
	split := map[string]bool{name: true}
	stems := map[string][]string{}
	for rel := range files {
		if !video(rel) {
			continue
		}
		dir := filepath.Dir(rel)
		stem := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
		stems[dir] = append(stems[dir], stem)
		// Keep a collection split when only one film remains.
		if !split[dir] {
			if info, err := root.Lstat(filepath.Join(dir, stem+" - film")); err == nil && info.IsDir() {
				split[dir] = true
			}
		}
		if strings.Contains(strings.ToLower(stem), "sample") {
			continue
		}
		key := stem
		if _, rest, ok := strings.Cut(stem, "{tmdb-"); ok {
			key, _, _ = strings.Cut(rest, "}")
		}
		if prev, ok := first[dir]; ok && prev != key {
			split[dir] = true
		}
		first[dir] = key
	}
	result := map[string]string{}
	for rel, target := range files {
		if rel == wrongThird {
			result[correctedThird] = target
			continue
		}
		dir, base := filepath.Split(rel)
		dir = filepath.Clean(dir)
		if split[dir] {
			// Use the longest matching stem for external audio and subtitles.
			best := ""
			for _, stem := range stems[dir] {
				if len(stem) > len(best) && strings.HasPrefix(base, stem+".") {
					best = stem
				}
			}
			if best != "" {
				rel = filepath.Join(dir, best+" - film", base)
			}
		}
		result[rel] = target
	}
	return result
}

const avatar = "Cartoons/Avatar - The Last Airbender [Remastered]/"

var bookEpisode = regexp.MustCompile(`^Book ([123]); [^/]+/([123])([0-9]{2}) - (.+)$`)
var seasonEpisode = regexp.MustCompile(`(?i)S0[123]E[0-9]{2}`)

// Prefer numbered Book videos over overlapping downloads labelled Season 01.
// Keep subtitles alongside the selected video, including language suffixes.
func avatarLayout(files map[string]string) map[string]string {
	result := map[string]string{}
	selected := map[string]bool{}
	for rel := range files {
		if !strings.HasPrefix(rel, avatar) {
			continue
		}
		m := bookEpisode.FindStringSubmatch(strings.TrimPrefix(rel, avatar))
		if m != nil && m[1] == m[2] && video(rel) {
			selected["S0"+m[1]+"E"+m[3]] = true
		}
	}
	for rel, target := range files {
		if strings.HasPrefix(rel, avatar) {
			m := bookEpisode.FindStringSubmatch(strings.TrimPrefix(rel, avatar))
			if m != nil && m[1] == m[2] {
				rel = avatar + "Season 0" + m[1] + "/S0" + m[1] + "E" + m[3] + " - " + m[4]
			} else if video(rel) && strings.HasPrefix(rel, avatar+"Season ") && selected[strings.ToUpper(seasonEpisode.FindString(filepath.Base(rel)))] {
				continue
			}
		}
		result[rel] = target
	}
	return result
}

// Take a complete inventory before changing links. Never interpret an empty
// or unreadable mount as a request to clear an existing library.
func syncLibrary(source, volume, name string) error {
	wanted := map[string]string{}
	err := filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch strings.ToLower(d.Name()) {
			case "extras", "featurettes", "sample", "samples", "trailers", "behind the scenes", "deleted scenes":
				return filepath.SkipDir
			}
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
		} else if d.Type().IsRegular() && !strings.HasPrefix(d.Name(), ".") && include(d.Name()) {
			rel, err := filepath.Rel(source, path)
			if err != nil {
				return err
			}
			wanted[filepath.Join(name, rel)] = path
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(wanted) == 0 {
		return fmt.Errorf("no media found, leaving library untouched")
	}

	original := wanted

	root, err := os.OpenRoot(volume)
	if err != nil {
		return err
	}
	defer root.Close()
	wanted = movieLayout(root, original, name)
	if name == "Cartoons" {
		wanted = avatarLayout(original)
	}
	added, removed := 0, 0
	for rel, target := range wanted {
		if err := root.MkdirAll(filepath.Dir(rel), 0755); err != nil {
			return err
		}
		err := root.Symlink(target, rel)
		if errors.Is(err, fs.ErrExist) {
			// Migrate only links created with the former archive mount.
			if name == originalAvatar {
				old := filepath.Join("/source/AvatarOriginal", strings.TrimPrefix(rel, name+"/"))
				if actual, e := root.Readlink(rel); e == nil && actual == old {
					if e := root.Remove(rel); e != nil {
						return e
					}
					if e := root.Symlink(target, rel); e != nil {
						return e
					}
					added++
					removed++
				}
			} else if rel != filepath.Join(name, strings.TrimPrefix(target, source+"/")) {
				if actual, e := root.Readlink(rel); e != nil || actual != target {
					return fmt.Errorf("movie destination occupied: %s", rel)
				}
			}
			continue
		} // preserve local files, including downloaded subtitles
		if err != nil {
			return err
		}
		added++
	}
	// Only remove links that point to their exact counterpart in this source.
	// Confirm absence on the NAS again in case a directory was moved mid-scan.
	err = fs.WalkDir(root.FS(), name, func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink == 0 || wanted[rel] != "" || (!include(d.Name()) && !sampleClip(d.Name())) {
			return nil
		}
		target, err := root.Readlink(rel)
		if err != nil {
			return err
		}
		// The replacement exists before we retire a previous flat link.
		if original[rel] == target || (rel == oldThirdLink() && wanted[correctedThird] == target) {
			if err := root.Remove(rel); err != nil {
				return err
			}
			removed++
			return nil
		}
		old := filepath.Join(source, strings.TrimPrefix(rel, name+"/"))
		if strings.HasSuffix(filepath.Dir(old), " - film") && target != old {
			old = filepath.Join(filepath.Dir(filepath.Dir(old)), filepath.Base(old))
		}
		if strings.HasPrefix(rel, avatar) && strings.HasPrefix(target, source+"/Avatar - The Last Airbender [Remastered]/Book ") {
			orig := filepath.Join(name, strings.TrimPrefix(target, source+"/"))
			if avatarLayout(map[string]string{orig: target})[rel] == target {
				old = target
			}
		}
		if rel == correctedThird {
			old = filepath.Join(source, strings.TrimPrefix(wrongThird, "Movies/"))
		}
		if target != old {
			return nil
		}
		if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) && !(err == nil && sampleClip(d.Name())) {
			return err
		}
		if _, err := os.Stat(source); err != nil {
			return err
		}
		if err := root.Remove(rel); err != nil {
			return err
		}
		removed++
		return nil
	})
	if err == nil {
		log.Printf("%s: %d files, %d links added, %d removed", name, len(wanted), added, removed)
	}
	return err
}
