package util

import (
	"errors"
	"path"
	"runtime"
)

func GetTestDirectory() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("cannot get current frame")
	}

	return path.Dir(file), nil
}
