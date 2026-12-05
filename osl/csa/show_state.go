package csa

// Copyright (C) 2004 NABEYA Kenichi (aka nanami@2ch)
// Copyright (C) 2007-2026 Daigo Moriwaki
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program; if not, write to the Free Software
// Foundation, Inc., 59 Temple Place, Suite 330, Boston, MA  02111-1307  USA
//
// Modified on 2026-07-11. Adapted CSA board rendering from shogi-server (shogi_server/board.rb).

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"

	"github.com/daigo/enlight/v2/osl"
)

// handOrder lists the seven droppable Ptypes sorted by their CSA name in
// ascending ASCII order (FU, GI, HI, KA, KE, KI, KY). This is the order in
// which Ruby's Board#to_s (board.rb) emits pieces held in hand.
var handOrder = sortedHandOrder()

func sortedHandOrder() [7]osl.Ptype {
	order := osl.BasicNonKings
	slices.SortFunc(order[:], func(a, b osl.Ptype) int {
		return cmp.Compare(osl.GetCsaName(a), osl.GetCsaName(b))
	})
	return order
}

// ShowState renders state in CSA position notation, byte-identical to Ruby's
// Board#to_s (board.rb:742-777): nine "P1".."P9" rank lines listing squares
// from x=9 down to x=1 (each square " * " when empty, else owner+ptype such
// as "+FU"/"-TO"), followed by a "P+" and/or "P-" hand line (only when that
// player holds pieces, each piece written as "00" + its base CSA name,
// sorted ascending), and finally a "+"/"-" line naming the side to move.
func ShowState(state *osl.NumEffectState) string {
	var out bytes.Buffer
	for y := 1; y <= 9; y++ {
		fmt.Fprintf(&out, "P%d", y)
		for x := 9; x >= 1; x-- {
			out.WriteString(ShowPiece(state.PieceAt(osl.NewSquare(x, y))))
		}
		out.WriteString("\n")
	}
	for _, pl := range osl.COLORS {
		var hand bytes.Buffer
		for _, pt := range handOrder {
			for i := 0; i < state.CountPiecesOnStand(pl, pt); i++ {
				hand.WriteString("00")
				hand.WriteString(ShowPtype(pt))
			}
		}
		if hand.Len() > 0 {
			fmt.Fprintf(&out, "P%s%s\n", ShowPlayer(pl), hand.String())
		}
	}
	out.WriteString(ShowPlayer(state.Turn()))
	out.WriteString("\n")
	return out.String()
}

/* vim: set ts=4 sw=4 ft=go : */
