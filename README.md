# Zeruk

**Strict by design. Simple by nature.**

English | [Русский](README.ru.md)

Zeruk is an experimental, statically and strictly typed programming language designed for backend development. Its goal is to combine readable syntax, compile-time safety, and convenient development of server-side applications.

The compiler is planned to be written in Go.

> **Project status:** Early development and language design. The features and syntax described below are planned and are not yet guaranteed to be implemented or stable.

## Design principles

- Readable, explicit syntax with minimal unnecessary complexity.
- Strict static typing and compile-time type checking.
- Automatic type inference without sacrificing type safety.
- Mutable variables by default, with explicit immutable declarations using `const`.
- Explicit error handling and absence of implicit null values.
- Composition over classical inheritance.
- Automatic memory management through garbage collection.
- Compilation into standalone native executables.

## Syntax preview

The following examples illustrate the proposed syntax and are not currently guaranteed to run.

### Hello, world!

```text
fn main(): void {
    print("Hello, Zeruk!");
}
```

### Variables and types

```text
int age = 18;
string name = "Zeruka";
var language = "Zeruk";

int counter = 0;
var score = 10;

counter = counter + 1;
score = 20;

const int MAX_USERS = 100;
const PI = 3.14159;

// MAX_USERS = 200; // Compile-time error
// score = "20";  // Compile-time error
```

Types appear before variable names. The `var` keyword enables type inference. Variables are mutable by default, while `const` prevents reassignment. A constant can have an explicit type or an inferred type. The type of a variable remains fixed after declaration.

### Functions

```text
fn sum(int a, int b): int {
    return a + b;
}
```

Functions use the `fn` keyword, with the return type specified after a colon. Blocks use curly braces, and statements such as declarations, assignments, and returns require semicolons.

## Planned features

| Feature | Design |
| --- | --- |
| Type system | Strict static typing with type inference |
| Mutability | Mutable by default; `const` prevents reassignment |
| Data modeling | Structs, methods, interfaces, and composition |
| Error handling | `Result<T, E>` with `Ok` and `Err` |
| Optional values | `Option<T>` with `Some` and `None`, instead of `null` |
| Memory management | Garbage collection |
| Execution | Native compilation |
| Source files | `.zk` (provisional) |
| Backend libraries | HTTP, JSON, database access, and API development |

## Compiler architecture

The initial approach is to translate Zeruk into Go and use the Go compiler and runtime to produce native executables.

```mermaid
flowchart TD
    A[Zeruk source code] --> B[Lexer]
    B --> C[Parser]
    C --> D[Abstract Syntax Tree]
    D --> E[Type Checker]
    E --> F[Go Code Generator]
    F --> G[Go Compiler]
    G --> H[Native executable]
```

An experimental interpreter is also planned to help validate language semantics during development.

## Roadmap

- [ ] Define the initial grammar and language specification.
- [ ] Implement the lexer and token model.
- [ ] Implement the parser and abstract syntax tree.
- [ ] Implement static type checking and `const` reassignment checks.
- [ ] Build an experimental interpreter.
- [ ] Implement Go code generation and native compilation.
- [ ] Add structs, methods, interfaces, and modules.
- [ ] Implement generic `Result` and `Option` types.
- [ ] Develop standard libraries for backend applications.
- [ ] Add CLI tooling, documentation, examples, and editor support.

Automated tests and diagnostics are intended to be developed alongside each stage.

## Getting started

Zeruk is not ready for general use yet. Installation instructions and supported CLI commands will be documented once a working prototype is available.

## About the project

Zeruk is an independent learning and engineering project created by Zeruka to explore programming language design, compiler construction, and backend development in Go.

The long-term goal is to evolve the language into a practical tool for building reliable backend applications.
