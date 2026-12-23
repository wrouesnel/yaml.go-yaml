// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/internal/testutil/assert"
)

// parent loads itself, and passes its name to one of its children.
type parent struct {
	Name  string
	First child
	Other child
}

type child struct {
	Value string
	From  string `yaml:"-"`
}

func (p *parent) UnmarshalYAML(n *yaml.Node) error {
	return n.Load(p,
		yaml.WithConstructorExclusions(p),
		yaml.WithCustomPointerUnmarshaler(&p.First, func(out any, n *yaml.Node) error {
			out.(*child).From = p.Name
			return &yaml.SubstituteError{Once: true}
		}))
}

func TestCustomPointer_UnmarshalContext(t *testing.T) {
	const input = `
- {name: foo, first: {value: a}, other: {value: b}}
- {name: bar, first: {value: c}}
`
	var got []*parent
	assert.NoError(t, yaml.Load([]byte(input), &got))
	assert.DeepEqual(t, []*parent{
		{"foo", child{"a", "foo"}, child{Value: "b"}},
		{"bar", child{"c", "bar"}, child{}},
	}, got)
}

func TestConstructorExclusions_LegacyMethod(t *testing.T) {
	var node yaml.Node
	assert.NoError(t, yaml.Load([]byte("{value: a}"), &node))
	var got legacyFailing
	if err := node.Load(&got); err == nil {
		t.Fatal("expected the method to be called")
	}
	assert.NoError(t, node.Load(&got, yaml.WithConstructorExclusions(&got)))
	assert.Equal(t, "a", got.Value)
}

type legacyFailing struct{ Value string }

func (*legacyFailing) UnmarshalYAML(func(any) error) error {
	return &yaml.LoadErrors{Errors: []*yaml.LoadError{{Message: "called"}}}
}

func TestCustomPointer_UnmarshalPrecedence(t *testing.T) {
	setFrom := func(from string) yaml.CustomUnmarshaler {
		return func(out any, _ *yaml.Node) error {
			out.(*child).From += from
			return &yaml.SubstituteError{Once: true}
		}
	}
	var got struct{ A, B child }
	assert.NoError(t, yaml.Load([]byte("{a: {value: x}, b: {value: y}}"), &got,
		yaml.WithCustomPointerUnmarshaler(&got.A, setFrom("pointer")),
		withUnmarshaler(reflect.TypeOf(child{}), setFrom("type"))))
	assert.DeepEqual(t, child{"x", "pointer"}, got.A)
	assert.DeepEqual(t, child{"y", "type"}, got.B)
}

func TestCustomPointer_Marshal(t *testing.T) {
	a, b, c := &circle{Radius: 1}, &circle{Radius: 1}, &square{3}
	replace := func(v any) (any, error) { return "replaced", nil }
	same := func(v any) (any, error) { return v, nil }
	out, err := yaml.Dump([]any{a, b, []*circle{a}, []*square{c}},
		yaml.WithCustomPointerMarshaler(a, replace),
		yaml.WithCustomPointerMarshaler(b, same),
		yaml.WithCustomPointerMarshaler(c, same))
	assert.NoError(t, err)
	assert.Equal(t,
		"- replaced\n- radius: 1\n- - replaced\n- - side: 3\n", string(out))

	// Marshalers for pointers and types can be combined.
	out, err = yaml.Dump([]*circle{a, b},
		yaml.WithCustomPointerMarshaler(a, replace),
		yaml.WithCustomPointerMarshaler(b, same),
		withMarshaler(reflect.TypeOf(circle{}),
			func(any) (any, error) { return "type", nil }))
	assert.NoError(t, err)
	assert.Equal(t, "- replaced\n- type\n", string(out))
}

func TestCustomPointer_InvalidRegistration(t *testing.T) {
	marshaler := func(v any) (any, error) { return v, nil }
	unmarshaler := func(any, *yaml.Node) error { return nil }
	for _, tc := range []struct {
		name string
		opt  yaml.Option
		want string
	}{
		{"marshal value", yaml.WithCustomPointerMarshaler(circle{}, marshaler), "non-nil pointer"},
		{"unmarshal nil", yaml.WithCustomPointerUnmarshaler(nil, unmarshaler), "non-nil pointer"},
		{"exclude nil pointer", yaml.WithConstructorExclusions((*circle)(nil)), "non-nil pointer"},
		{"exclude slice", yaml.WithConstructorExclusions([]int{}), "non-nil pointer"},
		{"pointer to pointer", yaml.WithCustomPointerUnmarshaler(new(*circle), unmarshaler), "not supported"},
		{"exclude node", yaml.WithConstructorExclusions(new(yaml.Node)), "not supported"},
		{"nil marshaler", yaml.WithCustomPointerMarshaler(&circle{}, nil), "must not be nil"},
		{"nil unmarshaler", yaml.WithCustomPointerUnmarshaler(&circle{}, nil), "must not be nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := yaml.NewLoader(strings.NewReader(""), tc.opt)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got error %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestConstructorExclusions_InlineStruct(t *testing.T) {
	type outer struct {
		Inner square2 `yaml:",inline"`
		Z     string
	}
	var got outer
	assert.NoError(t, yaml.Load([]byte("{side: 2, z: b}"), &got,
		yaml.WithConstructorExclusions(&got.Inner)))
	assert.DeepEqual(t, outer{square2{2}, "b"}, got)
}

// square2 has a method which does not set its exported field.
type square2 struct{ Side int }

func (*square2) UnmarshalYAML(*yaml.Node) error { return nil }

func TestCustomPointer_EndlessRecursion(t *testing.T) {
	p := &circle{}
	_, err := yaml.Dump(p, yaml.WithCustomPointerMarshaler(p,
		func(v any) (any, error) { return []any{v}, nil }))
	assert.ErrorMatches(t, "nested too deeply", err)
}
