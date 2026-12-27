---
title: String Validators for Go
description: Validate Go strings and *string pointers with Valgo, including containment, blank checks, rune length, byte length, equality, and custom rules.
---

Use `v.String(value, name?, title?)` and `v.StringP(&value, ...)`.

Common rules:

```go
v.Is(v.String("Dennis").EqualTo("Dennis"))
v.Is(v.String("RUNNING").EqualFold("running"))
v.Is(v.String("").Empty())
v.Is(v.String(" ").Blank())
v.Is(v.String("processing").InSlice([]string{"idle", "processing"}))
```

## Case-insensitive equality

Use `EqualFold()` to compare strings case-insensitively with Unicode simple
case folding. It has the same comparison semantics as `strings.EqualFold`:

```go
v.Is(v.String("RUNNING").EqualFold("running"))

status := "RUNNING"
v.Is(v.StringP(&status).EqualFold("running"))
```

`EqualFold()` does not normalize Unicode text or perform full case folding.
For example, `"Straße"` and `"STRASSE"` are not equal under simple case
folding. A nil `StringP` value also fails `EqualFold()`.

## Substrings and character classes

Starting in v0.10.0, `String` and `StringP` provide three containment rules.
`Contains(substring)` looks for an exact, case-sensitive substring.
`ContainsAny(chars)` looks for at least one Unicode code point from `chars`.
`ContainsFunc(predicate)` calls a non-nil `func(rune) bool` until a rune matches
or the string ends.

```go
v.Is(v.String("staging-us").Contains("-us"))
v.Is(v.String("café").ContainsAny("éè"))

// Using the standard library's unicode package.
v.Is(v.String(displayName, "display_name").Not().ContainsFunc(
    unicode.IsControl,
    "{{title}} must not contain control characters",
))
```

An empty substring matches any string, including an empty string. An empty
character set never matches. `ContainsFunc` fails on an empty string. A nil
`StringP` value fails each positive containment rule and passes when the rule
is negated with `Not()`.

## Length: bytes vs characters

Byte-based:

```go
v.Is(v.String("123456").MaxBytes(6))
v.Is(v.String("123").MinBytes(3))
v.Is(v.String("1234").ByteLength(4))
```

Rune-based (characters):

```go
v.Is(v.String("虎視眈々").MaxLength(4))
v.Is(v.String("虎視眈々").Length(4))
v.Is(v.String("虎視眈々").LengthBetween(2, 4))
```

`OfByteLength`, `OfByteLengthBetween`, `OfLength`, and `OfLengthBetween` are
deprecated aliases kept for compatibility. Use `ByteLength`,
`ByteLengthBetween`, `Length`, and `LengthBetween` instead. The `Of*` aliases
will be removed in v1.0.

## Regex

```go
regex, _ := regexp.Compile("pre-.+")
v.Is(v.String("pre-approved").MatchingTo(regex))
```

## Pointer-specific rules

```go
var s *string
v.Is(v.StringP(s).Nil())
```
