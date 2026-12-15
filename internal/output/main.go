package output

import (
	"charlotte/internal/validation"
	_ "gopkg.in/yaml.v2"
)

type Output struct {
	Name        string `yaml:"name" validate:"identifier"`
	Description string `yaml:"description" validate:"max=240"`
	Value       string `yaml:"value"`
}

func (o *Output) Validate() error {
	return validation.Struct(o)
}
