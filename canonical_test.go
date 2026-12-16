package main

import "testing"

func TestCanonicalizeSortsObjectKeys(t *testing.T) {
	input := []byte(`{"z":1,"a":{"y":2,"b":3},"m":[{"q":4,"p":5}]}`)
	got, err := Canonicalize(input)
	if err != nil {
		t.Fatalf(`Canonicalize returned error: %v`, err)
	}
	want := `{"a":{"b":3,"y":2},"m":[{"p":5,"q":4}],"z":1}`
	if string(got) != want {
		t.Fatalf(`got %s want %s`, got, want)
	}
}

func TestCanonicalizeNormalizesNumbers(t *testing.T) {
	input := []byte(`{"n":1.2300e2,"small":2.5e-3,"big":12345678901234567890}`)
	got, err := Canonicalize(input)
	if err != nil {
		t.Fatalf(`Canonicalize returned error: %v`, err)
	}
	want := `{"big":12345678901234567890,"n":123,"small":0.0025}`
	if string(got) != want {
		t.Fatalf(`got %s want %s`, got, want)
	}
}

func TestCanonicalizeKeepsArrayOrder(t *testing.T) {
	got, err := Canonicalize([]byte(`{"items":[3,1,2]}`))
	if err != nil {
		t.Fatalf(`Canonicalize returned error: %v`, err)
	}
	want := `{"items":[3,1,2]}`
	if string(got) != want {
		t.Fatalf(`got %s want %s`, got, want)
	}
}

func TestNormalizeNumber(t *testing.T) {
	names := []string{`integer`, `negative zero`, `trailing fraction`, `positive exponent`, `negative exponent`, `leading fraction`, `large integer`}
	inputs := []string{`42`, `-0.0`, `1.2300`, `1.2e3`, `2.5e-2`, `0.00100`, `12345678901234567890`}
	wants := []string{`42`, `0`, `1.23`, `1200`, `0.025`, `0.001`, `12345678901234567890`}
	for index := range names {
		t.Run(names[index], func(t *testing.T) {
			got, err := normalizeNumber(inputs[index])
			if err != nil {
				t.Fatalf(`normalizeNumber returned error: %v`, err)
			}
			if string(got) != wants[index] {
				t.Fatalf(`got %s want %s`, got, wants[index])
			}
		})
	}
}

func TestCanonicalizeRejectsTrailingData(t *testing.T) {
	if _, err := Canonicalize([]byte(`{"a":1} {"b":2}`)); err == nil {
		t.Fatal(`expected trailing data error`)
	}
}

func TestNormalizeNumberExpansionLimit(t *testing.T) {
	if _, err := normalizeNumber(`1e10001`); err == nil {
		t.Fatal(`expected expansion limit error`)
	}
}
