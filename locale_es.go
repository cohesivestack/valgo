package valgo

func getLocaleEs() *Locale {
	return &Locale{
		ErrorKeyAfter:    "{{title}} debe ser después \"{{value}}\"",
		ErrorKeyNotAfter: "{{title}} no puede ser después \"{{value}}\"",

		ErrorKeyAfterOrEqualTo:    "{{title}} debe ser después o igual a \"{{value}}\"",
		ErrorKeyNotAfterOrEqualTo: "{{title}} no puede ser después o igual a \"{{value}}\"",

		ErrorKeyBefore:    "{{title}} debe ser antes \"{{value}}\"",
		ErrorKeyNotBefore: "{{title}} no puede ser antes \"{{value}}\"",

		ErrorKeyBeforeOrEqualTo:    "{{title}} debe ser antes o igual a \"{{value}}\"",
		ErrorKeyNotBeforeOrEqualTo: "{{title}} no puede ser antes o igual a \"{{value}}\"",

		ErrorKeyBetween:    "{{title}} debe estar entre \"{{min}}\" y \"{{max}}\"",
		ErrorKeyNotBetween: "{{title}} no puede ser un valor entre \"{{min}}\" y \"{{max}}\"",

		ErrorKeyBlank:    "{{title}} debe estar en blanco",
		ErrorKeyNotBlank: "{{title}} no puede estar en blanco",

		ErrorKeyContains:    "{{title}} debe contener \"{{value}}\"",
		ErrorKeyNotContains: "{{title}} no puede contener \"{{value}}\"",

		ErrorKeyContainsAny:    "{{title}} debe contener al menos un carácter de \"{{value}}\"",
		ErrorKeyNotContainsAny: "{{title}} no puede contener ningún carácter de \"{{value}}\"",

		ErrorKeyEmpty:    "{{title}} debe estar vacío",
		ErrorKeyNotEmpty: "{{title}} no puede estar vacío",

		ErrorKeyEqualTo:    "{{title}} debe ser igual a \"{{value}}\"",
		ErrorKeyNotEqualTo: "{{title}} no puede ser igual a \"{{value}}\"",

		ErrorKeyFalse:    "{{title}} debe ser falso",
		ErrorKeyNotFalse: "{{title}} no debe ser falso",

		ErrorKeyGreaterOrEqualTo:    "{{title}} debe ser mayor o igual a \"{{value}}\"",
		ErrorKeyNotGreaterOrEqualTo: "{{title}} no puede ser mayor o igual a \"{{value}}\"",

		ErrorKeyGreaterThan:    "{{title}} debe ser mayor que \"{{value}}\"",
		ErrorKeyNotGreaterThan: "{{title}} no puede ser mayor que \"{{value}}\"",

		ErrorKeyInSlice:    "{{title}} no es válido",
		ErrorKeyNotInSlice: "{{title}} no es válido",

		ErrorKeyLength:    "{{title}} debe tener una longitud igual a \"{{length}}\"",
		ErrorKeyNotLength: "{{title}} no debe tener una longitud igual a \"{{length}}\"",

		ErrorKeyLengthBetween:    "{{title}} debe tener una longitud entre \"{{min}}\" and \"{{max}}\"",
		ErrorKeyNotLengthBetween: "{{title}} no debe tener una longitud entre \"{{min}}\" and \"{{max}}\"",

		ErrorKeyLessOrEqualTo:    "{{title}} debe ser menor o igual a \"{{value}}\"",
		ErrorKeyNotLessOrEqualTo: "{{title}} no debe ser menor o igual a \"{{value}}\"",

		ErrorKeyLessThan:    "{{title}} debe ser menor que \"{{value}}\"",
		ErrorKeyNotLessThan: "{{title}} no puede ser menor que \"{{value}}\"",

		ErrorKeyMatchingTo:    "{{title}} debe coincidir con \"{{regexp}}\"",
		ErrorKeyNotMatchingTo: "{{title}} no puede coincidir con \"{{regexp}}\"",

		ErrorKeyMaxLength:    "{{title}} no debe tener una longitud mayor a \"{{length}}\"",
		ErrorKeyNotMaxLength: "{{title}} no debe tener una longitud menor o igual a \"{{length}}\"",

		ErrorKeyMinLength:    "{{title}} no debe tener una longitud menor a \"{{length}}\"",
		ErrorKeyNotMinLength: "{{title}} no debe tener una longitud mayor o igual a \"{{length}}\"",

		ErrorKeyNil:    "{{title}} debe ser nulo",
		ErrorKeyNotNil: "{{title}} no debe ser nulo",

		ErrorKeyPassing:    "{{title}} no es válido",
		ErrorKeyNotPassing: "{{title}} no es válido",

		ErrorKeyTrue:    "{{title}} debe ser verdadero",
		ErrorKeyNotTrue: "{{title}} no debe ser verdadero",

		ErrorKeyZero:    "{{title}} debe ser cero",
		ErrorKeyNotZero: "{{title}} no debe ser cero",

		ErrorKeyPositive:    "{{title}} debe ser positivo",
		ErrorKeyNotPositive: "{{title}} no debe ser positivo",

		ErrorKeyNegative:    "{{title}} debe ser negativo",
		ErrorKeyNotNegative: "{{title}} no debe ser negativo",

		ErrorKeyZeroOrNil:    "{{title}} debe ser cero o nil",
		ErrorKeyNotZeroOrNil: "{{title}} no debe ser cero o nil",

		ErrorKeyPositiveOrNil:    "{{title}} debe ser positivo o nil",
		ErrorKeyNotPositiveOrNil: "{{title}} no debe ser positivo o nil",

		ErrorKeyNegativeOrNil:    "{{title}} debe ser negativo o nil",
		ErrorKeyNotNegativeOrNil: "{{title}} no debe ser negativo o nil",

		ErrorKeyNaN:    "{{title}} debe ser NaN",
		ErrorKeyNotNaN: "{{title}} no debe ser NaN",

		ErrorKeyInfinite:    "{{title}} debe ser infinito",
		ErrorKeyNotInfinite: "{{title}} no debe ser infinito",

		ErrorKeyFinite:    "{{title}} debe ser finito",
		ErrorKeyNotFinite: "{{title}} no debe ser finito",

		OrKeyPair:   " o ",
		OrKeyMiddle: "; ",
		OrKeyEnd:    "; o ",
	}
}
