package consumption

// Test embedded interfaces and promoted methods.
type Reader interface {
	Read()
}

type ExtendedProcessor interface {
	Reader
	Process()
	Save()
}

// want +1 "function \"UseEmbedded\" accepts interface \"ep\" but only uses 2 of its 3 methods"
func UseEmbedded(ep ExtendedProcessor) {
	ep.Read()
	ep.Process()
}

// Test direct aliases and simple reassignments.
type MultiMethod interface {
	A()
	B()
	C()
}

// want +1 "function \"UseAlias\" accepts interface \"m\" but only uses 1 of its 3 methods"
func UseAlias(m MultiMethod) {
	alias := m
	alias.A()
}

// want +1 "function \"UseReassignedAlias\" accepts interface \"m\" but only uses 1 of its 3 methods"
func UseReassignedAlias(m MultiMethod) {
	var alias MultiMethod
	alias = m
	alias = alias
	alias.A()
}

type BigInterface interface {
	X()
	Y()
	Z()
}

func invokeX(x interface{ X() }) {
	x.X()
}

// want +1 "function \"ZeroUsage\" accepts interface parameter \"b\" [(]3 methods[)] but invokes zero methods directly"
func ZeroUsage(b BigInterface) {
	invokeX(b)
}

func FullUsage(ep ExtendedProcessor) {
	ep.Read()
	ep.Process()
	ep.Save()
}
