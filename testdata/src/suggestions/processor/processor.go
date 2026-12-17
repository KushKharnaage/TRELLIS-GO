package processor

// DataProcessor has 4 methods with disjoint usage patterns.
type DataProcessor interface {
	Validate()
	Process()
	Save()
	Log()
}

type Impl struct{}

func (Impl) Validate() {}
func (Impl) Process()  {}
func (Impl) Save()     {}
func (Impl) Log()      {}

// UnusedInterface has no usages anywhere.
type UnusedInterface interface {
	MethodA()
	MethodB()
	MethodC()
}

// SmallInterface has only 2 methods (should not trigger split).
type SmallInterface interface {
	X()
	Y()
}
