# eolissai.lang

EOL — short for **eolissai** — is a small programming language written in
Go, with a lexer, Pratt parser, AST, evaluator, and an interactive REPL.
Its keywords are in Xitsonga. The implementation is inspired by the Monkey
language from *Writing An Interpreter In Go*.

## Requirements

- Go 1.26.2 (see `go.mod`)

## Run the REPL

    go run ./src

    >>> 5 + 5 * 2
    15
    >>> loko (1 < 2) { 10 } kumbe { 20 }
    10
    >>> !ntiyiso
    false
    >>> thlelisa 10;
    10

## Keywords

| Keyword     | Meaning  | Status      |
|-------------|----------|-------------|
| `nyika`     | let      | parsed only |
| `nthirho`   | function | parsed only |
| `loko`      | if       | evaluated   |
| `kumbe`     | else     | evaluated   |
| `ntiyiso`   | true     | evaluated   |
| `mavunwa`   | false    | evaluated   |
| `thlelisa`  | return   | evaluated   |

Operators: `+ - * / < > == !=`, prefix `!` and `-`, and `( )` grouping.

## Tests

    go test ./...

## Project layout

    src/main.go       entry point / banner
    src/token/        token types and keywords
    src/lexer/        lexer
    src/ast/          AST nodes
    src/parser/       Pratt parser
    src/object/       runtime values (integer, boolean, null, error)
    src/evaluator/    tree-walking evaluator
    src/repl/         REPL loop

## Status / limitations

- `let` bindings and function literals/calls parse but are not evaluated
  yet (no environment), so they produce no REPL output.
- The REPL evaluates one line at a time.
- Types so far: integers, booleans, null, and errors — no strings,
  arrays, or built-ins yet.
