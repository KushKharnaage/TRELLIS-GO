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
		if funcDecl.Type.Params == nil || len(funcDecl.Type.Params.List) == 0 {
			return
		}

		interfaceParams := make(map[string]*types.Interface)
		for _, field := range funcDecl.Type.Params.List {
			typ := pass.TypesInfo.TypeOf(field.Type)
			if typ == nil {
				continue
			}
			iface, ok := typ.Underlying().(*types.Interface)
			if !ok {
				continue
			}
			for _, name := range field.Names {
				interfaceParams[name.Name] = iface
			}
		}

		if len(interfaceParams) == 0 {
			return
		}

		calledMethods := make(map[string]map[string]bool)
		for paramName := range interfaceParams {
			calledMethods[paramName] = make(map[string]bool)
		}

		if funcDecl.Body != nil {
			ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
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
				paramName := ident.Name
				iface, isTrackedParam := interfaceParams[paramName]
				if !isTrackedParam {
					return true
				}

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
		}

		for paramName, iface := range interfaceParams {
			totalMethods := iface.NumMethods()
			usedMethodsCount := len(calledMethods[paramName])
			if totalMethods <= 1 || usedMethodsCount == 0 || usedMethodsCount == totalMethods {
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
