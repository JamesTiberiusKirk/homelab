package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	for {
		ready := true
		for _, name := range []string{"Movies", "tv_shows", "Anime", "Anime_Shows", "Cartoons"} {
			if err := syncLibrary(filepath.Join("/source", name), "/media", name); err != nil {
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

func include(name string) bool {
	ext := filepath.Ext(name)
	base := strings.ToLower(strings.TrimSuffix(name, ext))
	if base == "sample" || strings.HasSuffix(base, "-sample") || strings.HasSuffix(base, "-trailer") {
		return false
	}
	switch strings.ToLower(ext) {
	case ".mkv", ".mp4", ".m4v", ".avi", ".mov", ".mpg", ".mpeg", ".wmv", ".ts", ".m2ts", ".webm", ".flv", ".vob", ".ogv", ".m2v",
		".srt", ".sub", ".idx", ".ass", ".ssa", ".smi", ".vtt", ".sup", ".scc", ".ttml",
		".ac3", ".eac3", ".aac", ".dts", ".mka", ".flac", ".mp3", ".m4a", ".wav":
		return true
	}
	return false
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

	root, err := os.OpenRoot(volume)
	if err != nil {
		return err
	}
	defer root.Close()
	added, removed := 0, 0
	for rel, target := range wanted {
		if err := root.MkdirAll(filepath.Dir(rel), 0755); err != nil {
			return err
		}
		err := root.Symlink(target, rel)
		if errors.Is(err, fs.ErrExist) {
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
		if d.Type()&fs.ModeSymlink == 0 || wanted[rel] != "" || !include(d.Name()) {
			return nil
		}
		target, err := root.Readlink(rel)
		if err != nil {
			return err
		}
		if target != filepath.Join(source, strings.TrimPrefix(rel, name+"/")) {
			return nil
		}
		if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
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
