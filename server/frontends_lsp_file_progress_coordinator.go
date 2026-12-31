// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2020 ETH Zurich.

// Source: ViperServer src/main/scala/viper/server/frontends/lsp/file/ProgressCoordinator.scala

package server

import (
	"fmt"

	"github.com/darrenoakey/viper-go/rt"
)

type ProgressCoordinator struct {
	coordinator       *ClientCoordinator
	nofPredicates     int32
	nofFunctions      int32
	nofMethods        int32
	currentFunctions  int32
	currentMethods    int32
	currentPredicates int32
}

func NewProgressCoordinator(coordinator *ClientCoordinator, nofPredicates int, nofFunctions int, nofMethods int) *ProgressCoordinator {
	return &ProgressCoordinator{coordinator: coordinator, nofPredicates: int32(nofPredicates), nofFunctions: int32(nofFunctions), nofMethods: int32(nofMethods)}
}
func (p *ProgressCoordinator) NofPredicates() int         { return int(p.nofPredicates) }
func (p *ProgressCoordinator) NofFunctions() int          { return int(p.nofFunctions) }
func (p *ProgressCoordinator) NofMethods() int            { return int(p.nofMethods) }
func (p *ProgressCoordinator) CurrentFunctions() int      { return int(p.currentFunctions) }
func (p *ProgressCoordinator) SetCurrentFunctions(v int)  { p.currentFunctions = int32(v) }
func (p *ProgressCoordinator) CurrentMethods() int        { return int(p.currentMethods) }
func (p *ProgressCoordinator) SetCurrentMethods(v int)    { p.currentMethods = int32(v) }
func (p *ProgressCoordinator) CurrentPredicates() int     { return int(p.currentPredicates) }
func (p *ProgressCoordinator) SetCurrentPredicates(v int) { p.currentPredicates = int32(v) }

func (p *ProgressCoordinator) UpdateProgress(output *BackendOutput) {
	rt.TryCatch(func() struct{} {
		if output == nil {
			panic(rt.NewThrowableOf("java.lang.NullPointerException", ""))
		}
		switch output.Typ() {
		case BackendOutputType.MethodVerified():
			p.currentMethods += 1
		case BackendOutputType.FunctionVerified():
			p.currentFunctions += 1
		case BackendOutputType.PredicateVerified():
			p.currentPredicates += 1
		default:
			panic(rt.NewMatchError(output.Typ()))
		}
		return struct{}{}
	}, func(e error) (struct{}, bool) {
		p.coordinator.Logger().Debug(fmt.Sprintf("Error updating progress: %s", rt.Str(e)))
		return struct{}{}, true
	}, nil)
}

func (p *ProgressCoordinator) ToPercent() float64 {
	total := p.nofFunctions + p.nofMethods + p.nofPredicates
	current := p.currentFunctions + p.currentMethods + p.currentPredicates
	if total == 0 {
		panic(rt.NewThrowableOf("java.lang.ArithmeticException", "/ by zero"))
	}
	// The Scala Int additions, multiplication and division are signed
	// 32-bit operations. Only the integer quotient is widened to Double.
	return float64(100 * current / total)
}
