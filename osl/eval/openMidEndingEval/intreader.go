package OpenMidEndingEval

import (
	"encoding/binary"
	"io"
)

type IntReader interface {
	HasNext() bool
	Read() int
	Failed() bool
}

type IntIOReader struct {
	is          io.Reader
	nextVal     int
	nextIsValid bool
	failed_flag bool
}

func NewIntReader(is_ io.Reader) IntReader {
	return &IntIOReader{
		is:          is_,
		nextVal:     0,
		nextIsValid: false,
		failed_flag: false,
	}
}

func (r *IntIOReader) HasNext() bool {
	if r.nextIsValid {
		return true
	}
	if err := binary.Read(r.is, binary.LittleEndian, &r.nextVal); err != nil {
		r.nextIsValid = false
	} else {
		r.nextIsValid = true
	}
	return r.nextIsValid
}

func (r *IntIOReader) Read() int {
	if !r.HasNext() {
		r.failed_flag = true
		return 0
	}
	r.nextIsValid = false
	return r.nextVal
}

func (r *IntIOReader) Failed() bool {
	return r.failed_flag
}

/* vim: set ts=4 sw=4 ft=go : */
