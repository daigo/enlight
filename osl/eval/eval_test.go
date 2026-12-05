package eval

import "testing"

func TestProgressIndependentFeatureString(t *testing.T) {
	for _, tc := range []struct {
		feature ProgressIndependentFeature
		want    string
	}{
		{PIECE, "PIECE"},
		{BISHOP_EXCHANGE_SILVER_KING, "BISHOP_EXCHANGE_SILVER_KING"},
		{ENTER_KING_DEFENSE, "ENTER_KING_DEFENSE"},
		{KING25_EFFECT_ATTACK, "KING25_EFFECT_ATTACK"},
		{PIECE_PAIR, "PIECE_PAIR"},
		{PIECE_PAIR_KING, "PIECE_PAIR_KING"},
		{PROGRESS_INDEPENDENT_FEATURE_LIMIT, "PROGRESS_INDEPENDENT_FEATURE_LIMIT"},
	} {
		if got := tc.feature.String(); got != tc.want {
			t.Errorf("feature %d: got %q, want %q", tc.feature, got, tc.want)
		}
	}
}
