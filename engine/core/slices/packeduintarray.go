package slices

import (
	"errors"
	"fmt"
	"iter"
	"math/bits"

	"golang.org/x/exp/constraints"
)

var (
	ErrIndexOutside = errors.New("index outside the bounds of the array")
	ErrBitsTooLarge = errors.New("cannot store elements larger than 64 bits")
	ErrBitsTooSmall = errors.New("cannot store elements smaller than 0 bits")
)

type PackedUIntArray[T constraints.Unsigned] struct {
	bits         int
	count        int
	valuesPerElm int
	mask         uint64
	data         []uint64
}

func (p *PackedUIntArray[T]) InitSize(bits int, size int) *PackedUIntArray[T] {
	p.bits = 0
	p.count = 0
	p.valuesPerElm = 0
	p.mask = 0
	p.data = nil

	if (bits <= 0) || (bits > 64) || (size <= 0) {
		return p
	}
	// totalbits := (size * bits)

	/*
		t = s*b
		e = 64/b
		b = 64/e
		w = ceil(t/64)
		w = ceil((s*(64/e))/64)
		w = ceil((s*(1/e)))
		w = ceil(s/e)
		w = 1+((s-1)/e)
	*/

	p.bits = bits
	p.count = size
	p.valuesPerElm = 64 / p.bits
	if p.bits == 64 {
		p.mask = ^uint64(0)
	} else {
		p.mask = (1 << bits) - 1
	}
	// p.data = make([]uint64, 1+((totalbits-1)/64))
	words := 1 + ((size - 1) / p.valuesPerElm)
	p.data = make([]uint64, words)

	return p
}
func (p *PackedUIntArray[T]) InitData(bits int, data []T) *PackedUIntArray[T] {
	p.InitSize(bits, len(data))
	for i := range uint64(p.count) {
		setUnsafe(p.data, i, uint64(data[i]), uint64(p.valuesPerElm), uint64(p.bits), uint64(p.mask))
	}
	return p
}

func (p *PackedUIntArray[T]) Len() int {
	return p.count
}
func (p *PackedUIntArray[T]) Pairs() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i := range p.count {
			v := getUnsafe(p.data, uint64(i), uint64(p.valuesPerElm), uint64(p.bits), uint64(p.mask))
			if !yield(i, T(v)) {
				return
			}
		}
	}
}
func (p *PackedUIntArray[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := range p.count {
			v := getUnsafe(p.data, uint64(i), uint64(p.valuesPerElm), uint64(p.bits), uint64(p.mask))
			if !yield(T(v)) {
				return
			}
		}
	}
}

func getIndexShift(i, valuesPerElm, bits uint64) (idx, shft uint64) {
	idx = i / valuesPerElm
	mod := i % valuesPerElm
	shft = mod * bits

	return idx, shft
}
func getUnsafe(data []uint64, i, valuesPerElm, bits, mask uint64) uint64 {
	index, shft := getIndexShift(i, valuesPerElm, bits)
	long := data[index]

	return ((long >> shft) & mask)
}
func setUnsafe(data []uint64, i, v, valuesPerElm, bits, mask uint64) {
	index, shft := getIndexShift(i, valuesPerElm, bits)
	long := data[index]

	inverse := ^(mask << shft)
	value := (v & mask) << shft
	data[index] = (long & inverse) | value
}

func (p *PackedUIntArray[T]) Resize(bits int) error {
	if bits > 64 {
		return ErrBitsTooLarge
	}
	if bits <= 0 {
		return ErrBitsTooSmall
	}

	if p.count == 0 {
		p.InitSize(bits, p.Len())
	} else {
		olddata := p.data
		oldvalPerElm := uint64(p.valuesPerElm)
		oldBits := uint64(p.bits)
		oldMask := uint64(p.mask)
		p.InitSize(bits, p.Len())

		for i := range uint64(p.count) {
			v := getUnsafe(olddata, i, oldvalPerElm, oldBits, oldMask)
			setUnsafe(p.data, i, v, uint64(p.valuesPerElm), uint64(p.bits), uint64(p.mask))
		}
	}

	return nil
}

func (p *PackedUIntArray[T]) Get(i int) (T, error) {
	var NA T
	if i < 0 || i >= int(p.count) {
		return NA, fmt.Errorf("index %d: %w", i, ErrIndexOutside)
	}
	return T(getUnsafe(p.data, uint64(i), uint64(p.valuesPerElm), uint64(p.bits), uint64(p.mask))), nil
}
func (p *PackedUIntArray[T]) SetClamp(i int, v T) error {
	if i < 0 || i >= int(p.count) {
		return fmt.Errorf("index %d: %w", i, ErrIndexOutside)
	}
	setUnsafe(p.data, uint64(i), uint64(v), uint64(p.valuesPerElm), uint64(p.bits), uint64(p.mask))
	return nil
}
func (p *PackedUIntArray[T]) Set(i int, v T) error {
	if i < 0 || i >= int(p.count) {
		return fmt.Errorf("index %d: %w", i, ErrIndexOutside)
	}

	value := uint64(v)
	if value > uint64(p.mask) {
		err := p.Resize(64 - bits.LeadingZeros64(value))
		if err != nil {
			return err
		}
	}
	// ! REMEMBER TO USE THE NEW MASK
	setUnsafe(p.data, uint64(i), value, uint64(p.valuesPerElm), uint64(p.bits), uint64(p.mask))
	return nil
}
