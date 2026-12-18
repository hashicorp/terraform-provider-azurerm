// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import "testing"

func TestValidateTopLevelObjectValid(t *testing.T) {
	type Person struct {
		Name string `tfschema:"name"`
		Age  int    `tfschema:"int"`
	}
	if err := ValidateModelObject(&Person{}); err != nil {
		t.Fatalf("error: %+v", err)
	}
}

func TestValidateTopLevelObjectInvalid(t *testing.T) {
	t.Log("Person1")
	type Person1 struct {
		Age int `json:"int"`
	}
	if err := ValidateModelObject(&Person1{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person2")
	type Person2 struct {
		Name string
	}
	if err := ValidateModelObject(&Person2{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}
}

func TestValidateTopLevelObjectInvalidInterface(t *testing.T) {
	type Person struct {
		Name string `tfschema:"name"`
	}
	var p any = Person{}
	if err := ValidateModelObject(&p); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}
}

func TestValidateNestedObjectValid(t *testing.T) {
	type Pet struct {
		Name string `tfschema:"name"`
	}
	type Person struct {
		Name string `tfschema:"name"`
		Pets []Pet  `tfschema:"pets"`
	}
	if err := ValidateModelObject(&Person{}); err != nil {
		t.Fatalf("error: %+v", err)
	}
}

func TestValidateNestedObjectInvalid(t *testing.T) {
	type Pet struct {
		Name string `tfschema:"name"`
		Age  int
	}
	type Person struct {
		Name string `tfschema:"name"`
		Pets []Pet  `tfschema:"pets"`
	}
	if err := ValidateModelObject(&Person{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}
}

func TestValidateEmbeddedObjectValid(t *testing.T) {
	type Embedded struct {
		Age int `tfschema:"age"`
	}

	type Person struct {
		Name string `tfschema:"name"`

		Embedded
	}

	if err := ValidateModelObject(&Person{}); err != nil {
		t.Fatalf("error: %+v", err)
	}
}

func TestValidateEmbeddedObjectInvalid(t *testing.T) {
	t.Log("Person1")

	type Embedded1 struct {
		Age int
	}

	type Person1 struct {
		Name string `tfschema:"name"`

		Embedded1
	}

	// Missing schema tag on field of embedded struct
	if err := ValidateModelObject(&Person1{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person2")

	type Embedded2 struct {
		Age int `tfschema:"age"`
	}

	type Person2 struct {
		Name string `tfschema:"name"`

		*Embedded2
	}

	// Embedded model must not be a pointer
	if err := ValidateModelObject(&Person2{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person3")

	type Embedded3 struct {
		Age int `tfschema:"age"`
	}

	type Person3 struct {
		Name string `tfschema:"name"`

		Embedded3 `tfschema:"embedded"`
	}

	// Embedded anonymous field has a `tfschema` tag
	if err := ValidateModelObject(&Person3{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person4")

	type Embedded4 string

	type Person4 struct {
		Name string `tfschema:"name"`

		Embedded4
	}

	// Embedded model is not a struct
	if err := ValidateModelObject(&Person4{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person5")

	type Item5 struct {
		Value string `tfschema:"value"`
	}

	type Embedded5 []Item5

	type Person5 struct {
		Name string `tfschema:"name"`

		Embedded5
	}

	// Embedded model must not be a block / slice of structs
	if err := ValidateModelObject(&Person5{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}
}

func TestValidateNestedEmbeddedObjectValid(t *testing.T) {
	type Embedded struct {
		Age int `tfschema:"age"`
	}

	type Pet struct {
		Name string `tfschema:"name"`

		Embedded
	}

	type Person struct {
		Name string `tfschema:"name"`
		Pets []Pet  `tfschema:"pets"`
	}

	if err := ValidateModelObject(&Person{}); err != nil {
		t.Fatalf("error: %+v", err)
	}
}

func TestValidateNestedEmbeddedObjectInvalid(t *testing.T) {
	type Embedded struct {
		Age int
	}

	type Pet struct {
		Name string `tfschema:"name"`

		Embedded
	}

	type Person struct {
		Name string `tfschema:"name"`
		Pets []Pet  `tfschema:"pets"`
	}

	// Missing schema tag on embedded struct field within a nested block
	if err := ValidateModelObject(&Person{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}
}

func TestValidateNestedEmbeddedThreeLevelsDeepValid(t *testing.T) {
	type BaseEmbedded struct {
		Material string `tfschema:"material"`
	}

	type ToyEmbedded struct {
		Colour string `tfschema:"colour"`

		BaseEmbedded
	}

	type Toy struct {
		Name string `tfschema:"name"`

		ToyEmbedded
	}

	type PetEmbedded struct {
		Toys []Toy `tfschema:"toys"`
	}

	type Pet struct {
		Name string `tfschema:"name"`

		PetEmbedded
	}

	type Person struct {
		Name string `tfschema:"name"`
		Pets []Pet  `tfschema:"pets"`
	}

	if err := ValidateModelObject(&Person{}); err != nil {
		t.Fatalf("error: %+v", err)
	}
}

func TestValidateNestedEmbeddedThreeLevelsDeepInvalid(t *testing.T) {
	t.Log("Person1 - missing struct tag")

	type BaseEmbedded1 struct {
		Material string
	}

	type ToyEmbedded1 struct {
		Colour string `tfschema:"colour"`

		BaseEmbedded1
	}

	type Toy1 struct {
		Name string `tfschema:"name"`

		ToyEmbedded1
	}

	type PetEmbedded1 struct {
		Toys []Toy1 `tfschema:"toys"`
	}

	type Pet1 struct {
		Name string `tfschema:"name"`

		PetEmbedded1
	}

	type Person1 struct {
		Name string `tfschema:"name"`
		Pets []Pet1 `tfschema:"pets"`
	}

	// Missing schema tag on a field of an embedded model, which is itself embedded, three levels deep
	if err := ValidateModelObject(&Person1{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person2 - shadowed by parent field")

	type BaseEmbedded2 struct {
		Name string `tfschema:"base_name"`
	}

	type ToyEmbedded2 struct {
		Colour string `tfschema:"colour"`

		BaseEmbedded2
	}

	type Toy2 struct {
		Name string `tfschema:"name"`

		ToyEmbedded2
	}

	type PetEmbedded2 struct {
		Toys []Toy2 `tfschema:"toys"`
	}

	type Pet2 struct {
		Name string `tfschema:"name"`

		PetEmbedded2
	}

	type Person2 struct {
		Name string `tfschema:"name"`
		Pets []Pet2 `tfschema:"pets"`
	}

	// Embedded field `BaseEmbedded2.Name` is shadowed by `Toy2.Name`, three levels deep
	if err := ValidateModelObject(&Person2{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person3 - non-struct embedded type")

	type BaseEmbedded3 string

	type ToyEmbedded3 struct {
		Colour string `tfschema:"colour"`

		BaseEmbedded3
	}

	type Toy3 struct {
		Name string `tfschema:"name"`

		ToyEmbedded3
	}

	type PetEmbedded3 struct {
		Toys []Toy3 `tfschema:"toys"`
	}

	type Pet3 struct {
		Name string `tfschema:"name"`

		PetEmbedded3
	}

	type Person3 struct {
		Name string `tfschema:"name"`
		Pets []Pet3 `tfschema:"pets"`
	}

	// Embedded model is not a struct, three levels deep
	if err := ValidateModelObject(&Person3{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}
}

func TestValidateConflictingFieldsValid(t *testing.T) {
	type Person struct {
		Name    string `tfschema:"name,removedInNextMajorVersion"`
		NewName string `tfschema:"name,addedInNextMajorVersion"`
	}

	if err := ValidateModelObject(&Person{}); err != nil {
		t.Fatalf("error: %+v", err)
	}
}

func TestValidateConflictingFieldsInvalid(t *testing.T) {
	t.Log("Person1")

	type Person1 struct {
		Name      string `tfschema:"name"`
		OtherName string `tfschema:"name"`
	}

	// Two fields specify the same `tfschema` path
	if err := ValidateModelObject(&Person1{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person2")

	type Person2 struct {
		Name      string `tfschema:"name,removedInNextMajorVersion"`
		OtherName string `tfschema:"name,removedInNextMajorVersion"`
	}

	// Two fields specify the same `tfschema` path, both marked `removedInNextMajorVersion`
	if err := ValidateModelObject(&Person2{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}
}

func TestValidateConflictingEmbeddedFieldsInvalid(t *testing.T) {
	t.Log("Person1 - shadowed by parent field")

	type Embedded1 struct {
		Name string `tfschema:"embedded_name"`
	}

	type Person1 struct {
		Name string `tfschema:"name"`

		Embedded1
	}

	// Embedded field `Embedded1.Name` is shadowed by `Person1.Name`
	if err := ValidateModelObject(&Person1{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person2 - ambiguous between embedded models")

	type Embedded2A struct {
		Age int `tfschema:"age_a"`
	}

	type Embedded2B struct {
		Age int `tfschema:"age_b"`
	}

	type Person2 struct {
		Name string `tfschema:"name"`

		Embedded2A
		Embedded2B
	}

	// Embedded fields `Embedded2A.Age` and `Embedded2B.Age` are ambiguous, so both are hidden
	if err := ValidateModelObject(&Person2{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person3 - same `tfschema` path as parent field")

	type Embedded3 struct {
		EmbeddedName string `tfschema:"name"`
	}

	type Person3 struct {
		Name string `tfschema:"name"`

		Embedded3
	}

	// Embedded field specifies the same `tfschema` path as a parent field
	if err := ValidateModelObject(&Person3{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}

	t.Log("Person4 - shadowed within a nested block")

	type Embedded4 struct {
		Name string `tfschema:"embedded_name"`
	}

	type Pet4 struct {
		Name string `tfschema:"name"`

		Embedded4
	}

	type Person4 struct {
		Name string `tfschema:"name"`
		Pets []Pet4 `tfschema:"pets"`
	}

	// Embedded field `Embedded4.Name` is shadowed by `Pet4.Name` within a nested block
	if err := ValidateModelObject(&Person4{}); err == nil {
		t.Fatalf("expected an error but didn't get one")
	}
}
