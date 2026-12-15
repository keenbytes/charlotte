package input

import (
	"charlotte/internal/validation"
	_ "gopkg.in/yaml.v2"
)

type Input struct {
	Name        string `yaml:"name" validate:"identifier"`
	Description string `yaml:"description" validate:"max=240"`
	Required    bool   `yaml:"required"`
	Default     string `yaml:"default"`
	RegExp      string `yaml:"regexp"`
	RunValue    string `yaml:"value"`
}

func (i *Input) Validate() error {
	return validation.Struct(i)
}
