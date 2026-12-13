// Package naming has conversion functions to turn name cases into others.
package naming

func Convert(s string, style Case) string {
	return Emit(Parse(s), style)
}

func ToCamelCase(s string) string {
	return Convert(s, CamelCase)
}
func ToPascalCase(s string) string {
	return Convert(s, PascalCase)
}
func ToSnakeCase(s string) string {
	return Convert(s, SnakeCase)
}
func ToScreamingSnakeCase(s string) string {
	return Convert(s, ScreamingSnakeCase)
}
func ToKebabCase(s string) string {
	return Convert(s, KebabCase)
}
func ToScreamingKebabCase(s string) string {
	return Convert(s, ScreamingKebabCase)
}
func ToTrainCase(s string) string {
	return Convert(s, TrainCase)
}
func ToFlatCase(s string) string {
	return Convert(s, FlatCase)
}
func ToScreamingFlatCase(s string) string {
	return Convert(s, ScreamingFlatCase)
}
