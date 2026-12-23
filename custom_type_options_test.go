// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"reflect"
	"testing"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/internal/testutil/assert"
)

func TestCustomTypeOptions(t *testing.T) {
	circleType := reflect.TypeOf(circle{})
	opts := yaml.Options(
		yaml.WithCustomTypeUnmarshaler(circleType, func(out any, _ *yaml.Node) error {
			out.(*circle).Label = "loaded"
			return &yaml.SubstituteError{Once: true}
		}),
		yaml.WithCustomTypeMarshaler(circleType, func(v any) (any, error) {
			return v.(circle).Label, nil
		}),
	)
	var got []circle
	assert.NoError(t, yaml.Load([]byte("[{radius: 2}]"), &got, opts))
	assert.DeepEqual(t, []circle{{2, "loaded"}}, got)
	out, err := yaml.Dump(got, opts)
	assert.NoError(t, err)
	assert.Equal(t, "- loaded\n", string(out))

	_, err = yaml.Dump(got, yaml.WithCustomTypeMarshaler(circleType, nil))
	assert.ErrorMatches(t, "no function for", err)
}
