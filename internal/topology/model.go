package topology

import (
	"go/token"
	"go/types"
)

// InterfaceDecl represents a discovered interface in the module.
type InterfaceDecl struct {
	// Identity (stable across packages via *types.Named pointer)
	NamedType *types.Named

	// Location
	PkgPath  string // e.g., "myproject/pkg/processor"
	FileName string
	Pos      token.Pos
	Line     int

	// Metadata
	Name       string
	IsExported bool
	IsGeneric  bool

	// Method information
	Methods            []string // All methods (including promoted)
	ExplicitMethods    []string // Only methods declared directly (not embedded)
	EmbeddedInterfaces []string // Names of embedded interfaces

	// Implementations discovered in the module
	Implementations []Implementation
}

// Implementation represents a concrete type that satisfies an interface.
type Implementation struct {
	PkgPath  string
	TypeName string
	Pos      token.Pos
}

// UsageFact represents a single method invocation on an interface.
type UsageFact struct {
	InterfaceKey *types.Named // Points to the same *types.Named as InterfaceDecl.NamedType

	MethodName string
	CallerPkg  string // e.g., "myproject/pkg/user"
	CallerFunc string // e.g., "CreateUser"
	CallerFile string
	CallerPos  token.Pos
	IsTestFile bool
}

// ModuleReport is the aggregated output of the collector.
type ModuleReport struct {
	ModulePath string
	Interfaces map[*types.Named]*InterfaceDecl
	Usages     []*UsageFact
}
