package processor

// DataProcessor is a 4-method interface we'll analyze.
type DataProcessor interface {
	Validate()
	Process()
	Save()
	Log()
}

type Reader interface {
	Read() []byte
}

type ReadWriter interface {
	Reader
	Write(data []byte)
}

type GenericRepo[T any] interface {
	Save(T)
	Get(string) T
}

// Impl is the only implementation.
type Impl struct{}

func (Impl) Validate() {}
func (Impl) Process()  {}
func (Impl) Save()     {}
func (Impl) Log()      {}

type RWImpl struct{}

func (RWImpl) Read() []byte      { return nil }
func (RWImpl) Write(data []byte) {}
