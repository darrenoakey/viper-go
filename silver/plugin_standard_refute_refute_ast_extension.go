// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2022 ETH Zurich.

// Source: Silver src/main/scala/viper/silver/plugin/standard/refute/RefuteASTExtension.scala

package silver

import "github.com/darrenoakey/viper-go/rt"

// RefuteInfo is an `FailureExpectedInfo` info that tells us that this assert is a refute.
type RefuteInfo struct {
	FailureExpectedInfoBase
	refute *Refute
}

func NewRefuteInfo(refute *Refute) *RefuteInfo { return &RefuteInfo{refute: refute} }

func (i *RefuteInfo) Refute() *Refute        { return i.refute }
func (*RefuteInfo) ProductPrefix() string    { return "RefuteInfo" }
func (i *RefuteInfo) ProductElements() []any { return []any{i.refute} }

type Refute struct {
	StmtBase
	exp         Exp
	prettyPrint rt.Lazy[Cont]
}

func NewRefute(exp Exp, pos Position, info Info, errT ErrorTrafo) *Refute {
	x := &Refute{StmtBase: StmtBase{pos: pos, info: info, errT: errT}, exp: exp}
	x.InitSelf(x)
	return x
}

// NewRefuteDefault applies the original position, info and error-translation defaults.
func NewRefuteDefault(exp Exp) *Refute {
	return NewRefute(exp, NoPosition, NoInfo, NoTrafos)
}

func (*Refute) Is_ExtensionStmt() {}
func (x *Refute) Exp() Exp        { return x.exp }
func (x *Refute) PrettyPrint() Cont {
	return x.prettyPrint.Get(func() Cont {
		return ContPlus(FastPrettyPrinter.Text("refute"), FastPrettyPrinter.ToParenDoc(x.exp))
	})
}

func (x *Refute) ExtensionSubnodes() []Node              { return []Node{x.exp} }
func (*Refute) DeclarationsInParentScope() []Declaration { return nil }
func (*Refute) ProductPrefix() string                    { return "Refute" }
func (x *Refute) ProductElements() []any                 { return []any{x.exp} }
func (*Refute) ConstructFrom(args []any) any {
	return NewRefute(rt.As[Exp](args[0]), rt.As[Position](args[1]), rt.As[Info](args[2]), rt.As[ErrorTrafo](args[3]))
}
