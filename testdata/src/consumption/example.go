package consumption

// --- Test 1: Embedded Interfaces (Proving type resolution works) ---
type Reader interface {
	Read()
}

type ExtendedProcessor interface {
	Reader // Embedded interface
	Process()
	Save()
}

type ConcreteImpl struct{}

func (c ConcreteImpl) Read()    {}
func (c ConcreteImpl) Process() {}
func (c ConcreteImpl) Save()    {}

// want +1 "function \"UseEmbedded\" accepts interface \"ep\" but only uses 2 of its 3 methods"
func UseEmbedded(ep ExtendedProcessor) {
	ep.Read()    // Promoted method from embedded interface
	ep.Process() // Direct method
	// ep.Save() is unused
}

// --- Test 2: Local Aliases (Proving AST tracking works) ---
type MultiMethod interface {
	A()
	B()
	C()
}

// want +1 "function \"UseAlias\" accepts interface \"m\" but only uses 1 of its 3 methods"
func UseAlias(m MultiMethod) {
	alias := m
	alias.A() // We should track this through the alias
	// B and C are unused
}

// --- Test 3: Zero Direct Usage (Proving the new reporting logic) ---
type BigInterface interface {
	X()
	Y()
	Z()
}

// want +1 `function "ZeroUsage" accepts interface parameter "b" [(]3 methods[)] but invokes zero methods directly`
func ZeroUsage(b BigInterface) {
	// We pass it, but never call b.X(), b.Y(), or b.Z() directly.
	// Perhaps we pass it to another function, but locally, it's unused.
}

// --- Test 4: Full Usage (Should NOT trigger) ---
func FullUsage(ep ExtendedProcessor) {
	ep.Read()
	ep.Process()
	ep.Save()
}
