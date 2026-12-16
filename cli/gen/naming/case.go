package naming

type Case uint8

const (
	// CamelCase: myExampleName
	CamelCase Case = iota

	// PascalCase: MyExampleName
	PascalCase

	// SnakeCase: my_example_name
	SnakeCase

	// ScreamingSnakeCase: MY_EXAMPLE_NAME
	ScreamingSnakeCase

	// KebabCase: my-example-name
	KebabCase

	// ScreamingKebabCase: MY-EXAMPLE-NAME
	ScreamingKebabCase

	// TrainCase: My-Example-Name
	TrainCase

	// FlatCase: myexamplename
	FlatCase

	// ScreamingFlatCase: MYEXAMPLENAME
	ScreamingFlatCase
)
