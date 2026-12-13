package types

import (
	"fmt"
	"strings"
)

func (t *Type) String() string {
	if t == nil {
		return "<nil>"
	}

	switch t.Kind {
	case TypeKindVoid, TypeKindBuffer,
		TypeKindU8, TypeKindU16, TypeKindU32, TypeKindU64,
		TypeKindI8, TypeKindI16, TypeKindI32, TypeKindI64,
		TypeKindF32, TypeKindF64,
		TypeKindBool, TypeKindString, TypeKindUsize:
		return string(t.Kind)

	case TypeKindIdent:
		return fmt.Sprintf("ident(%q)", t.Name)

	case TypeKindAnonymous:
		return fmt.Sprintf("anonymous(%q)",
			t.Name,
		)

	case TypeKindResult:
		return fmt.Sprintf("result[%s,%s]",
			t.Type0,
			t.Type1,
		)

	case TypeKindOption:
		return fmt.Sprintf("option[%s]", t.Type0)

	case TypeKindStruct:
		return fmt.Sprintf("struct{%s}", formatFields(t.Fields))

	case TypeKindEnum:
		return fmt.Sprintf("enum[%s]%s",
			t.Name,
			formatVariants(t.Variants),
		)

	case TypeKindArray:
		return fmt.Sprintf("[%d]%s",
			t.Count,
			t.Type0,
		)

	case TypeKindSlice:
		return fmt.Sprintf("[]%s", t.Type0)

	case TypeKindFunc:
		return fmt.Sprintf("func(%s)(%s)",
			formatFields(t.Inputs),
			formatFields(t.Outputs),
		)

	default:
		return fmt.Sprintf("unknown(%q)", t.Kind)
	}
}

func formatFields(fields []TypeField) string {
	var b strings.Builder

	for i, field := range fields {
		if i > 0 {
			b.WriteString(",")
		}

		if field.Name != "" {
			fmt.Fprintf(&b, "%s:", field.Name)
		}

		fmt.Fprintf(&b, "%s", field.Type)
	}

	return b.String()
}
func formatVariants(variants []string) string {
	if len(variants) == 0 {
		return "{}"
	}

	return "{" + strings.Join(variants, ",") + "}"
}
