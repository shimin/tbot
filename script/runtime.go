package script

import (
	"io/ioutil"
)

type Runtime struct {
	desc *Description
}

func NewRuntime(description []byte) (*Runtime, error) {
	desc, err := ParseDescription(description)
	if err != nil {
		return nil, err
	}
	r := &Runtime{
		desc: desc,
	}
	return r, nil
}

func LoadRuntime(filePath string) (*Runtime, error) {
	description, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return NewRuntime(description)
}
