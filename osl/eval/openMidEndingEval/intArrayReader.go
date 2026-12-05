package OpenMidEndingEval

type IntArrayReader struct {
	cur   int
	array []int
}

func NewIntArrayReader(a []int) IntReader {
	return &IntArrayReader{
		cur:   0,
		array: a,
	}
}

func (a *IntArrayReader) HasNext() bool {
	return a.cur < len(a.array)
}

func (a *IntArrayReader) Failed() bool {
	return false
}

func (a *IntArrayReader) Read() int {
	ret := a.array[a.cur]
	a.cur++
	return ret
}

/* vim: set ts=4 sw=4 ft=go : */
