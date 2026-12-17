package topology

import (
	"go/ast"
	"go/types"
	"sort"
	"strings"

	"github.com/yourusername/go-trellis/internal/loader"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"
)

// Collect walks all packages in the module and aggregates interface topology.
func Collect(mod *loader.Module) (*ModuleReport, error) {
	report := &ModuleReport{
		ModulePath: mod.Path,
		Interfaces: make(map[*types.Named]*InterfaceDecl),
	}

	// Phase A: Discover all interface declarations across the module.
	// We use *types.Named as the key because it's shared across packages
	// (thanks to packages.NeedDeps), giving us stable identity.
	for _, pkg := range mod.Packages {
		discoverInterfaces(pkg, report)
	}

	// Phase B: Discover implementations (concrete types that satisfy interfaces).
	for _, pkg := range mod.Packages {
		discoverImplementations(pkg, report)
	}

	// Phase C: Walk all function bodies and collect method usage facts.
	for _, pkg := range mod.Packages {
		collectUsages(pkg, report)
	}
	for _, pkg := range mod.TestPackages {
		collectUsages(pkg, report)
	}

	return report, nil
}

// discoverInterfaces finds all interface declarations in a package.
func discoverInterfaces(pkg *packages.Package, report *ModuleReport) {
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok.String() != "type" {
				continue
			}
			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				ifaceType, ok := typeSpec.Type.(*ast.InterfaceType)
				if !ok {
					continue
				}

				// Resolve to *types.Named
				obj := pkg.TypesInfo.Defs[typeSpec.Name]
				if obj == nil {
					continue
				}
				named, ok := obj.Type().(*types.Named)
				if !ok {
					continue
				}

				// Edge case: skip generic interfaces
				if named.TypeParams() != nil && named.TypeParams().Len() > 0 {
					continue
				}

				iface, ok := named.Underlying().(*types.Interface)
				if !ok {
					continue
				}

				// Edge case: skip empty interfaces
				if iface.NumMethods() == 0 && iface.NumEmbeddeds() == 0 {
					continue
				}

				decl := &InterfaceDecl{
					NamedType:  named,
					PkgPath:    pkg.PkgPath,
					FileName:   pkg.Fset.Position(typeSpec.Pos()).Filename,
					Line:       pkg.Fset.Position(typeSpec.Pos()).Line,
					Pos:        typeSpec.Pos(),
					Name:       typeSpec.Name.Name,
					IsExported: ast.IsExported(typeSpec.Name.Name),
					IsGeneric:  false, // Already filtered above
				}

				// Collect all methods (including promoted from embeddings)
				for i := 0; i < iface.NumMethods(); i++ {
					decl.Methods = append(decl.Methods, iface.Method(i).Name())
				}
				sort.Strings(decl.Methods)

				// Collect explicitly declared methods (not embedded)
				for _, field := range ifaceType.Methods.List {
					if len(field.Names) > 0 {
						// Explicitly declared method
						for _, name := range field.Names {
							decl.ExplicitMethods = append(decl.ExplicitMethods, name.Name)
						}
					} else {
						// Embedded interface - record its name
						if sel, ok := field.Type.(*ast.SelectorExpr); ok {
							decl.EmbeddedInterfaces = append(decl.EmbeddedInterfaces, sel.Sel.Name)
						} else if ident, ok := field.Type.(*ast.Ident); ok {
							decl.EmbeddedInterfaces = append(decl.EmbeddedInterfaces, ident.Name)
						}
					}
				}
				sort.Strings(decl.ExplicitMethods)
				sort.Strings(decl.EmbeddedInterfaces)

				report.Interfaces[named] = decl
			}
		}
	}
}

// discoverImplementations finds concrete types that satisfy each interface.
func discoverImplementations(pkg *packages.Package, report *ModuleReport) {
	scope := pkg.Types.Scope()
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		if obj == nil {
			continue
		}

		// Resolve aliases
		actualType := obj.Type()
		actualType = types.Unalias(actualType)
		named, ok := actualType.(*types.Named)
		if !ok {
			continue
		}

		// Skip generic types
		if named.TypeParams() != nil && named.TypeParams().Len() > 0 {
			continue
		}
		// Interfaces are types, not concrete implementations.
		if _, isInterface := named.Underlying().(*types.Interface); isInterface {
			continue
		}

		// Check against every interface we've discovered
		for ifaceNamed, decl := range report.Interfaces {
			ifaceType := ifaceNamed.Underlying().(*types.Interface)

			implementsValue := types.Implements(named, ifaceType)
			implementsPointer := types.Implements(types.NewPointer(named), ifaceType)

			if implementsValue || implementsPointer {
				decl.Implementations = append(decl.Implementations, Implementation{
					PkgPath:  pkg.PkgPath,
					TypeName: named.Obj().Name(),
					Pos:      obj.Pos(),
				})
			}
		}
	}

	for _, decl := range report.Interfaces {
		sort.Slice(decl.Implementations, func(i, j int) bool {
			left := decl.Implementations[i]
			right := decl.Implementations[j]
			if left.PkgPath != right.PkgPath {
				return left.PkgPath < right.PkgPath
			}
			return left.TypeName < right.TypeName
		})
	}
}

// collectUsages walks function bodies and records method calls on interface parameters.
func collectUsages(pkg *packages.Package, report *ModuleReport) {
	for _, file := range pkg.Syntax {
		fileName := pkg.Fset.Position(file.Pos()).Filename
		isTest := isTestFile(fileName)
		if isTestPackageVariant(pkg) && !isTest {
			continue
		}

		insp := inspector.New([]*ast.File{file})
		nodeFilter := []ast.Node{(*ast.FuncDecl)(nil)}

		insp.Preorder(nodeFilter, func(n ast.Node) {
			funcDecl := n.(*ast.FuncDecl)
			if funcDecl.Type.Params == nil || funcDecl.Body == nil {
				return
			}

			// Map parameter *types.Var -> interface it refers to
			type paramBinding struct {
				varObj    *types.Var
				ifaceName *types.Named
			}
			var bindings []paramBinding

			for _, field := range funcDecl.Type.Params.List {
				fieldType := pkg.TypesInfo.TypeOf(field.Type)
				if fieldType == nil {
					continue
				}

				// Handle variadic: `p ...Iface` -> unwrap []Iface to Iface
				if ellipsis, ok := field.Type.(*ast.Ellipsis); ok {
					fieldType = pkg.TypesInfo.TypeOf(ellipsis.Elt)
					if fieldType == nil {
						continue
					}
				}

				// Handle generic type parameters
				if tp, ok := fieldType.(*types.TypeParam); ok {
					if bound, ok := tp.Constraint().(*types.Interface); ok {
						fieldType = bound
					}
				}

				fieldType = types.Unalias(fieldType)

				// Resolve to the interface's *types.Named
				var ifaceNamed *types.Named
				switch t := fieldType.(type) {
				case *types.Named:
					if _, ok := t.Underlying().(*types.Interface); ok {
						ifaceNamed = t
					}
				case *types.Interface:
					// Anonymous interface - skip (we only track named interfaces)
					continue
				}

				if ifaceNamed == nil {
					continue
				}

				// Test variants may have distinct type objects for the same declaration.
				decl := findInterface(report, ifaceNamed)
				if decl == nil {
					continue
				}

				for _, name := range field.Names {
					obj := pkg.TypesInfo.Defs[name]
					if obj == nil {
						continue
					}
					paramVar, ok := obj.(*types.Var)
					if !ok {
						continue
					}
					bindings = append(bindings, paramBinding{
						varObj:    paramVar,
						ifaceName: decl.NamedType,
					})
				}
			}

			aliases := make(map[*types.Var]*types.Var)
			resolveAlias := func(variable *types.Var) *types.Var {
				seen := make(map[*types.Var]bool)
				for aliases[variable] != nil && !seen[variable] {
					seen[variable] = true
					variable = aliases[variable]
				}
				return variable
			}

			registerAlias := func(lhs, rhs ast.Expr) {
				lhsIdent, lhsOK := lhs.(*ast.Ident)
				rhsIdent, rhsOK := rhs.(*ast.Ident)
				if !lhsOK || !rhsOK {
					return
				}
				rhsVar, ok := pkg.TypesInfo.Uses[rhsIdent].(*types.Var)
				if !ok {
					return
				}
				rhsVar = resolveAlias(rhsVar)
				isParam := false
				for _, binding := range bindings {
					if binding.varObj == rhsVar {
						isParam = true
						break
					}
				}
				if !isParam {
					return
				}
				lhsVar, ok := pkg.TypesInfo.Defs[lhsIdent].(*types.Var)
				if !ok {
					return
				}
				aliases[lhsVar] = rhsVar
			}

			registerInterfaceVariable := func(variable *types.Var) {
				if variable == nil {
					return
				}
				named, ok := types.Unalias(variable.Type()).(*types.Named)
				if !ok {
					return
				}
				if _, ok := named.Underlying().(*types.Interface); !ok {
					return
				}
				decl := findInterface(report, named)
				if decl == nil {
					return
				}
				bindings = append(bindings, paramBinding{
					varObj:    variable,
					ifaceName: decl.NamedType,
				})
			}

			// Walk the function body looking for method calls
			ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
				switch stmt := node.(type) {
				case *ast.AssignStmt:
					for i := 0; i < len(stmt.Lhs) && i < len(stmt.Rhs); i++ {
						registerAlias(stmt.Lhs[i], stmt.Rhs[i])
					}
				case *ast.ValueSpec:
					for i := 0; i < len(stmt.Names) && i < len(stmt.Values); i++ {
						registerAlias(stmt.Names[i], stmt.Values[i])
					}
					for _, name := range stmt.Names {
						variable, _ := pkg.TypesInfo.Defs[name].(*types.Var)
						registerInterfaceVariable(variable)
					}
				case *ast.RangeStmt:
					registerAlias(stmt.Value, stmt.X)
				}

				selExpr, ok := node.(*ast.SelectorExpr)
				if !ok {
					return true
				}

				ident, ok := selExpr.X.(*ast.Ident)
				if !ok {
					// Handle indexed access: dps[0].Method()
					if idx, ok := selExpr.X.(*ast.IndexExpr); ok {
						ident, _ = idx.X.(*ast.Ident)
					}
					if ident == nil {
						return true
					}
				}

				// Resolve the identifier to its *types.Var
				identObj := pkg.TypesInfo.Uses[ident]
				if identObj == nil {
					return true
				}
				identVar, ok := identObj.(*types.Var)
				if !ok {
					return true
				}
				identVar = resolveAlias(identVar)

				// Find the matching binding (handles shadowing via object identity)
				var matched *paramBinding
				for i := range bindings {
					if bindings[i].varObj == identVar {
						matched = &bindings[i]
						break
					}
				}
				if matched == nil {
					return true
				}

				// Verify this is a method call on the interface
				selection := pkg.TypesInfo.Selections[selExpr]
				if selection == nil || selection.Kind() != types.MethodVal {
					return true
				}

				methodName := selection.Obj().Name()

				// Record the usage fact
				report.Usages = append(report.Usages, &UsageFact{
					InterfaceKey: matched.ifaceName,
					MethodName:   methodName,
					CallerPkg:    pkg.PkgPath,
					CallerFunc:   funcDecl.Name.Name,
					CallerFile:   fileName,
					CallerPos:    selExpr.Pos(),
					IsTestFile:   isTest,
				})

				return true
			})
		})
	}
}

func isTestPackageVariant(pkg *packages.Package) bool {
	if pkg.ForTest != "" {
		return true
	}
	for _, file := range pkg.GoFiles {
		if strings.HasSuffix(file, "_test.go") {
			return true
		}
	}
	return false
}

func findInterface(report *ModuleReport, named *types.Named) *InterfaceDecl {
	if decl := report.Interfaces[named]; decl != nil {
		return decl
	}
	obj := named.Obj()
	if obj.Pkg() == nil {
		return nil
	}
	for candidate, decl := range report.Interfaces {
		candidateObj := candidate.Obj()
		if candidateObj.Pkg() != nil &&
			candidateObj.Pkg().Path() == obj.Pkg().Path() &&
			candidateObj.Name() == obj.Name() {
			return decl
		}
	}
	return nil
}

// isTestFile checks if a file is a test file.
func isTestFile(fileName string) bool {
	return strings.HasSuffix(fileName, "_test.go")
}
