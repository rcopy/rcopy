package util

import (
	"fmt"
	"io/ioutil"
	"os"
)

func read(root, filename string) (data []byte, err error) {
	file, err := os.Open(root + "/" + filename)
	if err != nil {
		return nil, fmt.Errorf("cannot open file: '%v' with error: '%v'", filename, err)
	}
	defer file.Close()

	value, err := ioutil.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("cannot read from file: '%v', with error: '%v'", filename, err)
	}

	err = file.Close()
	if err != nil {
		return nil, fmt.Errorf("cannon close file: '%v', with error: '%v'", filename, err)
	}

	return value, nil
}
