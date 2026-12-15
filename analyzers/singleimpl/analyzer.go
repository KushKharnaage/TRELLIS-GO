package singleimpl

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "singleimpl",
	Doc:      "identifies interfaces with only a single implementation in the same package",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (interface{}, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// We only care about type declarations
	nodeFilter := []ast.Node{
		(*ast.TypeSpec)(nil),
	}

	inspect.Preorder(nodeFilter, func(n ast.Node) {
		typeSpec := n.(*ast.TypeSpec)

		// 1. Is this an interface?
		_, ok := typeSpec.Type.(*ast.InterfaceType)
		if !ok {
			return
		}

		// 2. Get the semantic type information from go/types
		obj := pass.TypesInfo.Defs[typeSpec.Name]
		if obj == nil {
			return
		}

		ifaceTypeObj, ok := obj.Type().Underlying().(*types.Interface)
		if !ok {
			return
		}

		ifaceName := typeSpec.Name.Name
		var implementers []string

		// 3. Scan all named types in the current package scope
		scope := pass.Pkg.Scope()
		for _, name := range scope.Names() {
			if name == ifaceName {
				continue // Skip the interface itself
			}

			obj := scope.Lookup(name)
			if obj == nil {
				continue
			}

			// We only care about named types (like structs)
			named, ok := obj.Type().(*types.Named)
			if !ok {
				continue
			}
			if _, isInterface := named.Underlying().(*types.Interface); isInterface {
				continue
			}

			// 4. Check implementation (handles both value and pointer receivers)
			// types.Implements(V, T) checks if V's method set satisfies T.
			implementsValue := types.Implements(named, ifaceTypeObj)
			implementsPointer := types.Implements(types.NewPointer(named), ifaceTypeObj)

			if implementsValue || implementsPointer {
				implementers = append(implementers, name)
			}
		}

		// 5. Report if exactly one implementation is found
		if len(implementers) == 1 {
			pass.Reportf(
				typeSpec.Pos(),
				"interface %q has only one implementation in this package: %q. Review whether this abstraction provides sufficient architectural value (e.g., testing, future-proofing) or if it is unnecessary complexity.",
				ifaceName,
				implementers[0],
			)
		}
	})

	return nil, nil
}
