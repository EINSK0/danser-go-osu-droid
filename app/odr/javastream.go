package odr

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// javaStream is a minimal reader for the subset of the Java Object Serialization
// stream protocol that osu!droid uses when writing replays (Replay.java).
// Primitives live inside TC_BLOCKDATA / TC_BLOCKDATALONG blocks, objects are
// TC_STRING / TC_LONGSTRING / TC_REFERENCE / TC_NULL / simple TC_OBJECT.
type javaStream struct {
	b       []byte
	p       int
	blk     []byte
	handles []any
}

const (
	tcNull          = 0x70
	tcReference     = 0x71
	tcClassDesc     = 0x72
	tcObject        = 0x73
	tcString        = 0x74
	tcEndBlockData  = 0x78
	tcBlockData     = 0x77
	tcLongString    = 0x7C
	tcBlockDataLong = 0x7A
	baseHandle      = 0x7E0000
)

// javaObject is a deserialized plain object with primitive fields only.
type javaObject struct {
	Class  string
	Fields map[string]any
}

func newJavaStream(b []byte) (*javaStream, error) {
	if len(b) < 4 || b[0] != 0xAC || b[1] != 0xED {
		return nil, errors.New("odr: not a Java serialization stream")
	}
	return &javaStream{b: b, p: 4}, nil
}

func (s *javaStream) raw(n int) ([]byte, error) {
	if n < 0 || s.p+n > len(s.b) {
		return nil, errors.New("odr: unexpected end of data")
	}
	v := s.b[s.p : s.p+n]
	s.p += n
	return v, nil
}

func (s *javaStream) byte1() (byte, error) {
	v, err := s.raw(1)
	if err != nil {
		return 0, err
	}
	return v[0], nil
}

func (s *javaStream) prim(n int) ([]byte, error) {
	for len(s.blk) < n {
		t, err := s.byte1()
		if err != nil {
			return nil, err
		}
		var l int
		switch t {
		case tcBlockData:
			v, err := s.byte1()
			if err != nil {
				return nil, err
			}
			l = int(v)
		case tcBlockDataLong:
			v, err := s.raw(4)
			if err != nil {
				return nil, err
			}
			l = int(int32(binary.BigEndian.Uint32(v)))
		default:
			return nil, fmt.Errorf("odr: expected block data, got 0x%x at %d", t, s.p-1)
		}
		chunk, err := s.raw(l)
		if err != nil {
			return nil, err
		}
		s.blk = append(s.blk, chunk...)
	}
	v := s.blk[:n]
	s.blk = s.blk[n:]
	return v, nil
}

func (s *javaStream) Int() (int32, error) {
	v, err := s.prim(4)
	if err != nil {
		return 0, err
	}
	return int32(binary.BigEndian.Uint32(v)), nil
}

func (s *javaStream) Long() (int64, error) {
	v, err := s.prim(8)
	if err != nil {
		return 0, err
	}
	return int64(binary.BigEndian.Uint64(v)), nil
}

func (s *javaStream) Short() (int16, error) {
	v, err := s.prim(2)
	if err != nil {
		return 0, err
	}
	return int16(binary.BigEndian.Uint16(v)), nil
}

func (s *javaStream) Byte() (int8, error) {
	v, err := s.prim(1)
	if err != nil {
		return 0, err
	}
	return int8(v[0]), nil
}

func (s *javaStream) Bool() (bool, error) {
	v, err := s.Byte()
	return v != 0, err
}

func (s *javaStream) Float() (float32, error) {
	v, err := s.prim(4)
	if err != nil {
		return 0, err
	}
	return math.Float32frombits(binary.BigEndian.Uint32(v)), nil
}

func (s *javaStream) Bytes(n int) ([]byte, error) {
	return s.prim(n)
}

func (s *javaStream) utf() (string, error) {
	l, err := s.raw(2)
	if err != nil {
		return "", err
	}
	v, err := s.raw(int(binary.BigEndian.Uint16(l)))
	return string(v), err
}

// Object reads the next object: a string, nil, or a *javaObject.
func (s *javaStream) Object() (any, error) {
	if len(s.blk) > 0 {
		return nil, errors.New("odr: unread primitive data before object")
	}
	t, err := s.byte1()
	if err != nil {
		return nil, err
	}
	switch t {
	case tcNull:
		return nil, nil
	case tcString:
		v, err := s.utf()
		s.handles = append(s.handles, v)
		return v, err
	case tcLongString:
		l, err := s.raw(8)
		if err != nil {
			return nil, err
		}
		v, err := s.raw(int(binary.BigEndian.Uint64(l)))
		s.handles = append(s.handles, string(v))
		return string(v), err
	case tcReference:
		v, err := s.raw(4)
		if err != nil {
			return nil, err
		}
		h := int(binary.BigEndian.Uint32(v)) - baseHandle
		if h < 0 || h >= len(s.handles) {
			return nil, errors.New("odr: bad handle")
		}
		return s.handles[h], nil
	case tcObject:
		return s.object()
	}
	return nil, fmt.Errorf("odr: unsupported type code 0x%x at %d", t, s.p-1)
}

func (s *javaStream) object() (*javaObject, error) {
	t, err := s.byte1()
	if err != nil {
		return nil, err
	}
	if t != tcClassDesc {
		return nil, fmt.Errorf("odr: unsupported class descriptor 0x%x", t)
	}
	name, err := s.utf()
	if err != nil {
		return nil, err
	}
	if _, err = s.raw(9); err != nil { // serialVersionUID + flags
		return nil, err
	}
	nf, err := s.raw(2)
	if err != nil {
		return nil, err
	}
	s.handles = append(s.handles, name)

	type field struct {
		t    byte
		name string
	}
	fields := make([]field, 0)
	for i := 0; i < int(binary.BigEndian.Uint16(nf)); i++ {
		ft, err := s.byte1()
		if err != nil {
			return nil, err
		}
		fn, err := s.utf()
		if err != nil {
			return nil, err
		}
		if ft == 'L' || ft == '[' {
			if _, err = s.Object(); err != nil {
				return nil, err
			}
		}
		fields = append(fields, field{ft, fn})
	}
	if e, err := s.byte1(); err != nil || e != tcEndBlockData {
		return nil, errors.New("odr: class annotations not supported")
	}
	if e, err := s.byte1(); err != nil || e != tcNull {
		return nil, errors.New("odr: superclasses not supported")
	}

	obj := &javaObject{Class: name, Fields: map[string]any{}}
	s.handles = append(s.handles, obj)

	for _, f := range fields {
		switch f.t {
		case 'I':
			v, err := s.raw(4)
			if err != nil {
				return nil, err
			}
			obj.Fields[f.name] = int32(binary.BigEndian.Uint32(v))
		default:
			return nil, fmt.Errorf("odr: unsupported field type %c", f.t)
		}
	}
	return obj, nil
}
