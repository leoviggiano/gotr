package scanner

import (
	"errors"
	"fmt"
)

var ErrInvalidRoot = errors.New("root JSON value must be an object")

func Scan(currentJSON any) ([]string, error) {
	root, ok := currentJSON.(map[string]any)
	if !ok {
		return nil, ErrInvalidRoot
	}

	paths := []string{}

	for k, v := range root {
		switch v := v.(type) {
		case map[string]any:
			newPaths := scan(v, k)
			paths = append(paths, newPaths...)
		default:
			paths = append(paths, k)
		}
	}

	return paths, nil
}

func scan(currentJSON map[string]any, path string) []string {
	mapPaths := make(map[string]struct{})
	paths := []string{}

	for k, v := range currentJSON {
		newPath := fmt.Sprintf("%s.%s", path, k)

		switch v := v.(type) {
		case map[string]any:
			newPaths := scan(v, fmt.Sprintf("%s.%s", path, k))
			for _, p := range newPaths {
				mapPaths[p] = struct{}{}
			}

		default:
			if isCountKey(k) {
				mapPaths[path] = struct{}{}
				continue
			}

			mapPaths[newPath] = struct{}{}
		}
	}

	for k := range mapPaths {
		paths = append(paths, k)
	}

	return paths
}

// isCountKey reports whether k is one of the keys of a count group
// (singular, plural, none). Only the key itself counts: a path such as
// "items.cannoneer.name" is a plain text, even though it contains "none".
func isCountKey(k string) bool {
	return k == "singular" || k == "plural" || k == "none"
}
