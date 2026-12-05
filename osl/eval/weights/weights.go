package weights

/* weights.h */

type Weights struct {
	values []int8
	dim    int
}

func NewWeights(idim int) *Weights {
	return &Weights{
		values: make([]int8, idim),
		dim:    idim,
	}
}

func (w *Weights) ResetDimension(new_dim int) {
	w.dim = new_dim
	new_values := make([]int8, new_dim)
	copy(new_values, w.values)
	w.values = new_values
}

func (w *Weights) Value(index int) int {
	// assert(index < dim);
	return int(w.values[index])
}

func (w *Weights) Dimension() int {
	return w.dim
}

func (w *Weights) SetValue(index int, v int) {
	// assert(index < dim);
	w.values[index] = int8(v)
}

/* vim: set ts=4 sw=4 ft=go : */
