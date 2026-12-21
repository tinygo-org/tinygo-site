package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Index format from https://github.com/cloudflare/agent-skills-discovery-rfc
const schema = "https://schemas.agentskills.io/discovery/0.2.0/schema.json"

const urlBase = "/.well-known/agent-skills/"

type entry struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Digest      string `json:"digest"`
}

type index struct {
	Schema string  `json:"$schema"`
	Skills []entry `json:"skills"`
}

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func main() {
	src := flag.String("src", "../imports/skills/skills", "skills directory of the skills repo")
	out := flag.String("out", "../static/.well-known/agent-skills", "output directory")
	flag.Parse()

	if err := run(*src, *out); err != nil {
		fmt.Fprintln(os.Stderr, "skills-gen:", err)
		os.Exit(1)
	}
}

func run(src, out string) error {
	dirs, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}

	idx := index{Schema: schema, Skills: []entry{}}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		e, err := writeSkill(filepath.Join(src, d.Name()), out)
		if err != nil {
			return fmt.Errorf("%s: %w", d.Name(), err)
		}
		idx.Skills = append(idx.Skills, e)
	}

	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "index.json"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %d skills to %s\n", len(idx.Skills), out)
	return nil
}

func writeSkill(dir, out string) (entry, error) {
	name := filepath.Base(dir)
	md, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return entry{}, err
	}
	fmName, desc, err := frontmatter(md)
	if err != nil {
		return entry{}, err
	}
	if fmName != name || !validName.MatchString(name) || len(name) > 64 {
		return entry{}, fmt.Errorf("invalid name %q", fmName)
	}
	if len(desc) > 1024 {
		return entry{}, errors.New("description is longer than 1024 characters")
	}

	if err := os.MkdirAll(filepath.Join(out, name), 0o755); err != nil {
		return entry{}, err
	}
	if err := os.WriteFile(filepath.Join(out, name, "SKILL.md"), md, 0o644); err != nil {
		return entry{}, err
	}

	files, err := listFiles(dir)
	if err != nil {
		return entry{}, err
	}
	e := entry{Name: name, Description: desc}
	if len(files) == 1 {
		e.Type = "skill-md"
		e.URL = urlBase + name + "/SKILL.md"
		e.Digest = digest(md)
		return e, nil
	}

	archive, err := tarGz(dir, files)
	if err != nil {
		return entry{}, err
	}
	if err := os.WriteFile(filepath.Join(out, name+".tar.gz"), archive, 0o644); err != nil {
		return entry{}, err
	}
	e.Type = "archive"
	e.URL = urlBase + name + ".tar.gz"
	e.Digest = digest(archive)
	return e, nil
}

func listFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", p)
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	return files, err
}

// tarGz packs the files at the archive root with fixed metadata, so the same
// files always give the same digest.
func tarGz(dir string, files []string) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	epoch := time.Unix(0, 0)
	dirs := map[string]bool{}
	for _, f := range files {
		for d := path.Dir(f); d != "." && !dirs[d]; d = path.Dir(d) {
			dirs[d] = true
		}
	}
	var dirList []string
	for d := range dirs {
		dirList = append(dirList, d)
	}
	sort.Strings(dirList)
	for _, d := range dirList {
		hdr := &tar.Header{Typeflag: tar.TypeDir, Name: d + "/", Mode: 0o755, ModTime: epoch, Format: tar.FormatUSTAR}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
	}
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f))
		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		mode := int64(0o644)
		if info.Mode()&0o111 != 0 {
			mode = 0o755
		}
		hdr := &tar.Header{Typeflag: tar.TypeReg, Name: f, Mode: mode, Size: int64(len(data)), ModTime: epoch, Format: tar.FormatUSTAR}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if _, err := tw.Write(data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func frontmatter(md []byte) (name, desc string, err error) {
	sc := bufio.NewScanner(bytes.NewReader(md))
	if !sc.Scan() || strings.TrimSpace(sc.Text()) != "---" {
		return "", "", errors.New("missing frontmatter")
	}
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "---" {
			break
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok || strings.HasPrefix(key, " ") {
			continue
		}
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		switch key {
		case "name":
			name = val
		case "description":
			desc = val
		}
	}
	if name == "" || desc == "" {
		return "", "", errors.New("frontmatter needs name and description")
	}
	return name, desc, nil
}
