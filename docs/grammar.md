# Zeruk — формальная грамматика (EBNF)

> Статус: проект грамматики, не описание уже работающего компилятора. Версия 0.1.0 — целевой MVP. Расширения ниже не являются требованиями к MVP.

Источники: [спецификация](specification.ru.md), [English specification](specification.md), [дорожная карта](roadmap.md). При конфликте согласованных правил со вновь предложенными деталями необходимо согласовать изменение спецификации, а не молча менять язык.

## 1. Обозначения

В EBNF `=` задаёт правило, `|` обозначает альтернативу, `[ X ]` — необязательный элемент, `{ X }` — повторение ноль или более раз, `( X )` — группировку. Терминалы заключены в кавычки. `EOF` — конец ввода. Пробелы и комментарии между токенами игнорируются. Лексер не должен разбивать содержимое строк на обычные токены.

## 2. Лексика MVP

Предлагаемый начальный профиль: ASCII-идентификаторы, UTF-8 исходник и строки, десятичные числа. Расширение идентификаторов до Unicode, экспоненты, числовые разделители и дополнительные escape-последовательности требуют согласования.

```ebnf
letter       = "A"…"Z" | "a"…"z" | "_" ;
digit        = "0"…"9" ;
identifier   = letter, { letter | digit } ;
integer      = digit, { digit } ;
float        = digit, { digit }, ".", digit, { digit } ;
boolean      = "true" | "false" ;
string       = '"', { string_char | escape }, '"' ;
escape       = "\\", ( '"' | "\\" | "n" | "r" | "t" ) ;
whitespace   = " " | TAB | CR | LF ;
line_comment = "//", { non_newline }, ( newline | EOF ) ;
block_comment = "/*", { non_closing_comment_char }, "*/" ;
```

`string_char` — допустимый Unicode-символ, кроме двойной кавычки, обратной косой черты, CR и LF. `non_closing_comment_char` не включает последовательность `*/`; комментарий заканчивается на первом таком разделителе. `newline` — LF или CRLF (предлагается принимать также CR). Вложенные комментарии в MVP не поддерживаются (предложение). `///` распознаётся как документационный комментарий; его обработка инструментами отложена.

Ключевые слова MVP: `fn`, `var`, `const`, `int`, `float`, `string`, `bool`, `void`, `if`, `else`, `return`, `true`, `false`. `main` и `print` — идентификаторы с особой семантикой, не ключевые слова. `int64`/`float64` являются предусмотренными спецификацией псевдонимами; их распознавание в MVP необходимо согласовать отдельно, поскольку roadmap ограничивает первый релиз `int` и `float`.

Операторы: `+ - * / % = == != < <= > >= && || !`. Разделители: `( ) { } , : ;`. Лексер выбирает самый длинный допустимый токен (`>=` раньше `>`). Знак числа — отдельный унарный оператор. Неизвестный символ, недопустимый UTF-8, незакрытая строка или комментарий приводят к диагностике с диапазоном исходника.

## 3. Синтаксис MVP

```ebnf
program       = { top_decl }, EOF ;
top_decl      = function_decl | const_decl ;
function_decl = "fn", identifier, "(", [ parameters ], ")", ":", return_type, block ;
parameters    = parameter, { ",", parameter } ;
parameter     = value_type, identifier ;
value_type    = "int" | "float" | "string" | "bool" ;
return_type   = value_type | "void" ;
block         = "{", { statement }, "}" ;
statement     = variable_decl | const_decl | assignment | if_stmt
              | return_stmt | call_stmt | block ;
variable_decl = ( value_type | "var" ), identifier, "=", expression, ";" ;
const_decl    = "const", [ value_type ], identifier, "=", expression, ";" ;
assignment    = identifier, "=", expression, ";" ;
if_stmt       = "if", expression, block, [ "else", ( if_stmt | block ) ] ;
return_stmt   = "return", [ expression ], ";" ;
call_stmt     = call, ";" ;
call          = identifier, "(", [ arguments ], ")" ;
arguments     = expression, { ",", expression } ;
expression    = logical_or ;
logical_or    = logical_and, { "||", logical_and } ;
logical_and   = equality, { "&&", equality } ;
equality      = comparison, { ( "==" | "!=" ), comparison } ;
comparison    = additive, { ( "<" | "<=" | ">" | ">=" ), additive } ;
additive      = product, { ( "+" | "-" ), product } ;
product       = unary, { ( "*" | "/" | "%" ), unary } ;
unary         = ( "!" | "-" ), unary | primary ;
primary       = literal | conversion | call | identifier | "(", expression, ")" ;
conversion    = value_type, "(", expression, ")" ;
literal       = integer | float | string | boolean ;
```

Круглые скобки в условии уже поддерживаются правилом `primary`: отдельная альтернативная грамматика `if` не нужна. Фигурные скобки обязательны. Точка с запятой завершает простые инструкции, а не объявления функций или блоки `if`. Самостоятельные блоки, отсутствие завершающей запятой и допустимость только вызовов в качестве expression statements — предлагаемые упрощения MVP.

## 4. Приоритеты операторов MVP

От высшего к низшему: вызов и группировка; унарные `! -` (справа налево); `* / %`; `+ -`; `< <= > >=`; `== !=`; `&&`; `||`. Бинарные операторы группируются слева направо. Присваивание — инструкция, не выражение. Предлагается короткое замыкание `&&` и `||`. Цепочки сравнений не получают специальной математической семантики: проверка типов отклоняет несовместимые операнды.

## 5. Семантические проверки (не EBNF)

- Ровно одна `fn main(): void` в исполняемом MVP; библиотеки позже могут не иметь main.
- Обязательная инициализация; тип определяется один раз; `const` нельзя изменять.
- Глобально разрешены только константы в MVP. Обычные инструкции вне функций запрещены.
- Условия имеют тип bool; числовые преобразования только явные. Синтаксически допустимая конверсия ещё не обязательно корректна по типам.
- `void` не является типом переменной. Функции с возвращаемым типом, отличным от void должны вернуть значение на каждом нормально завершающемся пути; в void допустим `return;`.
- Целочисленное переполнение: ошибка компиляции, если обнаружимо статически, иначе аварийная диагностика. Деление на ноль, правила округления и конверсий, области видимости и shadowing, глобальные инициализаторы и точный API print требуют согласования до реализации соответствующего этапа.
- Предлагается лексическая область видимости, запрет повторного объявления в одной области и разрешение shadowing во вложенной; это не утверждённые решения.

## 6. Примеры и тесты MVP

```text
const int LIMIT = 10;
fn sum(int a, int b): int {
    return a + b;
}
fn main(): void {
    var result = sum(2, 3);
    if (result < LIMIT) {
        print("OK");
    } else {
        print("FAIL");
    }
}
```

| Вход | Ожидание |
|---|---|
| `var x = 1 + 2 * 3;` | AST: сложение с вложенным умножением |
| `var x = (1 + 2) * 3;` | AST: умножение с вложенным сложением |
| `int x;` | Синтаксическая ошибка |
| `var x = 1` | Пропущена точка с запятой |
| `if true print("x");` | Отсутствует блок |
| `int x = "a";` | Парсинг успешен, ошибка типов |
| `const X = 1; X = 2;` | Внутри функции: ошибка изменения константы |
| `if 1 {}` | Парсинг успешен, ошибка типов |
| Незакрытая строка | Ошибка лексера |
| Пустой файл | Парсинг успешен, отсутствует точка входа исполняемой программы |

## 7. Будущие расширения — эскизы EBNF, не часть MVP

Правила ниже иллюстрируют согласованные конструкции, но не образуют замкнутую грамматику. Их необходимо уточнять и интегрировать с основной грамматикой перед соответствующим релизом. `type`, `pattern`, `expr`, `member`, `attribute` и другие будущие нетерминалы намеренно оставлены абстрактными.

### 7.1. Типы и коллекции

```ebnf
type = primitive | qualified_name | generic_type | function_type ;
generic_type = qualified_name, "<", generic_arg, { ",", generic_arg }, ">" ;
generic_arg = type | integer ;
function_type = "fn", "(", [ type, { ",", type } ], ")", ":", return_type ;
list_literal = "[", [ expr, { ",", expr } ], "]" ;
map_literal = "{", [ expr, ":", expr, { ",", expr, ":", expr } ], "}" ;
```

`Array<T,N>`, `List<T>`, `Map<K,V>`, `Option<T>`, `Result<T,E>`; `char` с одинарными кавычками и ровно одним Unicode scalar; фиксированные числовые типы и псевдонимы из спецификации. Необходимо отличать `>` в generic-типах от сравнения, а `{` в литералах от начала блока. Доступ `a[i]`, `a.get(i)`, глубокая неизменяемость и ссылочная семантика проверяются отдельно.

### 7.2. Управление потоком

```ebnf
for_stmt = "for", identifier, "in", expr, block ;
while_stmt = "while", expr, block ;
loop_stmt = "loop", block ;
range_expr = expr, ( ".." | "..=" ), expr ;
break_stmt = "break", ";" ;
continue_stmt = "continue", ";" ;
yield_stmt = "yield", expr, ";" ;
if_expr = "if", expr, block, "else", ( block | if_expr ) ;
match_expr = "match", expr, "{", match_arm, { ",", match_arm }, [ "," ], "}" ;
match_arm = pattern, "=>", ( expr | block ) ;
ternary_expr = expr, "?", expr, ":", expr ;
```

Диапазоны, полнота match, yield на всех нормально завершающихся путях, приоритет тернарного оператора и границы range требуют формального уточнения. `match` в позиции самостоятельной инструкции в примерах завершается `;`.

### 7.3. Функции

```ebnf
generic_params = "<", generic_param, { ",", generic_param }, ">" ;
generic_param = identifier, [ ":", type ] ;
parameter_ext = [ "ref" ], type, [ "..." ], identifier, [ "=", expr ] ;
argument_ext = [ identifier, ":" ], [ "ref" | "..." ], expr ;
capture_list = "[", capture, { ",", capture }, "]" ;
capture = [ "ref" ], identifier ;
lambda = [ capture_list ], "(", [ parameters ], ")", "=>", ( expr | block ) ;
anonymous_fn = "fn", "(", [ parameters ], ")", ":", return_type, block ;
```

`fn identity<T>(T value): T`, ограничения `T: Comparable`, перегрузка по параметрам, именованные аргументы, значения по умолчанию, вариативный параметр в конце и распаковка. Необходимо уточнить типы функций с ref, разрешение перегрузок, вывод generic-типов, результат блочных лямбд и время вычисления значений по умолчанию. Захват по значению по умолчанию, явный `[ref x]` — по ссылке.

### 7.4. Структуры и интерфейсы

```ebnf
struct_decl = [ "pub" ], "struct", identifier, [ generic_params ], "{", { field }, "}" ;
field = [ "pub" ], type, identifier, ";" | "embed", type, ";" ;
impl_decl = "impl", type, [ "for", type ], "{", { method }, "}" ;
interface_decl = [ "pub" ], "interface", identifier, "{", { interface_method }, "}" ;
enum_decl = [ "pub" ], "enum", identifier, [ generic_params ], "{", variant, { ",", variant }, [ "," ], "}" ;
variant = identifier, [ "(", parameters, ")" ] ;
```

Структурные литералы `User { id: 1, name: "Roman" }` и позиционное создание `User(1, "Roman")`; методы `fn setName(ref self, string name): void`; методы по умолчанию в интерфейсах, `impl Interface for Struct`, приватность по умолчанию и `pub`. Необходимо определить грамматику методов и получателей, правила инициализации приватных и встроенных полей, видимость и конфликт имён.

### 7.5. Ошибки и Option

```ebnf
defer_stmt = "defer", call, ";" ;
propagate_expr = expr, "?" ;
coalesce_expr = expr, "??", expr ;
safe_member_expr = expr, "?.", identifier ;
```

`?` передаёт Err наверх без неявного преобразования ошибки. `??` ленивый; `?.` работает с Option, не null. `panic()` и `recover()` — будущие операции. Требуется устранить неоднозначность постфиксного `?` и тернарного `?`, определить chaining и flattening Option, форму recover, тип результата для операций без значения и семантику defer.

### 7.6. Конкурентность

```ebnf
spawn_expr = "spawn", ( call | lambda ) ;
select_stmt = "select", "{", select_arm, { ",", select_arm }, [ "," ], "}" ;
select_arm = "case", [ identifier, "=" ], expr, "=>", block
           | "timeout", expr, "=>", block ;
```

Каналы через методы, Task/WaitGroup, Mutex<T>, Context, отмена задач и select. Допустимые операции select ограничиваются специальными операциями ожидания; произвольное выражение из эскиза не означает разрешение произвольной блокирующей функции. Статическая безопасность разделяемых ссылок, время жизни задач, тип join и единицы timeout ещё не формализованы.

### 7.7. Модули, FFI и инструменты

```ebnf
import_decl = "import", string, [ "as", identifier | "::", "{", import_item, { ",", import_item }, "}" ], ";" ;
import_item = identifier, [ "as", identifier ] ;
go_import = "import", "go", string, [ "as", identifier ], ";" ;
extern_decl = "extern", string, "{", { function_signature, ";" }, "}" ;
attribute = "@", identifier ;
```

Модули соответствуют директориям, без wildcard и циклических зависимостей. `zeruk.toml` и `zeruk.lock` имеют отдельный формат и не являются частью EBNF исходного кода. FFI с Go/C и атрибуты `@test`, `@benchmark`, `@deprecated` требуют отдельных правил. Документационные комментарии `///` с Markdown.

## 8. Перед началом реализации

- [ ] Согласовать предлагаемые лексические правила и семантические вопросы MVP.
- [ ] Зафиксировать точный список токенов и диапазоны позиций (байтовые смещения, строки, столбцы).
- [ ] Написать табличные тесты лексера и парсера по разделу 6.
- [ ] Выбрать алгоритм разбора (рекомендуется recursive descent для инструкций и Pratt либо precedence climbing для выражений).
- [ ] Проверять грамматику при добавлении каждого нового синтаксиса; не реализовывать раздел 7 целиком заранее.

Грамматика не проверена генератором парсеров и не подтверждена тестами реального компилятора. Это стартовый проект для ручного парсера на Go.
