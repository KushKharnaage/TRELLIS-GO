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

	nodeFilter := []ast.Node{(*ast.TypeSpec)(nil)}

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

		// EDGE CASE FIX #1: Skip empty interfaces (interface{} / any)
		// Every type in the universe implements these, so they are never
		// "single implementation" candidates.
		if ifaceTypeObj.NumMethods() == 0 && ifaceTypeObj.NumEmbeddeds() == 0 {
			return
		}

		// EDGE CASE FIX #2: Skip generic (parameterized) interfaces
		// types.Implements doesn't work on uninstantiated generic types.
		// We'd need to instantiate them with concrete type arguments to check.
		if named, ok := obj.Type().(*types.Named); ok {
			if tp := named.TypeParams(); tp != nil && tp.Len() > 0 {
				return
			}
		}

		ifaceName := typeSpec.Name.Name
		implementers := make(map[*types.TypeName]string)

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

			// EDGE CASE FIX #3: Handle type aliases (Go 1.22+)
			// `type MyAlias = MyStruct` creates a *types.Alias, not *types.Named.
			// We must unwrap it to get the underlying named type.
			actualType := obj.Type()
			if alias, ok := actualType.(*types.Alias); ok {
				actualType = types.Unalias(alias)
			}

			named, ok := actualType.(*types.Named)
			if !ok {
				continue
			}

			// Skip if the named type itself is generic (uninstantiated)
			if named.TypeParams() != nil && named.TypeParams().Len() > 0 {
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
				implementers[named.Obj()] = named.Obj().Name()
			}
		}

		// 5. Report if exactly one implementation is found
		if len(implementers) == 1 {
			var implementer string
			for _, name := range implementers {
				implementer = name
			}
			pass.Reportf(
				typeSpec.Pos(),
				"interface %q has only one implementation in this package: %q. Review whether this abstraction provides sufficient architectural value (e.g., testing, future-proofing) or if it is unnecessary complexity.",
				ifaceName,
				implementer,
			)
		}
	})

	return nil, nil
}
