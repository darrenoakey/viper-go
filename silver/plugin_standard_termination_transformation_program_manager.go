// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silver src/main/scala/viper/silver/plugin/standard/termination/transformation/ProgramManager.scala

package silver

import (
	"strconv"

	"github.com/darrenoakey/viper-go/rt"
)

// ProgramManager is a simple interface to transform/extend a program.
// Contains utility functions to avoid name conflicts (e.g. when adding a new method)
type ProgramManager interface {
	// Program is the original program.
	Program() *Program
	ContainsName(name string) bool
	UniqueName(name string) string
}

type ProgramManagerBase struct {
	rt.SelfHolder
	// all names used in the program
	usedNames *rt.MutSet[string]
}

func (b *ProgramManagerBase) InitProgramManager(self ProgramManager) {
	b.InitSelf(self)
	declarations := self.Program().TransitiveScopedDecls()
	b.usedNames = rt.NewMutSet(rt.Map1(declarations, func(d Declaration) string { return d.Name() })...)
}

// ContainsName checks if a name already occurs in the program.
//
// @param name to be checked
// @return true iff the name is used in the program.
func (b *ProgramManagerBase) ContainsName(name string) bool {
	return b.usedNames.Contains(name)
}

// UniqueName creates a unique name for the program and adds it to the names already used in the program.
// Should be used whenever a field, method, predicate, etc. is added to the needed fields.
//
// @param name which is wanted
// @return a name which is unique in the program
func (b *ProgramManagerBase) UniqueName(name string) string {
	self := b.Self().(ProgramManager)
	i := int32(1)
	newName := name
	for self.ContainsName(newName) {
		newName = name + strconv.FormatInt(int64(i), 10)
		i += 1
	}
	b.usedNames.Add(newName)
	return newName
}

type ErrorReporter interface {
	// ReportError is the callback to report any errors occurring during transformation.
	ReportError() func(AbstractError)
}
