package osl

// PositionKeyForTest exposes positionKey to external test packages so its
// USI dialect can be pinned against usi.ShowPosition (which osl cannot
// import).
func PositionKeyForTest(state *NumEffectState) string {
	return positionKey(state)
}
