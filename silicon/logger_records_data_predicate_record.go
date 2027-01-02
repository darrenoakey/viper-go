// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silicon src/main/scala/logger/records/data/PredicateRecord.scala

package silicon

import (
	silver "github.com/darrenoakey/viper-go/silver"

	"github.com/darrenoakey/viper-go/rt"
)

// PredicateRecord is a data record for a predicate.
type PredicateRecord struct {
	memberRecordBase
	value       *silver.Predicate
	pcs         *InsertionOrderedSet[Term]
	toSimpleStr rt.Lazy[string]
}

// NewPredicateRecord constructs a PredicateRecord.
func NewPredicateRecord(v *silver.Predicate, p PathConditionStack) *PredicateRecord {
	x := &PredicateRecord{}
	x.InitSymbolicRecordBase(x)
	x.initMemberRecordBase()
	x.value = v
	if p != nil {
		x.pcs = p.Assumptions()
	}
	return x
}

func (*PredicateRecord) Is_DataRecord()   {}
func (*PredicateRecord) Is_MemberRecord() {}
func (x *PredicateRecord) Value() silver.Node {
	if x.value == nil {
		return nil
	}
	return x.value
}
func (x *PredicateRecord) PredicateValue() *silver.Predicate { return x.value }
func (x *PredicateRecord) Pcs() *InsertionOrderedSet[Term]   { return x.pcs }
func (*PredicateRecord) ToTypeString() string                { return "predicate" }

func (x *PredicateRecord) ToSimpleString() string {
	return x.toSimpleStr.Get(func() string {
		if x.value != nil {
			return x.value.Name()
		}
		return "null"
	})
}
