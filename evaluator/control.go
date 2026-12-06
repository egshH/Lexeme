package evaluator

import (
	"github.com/egshH/Lexeme/ast"
	"github.com/egshH/Lexeme/object"
)

func evalFor(node *ast.ForStatement, env *object.Environment) object.Object {
	for {
		loopEnv := object.NewEnclosedEnvironment(env)
		condition := Eval(node.Condition, loopEnv)
		if isControl(condition) {
			return condition
		}
		if !isTruthy(condition) {
			return NULL
		}
		result := Eval(node.Body, loopEnv)
		switch result.(type) {
		case *object.Break:
			return NULL
		case *object.Continue:
			continue
		}
		if isControl(result) {
			return result
		}
	}
}

func evalRange(node *ast.ForRangeStatement, env *object.Environment) object.Object {
	begin := Eval(node.Begin, env)
	if isControl(begin) {
		return begin
	}
	end := Eval(node.End, env)
	if isControl(end) {
		return end
	}
	b, ok := begin.(*object.Integer)
	if !ok {
		return newError("range bounds must be INTEGERS, got %s", begin.Type())
	}
	e, ok := end.(*object.Integer)
	if !ok {
		return newError("range bounds must be INTEGERS, got %s", end.Type())
	}
	step := int64(1)
	if b.Value > e.Value {
		step = -1
	}
	for i := b.Value; i != e.Value; i += step {
		loopEnv := object.NewEnclosedEnvironment(env)
		loopEnv.Set(node.Iterator.Value, &object.Integer{Value: i})
		result := Eval(node.Body, loopEnv)
		switch result.(type) {
		case *object.Break:
			return NULL
		case *object.Continue:
			continue
		}
		if isControl(result) {
			return result
		}
	}
	return NULL
}

// resolveTarget evaluates each container/index once, including for += and ++.
func resolveTarget(target ast.Expression, env *object.Environment) (object.Object, func(object.Object) object.Object, object.Object) {
	switch target := target.(type) {
	case *ast.Identifier:
		value, ok := env.Get(target.Value)
		if !ok {
			return nil, nil, newError("identifier not found: %s", target.Value)
		}
		if env.IsConst(target.Value) {
			return nil, nil, newError("unable to reassign constant: %s", target.Value)
		}
		return value, func(value object.Object) object.Object { return env.Assign(target.Value, value) }, nil
	case *ast.IndexExpression:
		if name := targetRoot(target); name != "" && env.IsConst(name) {
			return nil, nil, newError("unable to reassign constant: %s", name)
		}
		container := Eval(target.Left, env)
		if isControl(container) {
			return nil, nil, container
		}
		index := Eval(target.Index, env)
		if isControl(index) {
			return nil, nil, index
		}
		switch container := container.(type) {
		case *object.Array:
			i, ok := index.(*object.Integer)
			if !ok {
				return nil, nil, newError("array index must be INTEGER, got %s", index.Type())
			}
			if i.Value < 0 || i.Value >= int64(len(container.Elements)) {
				return nil, nil, newError("index %d out of bounds", i.Value)
			}
			return container.Elements[i.Value], func(value object.Object) object.Object {
				container.Elements[i.Value] = value
				return value
			}, nil
		case *object.Hash:
			hashable, ok := index.(object.Hashable)
			if !ok {
				return nil, nil, newError("unusable as hash key: %s", index.Type())
			}
			key := hashable.HashKey()
			var old object.Object = NULL
			if pair, ok := container.Pairs[key]; ok {
				old = pair.Value
			}
			return old, func(value object.Object) object.Object {
				container.Pairs[key] = object.HashPair{Key: index, Value: value}
				return value
			}, nil
		default:
			return nil, nil, newError("index assignment not supported: %s", container.Type())
		}
	default:
		return nil, nil, newError("invalid assignment target")
	}
}

func targetRoot(exp ast.Expression) string {
	switch exp := exp.(type) {
	case *ast.Identifier:
		return exp.Value
	case *ast.IndexExpression:
		return targetRoot(exp.Left)
	}
	return ""
}

func evalAssignment(left ast.Expression, operator string, right ast.Expression, env *object.Environment) object.Object {
	old, assign, control := resolveTarget(left, env)
	if control != nil {
		return control
	}
	value := Eval(right, env)
	if isControl(value) {
		return value
	}
	if operator != "=" {
		l, lok := old.(*object.Integer)
		r, rok := value.(*object.Integer)
		if !lok || !rok {
			return newError("operator %s requires INTEGER operands, got %s and %s", operator, old.Type(), value.Type())
		}
		switch operator {
		case "+=":
			value = &object.Integer{Value: l.Value + r.Value}
		case "-=":
			value = &object.Integer{Value: l.Value - r.Value}
		default:
			return newError("unknown assignment operator: %s", operator)
		}
	}
	return assign(value)
}
