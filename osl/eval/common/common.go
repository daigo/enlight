package common

const (
	NStages      = 4
	EvalStages   = 4
	EndgameIndex = EvalStages - 1
)

var (
	STAGES = [4]int{0, 1, 2, EndgameIndex}
)

/* vim: set ts=4 sw=4 ft=go : */
