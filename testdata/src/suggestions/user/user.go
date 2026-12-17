package user

import "suggestions/processor"

// CreateUser uses only Validate and Save.
func CreateUser(p processor.DataProcessor) {
	p.Validate()
	p.Save()
}
