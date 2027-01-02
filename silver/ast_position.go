// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silver src/main/scala/viper/silver/ast/Position.scala

package silver

import (
	"fmt"
	"sync"

	"github.com/darrenoakey/viper-go/rt"
)

// Position is a trait describing the position of occurrence of an AST node.
type Position interface {
	Is_Position()
	DeltaColumn(delta int) Position
}

// NoPositionT describes "no location" for cases where a Position is expected, but not available.
type NoPositionT struct{ _ byte }

var NoPosition = &NoPositionT{}

func (*NoPositionT) Is_Position()               {}
func (p *NoPositionT) DeltaColumn(int) Position { return p }
func (*NoPositionT) String() string             { return "<no position>" }
func (*NoPositionT) ProductPrefix() string      { return "NoPosition" }
func (*NoPositionT) ProductElements() []any     { return nil }

// HasLineColumn is a position that references a line and a column.
type HasLineColumn interface {
	Position
	Is_HasLineColumn()
	Line() int
	Column() int
	Le(other HasLineColumn) bool
	String() string
}

func HasLineColumn_Le(self, other HasLineColumn) bool {
	if self.Line() < other.Line() {
		return true
	} else if self.Line() > other.Line() {
		return false
	}
	return self.Column() <= other.Column()
}

func HasLineColumn_String(self HasLineColumn) string {
	return fmt.Sprintf("%d.%d", self.Line(), self.Column())
}

// HasIdentifier is a position that references an identifier, intended to be used
// by frontends to identify the origin of a node.
type HasIdentifier interface {
	HasLineColumn
	Is_HasIdentifier()
	Id() string
}

type LineColumnPosition struct{ line, column int }

func NewLineColumnPosition(line, column int) *LineColumnPosition {
	return &LineColumnPosition{line, column}
}
func (*LineColumnPosition) Is_Position()                  {}
func (*LineColumnPosition) Is_HasLineColumn()             {}
func (p *LineColumnPosition) Line() int                   { return p.line }
func (p *LineColumnPosition) Column() int                 { return p.column }
func (p *LineColumnPosition) Le(other HasLineColumn) bool { return HasLineColumn_Le(p, other) }
func (p *LineColumnPosition) DeltaColumn(delta int) Position {
	return NewLineColumnPosition(p.line, p.column+delta)
}
func (p *LineColumnPosition) String() string         { return HasLineColumn_String(p) }
func (*LineColumnPosition) ProductPrefix() string    { return "LineColumnPosition" }
func (p *LineColumnPosition) ProductElements() []any { return []any{p.line, p.column} }

// AbstractSourcePosition represents a source code position by referencing a file, a line and a column.
// Optionally, an additional end position can be specified.
type AbstractSourcePosition interface {
	HasLineColumn
	Is_AbstractSourcePosition()
	File() *rt.Path
	Start() HasLineColumn
	End() rt.Option[HasLineColumn]
}

// AbstractSourcePositionBase holds the abstract vals shared by all implementations.
type AbstractSourcePositionBase struct {
	rt.SelfHolder
	file  *rt.Path
	start HasLineColumn
	end   rt.Option[HasLineColumn]

	// Original AbstractSourcePosition lazy coordinate values, excluding
	// them from the source's equality-defining members and products.
	coordMu sync.Mutex
	lineReady, columnReady bool
	lineValue, columnValue int
}

func (*AbstractSourcePositionBase) Is_Position()                    {}
func (*AbstractSourcePositionBase) Is_HasLineColumn()               {}
func (*AbstractSourcePositionBase) Is_AbstractSourcePosition()      {}
func (b *AbstractSourcePositionBase) File() *rt.Path                { return b.file }
func (b *AbstractSourcePositionBase) Start() HasLineColumn          { return b.start }
func (b *AbstractSourcePositionBase) End() rt.Option[HasLineColumn] { return b.end }
func (b *AbstractSourcePositionBase) Line() int {
	b.coordMu.Lock()
	defer b.coordMu.Unlock()
	if !b.lineReady {
		b.lineValue = b.start.Line()
		b.lineReady = true
	}
	return b.lineValue
}
func (b *AbstractSourcePositionBase) Column() int {
	b.coordMu.Lock()
	defer b.coordMu.Unlock()
	if !b.columnReady {
		b.columnValue = b.start.Column()
		b.columnReady = true
	}
	return b.columnValue
}
func (b *AbstractSourcePositionBase) Le(other HasLineColumn) bool {
	return HasLineColumn_Le(b.Self().(HasLineColumn), other)
}

func (b *AbstractSourcePositionBase) fileComponent() string {
	if b.file == nil || b.file.GetFileName() == nil {
		return ""
	}
	return b.file.GetFileName().String() + "@"
}

func (b *AbstractSourcePositionBase) lineColComponent(lc_pos HasLineColumn) string {
	return fmt.Sprintf("%d.%d", lc_pos.Line(), lc_pos.Column())
}

func (b *AbstractSourcePositionBase) String() string {
	end_pos, ok := b.end.Unpack()
	if !ok {
		return b.fileComponent() + b.lineColComponent(b.start)
	}
	return b.fileComponent() + b.lineColComponent(b.start) + "--" + b.lineColComponent(end_pos)
}

type AbstractSourcePositionObjT struct{ _ byte }

var AbstractSourcePositionObj = &AbstractSourcePositionObjT{}

func (*AbstractSourcePositionObjT) Unapply(pos AbstractSourcePosition) rt.Option[rt.Tuple2[int, int]] {
	return rt.Some(rt.T2(pos.Line(), pos.Column()))
}

// SourcePosition is an implementation of AbstractSourcePosition.
//
// file is the source file, start the start position in the source file and
// end the optional end position in the source file.
type SourcePosition struct{ AbstractSourcePositionBase }

func NewSourcePosition(file *rt.Path, start HasLineColumn, end rt.Option[HasLineColumn]) *SourcePosition {
	p := &SourcePosition{AbstractSourcePositionBase{file: file, start: start, end: end}}
	p.InitSelf(p)
	return p
}

func deltaEnd(end rt.Option[HasLineColumn], delta int) rt.Option[HasLineColumn] {
	return end.Map(func(e HasLineColumn) HasLineColumn { return e.DeltaColumn(delta).(HasLineColumn) })
}

func (p *SourcePosition) DeltaColumn(delta int) Position {
	return NewSourcePosition(p.file, p.start.DeltaColumn(delta).(HasLineColumn), deltaEnd(p.end, delta))
}

// EqualityDefiningMembers drives StructuralEquality.
func (p *SourcePosition) EqualityDefiningMembers() []any {
	return []any{pathOrNull(p.file), p.start, p.end}
}
func (p *SourcePosition) Equals(other any) bool { return StructuralEquality_Equals(p, other) }
func (p *SourcePosition) HashCode() int32       { return StructuralEquality_HashCode(p) }

// pathOrNull keeps a null file an untyped nil when viewed as any.
func pathOrNull(p *rt.Path) any {
	if p == nil {
		return nil
	}
	return p
}

type IdentifierPosition struct {
	AbstractSourcePositionBase
	id string
}

func NewIdentifierPosition(file *rt.Path, start HasLineColumn, end rt.Option[HasLineColumn], id string) *IdentifierPosition {
	p := &IdentifierPosition{AbstractSourcePositionBase{file: file, start: start, end: end}, id}
	p.InitSelf(p)
	return p
}
func (*IdentifierPosition) Is_HasIdentifier() {}
func (p *IdentifierPosition) Id() string      { return p.id }
func (p *IdentifierPosition) DeltaColumn(delta int) Position {
	return NewIdentifierPosition(p.file, p.start.DeltaColumn(delta).(HasLineColumn), deltaEnd(p.end, delta), p.id)
}
func (p *IdentifierPosition) EqualityDefiningMembers() []any {
	return []any{pathOrNull(p.file), p.start, p.end, p.id}
}
func (p *IdentifierPosition) Equals(other any) bool { return StructuralEquality_Equals(p, other) }
func (p *IdentifierPosition) HashCode() int32       { return StructuralEquality_HashCode(p) }

type LineCol struct{ fp FastParserHost }

func NewLineCol(fp FastParserHost) *LineCol { return &LineCol{fp} }

func (l *LineCol) GetPos(index int) (int, int) {
	line_offset := l.fp.Line_offset_()
	if len(line_offset) == 0 {
		return 1, 1
	}
	// Match java.util.Arrays.binarySearch(int[], int), including its
	// midpoint choice for duplicate offsets and negative insertion result.
	// OpenJDK jdk-11+28, Arrays.java; canonical Java Int inputs only.
	lo, hi := 0, len(line_offset)-1
	key := int32(index)
	result := int32(-1)
	for lo <= hi {
		m := lo + (hi-lo)/2
		value := int32(line_offset[m])
		if value == key {
			result = int32(m)
			break
		}
		if value < key {
			lo = m + 1
		} else {
			hi = m - 1
		}
	}
	if result < 0 {
		result = -int32(lo) - 1
	}
	line := result
	if result < 0 {
		line = -result - 2
	}
	return int(line + 1), int(key - int32(line_offset[line]) + 1)
}

type SourcePositionObjT struct{ _ byte }

var SourcePositionObj = &SourcePositionObjT{}

func (*SourcePositionObjT) Apply(file *rt.Path, line int, column int) *SourcePosition {
	return NewSourcePosition(file, NewLineColumnPosition(line, column), rt.None[HasLineColumn]())
}
func (*SourcePositionObjT) Apply2(file *rt.Path, start HasLineColumn, end HasLineColumn) *SourcePosition {
	return NewSourcePosition(file, start, rt.Some(end))
}
func (*SourcePositionObjT) Unapply(sp *SourcePosition) rt.Option[rt.Tuple3[*rt.Path, HasLineColumn, rt.Option[HasLineColumn]]] {
	return rt.Some(rt.T3(sp.file, sp.start, sp.end))
}

// TranslatedPosition refers to a position in a source language that has been translated to Silver.
type TranslatedPosition struct {
	AbstractSourcePositionBase
	pos AbstractSourcePosition
}

func NewTranslatedPosition(pos AbstractSourcePosition) *TranslatedPosition {
	p := &TranslatedPosition{AbstractSourcePositionBase{file: pos.File(), start: pos.Start(), end: pos.End()}, pos}
	p.InitSelf(p)
	return p
}
func (p *TranslatedPosition) Pos() AbstractSourcePosition { return p.pos }
func (p *TranslatedPosition) DeltaColumn(delta int) Position {
	return NewTranslatedPosition(p.pos.DeltaColumn(delta).(AbstractSourcePosition))
}
func (*TranslatedPosition) ProductPrefix() string    { return "TranslatedPosition" }
func (p *TranslatedPosition) ProductElements() []any { return []any{p.pos} }

type FilePosition struct {
	file       *rt.Path
	vline, col int

	// The original lazy toString and lineContents are separate values.
	// Neither contributes to the case-class product.
	stringMu sync.Mutex
	stringReady bool
	stringValue string
	contentsMu sync.Mutex
	contentsReady bool
	contentsValue string
}

func NewFilePosition(file *rt.Path, vline int, col int) *FilePosition {
	return &FilePosition{file: file, vline: vline, col: col}
}
func (*FilePosition) Is_Position()                  {}
func (*FilePosition) Is_HasLineColumn()             {}
func (p *FilePosition) File() *rt.Path              { return p.file }
func (p *FilePosition) Vline() int                  { return p.vline }
func (p *FilePosition) Col() int                    { return p.col }
func (p *FilePosition) Line() int                   { return p.vline }
func (p *FilePosition) Column() int                 { return p.col }
func (p *FilePosition) Le(other HasLineColumn) bool { return HasLineColumn_Le(p, other) }
func (p *FilePosition) LineContents() string {
	p.contentsMu.Lock()
	defer p.contentsMu.Unlock()
	if !p.contentsReady {
		p.contentsValue = p.String()
		p.contentsReady = true
	}
	return p.contentsValue
}
func (p *FilePosition) String() string {
	p.stringMu.Lock()
	defer p.stringMu.Unlock()
	if !p.stringReady {
		p.stringValue = fmt.Sprintf("%s@%d.%d", rt.Str(pathOrNull(p.file.GetFileName())), p.vline, p.col)
		p.stringReady = true
	}
	return p.stringValue
}
func (p *FilePosition) DeltaColumn(delta int) Position {
	return NewFilePosition(p.file, p.vline, p.col+delta)
}
func (*FilePosition) ProductPrefix() string    { return "FilePosition" }
func (p *FilePosition) ProductElements() []any { return []any{pathOrNull(p.file), p.vline, p.col} }

type FilePositionObjT struct{ _ byte }

var FilePositionObj = &FilePositionObjT{}

func (*FilePositionObjT) Apply(pos rt.Tuple2[int, int], file *rt.Path) *FilePosition {
	return NewFilePosition(file, pos.F1, pos.F2)
}

// VirtualPosition is a virtual position that can be used for nodes that do not naturally have a
// position like, e.g., synthesized nodes. identifier is the string identifying the position.
type VirtualPosition struct{ identifier string }

func NewVirtualPosition(identifier string) *VirtualPosition { return &VirtualPosition{identifier} }
func (*VirtualPosition) Is_Position()                       {}
func (p *VirtualPosition) Identifier() string               { return p.identifier }
func (p *VirtualPosition) String() string                   { return p.identifier }
func (p *VirtualPosition) DeltaColumn(int) Position         { return p }
func (*VirtualPosition) ProductPrefix() string              { return "VirtualPosition" }
func (p *VirtualPosition) ProductElements() []any           { return []any{p.identifier} }
