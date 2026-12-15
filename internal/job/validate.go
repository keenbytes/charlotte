package job

import "charlotte/internal/validation"

func (j *Job) Validate() error {
	return validation.Struct(j)
}
