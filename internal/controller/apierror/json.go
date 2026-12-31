package apierror

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
)

func jsonTypeFields(err error) map[string]string {
	var typeError *json.UnmarshalTypeError
	if !errors.As(err, &typeError) {
		return nil
	}

	field := typeError.Field
	if field == "" {
		field = "request"
	}

	return map[string]string{field: jsonTypeMessage(typeError.Type)}
}

func jsonTypeMessage(valueType reflect.Type) string {
	for valueType.Kind() == reflect.Pointer {
		valueType = valueType.Elem()
	}

	switch valueType.Kind() {
	case reflect.String:
		return "must be a string"
	case reflect.Bool:
		return "must be a boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		minimum := int64(-1) << (valueType.Bits() - 1)
		return fmt.Sprintf("must be an integer between %d and %d", minimum, ^minimum)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		maximum := ^uint64(0) >> (64 - valueType.Bits())
		return fmt.Sprintf("must be an integer between 0 and %d", maximum)
	case reflect.Float32, reflect.Float64:
		return "must be a number"
	case reflect.Slice, reflect.Array:
		return "must be an array"
	case reflect.Map, reflect.Struct:
		return "must be an object"
	default:
		return "must match the expected JSON type"
	}
}
