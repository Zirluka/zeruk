# Zeruk — Language Specification

[English](specification.md) | [Русский](specification.ru.md)

> Status: design draft. This records agreed design directions, not implemented compiler behavior. All examples are illustrative; some snippets assume an enclosing function or library context. Open questions must not be treated as settled rules.

## 1. Overview

Zeruk is a planned compiled backend language implemented in Go. It uses strict static typing, local type inference, garbage collection, composition instead of classical inheritance, and no null. Source files use `.zk`. The initial compiler will translate Zeruk into Go and invoke the Go compiler to produce an executable; the educational interpreter is an intermediate milestone, not the final execution model. The Go runtime supplies garbage collection initially. A custom backend/runtime is a possible future direction, not a requirement.

```text
fn main(): void {
    print("Hello, World!");
}
```

## 2. Types and values

### 2.1 Primitive types

| Type | Meaning |
|---|---|
| `int`, `int64` | Signed 64-bit integer; aliases |
| `float`, `float64` | 64-bit floating-point; aliases |
| `int8`, `int16`, `int32` | Signed integers of specified width |
| `uint8`, `uint16`, `uint32`, `uint64` | Unsigned integers of specified width |
| `byte` | Alias of `uint8` |
| `float32` | 32-bit floating-point |
| `bool` | `true` or `false` |
| `char` | 32-bit Unicode scalar value |
| `string` | Immutable UTF-8 string |
| `void` | No function return value |

Widths are independent of target architecture. `var` infers the type once; integer and floating literals default to `int` and `float`. Numeric literals can adopt a contextual type if representable. No implicit conversions between numeric types; explicit conversions use `float(x)` or similar. Integer overflow detected at compile time is an error; otherwise ordinary arithmetic panics. Future explicit checked, wrapping and saturating arithmetic (provisional names `checkedAdd`, `wrappingAdd`, `saturatingAdd`) permits intentional alternatives. Float special values, division by zero, conversion overflow and rounding remain to be specified.

### 2.2 Declarations and immutability

Every variable and constant requires an initializer. Variables are mutable unless declared `const`. Both explicit and inferred constants are supported. `const` means deep immutability, including nested values and mutation through aliases; implementation strategy remains open. Types never change on assignment. Strings cannot be modified in place; a variable can receive another string. Character literals use single quotes and contain one Unicode scalar; strings use double quotes. A future `StringBuilder` is planned.

### 2.3 Collections and assignment

- `Array<T, N>`: fixed-size array; `List<T>`: dynamic list; `Map<K, V>`: key-value dictionary. Generic syntax is shared with `Option<T>` and `Result<T, E>`.
- Arrays and lists use zero-based indexing. Negative indices are invalid. Out-of-bounds indexing panics; statically detectable errors are rejected. `get(index)` returns `Option<T>`.
- Primitives, strings, fixed arrays and structs have value semantics; struct and array copies are shallow with respect to reference-valued members. Lists and maps share the underlying collection on assignment. `clone()` provides independent collection storage; nested-copy behavior is TBD.
- Map lookup, key constraints, iteration order, string indexing, literal inference and the mechanism for enforcing deep const across aliases remain open.

```text
int age = 18;
var price = 3.14;
const int LIMIT = 100;
const PI = 3.14159;
char letter = 'Я';
float total = float(age) + price;
Array<int, 3> array = [1, 2, 3];
List<int> items = [1, 2, 3];
Map<string, int> ages = {"Roman": 18};
Option<int> item = items.get(5);
```

## 3. Control flow

Braces are mandatory for blocks and semicolons terminate ordinary statements. `if`, `else if`, `else` require a boolean condition; parentheses are optional. `for` iterates collections and ranges, `while` uses a boolean condition (optional parentheses), and `loop` is unconditional. `break` and `continue` control iteration. `a..b` excludes the upper bound; `a..=b` includes it. Step and descending ranges are TBD.

`match` replaces `switch`, supports patterns, executes the first matching arm without fallthrough, and must be exhaustive. `_` is the catch-all pattern. Expression arms must have the same result type (subject to contextual literal typing). Both ternary `condition ? a : b` and `if` expressions are supported. Block expressions use `yield value;`, not an implicit final expression; every normally completing path must yield a value of the required type. `return` exits a function. Exact match-arm grammar and semicolon placement for compound statements need formal grammar.

```text
if (age >= 18) {
    print("Adult");
}
for i in 0..=5 {
    print(i);
}
string label = age >= 18 ? "Adult" : "Child";
int value = if active {
    yield 10;
} else {
    yield 0;
};
string message = match status {
    200 => "OK",
    _ => "Unknown"
};
```

## 4. Functions and generics

Functions use `fn name(Type parameter): ReturnType` and `return`. Overloading is based on parameter count and types, never return type alone; ambiguous calls are errors. Default and named arguments are supported: required parameters precede optional ones, positional arguments precede named ones, names may be reordered and duplicate binding is invalid. Precise overload ranking, default evaluation and contextual literal resolution are TBD.

`ref` must appear on both parameter and call argument for explicit reference passing; the argument must be a mutable storage location of exactly the required type, not a constant or temporary. Ordinary parameters follow value/reference semantics in section 2.

Named functions, anonymous functions and short lambdas are supported. Lambda result types are inferred. Function types use `fn(Type): ReturnType`; parameter names are not part of the type. Closures capture by value by default (including shared collection references), with explicit `[ref name]` capture by reference. Lifetime, mutation and reference escape rules remain open.

Variadic functions use `Type ...name` as the final parameter; `...items` expands a collection in a call. User generics support inference and interface constraints via `<T: Interface>`. Generic structs/enums are planned as required by collections and algebraic types. Generic implementation strategy, constraint model and const generic parameters such as array lengths remain open.

```text
fn sum(int a, int b): int { return a + b; }
fn sum(float a, float b): float { return a + b; }
fn connect(string host = "localhost", int port = 8080): void {}
fn increment(ref int x): void { x = x + 1; }
fn identity<T>(T value): T { return value; }
fn max<T: Comparable>(T a, T b): T {
    return a.compareTo(b) > 0 ? a : b;
}
fn sumAll(int ...numbers): int {
    int total = 0;
    for number in numbers { total = total + number; }
    return total;
}
// Example statements inside a function:
connect(port: 3000);
int number = 10;
increment(ref number);
fn(int): int double = (int x) => x * 2;
var anonymous = fn(int x): int { return x * 2; };
var capture = [ref number](int x) => x * number;
List<int> items = [1, 2, 3];
print(sumAll(...items));
```

## 5. User-defined types

Structures combine typed fields. Named field literals `Type { field: value }` and positional initialization `Type(...)` are supported; no `new`. Every required field must be initialized. Methods live in `impl Type` blocks; `self` is the receiver. Ordinary methods are read-only, including nested state; mutation requires `ref self` and a mutable receiver. Deep read-only enforcement and alias escape are open.

Declarations are private to their module by default; `pub` exposes types, fields, functions, methods and interfaces. No classical inheritance or `protected`. Interfaces require explicit `impl Interface for Type` declarations; the compiler verifies signatures and required methods. Interfaces may supply default implementations which can be overridden. Composition supports named nested fields and `embed Type;` to promote accessible members. Ambiguous promotion is an error. Constructor access, interface dispatch and visibility of interface methods need precise rules.

Enums may contain payloads (algebraic data types), with exhaustive pattern matching. Unit variants are also supported. Generic enums underpin `Option` and `Result`.

```text
pub struct User {
    pub int id;
    string name;
}
impl User {
    pub fn greet(): string { return "Hello, " + self.name; }
    pub fn setName(ref self, string name): void { self.name = name; }
}
interface Logger {
    fn log(string message): void;
    fn info(string message): void { self.log("[INFO] " + message); }
}
struct ConsoleLogger {}
impl Logger for ConsoleLogger {
    fn log(string message): void { print(message); }
}
struct Timestamps { pub string createdAt; pub string updatedAt; }
struct Record { embed Timestamps; }
enum Payment { Cash, Card(string number), Crypto(string wallet) }
// Within the defining module:
User first = User { id: 1, name: "Roman" };
User second = User(2, "Alex");
```

## 6. Errors and absence

Expected failures use `Result<T, E>` with `Ok(value)` and `Err(error)`. Developers must explicitly handle or propagate errors; the exact discard policy is TBD. Postfix `?` unwraps success or returns the error from the enclosing function; implicit error conversions are forbidden. `match` supports explicit handling.

`Option<T>` with `Some(value)` and `None` replaces null. Support `match`, `isSome()`, `isNone()`, `unwrapOr()`, lazy fallback `??` and safe member/method access `?.`. Flattening nested options and propagation of `Option` via postfix `?` are undecided. Constructor qualification and inference for `None`, `Ok`, `Err` remain to be formalized.

`panic()` is reserved for unexpected failures; `recover()` can intercept panic at controlled execution boundaries. Unrecovered panic terminates the program under the current design; task-specific behavior and recovery syntax remain open. `defer` registers a function-exit action, evaluates arguments immediately, and executes actions in reverse registration order on return, `?` propagation or stack unwinding. Resource-close failures and interaction with recover need specification.

```text
enum Option<T> { Some(T value), None }
enum Result<T, E> { Ok(T value), Err(E error) }
fn readFile(): Result<string, IOError> {
    var file = File.open("data.txt")?;
    defer file.close();
    return file.read();
}
Option<string> name = Some("Roman");
string username = name ?? "Guest";
Option<string> email = user?.email;
```

## 7. Concurrency

Concurrency uses lightweight tasks (`spawn`) backed initially by Go goroutines, not mandatory async/await. Execution order is unspecified. `Task<T>` handles individual tasks and `join()` obtains their result; `WaitGroup` coordinates groups (`add`, `done`, `wait`). Task panic/result propagation and lifecycle at program exit remain open.

`Channel<T>` supports buffered and unbuffered operation with `send`, `receive`, `trySend`, `tryReceive`, `close`. `receive` returns `Option<T>`, with `None` after closure and draining. Exact nonblocking return types, close/send errors and ownership rules are TBD. `Mutex<T>` provides callback-based `withLock` access, releases automatically even during panic unwinding, and forbids protected references escaping the callback.

The compiler must reject unsynchronized sharing of mutable state. Independent copies, deeply immutable values, channels, mutex-protected containers and atomic types are intended safe categories; transitive contents must also satisfy the safety model. This guarantee is a design goal, not a property of Go's runtime alone. Alias tracking, escape analysis and FFI interactions require dedicated design.

Cancellation is cooperative via `Context` and `Task.cancel()`; tasks observe cancellation and clean up rather than being forcibly killed. Timeouts and task/context propagation need precise semantics. `select` waits for one ready operation among channels, tasks and timers. Tie-breaking, fairness, cancellation behavior and time units remain open. API and syntax below are illustrative.

```text
fn calculate(int x): int { return x * 2; }
var task = spawn calculate(10);
int result = task.join();
Channel<int> channel = Channel<int>();
Mutex<int> counter = Mutex(0);
counter.withLock((ref int value) => { value = value + 1; });
Context ctx = Context.withTimeout(5000);
select {
    case message = channel.receive() => { print(message); },
    case value = task.join() => { print(value); },
    timeout 5000 => { print("Timeout"); }
}
```

## 8. Modules and projects

Each directory is a module; all `.zk` files in it share the module. No explicit namespace declaration. Full and selective imports support aliases (`as`); wildcard imports, unresolved name conflicts and cyclic module dependencies are forbidden. Only public declarations are importable. Import resolution and initialization order remain open.

Global constants and protected global state are allowed; ordinary mutable globals are forbidden. Protected global bindings cannot be reassigned, but synchronized contents may change. Executables require exactly one `fn main(): void` in the entry module; libraries do not. Ordinary executable statements outside functions are forbidden.

Project manifest: `zeruk.toml` (TOML). Lockfile: `zeruk.lock` for reproducible dependency resolution. Package management will support local paths, Git repositories and a future registry, in that order. Manifest schema, version resolution, integrity checks and registry protocol are TBD.

```text
import "std/http";
import "std/json"::{encode, decode};
import "app/services/users" as userService;
import "std/json"::{encode as toJson};
const int PORT = 8080;
Mutex<int> requestCount = Mutex(0);
fn main(): void { print(PORT); }
```

```toml
[package]
name = "my-backend"
version = "0.1.0"
author = "Zeruka"

[dependencies]
# Illustrative / Пример
router = "1.2.0"
database = { git = "https://github.com/author/database" }
utils = { path = "../utils" }

[build]
entry = "src/main.zk"
```

## 9. Standard library and interoperability

Planned standard modules: `std/http`, `std/json`, `std/io`, `std/fs`, `std/net`, `std/time`, `std/crypto`, `std/log`, `std/sync`, `std/testing`, `std/env`, `std/math`. Planned separately installed official packages: `zeruk/web`, `zeruk/orm`, `zeruk/validation`, `zeruk/auth`, `zeruk/redis`, `zeruk/postgres`. Names and APIs are provisional; no framework is mandatory.

Interoperability with Go libraries comes first, then C FFI. Foreign code crosses an explicit trust boundary because Zeruk cannot verify its safety guarantees. Type mapping, error handling, memory ownership, callbacks, ABI and cross-compilation restrictions need design. Standalone binary distribution may depend on external libraries when C FFI is used.

```text
import go "net/http" as http;
extern "C" {
    fn abs(int32 value): int32;
}
```

## 10. Developer tooling

Testing uses `@test` functions and `zeruk test`; future attributes include `@benchmark`, `@deprecated`, `@inline`, `@ignore`. An official nonconfigurable formatter (`zeruk fmt`) is planned: four spaces, opening brace on the same line, spaces around binary operators and after commas/colons where appropriate. Ordinary comments use `//` and `/* ... */`; documentation uses `///` with Markdown and `zeruk doc` (planned HTML output).

Diagnostics include source spans, error codes, explanatory messages and suggestions where appropriate; JSON output supports editors (`zeruk check --format json`). Exact diagnostic schema is TBD. Editor support starts with VS Code highlighting, then LSP (completion, diagnostics, navigation, rename, hover/type hints), DAP debugger, profiler and test integration.

Planned CLI: `init`, `new`, `run`, `build`, `check`, `test`, `bench`, `fmt`, `doc`, `add`, `remove`, `update`, `clean`, `version`, `help`. `run` compiles and executes in the target design; the educational interpreter may use it provisionally before code generation. CLI flags and exit codes remain to be specified.

```text
/// Returns the sum of two integers.
fn sum(int a, int b): int { return a + b; }
@test
fn testSum(): void { assertEqual(sum(2, 3), 5); }
```

## 11. First release scope and implementation plan

The first release need not implement the entire specification. Proposed minimal vertical slice: UTF-8 source, tokens with locations, AST and parser, basic int/float/string/bool/void, initialized declarations, var and scalar const, checked integer arithmetic, explicit conversions, simple if, named functions without overloading, main and print. First validate semantics with an interpreter, then generate Go code and build an executable. Include negative tests. Advanced types and constructs follow incrementally.

| Version | Provisional goal |
|---|---|
| 0.1 | Core and compilation |
| 0.2 | Loops, ranges, match, yield, advanced functions |
| 0.3 | Collections, structs, methods, interfaces, enums |
| 0.4 | Generics, Result, Option, defer, panic/recover |
| 0.5 | Modules, configuration, dependencies |
| 0.6 | Safe concurrency |
| 0.7 | Backend libraries and Go FFI |
| 0.8 | Tooling |
| 0.9 | Stabilization |
| 1.0 | Stable release |

This plan is provisional: dependencies may require reordering, e.g. basic generics are needed for collections and enums. Before implementation, separately define EBNF, operator precedence, naming and scope rules, exact literal semantics and diagnostics. Do not start late features before the core slice works.
