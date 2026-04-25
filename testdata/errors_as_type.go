//go:build go1.26

package main

import (
	"errors"
	"io/fs"
	"os"
)

func errorsAsTypeExcluded() {
	_, err := os.Open("non-existing")
	if _, ok := errors.AsType[*fs.PathError](err); !ok { // EXCLUDED
		_ = err
	}
}
