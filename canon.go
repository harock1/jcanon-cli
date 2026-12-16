package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func Canonicalize(data []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf(`decode: %w`, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf(`decode: trailing JSON value`)
		}
		return nil, fmt.Errorf(`decode trailing data: %w`, err)
	}
	normalized, err := normalizeValue(value)
	if err != nil {
		return nil, err
	}
	return json.Marshal(normalized)
}

func normalizeValue(value any) (any, error) {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			normalized, err := normalizeValue(item)
			if err != nil {
				return nil, err
			}
			out[key] = normalized
		}
		return out, nil
	case []any:
		out := make([]any, len(typed))
		for index, item := range typed {
			normalized, err := normalizeValue(item)
			if err != nil {
				return nil, err
			}
			out[index] = normalized
		}
		return out, nil
	case json.Number:
		return normalizeNumber(string(typed))
	default:
		return value, nil
	}
}

const maxExpansion = 10000

func normalizeNumber(raw string) (json.Number, error) {
	if raw == "" {
		return "", fmt.Errorf(`empty number`)
	}
	negative := false
	if raw[0] == '-' {
		negative = true
		raw = raw[1:]
	}
	if raw == "" {
		return "", fmt.Errorf(`empty number`)
	}
	mantissa := raw
	exponent := 0
	if index := strings.IndexAny(raw, `eE`); index >= 0 {
		mantissa = raw[:index]
		parsed, err := strconv.Atoi(raw[index+1:])
		if err != nil {
			return "", fmt.Errorf(`invalid number %q: %w`, raw, err)
		}
		exponent = parsed
	}
	integerPart := mantissa
	fractionPart := ""
	if index := strings.IndexByte(mantissa, '.'); index >= 0 {
		integerPart = mantissa[:index]
		fractionPart = mantissa[index+1:]
	}
	if !allDigits(integerPart) || (strings.Contains(mantissa, ".") && !allDigits(fractionPart)) {
		return "", fmt.Errorf(`invalid number %q`, raw)
	}
	digits := integerPart + fractionPart
	exponent -= len(fractionPart)
	digits = strings.TrimLeft(digits, `0`)
	if digits == "" {
		return json.Number(`0`), nil
	}
	trimmed := strings.TrimRight(digits, `0`)
	exponent += len(digits) - len(trimmed)
	digits = trimmed
	if exponent > maxExpansion || exponent < -maxExpansion {
		return "", fmt.Errorf(`number %q expands beyond limit`, raw)
	}
	var builder strings.Builder
	if negative {
		builder.WriteByte('-')
	}
	if exponent >= 0 {
		builder.WriteString(digits)
		builder.WriteString(strings.Repeat(`0`, exponent))
	} else {
		point := len(digits) + exponent
		if point > 0 {
			builder.WriteString(digits[:point])
			builder.WriteByte('.')
			builder.WriteString(digits[point:])
		} else {
			builder.WriteString(`0.`)
			builder.WriteString(strings.Repeat(`0`, -point))
			builder.WriteString(digits)
		}
	}
	return json.Number(builder.String()), nil
}

func allDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}
