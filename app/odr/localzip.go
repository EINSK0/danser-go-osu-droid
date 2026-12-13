package odr

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"io"
)

// readFirstLocalEntry decompresses the first local file entry of a zip that
// has no central directory.
func readFirstLocalEntry(data []byte) ([]byte, error) {
	if !IsReplayArchive(data) || len(data) < 30 {
		return nil, errors.New("odr: not a zip entry")
	}
	method := binary.LittleEndian.Uint16(data[8:])
	nameLen := int(binary.LittleEndian.Uint16(data[26:]))
	extraLen := int(binary.LittleEndian.Uint16(data[28:]))
	start := 30 + nameLen + extraLen
	if start > len(data) {
		return nil, errors.New("odr: truncated zip entry")
	}
	body := data[start:]
	switch method {
	case 0:
		size := int(binary.LittleEndian.Uint32(data[18:]))
		if size == 0 || size > len(body) {
			return nil, errors.New("odr: unknown stored size")
		}
		return body[:size], nil
	case 8:
		return io.ReadAll(flate.NewReader(bytes.NewReader(body)))
	}
	return nil, errors.New("odr: unsupported zip method")
}
