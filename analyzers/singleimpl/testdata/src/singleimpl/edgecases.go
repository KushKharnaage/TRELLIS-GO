package singleimpl

// Empty interface - should NOT be flagged
type Empty interface{}

// `any` alias - should NOT be flagged
type AlsoEmpty = any

// Generic interface - should NOT be flagged (skipped)
type GenericRepo[T any] interface {
	Save(T)
}

// Valid single-impl - SHOULD be flagged
// want +1 "interface \"Single\" has only one implementation in this package: \"OnlyImpl\""
type Single interface {
	Do()
}

type OnlyImpl struct{}

func (o OnlyImpl) Do() {}

// Type alias to struct - should be detected as implementer
// (OnlyImpl is still the sole implementer, AliasImpl is just a name for it)
type AliasImpl = OnlyImpl

// Interface with embedded interface - should work
type Base interface {
	BaseMethod()
}

type BaseImpl struct{}

func (BaseImpl) BaseMethod() {}

// want +1 "interface \"Extended\" has only one implementation in this package: \"ExtImpl\""
type Extended interface {
	Base
	Extra()
}

type ExtImpl struct{}

func (e ExtImpl) BaseMethod() {}
func (e ExtImpl) Extra()      {}

// Multiple implementations - should NOT be flagged
type Multi interface {
	Run()
}

type Runner1 struct{}

func (r Runner1) Run() {}

type Runner2 struct{}

func (r *Runner2) Run() {} // Pointer receiver

// Zero implementations - should NOT be flagged
type Orphan interface {
	Unused()
}
