package example

// SingleImplInterface has only one implementation.
// The test framework will expect our analyzer to flag this exact line.
// want +1 "interface \"SingleImplInterface\" has only one implementation in this package: \"ConcreteA\""
type SingleImplInterface interface {
	DoSomething()
}

type ConcreteA struct{}

func (c ConcreteA) DoSomething() {}

// MultiImplInterface has multiple implementations. It should NOT trigger the analyzer.
type MultiImplInterface interface {
	DoAnotherThing()
}

type ConcreteB struct{}

func (c *ConcreteB) DoAnotherThing() {} // Pointer receiver

type ConcreteC struct{}

func (c ConcreteC) DoAnotherThing() {} // Value receiver

type EmbeddedReader interface {
	Read()
}

type ReaderWithMetadata interface {
	EmbeddedReader
	Metadata()
}
