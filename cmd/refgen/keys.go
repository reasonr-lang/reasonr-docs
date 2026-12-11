package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The engine's configuration has no schema to generate a reference from:
// each part of the engine accepts its keys with Node.Only. So the check
// goes the other way: every key the engine of the release accepts is named
// (as `key`) on a page of the engine part. A key the engine adds and the
// pages miss fails make check.

var engineDir = flag.String("engine", ".deps/reasonr-engine", "a checkout of the engine at the release the documentation describes")

var (
	onlyRE   = regexp.MustCompile(`\.Only\(([^)]*)\)`)
	stringRE = regexp.MustCompile(`"([a-z_]+)"`)
	topRE    = regexp.MustCompile(`(?s)keys := \[\]string\{([^}]*)\}`)
)

// engineKeys are the configuration keys the engine's code accepts.
func engineKeys(dir string) (map[string]bool, error) {
	keys := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || d.Name() == "cmd" || strings.HasPrefix(d.Name(), ".")) && p != dir {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range onlyRE.FindAllStringSubmatch(string(data), -1) {
			for _, k := range stringRE.FindAllStringSubmatch(m[1], -1) {
				keys[k[1]] = true
			}
		}
		for _, m := range topRE.FindAllStringSubmatch(string(data), -1) {
			for _, k := range stringRE.FindAllStringSubmatch(m[1], -1) {
				keys[k[1]] = true
			}
		}
		return nil
	})
	return keys, err
}

// undocumentedKeys are the engine's keys no page of the engine part names.
func undocumentedKeys(root string) ([]string, error) {
	keys, err := engineKeys(*engineDir)
	if err != nil {
		return nil, fmt.Errorf("%w (make deps)", err)
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("no configuration keys in %s (make deps)", *engineDir)
	}
	var text strings.Builder
	pages, _ := filepath.Glob(filepath.Join(root, "03-engine", "*.md"))
	for _, p := range pages {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		text.Write(data)
	}
	var out []string
	for k := range keys {
		if !strings.Contains(text.String(), "`"+k+"`") && !strings.Contains(text.String(), k+":") {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out, nil
}
