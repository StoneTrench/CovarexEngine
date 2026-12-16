// Package naming has conversion functions to turn identifiers into different cases.
package naming

func Convert(s string, style Case) string {
	return Emit(Parse(s), style)
}

// ToCamelCase converts s to to CamelCase.
// 	myExampleName
func ToCamelCase(s string) string {
	return Convert(s, CamelCase)
}

// ToPascalCase converts s to to PascalCase.
// 	MyExampleName
func ToPascalCase(s string) string {
	return Convert(s, PascalCase)
}

// ToSnakeCase converts s to to SnakeCase.
// 	my_example_name
func ToSnakeCase(s string) string {
	return Convert(s, SnakeCase)
}

// ToScreamingSnakeCase converts s to to ScreamingSnakeCase.
// 	MY_EXAMPLE_NAME
func ToScreamingSnakeCase(s string) string {
	return Convert(s, ScreamingSnakeCase)
}

// ToKebabCase converts s to to KebabCase.
// 	my-example-name
func ToKebabCase(s string) string {
	return Convert(s, KebabCase)
}

// ToScreamingKebabCase converts s to to ScreamingKebabCase.
// 	MY-EXAMPLE-NAME
func ToScreamingKebabCase(s string) string {
	return Convert(s, ScreamingKebabCase)
}

// ToTrainCase converts s to to TrainCase.
// 	My-Example-Name
func ToTrainCase(s string) string {
	return Convert(s, TrainCase)
}

// ToFlatCase converts s to to FlatCase.
// 	myexamplename
func ToFlatCase(s string) string {
	return Convert(s, FlatCase)
}

// ToScreamingFlatCase converts s to to ScreamingFlatCase.
// 	MYEXAMPLENAME
func ToScreamingFlatCase(s string) string {
	return Convert(s, ScreamingFlatCase)
}
