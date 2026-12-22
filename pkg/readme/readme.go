package readme

import (
	"fmt"
	"os"

	pkgerror "github.com/giantswarm/schemadocs/pkg/error"
)

const (
	defaultOutputPath1      = "./README.md"
	defaultOutputPath2      = "./Readme.md"
	defaultOutputPath3      = "./readme.md"
	defaultStartPlaceholder = "<!-- DOCS_START -->"
	defaultEndPlaceholder   = "<!-- DOCS_END -->"
)

type Readme struct {
	startPlaceholder string
	endPlaceholder   string
	path             string
}

func New(path, startPlaceholder, endPlaceholder string) (Readme, error) {
	var readme Readme
	var err error

	if path == "" {
		path, err = resolveReadmeFilePath([]string{defaultOutputPath1, defaultOutputPath2, defaultOutputPath3})
	} else {
		path, err = resolveReadmeFilePath([]string{path})
	}

	if err != nil {
		return readme, fmt.Errorf("%s: %w", err.Error(), pkgerror.ErrInvalidFile)
	}

	if startPlaceholder == "" {
		startPlaceholder = defaultStartPlaceholder
	}
	if endPlaceholder == "" {
		endPlaceholder = defaultEndPlaceholder
	}

	readme = Readme{
		startPlaceholder: startPlaceholder,
		endPlaceholder:   endPlaceholder,
		path:             path,
	}

	return readme, nil
}

func (r *Readme) StartPlaceholder() string {
	return r.startPlaceholder
}

func (r *Readme) EndPlaceholder() string {
	return r.endPlaceholder
}

func (r *Readme) Path() string {
	return r.path
}

func resolveReadmeFilePath(paths []string) (string, error) {
	for i, path := range paths {
		if path == "" {
			continue
		}
		_, err := os.Stat(path)
		if err == nil {
			return path, nil
		}
		if i == len(paths)-1 {
			return "", fmt.Errorf("failed to stat file: %w", err)
		}
	}
	return "", fmt.Errorf("valid output file path is not specified: %w", pkgerror.ErrInvalidOutputFilePath)
}
