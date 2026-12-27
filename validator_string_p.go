package valgo

import (
	"regexp"

	"github.com/cohesivestack/valgo/is"
)

// The String pointer validator type that keeps its validator context.
type ValidatorStringP[T ~string] struct {
	context *ValidatorContext
}

// Receives a string pointer to validate.
//
// The value also can be a custom boolean type such as `type Status *string;`
//
// Optionally, the function can receive a name and title, in that order,
// to be used in the error messages. A `value_%N`` pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`

func StringP[T ~string](value *T, nameAndTitle ...string) *ValidatorStringP[T] {
	return &ValidatorStringP[T]{context: NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorStringP[T]) Context() *ValidatorContext {
	return validator.context
}

// Invert the logical value associated to the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Blank() function
//	status := ""
//	Is(v.StringP(&status).Not().Blank()).Valid()
func (validator *ValidatorStringP[T]) Not() *ValidatorStringP[T] {
	validator.context.Not()

	return validator
}

// Or introduces a logical OR boundary in the current validator chain.
//
// Or groups adjacent validation fragments into a single OR-group that is
// evaluated left-to-right until one fragment succeeds. The OR-group succeeds
// if any fragment succeeds; it fails only if all fragments fail.
//
// Precedence: the OR-group is evaluated as a unit before the implicit AND
// that continues the chain. For example:
//
//	A.Or().B.C   == (A OR B) AND C
//
// Error reporting: if the OR-group fails, the error message for that group is
// a single message composed by joining the failing fragments' messages using
// the localized OR list format.
//
// Example:
//
//	// Passes because input equals "test" (MinLength(5) OR EqualTo("test")).
//	input := "test"
//	isValid := v.Is(v.StringP(&input).MinLength(5).Or().EqualTo("test")).Valid()
func (validator *ValidatorStringP[T]) Or() *ValidatorStringP[T] {
	validator.context.Or()

	return validator
}

// OrElse introduces a logical OR boundary with a cut (short-circuit) in the
// validator chain.
//
// OrElse behaves like Or for building an OR-group, but with an additional rule:
// if the left side (a single fragment, or the entire OR-group accumulated to
// the left of OrElse) succeeds, validation stops and no fragments to the right
// of OrElse are evaluated.
//
// This is primarily used to express "accept X, otherwise validate the rest"
// without repeating X across multiple OR fragments.
//
// Precedence: OrElse still participates in OR-grouping precedence. For example:
//
//	A.OrElse().B.C  == A OR (B AND C)   (with a cut if A succeeds)
//
// Error reporting: if the OR-group fails, its message is composed the same way
// as Or (localized OR list join).
//
// Example:
//
//	// If input is empty, the chain succeeds and MinLength/EqualTo are not evaluated.
//	// Otherwise, input must have MinLength(5) AND EqualTo("test").
//	input := ""
//	isValid := v.Is(v.StringP(&input).Empty().OrElse().MinLength(5).EqualTo("test")).Valid()
func (validator *ValidatorStringP[T]) OrElse() *ValidatorStringP[T] {
	validator.context.OrElse()

	return validator
}

// Validate if the value of a string pointer is equal to a another value.
// For example:
//
//	status := "running"
//	Is(v.StringP(&status).Equal("running"))
func (validator *ValidatorStringP[T]) EqualTo(value T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPEqualTo(validator.context.Value().(*T), value)
		},
		ErrorKeyEqualTo, value, template...)

	return validator
}

// EqualFold validates that the value of a string pointer is equal to another
// under Unicode simple case folding (a form of case-insensitive comparison).
// This function internally uses strings.EqualFold and does not normalize the
// strings before comparing them. A nil pointer is not equal to any string.
// For example:
//
//	status := "RUNNING"
//	Is(v.StringP(&status).EqualFold("running"))
func (validator *ValidatorStringP[T]) EqualFold(value T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPEqualFold(validator.context.Value().(*T), value)
		},
		ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if a string value is greater than another. This function internally
// uses the golang `>` operator.
// For example:
//
//	section := "bb"
//	Is(v.StringP(&section).GreaterThan("ba"))
func (validator *ValidatorStringP[T]) GreaterThan(value T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPGreaterThan(validator.context.Value().(*T), value)
		},
		ErrorKeyGreaterThan, value, template...)

	return validator
}

// Validate if a string value is greater than or equal to another. This function
// internally uses the golang `>=` operator.
// For example:
//
//	section := "bc"
//	Is(v.StringP(&section).GreaterOrEqualTo("bc"))

func (validator *ValidatorStringP[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPGreaterOrEqualTo(validator.context.Value().(*T), value)
		},
		ErrorKeyGreaterOrEqualTo, value, template...)

	return validator
}

// Validate if a string value is less than another. This function internally
// uses the golang `<` operator.
// For example:
//
//	section := "bb"
//	Is(v.StringP(&section).LessThan("bc"))
func (validator *ValidatorStringP[T]) LessThan(value T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPLessThan(validator.context.Value().(*T), value)
		},
		ErrorKeyLessThan, value, template...)

	return validator
}

// Validate if a string value is less or equal to another. This function
// internally uses the golang `<=` operator to compare two strings.
// For example:
//
//	section := "bc"
//	Is(v.StringP(&section).LessOrEqualTo("bc"))
func (validator *ValidatorStringP[T]) LessOrEqualTo(value T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPLessOrEqualTo(validator.context.Value().(*T), value)
		},
		ErrorKeyLessOrEqualTo, value, template...)

	return validator
}

// Validate if a string value is empty. Empty will be false if the length
// of the string is greater than zero, even if the string has only spaces.
// For checking if the string has only spaces, uses the function `Blank()`
// instead.
// For example:
//
//	status := ""
//	Is(v.StringP(&status).Empty()) // Will be true
//	status = " "
//	Is(v.StringP(&status).Empty()) // Will be false
func (validator *ValidatorStringP[T]) Empty(template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPEmpty(validator.context.Value().(*T))
		},
		ErrorKeyEmpty, validator.context.Value(), template...)

	return validator
}

// Validate if a string value is empty or nil. Empty will be false if the length
// of the string is greater than zero, even if the string has only spaces.
// For checking if the string has only spaces, uses the function `BlankOrNil()`
// instead.
// For example:
//
//	status := ""
//	Is(v.StringP(&status).EmptyOrNil()) // Will be true
//	status = " "
//	Is(v.StringP(&status).EmptyOrNil()) // Will be false
//	var _status *string
//	Is(v.StringP(_status).EmptyOrNil()) // Will be true
func (validator *ValidatorStringP[T]) EmptyOrNil(template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPEmptyOrNil(validator.context.Value().(*T))
		},
		ErrorKeyEmpty, validator.context.Value(), template...)

	return validator
}

// Validate if a string value is blank. Blank will be true if the length
// of the string is zero or if the string only has spaces.
// For example:
//
//	status := ""
//	Is(v.StringP(&status).Blank()) // Will be true
//	status = " "
//	Is(v.StringP(&status).Blank()) // Will be true
func (validator *ValidatorStringP[T]) Blank(template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPBlank(validator.context.Value().(*T))
		},
		ErrorKeyBlank, validator.context.Value(), template...)

	return validator
}

// Validate if a string value is blank or nil. Blank will be true if the length
// of the string is zero or if the string only has spaces.
// For example:
//
//	status := ""
//	Is(v.StringP(&status).BlankOrNil()) // Will be true
//	status = " "
//	Is(v.StringP(&status).BlankOrNil()) // Will be true
//	var _status *string
//	Is(v.StringP(_status).BlankOrNil()) // Will be true
func (validator *ValidatorStringP[T]) BlankOrNil(template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPBlankOrNil(validator.context.Value().(*T))
		},
		ErrorKeyBlank, validator.context.Value(), template...)

	return validator
}

// Contains validates that the pointed-to string contains the exact substring.
// An empty substring matches any non-nil value.
func (validator *ValidatorStringP[T]) Contains(substring T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPContains(validator.context.Value().(*T), substring)
		},
		ErrorKeyContains, substring, template...)

	return validator
}

// ContainsAny validates that the pointed-to string contains at least one rune
// from chars. A nil pointer or an empty chars string fails validation.
func (validator *ValidatorStringP[T]) ContainsAny(chars T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPContainsAny(validator.context.Value().(*T), chars)
		},
		ErrorKeyContainsAny, chars, template...)

	return validator
}

// ContainsFunc validates that at least one rune in the pointed-to string
// satisfies the given non-nil predicate. A nil pointer fails validation.
func (validator *ValidatorStringP[T]) ContainsFunc(predicate func(rune) bool, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPContainsFunc(validator.context.Value().(*T), predicate)
		},
		ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if a string pointer pass a custom function.
// For example:
//
//	status := ""
//	Is(v.StringP(&status).Passing((v string) bool {
//		return v == getNewStatus()
//	})
func (validator *ValidatorStringP[T]) Passing(function func(v0 *T) bool, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.Passing(validator.context.Value().(*T), function)
		},
		ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if the value of a string pointer is present in a string slice.
// For example:
//
//	status := "idle"
//	validStatus := []string{"idle", "paused", "stopped"}
//	Is(v.StringP(&status).InSlice(validStatus))
func (validator *ValidatorStringP[T]) InSlice(slice []T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPInSlice(validator.context.Value().(*T), slice)
		},
		ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if the value of a string pointer match a regular expression.
// For example:
//
//	status := "pre-approved"
//	regex, _ := regexp.Compile("pre-.+")
//	Is(v.StringP(&status).MatchingTo(regex))
func (validator *ValidatorStringP[T]) MatchingTo(regex *regexp.Regexp, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPMatchingTo(validator.context.Value().(*T), regex)
		},
		ErrorKeyMatchingTo,
		map[string]any{"title": validator.context.title, "regexp": regex, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the maximum length (in bytes) of a string pointer's value.
// For example:
//
//	slug := "myname"
//	Is(v.StringP(&slug).MaxBytes(6))
//
// For character count, use `MaxLength` instead.
func (validator *ValidatorStringP[T]) MaxBytes(length int, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPMaxBytes(validator.context.Value().(*T), length)
		},
		ErrorKeyMaxLength,
		map[string]any{"title": validator.context.title, "length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the minimum length (in bytes) of a string pointer's value.
// For example:
//
//	slug := "myname"
//	Is(v.StringP(&slug).MinBytes(6))
//
// For character count, use `MinLength` instead.
func (validator *ValidatorStringP[T]) MinBytes(length int, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPMinBytes(validator.context.Value().(*T), length)
		},
		ErrorKeyMinLength,
		map[string]any{"title": validator.context.title, "length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the length (in bytes) of a string pointer's value.
// For example:
//
//	slug := "myname"
//	Is(v.StringP(&slug).ByteLength(6))
//
// For character count, use `Length` instead.
func (validator *ValidatorStringP[T]) ByteLength(length int, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPByteLength(validator.context.Value().(*T), length)
		},
		ErrorKeyLength,
		map[string]any{"title": validator.context.title, "length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// OfByteLength validates the length (in bytes) of a string pointer's value.
//
// Deprecated: use ByteLength instead. OfByteLength will be removed in v1.0.
func (validator *ValidatorStringP[T]) OfByteLength(length int, template ...string) *ValidatorStringP[T] {
	return validator.ByteLength(length, template...)
}

// Validate if the length (in bytes) of a string pointer's value is in a range (inclusive).
// For example:
//
//	slug := "myname"
//	Is(v.StringP(&slug).ByteLengthBetween(2,6))
//
// For character count, use `LengthBetween` instead.
func (validator *ValidatorStringP[T]) ByteLengthBetween(min int, max int, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPByteLengthBetween(validator.context.Value().(*T), min, max)
		},
		ErrorKeyLengthBetween,
		map[string]any{"title": validator.context.title, "min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// OfByteLengthBetween validates if the length (in bytes) of a string pointer's
// value is in a range (inclusive).
//
// Deprecated: use ByteLengthBetween instead. OfByteLengthBetween will be removed in v1.0.
func (validator *ValidatorStringP[T]) OfByteLengthBetween(min int, max int, template ...string) *ValidatorStringP[T] {
	return validator.ByteLengthBetween(min, max, template...)
}

// Validate the maximum length (in runes/characters) of a string pointer's value.
// For example:
//
//	slug := "虎視眈々" // 4 runes, len(slug) = 12 bytes
//	Is(v.StringP(&slug).MaxLength(4))
func (validator *ValidatorStringP[T]) MaxLength(length int, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPMaxLength(validator.context.Value().(*T), length)
		},
		ErrorKeyMaxLength,
		map[string]any{"title": validator.context.title, "length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the minimum length (in runes/characters) of a string pointer's value.
// For example:
//
//	slug := "虎視眈々" // 4 runes, len(slug) = 12 bytes
//	Is(v.StringP(&slug).MinLength(4))
func (validator *ValidatorStringP[T]) MinLength(length int, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPMinLength(validator.context.Value().(*T), length)
		},
		ErrorKeyMinLength,
		map[string]any{"title": validator.context.title, "length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the length (in runes/characters) of a string pointer's value.
// For example:
//
//	slug := "虎視眈々" // 4 runes, len(slug) = 12 bytes
//	Is(v.StringP(&slug).Length(4))
func (validator *ValidatorStringP[T]) Length(length int, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPLength(validator.context.Value().(*T), length)
		},
		ErrorKeyLength,
		map[string]any{"title": validator.context.title, "length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// OfLength validates the length (in runes/characters) of a string pointer's value.
//
// Deprecated: use Length instead. OfLength will be removed in v1.0.
func (validator *ValidatorStringP[T]) OfLength(length int, template ...string) *ValidatorStringP[T] {
	return validator.Length(length, template...)
}

// Validate if the length (in runes/characters) of a string pointer's value is in a range (inclusive).
// For example:
//
//	slug := "虎視眈々" // 4 runes, len(slug) = 12 bytes
//	Is(v.StringP(&slug).LengthBetween(2,4))
func (validator *ValidatorStringP[T]) LengthBetween(min int, max int, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			if is.StringPNil(validator.context.Value().(*T)) {
				return false
			}
			return is.StringPLengthBetween(validator.context.Value().(*T), min, max)
		},
		ErrorKeyLengthBetween,
		map[string]any{"title": validator.context.title, "min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// OfLengthBetween validates if the length (in runes/characters) of a string
// pointer's value is in a range (inclusive).
//
// Deprecated: use LengthBetween instead. OfLengthBetween will be removed in v1.0.
func (validator *ValidatorStringP[T]) OfLengthBetween(min int, max int, template ...string) *ValidatorStringP[T] {
	return validator.LengthBetween(min, max, template...)
}

// Validate if the value of a string pointer's value is in a range (inclusive).
// For example:
//
//	slug := "ab"
//	Is(v.StringP(&slug).Between("ab","ac"))
func (validator *ValidatorStringP[T]) Between(min T, max T, template ...string) *ValidatorStringP[T] {
	validator.context.AddWithParams(
		func() bool {
			return is.StringPBetween(validator.context.Value().(*T), min, max)
		},
		ErrorKeyBetween,
		map[string]any{"title": validator.context.title, "min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate if a string pointer is nil.
// For example:
//
//	var status *string
//	Is(v.StringP(status).Nil())
func (validator *ValidatorStringP[T]) Nil(template ...string) *ValidatorStringP[T] {
	validator.context.AddWithValue(
		func() bool {
			return is.StringPNil(validator.context.Value().(*T))
		},
		ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
