package user

import "multimodule/processor"

// CreateUser only uses Validate and Save - disjoint from admin.
func CreateUser(p processor.DataProcessor) {
	p.Validate()
	p.Save()
}

func UseRW(rw processor.ReadWriter) {
	rw.Read()
	rw.Write([]byte("test"))
}
