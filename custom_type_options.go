// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"reflect"

	"go.yaml.in/yaml/v4/internal/libyaml"
)

// WithCustomTypeMarshaler registers a function which marshals values of typ.
// It is equivalent to passing a [CustomTypePlugin] to [WithPlugin].
func WithCustomTypeMarshaler(typ reflect.Type, marshaler CustomMarshaler) Option {
	return withCustomType(CustomType{Type: typ, Marshal: marshaler})
}

// WithCustomTypeUnmarshaler registers a function which unmarshals values of
// typ.
// It is equivalent to passing a [CustomTypePlugin] to [WithPlugin].
func WithCustomTypeUnmarshaler(typ reflect.Type, unmarshaler CustomUnmarshaler) Option {
	return withCustomType(CustomType{Type: typ, Unmarshal: unmarshaler})
}

func withCustomType(t CustomType) Option {
	set, err := libyaml.NewCustomTypeSet([]CustomType{t})
	return func(o *libyaml.Options) error {
		if err != nil {
			return err
		}
		o.AddCustomTypes(set)
		return nil
	}
}
