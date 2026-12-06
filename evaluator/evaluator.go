// Package evaluator implements the tree-walking Monkey interpreter.
package evaluator

import (
	"fmt"

	"github.com/egshH/Lexeme/ast"
	"github.com/egshH/Lexeme/object"
)

var (
	NULL  = &object.Null{}
	TRUE  = &object.Boolean{Value: true}
	FALSE = &object.Boolean{Value: false}
)

// Eval evaluates a successfully parsed AST in env. Declarations and empty
// programs return nil (no output); language-level absence of a value is NULL.
// Unsupported syntax returns an Error rather than silently producing null.
func Eval(node ast.Node, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.Program:
		return evalProgram(node, env)
	case *ast.ExpressionStatement:
		return Eval(node.Expression, env)
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.StringLiteral:
		return &object.String{Value: node.Value}
	case *ast.FunctionLiteral:
		return &object.Function{Parameters: node.Parameters, Body: node.Body, Env: env}
	case *ast.CallExpression:
		function := Eval(node.Function, env)
		if isControl(function) {
			return function
		}
		args, control := evalExpressions(node.Arguments, env)
		if control != nil {
			return control
		}
		return applyFunction(function, args)
	case *ast.ArrayLiteral:
		elements, control := evalExpressions(node.Elements, env)
		if control != nil {
			return control
		}
		return &object.Array{Elements: elements}
	case *ast.IndexExpression:
		left := Eval(node.Left, env)
		if isControl(left) {
			return left
		}
		index := Eval(node.Index, env)
		if isControl(index) {
			return index
		}
		return evalIndexExpression(left, index)
	case *ast.HashLiteral:
		return evalHashLiteral(node, env)
	case *ast.Boolean:
		return booleanObject(node.Value)
	case *ast.PrefixExpression:
		right := Eval(node.Right, env)
		if isControl(right) {
			return right
		}
		return evalPrefixExpression(node.Operator, right)
	case *ast.InfixExpression:
		return evalInfixExpression(node, env)
	case *ast.BlockStatement:
		return evalBlockStatement(node, env)
	case *ast.IfExpression:
		condition := Eval(node.Condition, env)
		if isControl(condition) {
			return condition
		}
		if isTruthy(condition) {
			return Eval(node.Consequence, env)
		}
		if node.Alternative != nil {
			return Eval(node.Alternative, env)
		}
		return NULL
	case *ast.ReturnStatement:
		value := Eval(node.ReturnValue, env)
		if isControl(value) {
			return value
		}
		return &object.ReturnValue{Value: value}
	case *ast.LetStatement:
		value := Eval(node.Value, env)
		if isControl(value) {
			return value
		}
		if result := env.Define(node.Name.Value, value, false); isControl(result) {
			return result
		}
		return nil
	case *ast.ConstStatement:
		value := Eval(node.Value, env)
		if isControl(value) {
			return value
		}
		if result := env.Define(node.Name.Value, value, true); isControl(result) {
			return result
		}
		return nil
	case *ast.AssignExpression:
		return evalAssignment(node.Left, node.Operator, node.Right, env)
	case *ast.PostfixExpression:
		operator := "+="
		if node.Operator == "--" {
			operator = "-="
		}
		return evalAssignment(node.Left, operator, &ast.IntegerLiteral{Value: 1}, env)
	case *ast.ForStatement:
		return evalFor(node, env)
	case *ast.ForRangeStatement:
		return evalRange(node, env)
	case *ast.BreakStatement:
		return &object.Break{}
	case *ast.ContinueStatement:
		return &object.Continue{}
	case *ast.TryStatement:
		result := Eval(node.Body, object.NewEnclosedEnvironment(env))
		if err, ok := result.(*object.Error); ok {
			if node.Consequence == nil {
				return NULL
			}
			catchEnv := object.NewEnclosedEnvironment(env)
			catchEnv.Define(node.ErrorIdent.Value, &object.String{Value: err.Inspect()}, true)
			return Eval(node.Consequence, catchEnv)
		}
		if isControl(result) {
			return result
		}
		return NULL
	case *ast.Identifier:
		if value, ok := env.Get(node.Value); ok {
			return value
		}
		if builtin := sessionBuiltin(node.Value, env); builtin != nil {
			return builtin
		}
		if builtin, ok := builtins[node.Value]; ok {
			return builtin
		}
		return newError("identifier not found: %s", node.Value)
	case nil: // A bare return; has no expression.
		return NULL
	default:
		return newError("evaluation not implemented for %T", node)
	}
}

func evalProgram(program *ast.Program, env *object.Environment) object.Object {
	var result object.Object
	for _, stmt := range program.Statements {
		result = Eval(stmt, env)
		switch result := result.(type) {
		case *object.ReturnValue:
			return result.Value
		case *object.Error, *object.Exit:
			return result
		case *object.Break:
			return newError("unexpected break keyword")
		case *object.Continue:
			return newError("unexpected continue keyword")
		}
	}
	return result
}

func evalBlockStatement(block *ast.BlockStatement, env *object.Environment) object.Object {
	var result object.Object = NULL
	for _, stmt := range block.Statements {
		result = Eval(stmt, env)
		if isControl(result) {
			return result
		}
	}
	if result == nil {
		return NULL
	}
	return result
}

func evalPrefixExpression(operator string, right object.Object) object.Object {
	switch operator {
	case "!":
		return booleanObject(!isTruthy(right))
	case "-":
		if integer, ok := right.(*object.Integer); ok {
			return &object.Integer{Value: -integer.Value}
		}
	}
	return newError("unknown operator: %s%s", operator, right.Type())
}

func evalInfixExpression(node *ast.InfixExpression, env *object.Environment) object.Object {
	left := Eval(node.Left, env)
	if isControl(left) {
		return left
	}
	// Lexeme also has logical operators. Return booleans and skip the unused
	// operand, just as if/else skips the unused branch.
	if node.Operator == "&&" && !isTruthy(left) {
		return FALSE
	}
	if node.Operator == "||" && isTruthy(left) {
		return TRUE
	}
	right := Eval(node.Right, env)
	if isControl(right) {
		return right
	}
	if node.Operator == "&&" || node.Operator == "||" {
		return booleanObject(isTruthy(right))
	}
	if l, ok := left.(*object.Integer); ok {
		if r, ok := right.(*object.Integer); ok {
			return evalIntegerInfixExpression(node.Operator, l.Value, r.Value)
		}
	}
	if l, ok := left.(*object.String); ok {
		if r, ok := right.(*object.String); ok {
			switch node.Operator {
			case "+":
				return &object.String{Value: l.Value + r.Value}
			case "==":
				return booleanObject(l.Value == r.Value)
			case "!=":
				return booleanObject(l.Value != r.Value)
			}
			return newError("unknown operator: STRING %s STRING", node.Operator)
		}
	}
	// Preserve Lexeme's existing equality between different types.
	if node.Operator == "==" {
		return booleanObject(equalObjects(left, right))
	}
	if node.Operator == "!=" {
		return booleanObject(!equalObjects(left, right))
	}
	if left.Type() != right.Type() {
		return newError("type mismatch: %s %s %s", left.Type(), node.Operator, right.Type())
	}
	return newError("unknown operator: %s %s %s", left.Type(), node.Operator, right.Type())
}

func evalIntegerInfixExpression(operator string, left, right int64) object.Object {
	switch operator {
	case "+":
		return &object.Integer{Value: left + right}
	case "-":
		return &object.Integer{Value: left - right}
	case "*":
		return &object.Integer{Value: left * right}
	case "/":
		if right == 0 {
			return newError("division by zero")
		}
		return &object.Integer{Value: left / right}
	case "<":
		return booleanObject(left < right)
	case ">":
		return booleanObject(left > right)
	case "<=":
		return booleanObject(left <= right)
	case ">=":
		return booleanObject(left >= right)
	case "==":
		return booleanObject(left == right)
	case "!=":
		return booleanObject(left != right)
	default:
		return newError("unknown operator: INTEGER %s INTEGER", operator)
	}
}

func equalObjects(left, right object.Object) bool {
	if l, ok := left.(*object.Boolean); ok {
		r, ok := right.(*object.Boolean)
		return ok && l.Value == r.Value
	}
	return left == right
}

// Only false and null are falsey; even integer zero is truthy in Monkey.
func isTruthy(value object.Object) bool {
	switch value := value.(type) {
	case *object.Null:
		return false
	case *object.Boolean:
		return value.Value
	default:
		return true
	}
}

func booleanObject(value bool) *object.Boolean {
	if value {
		return TRUE
	}
	return FALSE
}

func isControl(value object.Object) bool {
	if value == nil {
		return false
	}
	switch value.Type() {
	case object.ERROR_OBJ, object.RETURN_VALUE_OBJ, object.BREAK_OBJ, object.CONTINUE_OBJ, object.EXIT_OBJ:
		return true
	}
	return false
}

func newError(format string, args ...any) *object.Error {
	return &object.Error{Message: fmt.Sprintf(format, args...)}
}

// evalExpressions preserves argument order and stops at the first error or return.
func evalExpressions(expressions []ast.Expression, env *object.Environment) ([]object.Object, object.Object) {
	values := make([]object.Object, 0, len(expressions))
	for _, expression := range expressions {
		value := Eval(expression, env)
		if isControl(value) {
			return nil, value
		}
		values = append(values, value)
	}
	return values, nil
}

func applyFunction(fn object.Object, args []object.Object) object.Object {
	switch fn := fn.(type) {
	case *object.Function:
		if len(args) != len(fn.Parameters) {
			return newError("wrong number of arguments. got=%d, want=%d", len(args), len(fn.Parameters))
		}
		env := object.NewEnclosedEnvironment(fn.Env)
		for i, param := range fn.Parameters {
			env.Set(param.Value, args[i])
		}
		value := Eval(fn.Body, env)
		if ret, ok := value.(*object.ReturnValue); ok {
			return ret.Value
		}
		switch value.(type) {
		case *object.Break:
			return newError("unexpected break keyword")
		case *object.Continue:
			return newError("unexpected continue keyword")
		}
		return value
	case *object.Builtin:
		return fn.Fn(args...)
	default:
		return newError("not a function: %s", fn.Type())
	}
}

func evalIndexExpression(left, index object.Object) object.Object {
	switch left := left.(type) {
	case *object.Array:
		i, ok := index.(*object.Integer)
		if !ok {
			return newError("index operator not supported: %s", left.Type())
		}
		if i.Value < 0 || i.Value >= int64(len(left.Elements)) {
			return NULL
		}
		return left.Elements[i.Value]
	case *object.String:
		i, ok := index.(*object.Integer)
		if !ok {
			return newError("index operator not supported: STRING")
		}
		if i.Value < 0 || i.Value >= int64(len(left.Value)) {
			return NULL
		}
		return &object.String{Value: string(left.Value[i.Value])}
	case *object.Hash:
		key, ok := index.(object.Hashable)
		if !ok {
			return newError("unusable as hash key: %s", index.Type())
		}
		pair, ok := left.Pairs[key.HashKey()]
		if !ok {
			return NULL
		}
		return pair.Value
	default:
		return newError("index operator not supported: %s", left.Type())
	}
}

func evalHashLiteral(node *ast.HashLiteral, env *object.Environment) object.Object {
	pairs := make(map[object.HashKey]object.HashPair)
	for keyNode, valueNode := range node.Pairs {
		key := Eval(keyNode, env)
		if isControl(key) {
			return key
		}
		hashable, ok := key.(object.Hashable)
		if !ok {
			return newError("unusable as hash key: %s", key.Type())
		}
		value := Eval(valueNode, env)
		if isControl(value) {
			return value
		}
		pairs[hashable.HashKey()] = object.HashPair{Key: key, Value: value}
	}
	return &object.Hash{Pairs: pairs}
}
