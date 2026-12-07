package services

import (
	"go/ast"
	astparser "go/parser"
	gotoken "go/token"
	"strconv"
	"testing"
)

func TestTenantDataRouteGroupsUseTenantMiddleware(t *testing.T) {
	file, err := astparser.ParseFile(gotoken.NewFileSet(), "../../goledger-api/app.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	ast.Inspect(file, func(node ast.Node) bool {
		assignment, ok := node.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for _, expression := range assignment.Rhs {
			call, ok := expression.(*ast.CallExpr)
			if !ok || !isSelectorCall(call, "v1Router", "Group") || len(call.Args) == 0 {
				continue
			}
			path, ok := call.Args[0].(*ast.BasicLit)
			if !ok {
				continue
			}
			group, err := strconv.Unquote(path.Value)
			if err != nil {
				t.Errorf("invalid v1 route group path %s: %v", path.Value, err)
				continue
			}
			if group == "/tenants" {
				continue // each tenant administration route is guarded individually
			}
			checked++
			if !hasCall(call.Args[1:], "middlewares", "TenantMiddleWare") {
				t.Errorf("v1 route group %q does not use TenantMiddleWare", group)
			}
		}
		return true
	})
	if checked == 0 {
		t.Fatal("no tenant route groups were checked; app.go route setup may have changed")
	}
}

func TestTenantAdministrationEndpointsUseTenantMiddleware(t *testing.T) {
	file, err := astparser.ParseFile(gotoken.NewFileSet(), "../../goledger-api/controllers/tenantsController.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) < 3 {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != "GET" && selector.Sel.Name != "POST" && selector.Sel.Name != "PUT" && selector.Sel.Name != "DELETE" {
			return true
		}
		if receiver, ok := selector.X.(*ast.Ident); !ok || receiver.Name != "router" {
			return true
		}
		pathLiteral, ok := call.Args[0].(*ast.BasicLit)
		if !ok {
			return true
		}
		path, err := strconv.Unquote(pathLiteral.Value)
		if err != nil {
			t.Errorf("invalid tenant route path %s: %v", pathLiteral.Value, err)
			return true
		}
		if path == "" || path == "/with-zone" {
			checked++
			return true
		}
		checked++
		if !hasCall(call.Args[2:], "middlewares", "TenantMiddleWare") {
			t.Errorf("tenant administration route %s does not use TenantMiddleWare", selector.Sel.Name)
		}
		return true
	})
	if checked == 0 {
		t.Fatal("no tenant administration endpoints were checked")
	}
}

func TestPreselectionTenantEndpointsFilterByMembership(t *testing.T) {
	file, err := astparser.ParseFile(gotoken.NewFileSet(), "../../goledger-api/controllers/tenantsController.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, handlerName := range []string{"findAll", "findAllWithZone"} {
		found := false
		ast.Inspect(file, func(node ast.Node) bool {
			function, ok := node.(*ast.FuncDecl)
			if !ok || function.Name.Name != handlerName {
				return true
			}
			found = true
			if !hasSelectorCallInNode(function.Body, "GetAuthenticatedUserTenants") {
				t.Errorf("pre-selection tenant handler %s must return only the authenticated user's memberships", handlerName)
			}
			return false
		})
		if !found {
			t.Errorf("pre-selection tenant handler %s not found", handlerName)
		}
	}
}

func isSelectorCall(call *ast.CallExpr, receiver, method string) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != method {
		return false
	}
	ident, ok := selector.X.(*ast.Ident)
	return ok && ident.Name == receiver
}

func hasCall(expressions []ast.Expr, packageName, functionName string) bool {
	for _, expression := range expressions {
		if hasCallInNode(expression, packageName, functionName) {
			return true
		}
	}
	return false
}

func hasCallInNode(root ast.Node, packageName, functionName string) bool {
	found := false
	ast.Inspect(root, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != functionName {
			return true
		}
		ident, ok := selector.X.(*ast.Ident)
		found = found || ok && ident.Name == packageName
		return true
	})
	return found
}

func hasSelectorCallInNode(root ast.Node, functionName string) bool {
	found := false
	ast.Inspect(root, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		found = found || ok && selector.Sel.Name == functionName
		return true
	})
	return found
}
