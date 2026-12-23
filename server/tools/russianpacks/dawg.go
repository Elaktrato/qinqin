package main

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// A DAWG as the dawgdic library writes it and the DAWG and DAWG-Python
// packages read it (pymorphy's words.dawg): the dictionary (a count, then
// that many uint32 units of a double array) and the guide (a count, then two
// bytes per unit: the label of a unit's first child and of its next sibling),
// both little-endian. Keys are bytes; a BytesDAWG's key is the word, 0x01 and
// its value in base64.
type dawg struct {
	units []uint32
	guide []byte
}

const (
	dawgHasLeaf   = 1 << 8
	dawgExtension = 1 << 9
	dawgIsLeaf    = 1 << 31
)

func readDAWG(b []byte) (*dawg, error) {
	if len(b) < 4 {
		return nil, errors.New("too short for a DAWG")
	}
	n := int(binary.LittleEndian.Uint32(b))
	at := 4 + 4*n
	if n == 0 || at+4 > len(b) {
		return nil, fmt.Errorf("a dictionary of %d units does not fit in %d bytes", n, len(b))
	}
	d := &dawg{units: make([]uint32, n)}
	for i := range d.units {
		d.units[i] = binary.LittleEndian.Uint32(b[4+4*i:])
	}
	g := int(binary.LittleEndian.Uint32(b[at:]))
	if g != n || at+4+2*g > len(b) {
		return nil, fmt.Errorf("the guide has %d units for a dictionary of %d", g, n)
	}
	d.guide = b[at+4 : at+4+2*g]
	return d, nil
}

func dawgOffset(u uint32) uint32 { return (u >> 10) << ((u & dawgExtension) >> 6) }

// follow is the unit reached from index by label, or false.
func (d *dawg) follow(label byte, index uint32) (uint32, bool) {
	next := index ^ dawgOffset(d.units[index]) ^ uint32(label)
	if int(next) >= len(d.units) || d.units[next]&(dawgIsLeaf|0xFF) != uint32(label) {
		return 0, false
	}
	return next, true
}

func (d *dawg) hasValue(index uint32) bool { return d.units[index]&dawgHasLeaf != 0 }

// each calls fn with every key, in byte order (the guide's walk, as
// DAWG-Python's Completer does it).
func (d *dawg) each(fn func(key []byte) error) error {
	var key []byte
	var walk func(index uint32) error
	walk = func(index uint32) error {
		if d.hasValue(index) {
			if err := fn(key); err != nil {
				return err
			}
		}
		for label := d.guide[2*index]; label != 0; {
			next, ok := d.follow(label, index)
			if !ok {
				return fmt.Errorf("the guide's label %#x does not follow from unit %d", label, index)
			}
			key = append(key, label)
			if err := walk(next); err != nil {
				return err
			}
			key = key[:len(key)-1]
			label = d.guide[2*next+1]
		}
		return nil
	}
	return walk(0)
}
