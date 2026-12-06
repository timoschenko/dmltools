// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"testing"

	"github.com/timoschenko/dmltools/pkg/lsp"
)

func TestConfig_StrictValidationErrors(t *testing.T) {
	invalidSettings := []struct {
		name string
		raw  string
	}{
		{
			name: "unknown key typo",
			raw:  `{"dmlsp":{"incude":{"*":["/tmp"]}}}`,
		},
		{
			name: "non-object dmlsp section",
			raw:  `{"dmlsp":["/tmp"]}`,
		},
		{
			name: "empty pattern",
			raw:  `{"dmlsp":{"include":{"":["/tmp"]}}}`,
		},
		{
			name: "trailing slash pattern",
			raw:  `{"dmlsp":{"include":{"common/":["/tmp"]}}}`,
		},
		{
			name: "unclosed char class",
			raw:  `{"dmlsp":{"include":{"common/[ab":["/tmp"]}}}`,
		},
		{
			name: "empty char class",
			raw:  `{"dmlsp":{"include":{"common/[]":["/tmp"]}}}`,
		},
		{
			name: "slash in char class",
			raw:  `{"dmlsp":{"include":{"common/[a/b]":["/tmp"]}}}`,
		},
		{
			name: "trailing backslash",
			raw:  `{"dmlsp":{"include":{"common\\":["/tmp"]}}}`,
		},
		{
			name: "empty include path",
			raw:  `{"dmlsp":{"include":{"*":[""]}}}`,
		},
		{
			name: "null inside include array",
			raw:  `{"dmlsp":{"include":{"*":[null]}}}`,
		},
		{
			name: "null include entry value",
			raw:  `{"dmlsp":{"include":{"*":null}}}`,
		},
		{
			name: "array define value",
			raw:  `{"dmlsp":{"define":{"*":{"x":[1,2]}}}}`,
		},
		{
			name: "object define value",
			raw:  `{"dmlsp":{"define":{"*":{"x":{"a":1}}}}}`,
		},
		{
			name: "invalid define identifier",
			raw:  `{"dmlsp":{"define":{"*":{"1bad":true}}}}`,
		},
		{
			name: "null define entry object",
			raw:  `{"dmlsp":{"define":{"*":null}}}`,
		},
		{
			name: "malformed json",
			raw:  `{"dmlsp":{"include":`,
		},
		{
			name: "non-object format",
			raw:  `{"dmlsp":{"format":true}}`,
		},
		{
			name: "unknown key in format",
			raw:  `{"dmlsp":{"format":{"unknown":true}}}`,
		},
		{
			name: "null format enable",
			raw:  `{"dmlsp":{"format":{"enable":null}}}`,
		},
		{
			name: "string format enable",
			raw:  `{"dmlsp":{"format":{"enable":"true"}}}`,
		},
		{
			name: "null format fast",
			raw:  `{"dmlsp":{"format":{"fast":null}}}`,
		},
		{
			name: "int format fast",
			raw:  `{"dmlsp":{"format":{"fast":1}}}`,
		},
		{
			name: "zero format lineLength",
			raw:  `{"dmlsp":{"format":{"lineLength":0}}}`,
		},
		{
			name: "negative format lineLength",
			raw:  `{"dmlsp":{"format":{"lineLength":-5}}}`,
		},
		{
			name: "float format lineLength",
			raw:  `{"dmlsp":{"format":{"lineLength":80.5}}}`,
		},
		{
			name: "string format lineLength",
			raw:  `{"dmlsp":{"format":{"lineLength":"80"}}}`,
		},
		{
			name: "null format lineLength",
			raw:  `{"dmlsp":{"format":{"lineLength":null}}}`,
		},
	}

	for _, tc := range invalidSettings {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := lsp.ParseSettings([]byte(tc.raw)); err == nil {
				t.Fatalf("expected error for %s (%s), got nil", tc.name, tc.raw)
			}
		})
	}

	// Missing "dmlsp" key is ignored without error.
	cfg, present, err := lsp.ParseSettings([]byte(`{"other":{"x":1}}`))
	if err != nil || present || cfg != nil {
		t.Fatalf(
			"expected (nil, false, nil) for unrelated settings, got (%v, %v, %v)",
			cfg,
			present,
			err,
		)
	}

	// "dmlsp": null clears/empties config cleanly.
	cfg, present, err = lsp.ParseSettings([]byte(`{"dmlsp":null}`))
	if err != nil || !present || cfg == nil {
		t.Fatalf(
			"expected (empty, true, nil) for dmlsp:null, got (%v, %v, %v)",
			cfg,
			present,
			err,
		)
	}
}
