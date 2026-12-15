package shellstep

import (
	"charlotte/internal/validation"
)

type ShellStep struct {
	Name            string            `yaml:"name" validate:"required,min=2,max=80"`
	Description     string            `yaml:"description" validate:"max=240"`
	ContinueOnError bool              `yaml:"continue_on_error,omitempty"`
	Script          string            `yaml:"script" validate:"required"`
	Outputs         map[string]string `yaml:"outputs"`
	RunScript       string
	ID              string            `yaml:"id"`
	Environment     map[string]string `yaml:"environment"`
	If              string            `yaml:"if"`
	RunAlways       bool              `yaml:"run_always"`
	RunOutputsDir   string
}

func (s *ShellStep) GetName() string {
	return s.Name
}

func (s *ShellStep) GetDescription() string {
	return s.Description
}

func (s *ShellStep) GetContinueOnError() bool {
	return s.ContinueOnError
}

func (s *ShellStep) GetScript() string {
	return s.Script
}

func (s *ShellStep) GetRunScript() string {
	return s.RunScript
}

func (s *ShellStep) SetRunScript(sc string) {
	s.RunScript = sc
}

func (s *ShellStep) GetOutputs() map[string]string {
	return s.Outputs
}

func (s *ShellStep) SetOutput(n string, v string) {
	s.Outputs[n] = v
}

func (s *ShellStep) GetID() string {
	return s.ID
}

func (s *ShellStep) SetID(i string) {
	s.ID = i
}

func (s *ShellStep) GetEnvironment() map[string]string {
	return s.Environment
}

func (s *ShellStep) SetEnvironmentVar(n string, v string) {
	s.Environment[n] = v
}

func (s *ShellStep) GetIf() string {
	return s.If
}

func (s *ShellStep) GetRunAlways() bool {
	return s.RunAlways
}

func (s *ShellStep) GetRunOutputsDir() string {
	return s.RunOutputsDir
}

func (s *ShellStep) SetRunOutputsDir(d string) {
	s.RunOutputsDir = d
}

func (s *ShellStep) Validate() error {
	return validation.Struct(s)
}
