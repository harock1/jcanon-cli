# jcanon-cli

jcanon-cli is a small Go command line tool for making JSON files easier to compare. It rewrites an input document with object keys in sorted order and numbers in a simple decimal form.

## What it does

- Decodes one JSON value from a file or standard input.
- Sorts object keys recursively before writing the result.
- Keeps array order unchanged.
- Normalizes numbers such as `1.2300e2` to `123`.
- Rejects trailing content after the first JSON value.
- Writes compact JSON with one trailing newline.

## Usage

```sh
go run . input.json --out output.json
```

Use `-` as the input path to read from standard input:

```sh
printf '{"b":2,"a":1}' | go run . -
```

The output goes to standard output when `--out` is omitted.

## Edge cases

- `-0.0` becomes `0`.
- Very large exponents are rejected instead of expanded into huge strings.
- Duplicate object keys are handled by Go's JSON decoder; the last value wins.
- Arrays stay in their original order.

## Tests

```sh
go test ./...
```

The test suite uses table-driven cases for number normalization and key ordering.
