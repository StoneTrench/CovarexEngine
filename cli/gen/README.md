# Binding generator

Reads the `.abi` abi declaration file, and uses the embedded templates to generate bindings for the target language.

Functions cannot be sent over the wire. Generics evaluate into their raw body, so its best to wrap them in a named type declaration.

## Usage

```sh
gen -l go -s ./env.abi -o ./out/
```

## Behaviour

Steps:
1. Parse the input `.abi` file
1. Collect function and type declarations, and evaluate generics
1. Build IR (intermediate representation)
1. Apply the chosen templates to the IR
1. Write the generated bindings

## Syntax

A custom syntax highlighter extension can be found in this repository [here](/cli/gen/vscode-extension/). Just install `covarex-engine-abi-0.0.1.vsix` or build it yourself with `build.sh` as long as you have the required dependencies (there's comments in `build.sh`).

```
module lib_abi_math {
	type Vec3<T> struct { 
		X T
		Y T
		Z T
	}
	type Color<T> struct{ 
		R T
		G T
		B T
		A T
	}
	type AABB struct {
		Offset Vec3<f32>
		Scale Vec3<f32>
	}
}

module env {
	fn log-info(msg string)
	fn log-warn(msg string)
	fn log-error(msg string)

	fn config-set-int(name string, value i64)
	fn config-set-float(name string, value f64)
	fn config-set-string(name string, value string)

	fn config-get-int(name string)(value i64)
	fn config-get-float(name string)(value f64)
	fn config-get-string(name string)(value string)
}

module resources {
	import lib_abi_math
	
	type BlockType struct {
		Name string
		Color Color<u8>
		IsSolid bool
		Collision []AABB
		ModelIdentifier string
	}

	fn reg-add-block(block BlockType)(namespaceid Result<string, string>)
	fn reg-get-block(namespaceid string)(block Result<BlockType, string>)
	fn append-lang(name string)(err Option<string>)
}
```

# Intermediate Representation (IR)

The `guest.tmpl` and `host.tmpl` entrypoint templates should be called `main`.

## Helper functions

These convert a string in any case to the given case.

- `ToCamelCase`
- `ToPascalCase`
- `ToSnakeCase`
- `ToScreamingSnakeCase`
- `ToKebabCase`
- `ToScreamingKebabCase`
- `ToTrainCase`
- `ToFlatCase`
- `ToScreamingFlatCase`

## IR Module

- `Name`: `string`
- `Types`: [`[]Name`](#ir-name-or-typefield)
- `Guest`: [`[]FuncDecl`](#ir-funcdecl)
- `Host`: [`[]FuncDecl`](#ir-funcdecl)

## IR FuncDecl

- `Module`: [`*Module`](#ir-module)
- `Name`: `string`
- `Input`: [`[]Name`](#ir-name-or-typefield)
- `Output`: [`[]Name`](#ir-name-or-typefield)
- `OutputAsStruct`: [`*Type`](#ir-type)
- `AbiMode`: [`AbiMode`](#ir-abi-mode)

- `WriteBuffer`: [`Name`](#ir-name-or-typefield)
- `ReadBuffer`: [`Name`](#ir-name-or-typefield)

- `Block`: [`[]Instr`](#ir-instr)

## IR Abi Mode

| `AbiMode`           | Value        | Description                                    |
|---------------------|--------------|------------------------------------------------|
| `AbiMode_ReadWrite` | `read_write` | Binding (Func) has both inputs and outputs. Wire should get all 4 arguments (input pointer, input size, output pointer pointer, output size pointer).    |
| `AbiMode_Read`      | `read`       | Binding (Func) only has outputs. Wire should get only 2 arguments (output pointer pointer, output size pointer).               |
| `AbiMode_Write`     | `write`      | Binding (Func) only has inputs. Wire should get only 2 arguments (input pointer, input size).                |
| `AbiMode_Void`      | `void`       | Binding (Func) has neither inputs nor outputs. Wire should get no arguments.   |

## IR Instr

- `Func`: [`*FuncDecl`](#ir-funcdecl)
- `Kind`: [`InstrKind`](#ir-instrkind)
- `Index`: `int` Index of the instruction in the block.
- `Args`: [`[]Argument`](#ir-argument)

## IR InstrKind

| `InstrKind`             | Value            | Argument signature                                 | Description                                    |
|-------------------------|------------------|----------------------------------------------------|------------------------------------------------|
| `InstrCall`             | `call`           | `<fn:string,Name> <in:[]Name> <out:[]Name>`        | Calls a function.                              |
| `InstrCallWire`         | `call_wire`      | `<in_buf:Name> <out_buf:Name>`                     | Calls the host, mode is dictated by `AbiMode`. |
| `InstrStructGet`        | `struct_get`     | `<struct:Name> <field:string> <out:Name>`          |                                                |
| `InstrStructSet`        | `struct_set`     | `<struct:Name> <field:string> <in:Name>`           |                                                |
| `InstrArrayGet`         | `array_get`      | `<array:Name> <index:Name> <out:Name>`             |                                                |
| `InstrArraySet`         | `array_set`      | `<array:Name> <index:Name> <in:Name>`              |                                                |
| `InstrSliceLength`      | `slice_length`   | `<slice:Name> <out:Name>`                          |                                                |
| `InstrSliceGet`         | `slice_get`      | `<array:Name> <index:Name> <out:Name>`             |                                                |
| `InstrSliceSet`         | `slice_set`      | `<array:Name> <index:Name> <in:Name>`              |                                                |
| `InstrStmtIf`           | `stmt_if`        | `<cond:Name> <body:[]Instr> <else:[]Instr>`                       |                                                |
| `InstrStmtFor`          | `stmt_for`       | `<index:Name> <count:Name,integer> <body:[]Instr>` |                                                |
| `InstrStmtValueNew`     | `value_new`      | `<out:Name>`                                       |                                                |
| `InstrStmtValueNewSize` | `value_new_size` | `<out:Name> <size:Name>`                           |                                                |
| `InstrEnumTagGet`       | `enum_tag_get`   | `<enum:Name> <out:Name>`                           |                                                |
| `InstrEnumTagSet`       | `enum_tag_set`   | `<enum:Name> <in:Name>`                            |                                                |

## IR Argument

- `Kind`: [`ArgKind`](#ir-argkind)
- `Args`: [`[]Argument`](#ir-argument)
- `Block`: [`[]Instr`](#ir-instr)
- `Name`: `string`
- `Integer`: `int`
- `Type`: [`*Type`](#ir-type)

## IR ArgKind

| `ArgKind`        | Value     | Field        | Description               |
|------------------|-----------|--------------|---------------------------|
| `ArgKindArgs`    | `args`    | `Args`       | List of nested arguments. |
| `ArgKindBlock`   | `block`   | `Block`      | List of instructions.     |
| `ArgKindName`    | `name`    | `Name, Type` | Name and type of a value. |
| `ArgKindString`  | `string`  | `Name`       | String literal.           |
| `ArgKindInteger` | `integer` | `Integer`    | Integer literal.          |
| `ArgKindType`    | `type`    | `Type`       | Type reference.           |
| `ArgKindNil`     | `nil`     |              | No value.                 |

## IR Name or TypeField

- `Name`: `string`
- `Type`: [`*Type`](#ir-type)

## IR Type

- `Kind`: [`TypeKind`](#ir-typekind)
- `Name`: `string`
- `Type0`: [`*Type`](#ir-type)
- `Type1`: [`*Type`](#ir-type)
- `Count`: `int`
- `Fields`: [`[]TypeField`](#ir-name-or-typefield)
- `Inputs`: [`[]TypeField`](#ir-name-or-typefield)
- `Outputs`: [`[]TypeField`](#ir-name-or-typefield)
- `Variants`: `[]string`

| Type                | `Name` | `Type0` | `Type1` | `Fields` | `Variants` | `Count` | `Inputs` | `Outputs` |
|---------------------|--------|---------|---------|----------|------------|---------|----------|-----------|
| `TypeKindIdent`     | x      | x       |         |          |            |         |          |           |
| `TypeKindAnonymous` | x      |         |         |          |            |         |          |           |
| `TypeKindResult`    |        | x       | x       |          |            |         |          |           |
| `TypeKindOption`    |        | x       |         |          |            |         |          |           |
| `TypeKindStruct`    |        |         |         | x        |            |         |          |           |
| `TypeKindEnum`      | x      | x       |         |          | x          |         |          |           |
| `TypeKindArray`     |        | x       |         |          |            | x       |          |           |
| `TypeKindSlice`     |        | x       |         |          |            |         |          |           |
| `TypeKindFunc`      |        |         |         |          |            |         | x        | x         |

## IR TypeKind

These are the kinds of types that the ir uses.

| `TypeKind`          | Value           | Description                                            |
|---------------------|-----------------|--------------------------------------------------------|
| `TypeKindVoid`      | `void`          | Type that does nothing.                                |
| `TypeKindBuffer`    | `buffer`        | Buffer. Cannot be encoded.                             |
| `TypeKindU8`        | `u8`            | Unsigned 8-bit integer.                                |
| `TypeKindU16`       | `u16`           | Unsigned 16-bit integer.                               |
| `TypeKindU32`       | `u32`           | Unsigned 32-bit integer.                               |
| `TypeKindU64`       | `u64`           | Unsigned 64-bit integer.                               |
| `TypeKindI8`        | `i8`            | Signed 8-bit integer.                                  |
| `TypeKindI16`       | `i16`           | Signed 16-bit integer.                                 |
| `TypeKindI32`       | `i32`           | Signed 32-bit integer.                                 |
| `TypeKindI64`       | `i64`           | Signed 64-bit integer.                                 |
| `TypeKindF32`       | `f32`           | 32-bit floating-point number.                          |
| `TypeKindF64`       | `f64`           | 64-bit floating-point number.                          |
| `TypeKindBool`      | `bool`          | Boolean value.                                         |
| `TypeKindString`    | `string`        | String value.                                          |
| `TypeKindUsize`     | `usize`         | Platform-sized unsigned integer.                       |
| `TypeKindIdent`     | `ident`         | Type depends on the associated body.                   |
| `TypeKindAnonymous` | `ident_unknown` | Anonymous type. Cannot be encoded.                     |
| `TypeKindResult`    | `result`        | Flag and raw byte union of success and failure values. |
| `TypeKindOption`    | `option`        | Flag and storage space for an optional value.          |
| `TypeKindStruct`    | `struct`        | Collection of individual fields.                       |
| `TypeKindEnum`      | `enum`          | Enumeration represented by a raw tag.                  |
| `TypeKindArray`     | `array`         | Fixed-size collection.                                 |
| `TypeKindSlice`     | `slice`         | Dynamic-size collection.                               |
| `TypeKindFunc`      | `func`          | Function type. Cannot be encoded.                      |

## IR Buffer helper functions

These are referenced by `InstrCall`. They have to be implemented in the host and guest.

- `BufferWriteU8 (<buf:Name> <value:Name>) ()`
- `BufferWriteU16 (<buf:Name> <value:Name>) ()`
- `BufferWriteU32 (<buf:Name> <value:Name>) ()`
- `BufferWriteU64 (<buf:Name> <value:Name>) ()`
- `BufferWriteI8 (<buf:Name> <value:Name>) ()`
- `BufferWriteI16 (<buf:Name> <value:Name>) ()`
- `BufferWriteI32 (<buf:Name> <value:Name>) ()`
- `BufferWriteI64 (<buf:Name> <value:Name>) ()`
- `BufferWriteF32 (<buf:Name> <value:Name>) ()`
- `BufferWriteF64 (<buf:Name> <value:Name>) ()`

- `BufferWriteBool (<buf:Name> <value:Name>) ()`
- `BufferWriteString (<buf:Name> <value:Name>) ()`
- `BufferWriteUsize (<buf:Name> <value:Name>) ()`

- `BufferReadU8 (<buf:Name>) (<value:Name>)`
- `BufferReadU16 (<buf:Name>) (<value:Name>)`
- `BufferReadU32 (<buf:Name>) (<value:Name>)`
- `BufferReadU64 (<buf:Name>) (<value:Name>)`
- `BufferReadI8 (<buf:Name>) (<value:Name>)`
- `BufferReadI16 (<buf:Name>) (<value:Name>)`
- `BufferReadI32 (<buf:Name>) (<value:Name>)`
- `BufferReadI64 (<buf:Name>) (<value:Name>)`
- `BufferReadF32 (<buf:Name>) (<value:Name>)`
- `BufferReadF64 (<buf:Name>) (<value:Name>)`

- `BufferReadBool (<buf:Name>) (<value:Name>)`
- `BufferReadString (<buf:Name>) (<value:Name>)`
- `BufferReadUsize (<buf:Name>) (<value:Name>)`

## Wire format

| Type                | Syntax          | Layout                                                |
|---------------------|-----------------|-------------------------------------------------------|
| `TypeKindVoid`      | `void`          | Empty, no data.                                       |
| `TypeKindBuffer`    | `buffer`        | Not serializable.                                     |
| `TypeKindU8`        | `u8`            | `u8`.                                                 |
| `TypeKindU16`       | `u16`           | `u16` LE.                                             |
| `TypeKindU32`       | `u32`           | `u32` LE.                                             |
| `TypeKindU64`       | `u64`           | `u64` LE.                                             |
| `TypeKindI8`        | `i8`            | `i8` two’s complement.                                |
| `TypeKindI16`       | `i16`           | `i16` two’s complement, LE.                           |
| `TypeKindI32`       | `i32`           | `i32` two’s complement, LE.                           |
| `TypeKindI64`       | `i64`           | `i64` two’s complement, LE.                           |
| `TypeKindF32`       | `f32`           | IEEE 754, LE.                                         |
| `TypeKindF64`       | `f64`           | IEEE 754, LE.                                         |
| `TypeKindBool`      | `bool`          | `u8`: `0` = false, `1` = true.                        |
| `TypeKindString`    | `string`        | `u32` byte length + UTF-8 bytes.                      |
| `TypeKindUsize`     | `usize`         | `u64` LE.                                             |
| `TypeKindIdent`     | `ident`         | Layout of the referenced type.                        |
| `TypeKindAnonymous` | `ident_unknown` | Not serializable.                                     |
| `TypeKindResult`    | `Result<T, E>`  | `u8` tag (`0` = `T`, `1` = `E`) + selected payload.   |
| `TypeKindOption`    | `Option<T>`     | `u8` tag (`0` = none, `1` = some) + `T` if present.   |
| `TypeKindStruct`    | `struct`        | Fields sequentially in declaration order, no padding. |
| `TypeKindEnum`      | `enum`          | `u32` variant index (zero-based).                     |
| `TypeKindArray`     | `[N]T`          | Exactly `N` consecutive `T` values, no length prefix. |
| `TypeKindSlice`     | `[]T`           | `u32` element count + consecutive `T` values.         |
| `TypeKindFunc`      | `func`          | Not serializable.                                     |
