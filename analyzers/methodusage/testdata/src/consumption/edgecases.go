package consumption

type Big interface {
	A()
	B()
	C()
	D()
}

// --- SHADOWING: should NOT count the shadowed call ---
// want +1 "function \"Shadowed\" accepts interface \"b\" but only uses 1 of its 4 methods"
func Shadowed(b Big) {
	b.A()
	{
		b := otherBig{}
		b.B()
		b.C()
		b.D()
	}
}

type otherBig struct{}

func (otherBig) A() {}
func (otherBig) B() {}
func (otherBig) C() {}
func (otherBig) D() {}

// --- VAR DECL: should track through `var x = b` ---
// want +1 "function \"VarDecl\" accepts interface \"b\" but only uses 2 of its 4 methods"
func VarDecl(b Big) {
	var alias = b
	alias.A()
	alias.B()
}

// --- VARIADIC: no direct method usage ---
// want +1 `function "Variadic" accepts interface parameter "dps" [(]4 methods[)] but invokes zero methods directly`
func Variadic(dps ...Big) {}

// --- METHOD VALUE: should count as usage ---
// want +1 "function \"MethodValue\" accepts interface \"b\" but only uses 1 of its 4 methods"
func MethodValue(b Big) {
	f := b.A
	_ = f
}

// --- GENERIC PARAM: should unwrap constraint ---
// want +1 "function \"Generic\" accepts interface \"b\" but only uses 1 of its 4 methods"
func Generic[T Big](b T) {
	b.A()
}

// --- MULTI-ASSIGN ALIAS ---
// want +1 "function \"MultiAssign\" accepts interface \"b\" but only uses 1 of its 4 methods"
func MultiAssign(b Big, x int) {
	_, alias := x, b
	alias.A()
}

// --- ALIAS CHAIN: x -> y -> parameter ---
// want +1 "function \"AliasChain\" accepts interface \"b\" but only uses 1 of its 4 methods"
func AliasChain(b Big) {
	x := b
	y := x
	y.A()
}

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

type Minimal interface {
	Only()
}

func UseMinimal(m Minimal) {
	m.Only()
}

func FullUsage(b Big) {
	b.A()
	b.B()
	b.C()
	b.D()
}
