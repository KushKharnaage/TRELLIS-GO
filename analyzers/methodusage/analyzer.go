package methodusage

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "methodusage",
	Doc:      "identifies functions that accept an interface but only use a subset of its methods",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (interface{}, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{(*ast.FuncDecl)(nil)}

	inspect.Preorder(nodeFilter, func(n ast.Node) {
		funcDecl := n.(*ast.FuncDecl)
		if funcDecl.Type.Params == nil || len(funcDecl.Type.Params.List) == 0 || funcDecl.Body == nil {
			return
		}

		// 1. Map parameter *objects* (not just names) to their interface types.
		//    Using *types.Var objects lets us detect shadowing correctly.
		type paramInfo struct {
			obj   *types.Var // the parameter's types.Var object
			iface *types.Interface
			name  string
		}
		params := make(map[*types.Var]*paramInfo)
		nameToParam := make(map[string]*paramInfo)

		for _, field := range funcDecl.Type.Params.List {
			fieldType := pass.TypesInfo.TypeOf(field.Type)
			if fieldType == nil {
				continue
			}

			// Variadic parameters are represented by an *ast.Ellipsis in Field.Type.
			if ellipsis, ok := field.Type.(*ast.Ellipsis); ok {
				fieldType = pass.TypesInfo.TypeOf(ellipsis.Elt)
				if fieldType == nil {
					continue
				}
			}

			// Handle generic type parameters: `func Foo[T Iface](t T)`
			if tp, ok := fieldType.(*types.TypeParam); ok {
				if bound, ok := tp.Constraint().(*types.Interface); ok {
					fieldType = bound
				}
			}

			iface, ok := fieldType.Underlying().(*types.Interface)
			if !ok || iface.NumMethods() <= 1 {
				continue
			}

			for _, name := range field.Names {
				obj := pass.TypesInfo.Defs[name]
				if obj == nil {
					continue
				}
				paramVar, ok := obj.(*types.Var)
				if !ok {
					continue
				}
				info := &paramInfo{obj: paramVar, iface: iface, name: name.Name}
				params[paramVar] = info
				nameToParam[name.Name] = info
			}
		}

		if len(params) == 0 {
			return
		}

		// 2. Track called methods per parameter OBJECT (not name)
		calledMethods := make(map[*types.Var]map[string]bool)
		for p := range params {
			calledMethods[p] = make(map[string]bool)
		}

		// Map from alias *types.Var object -> original param *types.Var object
		aliases := make(map[*types.Var]*types.Var)

		resolveAlias := func(variable *types.Var) *types.Var {
			for aliases[variable] != nil {
				variable = aliases[variable]
			}
			return variable
		}

		// Helper: register an alias assignment (handles `:=`, `=`, and `var x = y`)
		registerAlias := func(lhsIdent, rhsIdent *ast.Ident) {
			rhsObj := pass.TypesInfo.Uses[rhsIdent]
			if rhsObj == nil {
				return
			}
			rhsVar, ok := rhsObj.(*types.Var)
			if !ok {
				return
			}
			original := resolveAlias(rhsVar)
			if _, isParam := params[original]; !isParam {
				return
			}

			lhsObj := pass.TypesInfo.Defs[lhsIdent]
			if lhsObj == nil {
				return
			}
			lhsVar, ok := lhsObj.(*types.Var)
			if !ok {
				return
			}
			aliases[lhsVar] = original
			calledMethods[lhsVar] = make(map[string]bool)
		}

		registerRangeAlias := func(lhsIdent, rhsIdent *ast.Ident) {
			rhsObj, _ := pass.TypesInfo.Uses[rhsIdent].(*types.Var)
			if rhsObj == nil {
				return
			}
			original := resolveAlias(rhsObj)
			if _, isParam := params[original]; !isParam {
				return
			}

			lhsObj := pass.TypesInfo.Defs[lhsIdent]
			if lhsObj == nil {
				lhsObj = pass.TypesInfo.Uses[lhsIdent]
			}
			lhsVar, ok := lhsObj.(*types.Var)
			if !ok {
				return
			}
			aliases[lhsVar] = original
			calledMethods[lhsVar] = make(map[string]bool)
		}

		// 3. AST Traversal
		ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
			// Handle `x := dp` and `x, y := a, dp`
			if assign, ok := node.(*ast.AssignStmt); ok {
				for i := 0; i < len(assign.Lhs) && i < len(assign.Rhs); i++ {
					lhsIdent, lOk := assign.Lhs[i].(*ast.Ident)
					rhsIdent, rOk := assign.Rhs[i].(*ast.Ident)
					if lOk && rOk {
						registerAlias(lhsIdent, rhsIdent)
					}
				}
			}

			if valueSpec, ok := node.(*ast.ValueSpec); ok {
				for i := 0; i < len(valueSpec.Names) && i < len(valueSpec.Values); i++ {
					lhsIdent := valueSpec.Names[i]
					rhsIdent, rhsOK := valueSpec.Values[i].(*ast.Ident)
					if rhsOK {
						registerAlias(lhsIdent, rhsIdent)
					}
				}
			}

			if rangeStmt, ok := node.(*ast.RangeStmt); ok {
				lhs, lhsOK := rangeStmt.Value.(*ast.Ident)
				rhs, rhsOK := rangeStmt.X.(*ast.Ident)
				if lhsOK && rhsOK {
					registerRangeAlias(lhs, rhs)
				}
			}

			// Track method calls AND method values (e.g., `f := dp.Process`)
			selExpr, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}

			var ident *ast.Ident
			switch receiver := selExpr.X.(type) {
			case *ast.Ident:
				ident = receiver
			case *ast.IndexExpr:
				ident, _ = receiver.X.(*ast.Ident)
			}
			if ident == nil {
				return true
			}

			// CRITICAL: Resolve via types.Object to handle shadowing
			identObj := pass.TypesInfo.Uses[ident]
			if identObj == nil {
				return true
			}
			identVar, ok := identObj.(*types.Var)
			if !ok {
				return true
			}

			// Resolve alias chain
			targetVar := resolveAlias(identVar)

			info, isTracked := params[targetVar]
			if !isTracked {
				return true
			}

			// Verify this is a method of the interface
			selection := pass.TypesInfo.Selections[selExpr]
			if selection == nil || selection.Kind() != types.MethodVal {
				return true
			}
			methodName := selection.Obj().Name()

			for i := 0; i < info.iface.NumMethods(); i++ {
				if info.iface.Method(i).Name() == methodName {
					calledMethods[targetVar][methodName] = true
					break
				}
			}

			return true
		})

		// 4. Report
		for _, info := range params {
			totalMethods := info.iface.NumMethods()
			usedMethodsCount := len(calledMethods[info.obj])

			if usedMethodsCount == 0 {
				pass.Reportf(
					info.obj.Pos(),
					"function %q accepts interface parameter %q (%d methods) but invokes zero methods directly. Verify if this parameter is necessary or if usage is hidden behind indirect calls.",
					funcDecl.Name.Name,
					info.name,
					totalMethods,
				)
			} else if usedMethodsCount < totalMethods {
				var unused []string
				for i := 0; i < totalMethods; i++ {
					mName := info.iface.Method(i).Name()
					if !calledMethods[info.obj][mName] {
						unused = append(unused, mName)
					}
				}
				pass.Reportf(
					info.obj.Pos(),
					"function %q accepts interface %q but only uses %d of its %d methods (unused: %v). Consider if a smaller, more focused interface would improve modularity.",
					funcDecl.Name.Name,
					info.name,
					usedMethodsCount,
					totalMethods,
					unused,
				)
			}
		}
	})

	return nil, nil
}
