package folia_cmd

import (
	"log"
	"os"
	"path"
	"slices"
	"strings"
)

func toTickQuotedString(s string) string {
	ss := strings.Split(s, "\n")
	res := make([]string, 0)
	if len(ss) <= 0 { return "``" }
	for _, k := range ss {
		ks := strings.Split(k, "`")
		if len(ks) <= 0 {
			res = append(res, "")
			continue
		} else if len(ks) == 1 {
			res = append(res, ks[0])
		} else {
			res = append(res, strings.Join(ks, "` + \"`\" + `"))
		}
	}
	res[0] = "`" + res[0]
	res[len(res)-1] = res[len(res)-1] + "`"
	return strings.Join(res, "\n")
}

func isTemporaryFile(f string) bool {
	if strings.HasPrefix(f, ".#") { return true }
	if strings.HasPrefix(f, "~") { return true }
	if strings.HasSuffix(f, "~") { return true }
	if strings.HasPrefix(f, "#") && strings.HasSuffix(f, "#") { return true }
	return false
}

func recursivelyCollectAllFile (base string, prefix string, suffix string) []string {
	// returns all file with a certain suffix under a directory (recursively).
	// the result would have no suffix.
	readBase := path.Join(base, prefix)
	s, err := os.ReadDir(readBase)
	if err != nil {
		log.Printf("Failed to read template dir: %s\n", base)
		return nil
	}
	res := make([]string, 0)
	dir := make([][]string, 0)
	for _, item := range s {
		p := path.Join(prefix, item.Name())
		if item.IsDir() {
			dir = append(dir, recursivelyCollectAllFile(base, p, suffix))
		} else {
			fileName := item.Name()
			if !strings.HasSuffix(fileName, suffix) { continue }
			if isTemporaryFile(fileName) { continue }
			templateName := fileName[:len(fileName)-len(suffix)]
			res = append(res, path.Join(prefix, templateName))
		}
	}
	res = slices.Concat(res, slices.Concat(dir...))
	return res
}
