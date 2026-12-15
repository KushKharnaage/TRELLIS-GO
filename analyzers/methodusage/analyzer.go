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

		interfaceParams := make(map[string]*types.Interface)
		parameterVars := make(map[*types.Var]string)
		for _, field := range funcDecl.Type.Params.List {
			typ := pass.TypesInfo.TypeOf(field.Type)
			if typ == nil {
				continue
			}
			iface, ok := typ.Underlying().(*types.Interface)
			if !ok || iface.NumMethods() <= 1 {
				continue
			}
			for _, name := range field.Names {
				interfaceParams[name.Name] = iface
				if variable, ok := pass.TypesInfo.Defs[name].(*types.Var); ok {
					parameterVars[variable] = name.Name
				}
			}
		}

		if len(interfaceParams) == 0 {
			return
		}

		calledMethods := make(map[string]map[string]bool)
		aliases := make(map[*types.Var]string)
		for paramName := range interfaceParams {
			calledMethods[paramName] = make(map[string]bool)
		}

		resolveParam := func(ident *ast.Ident) (string, bool) {
			variable, _ := pass.TypesInfo.Uses[ident].(*types.Var)
			if variable == nil {
				variable, _ = pass.TypesInfo.Defs[ident].(*types.Var)
			}
			if paramName, ok := parameterVars[variable]; ok {
				return paramName, true
			}
			paramName, ok := aliases[variable]
			return paramName, ok
		}

		ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
			switch statement := node.(type) {
			case *ast.AssignStmt:
				if len(statement.Lhs) == 1 {
					lhs, lhsOK := statement.Lhs[0].(*ast.Ident)
					var paramName string
					var rhsIsAlias bool
					if len(statement.Rhs) == 1 {
						if rhs, rhsOK := statement.Rhs[0].(*ast.Ident); rhsOK {
							paramName, rhsIsAlias = resolveParam(rhs)
						}
					}

					variable, _ := pass.TypesInfo.Defs[lhs].(*types.Var)
					if variable == nil {
						variable, _ = pass.TypesInfo.Uses[lhs].(*types.Var)
					}
					if lhsOK && variable != nil {
						delete(aliases, variable)
						if rhsIsAlias {
							aliases[variable] = paramName
						}
					}
				}
			case *ast.ValueSpec:
				if len(statement.Names) == 1 && len(statement.Values) == 1 {
					lhs := statement.Names[0]
					variable, _ := pass.TypesInfo.Defs[lhs].(*types.Var)
					if variable != nil {
						delete(aliases, variable)
						if rhs, ok := statement.Values[0].(*ast.Ident); ok {
							if paramName, ok := resolveParam(rhs); ok {
								aliases[variable] = paramName
							}
						}
					}
				}
			}

			callExpr, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selExpr, ok := callExpr.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := selExpr.X.(*ast.Ident)
			if !ok {
				return true
			}

			paramName, isTrackedParam := resolveParam(ident)
			if !isTrackedParam {
				return true
			}
			iface := interfaceParams[paramName]

			selection := pass.TypesInfo.Selections[selExpr]
			if selection != nil && selection.Kind() == types.MethodVal {
				methodName := selection.Obj().Name()
				for i := 0; i < iface.NumMethods(); i++ {
					if iface.Method(i).Name() == methodName {
						calledMethods[paramName][methodName] = true
						break
					}
				}
			}

			return true
		})

		for paramName, iface := range interfaceParams {
			totalMethods := iface.NumMethods()
			usedMethodsCount := len(calledMethods[paramName])

			if usedMethodsCount == 0 {
				pass.Reportf(
					funcDecl.Pos(),
					"function %q accepts interface parameter %q (%d methods) but invokes zero methods directly. Verify if this parameter is necessary or if usage is hidden behind indirect calls.",
					funcDecl.Name.Name,
					paramName,
					totalMethods,
				)
				continue
			}
			if usedMethodsCount == totalMethods {
				continue
			}

			var unused []string
			for i := 0; i < totalMethods; i++ {
				methodName := iface.Method(i).Name()
				if !calledMethods[paramName][methodName] {
					unused = append(unused, methodName)
				}
			}

			pass.Reportf(
				funcDecl.Pos(),
				"function %q accepts interface %q but only uses %d of its %d methods (unused: %v). Consider if a smaller, more focused interface would improve modularity.",
				funcDecl.Name.Name,
				paramName,
				usedMethodsCount,
				totalMethods,
				unused,
			)
		}
	})

	return nil, nil
}
