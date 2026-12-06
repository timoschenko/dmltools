// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
)

type strictIncludeList []string

func (s *strictIncludeList) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return errors.New("include entry must be an array of strings, not null")
	}

	var elems []json.RawMessage
	if err := json.Unmarshal(trimmed, &elems); err != nil {
		return fmt.Errorf("include entry must be an array of strings: %w", err)
	}

	out := make([]string, len(elems))
	for i, rawElem := range elems {
		elemTrim := bytes.TrimSpace(rawElem)
		if len(elemTrim) == 0 || elemTrim[0] != '"' {
			return fmt.Errorf("include path at index %d must be a string", i)
		}
		if err := json.Unmarshal(elemTrim, &out[i]); err != nil {
			return fmt.Errorf("include path at index %d: %w", i, err)
		}
	}
	*s = out
	return nil
}

type strictDefineEntries map[string]DefineValue

func (m *strictDefineEntries) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return errors.New("define entry must be an object, not null")
	}
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("define entry must be a JSON object")
	}

	var rawMap map[string]DefineValue
	if err := json.Unmarshal(trimmed, &rawMap); err != nil {
		return err
	}
	*m = rawMap
	return nil
}

type strictBool struct {
	set bool
	val bool
}

func (b *strictBool) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("true")) {
		b.set = true
		b.val = true
		return nil
	}
	if bytes.Equal(trimmed, []byte("false")) {
		b.set = true
		b.val = false
		return nil
	}
	return errors.New("expected a boolean")
}

type strictInt struct {
	set bool
	val int
}

func (n *strictInt) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] == '"' ||
		bytes.Equal(trimmed, []byte("null")) ||
		bytes.Equal(trimmed, []byte("true")) ||
		bytes.Equal(trimmed, []byte("false")) {
		return errors.New("expected an integer")
	}
	if bytes.ContainsAny(trimmed, ".eE") {
		return errors.New("expected an integer, not a floating-point number")
	}
	parsed, err := strconv.Atoi(string(trimmed))
	if err != nil {
		return fmt.Errorf("expected an integer: %w", err)
	}
	n.set = true
	n.val = parsed
	return nil
}

type strictFormatPayload struct {
	Enable     strictBool `json:"enable"`
	LineLength strictInt  `json:"lineLength"`
	Fast       strictBool `json:"fast"`
}

type strictFormatConfig struct {
	raw *RawFormatConfig
}

func (f *strictFormatConfig) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		f.raw = nil
		return nil
	}
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("format configuration must be a JSON object")
	}

	var payload strictFormatPayload
	if err := decodeStrictJSON(trimmed, &payload); err != nil {
		return fmt.Errorf("format: %w", err)
	}

	raw := &RawFormatConfig{}
	if payload.Enable.set {
		v := payload.Enable.val
		raw.Enable = &v
	}
	if payload.LineLength.set {
		v := payload.LineLength.val
		raw.LineLength = &v
	}
	if payload.Fast.set {
		v := payload.Fast.val
		raw.Fast = &v
	}
	f.raw = raw
	return nil
}

type jsonSectionPayload struct {
	Include map[string]strictIncludeList   `json:"include"`
	Define  map[string]strictDefineEntries `json:"define"`
	Format  strictFormatConfig             `json:"format"`
}

// ParseSection parses an unwrapped "dmlsp" configuration object
// (e.g. {"include": {...}, "define": {...}} or null).
func ParseSection(raw []byte) (*Config, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return EmptyConfig(), nil
	}
	if trimmed[0] != '{' {
		return nil, errors.New("dmlsp configuration must be a JSON object")
	}

	var payload jsonSectionPayload
	if err := decodeStrictJSON(trimmed, &payload); err != nil {
		return nil, err
	}

	rawCfg := RawConfig{
		Format: payload.Format.raw,
	}
	if payload.Include != nil {
		rawCfg.Include = make(map[string][]string, len(payload.Include))
		for k, v := range payload.Include {
			rawCfg.Include[k] = []string(v)
		}
	}
	if payload.Define != nil {
		rawCfg.Define = make(
			map[string]map[string]DefineValue,
			len(payload.Define),
		)
		for k, v := range payload.Define {
			rawCfg.Define[k] = map[string]DefineValue(v)
		}
	}
	return NewConfig(rawCfg)
}

// ParseSettings parses a wrapped LSP settings object looking for the "dmlsp"
// section key. If raw is empty/null or does not contain a "dmlsp" key,
// present is false and err is nil.
func ParseSettings(raw []byte) (cfg *Config, present bool, err error) {
	cfg, present, _, err = parseSettings(raw)
	return cfg, present, err
}

func parseSettings(
	raw []byte,
) (cfg *Config, present bool, isEmptyObj bool, err error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, false, false, nil
	}
	if trimmed[0] != '{' {
		return nil, false, false, errors.New(
			"settings payload must be a JSON object",
		)
	}

	var top map[string]json.RawMessage
	if err := decodeStrictJSON(trimmed, &top); err != nil {
		return nil, false, false, err
	}
	if len(top) == 0 {
		return nil, false, true, nil
	}

	sectionRaw, ok := top["dmlsp"]
	if !ok {
		return nil, false, false, nil
	}

	cfg, err = ParseSection(sectionRaw)
	if err != nil {
		return nil, true, false, err
	}
	return cfg, true, false, nil
}

func decodeStrictJSON(data []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return checkNoTrailingTokens(dec)
}

func checkNoTrailingTokens(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON data")
		}
		return err
	}
	return nil
}
