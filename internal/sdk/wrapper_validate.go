// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// ValidateModelObject validates that the object contains the specified `tfschema` tags
// required to be used with the Encode and Decode functions
func ValidateModelObject(input any) error {
	if input == nil {
		// model not used for this resource
		return nil
	}

	if reflect.TypeOf(input).Kind() != reflect.Pointer {
		return errors.New("need a pointer to the model object")
	}

	// TODO: could we also validate that each `tfschema` tag exists in the schema?

	objType := reflect.TypeOf(input).Elem()
	objVal := reflect.ValueOf(input).Elem()

	if objVal.Kind() == reflect.Interface {
		return errors.New("cannot resolve pointer to interface")
	}

	return validateModelObjectRecursively("", objType, objVal)
}

func validateModelObjectRecursively(prefix string, objType reflect.Type, objVal reflect.Value) (errOut error) {
	defer func() {
		if r := recover(); r != nil {
			out, ok := r.(error)
			if !ok {
				return
			}

			errOut = out
		}
	}()

	visibleFields := reflect.VisibleFields(objType)
	for _, field := range visibleFields {
		fieldName := strings.TrimPrefix(fmt.Sprintf("%s.%s", prefix, field.Name), ".")

		// this must be checked first, VisibleFields walks into embedded pointers which can't be safely accessed below, and embedded non-struct types (e.g. slices) would otheewise be treated as nested blocks
		if field.Anonymous && field.Type.Kind() != reflect.Struct {
			return fmt.Errorf("anonymous field %q must be a struct, got %s", fieldName, field.Type.Kind())
		}

		fieldVal := objVal.FieldByIndex(field.Index)

		if field.Type.Kind() == reflect.Slice {
			sv := fieldVal.Slice(0, fieldVal.Len())
			innerType := sv.Type().Elem()
			innerVal := reflect.Indirect(reflect.New(innerType))
			if err := validateModelObjectRecursively(fieldName, innerType, innerVal); err != nil {
				return err
			}
		}

		structTags, err := parseStructTags(field.Tag)
		if err != nil {
			return fmt.Errorf("parsing struct tags for %q", fieldName)
		}

		if structTags == nil && !field.Anonymous {
			return fmt.Errorf("field %q is missing a struct tag for `tfschema`", fieldName)
		}

		if structTags != nil && field.Anonymous {
			return fmt.Errorf("anonymous field %q must not specify a struct tag for `tfschema`", fieldName)
		}
	}

	// this must run after the checks above, as it assumes all anonymous fields are structs
	return validateNoFieldConflicts(prefix, visibleFields)
}

// validateNoFieldConflicts ensures an anonymous struct's promoted fields do not define the same field, or `tfschema` tag, name as the outer struct
// It allows conflicting fields as long as they are never active simultaneously, e.g. when specifying `removedInNextMajorVersion` and `addedInNextMajorVersion`.
func validateNoFieldConflicts(prefix string, visibleFields []reflect.StructField) error {
	fullName := func(name string) string {
		return strings.TrimPrefix(fmt.Sprintf("%s.%s", prefix, name), ".")
	}

	hasAnonymousFields := slices.ContainsFunc(visibleFields, func(field reflect.StructField) bool {
		return field.Anonymous
	})

	var visibleIndexes map[string]struct{}
	if hasAnonymousFields {
		visibleIndexes = make(map[string]struct{}, len(visibleFields))
		for _, field := range visibleFields {
			visibleIndexes[fmt.Sprint(field.Index)] = struct{}{}
		}
	}

	hclPaths := make(map[string]reflect.StructField)
	for _, field := range visibleFields {
		if field.Anonymous {
			for _, promotedField := range reflect.VisibleFields(field.Type) {
				index := append(slices.Clone(field.Index), promotedField.Index...)
				if _, ok := visibleIndexes[fmt.Sprint(index)]; !ok {
					return fmt.Errorf("field %q of embedded model %q conflicts with another field named %q", promotedField.Name, fullName(field.Name), promotedField.Name)
				}
			}
		}

		structTags, err := parseStructTags(field.Tag)
		if err != nil {
			return fmt.Errorf("parsing struct tags for %q", fullName(field.Name))
		}

		if structTags == nil {
			continue
		}

		if existing, ok := hclPaths[structTags.hclPath]; ok {
			existingTags, err := parseStructTags(existing.Tag)
			if err != nil {
				return fmt.Errorf("parsing struct tags for %q", existing.Name)
			}

			replacesExisting := existingTags.removedInNextMajorVersion && structTags.addedInNextMajorVersion
			replacedByExisting := existingTags.addedInNextMajorVersion && structTags.removedInNextMajorVersion
			if !replacesExisting && !replacedByExisting {
				return fmt.Errorf("fields %q and %q both specify the `tfschema` path %q", fullName(existing.Name), fullName(field.Name), structTags.hclPath)
			}
		}

		hclPaths[structTags.hclPath] = field
	}

	return nil
}
