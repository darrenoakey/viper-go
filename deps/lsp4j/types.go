// SPDX-License-Identifier: EPL-2.0 OR BSD-3-Clause
// Copyright (c) 2016-2018 TypeFox and others.
// Go port or binding of the parts Viper uses, changed from the original: org.eclipse.lsp4j:org.eclipse.lsp4j:0.20.1.
// See THIRD_PARTY.md and licenses/.

// Protocol types of org.eclipse.lsp4j as used by ViperServer. The API is documented in API.md.
//
// Source: deps lsp4j (library stand-in, not a Viper source file)

package lsp4j

import (
	"encoding/json"
	"math"

	"github.com/darrenoakey/viper-go/rt"
)

// The codec (codec.go) reads and writes the unexported fields: the JSON name is the field name without a trailing
// underscore, and a nil field or a zero enum value is Java null, which is omitted. Nullable scalars are pointers.

// Position is a zero-based line and UTF-16 character offset. Equals, String and HashCode are structural, as in LSP4J.
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Range is a half-open range of a document.
type Range struct {
	Start *Position `json:"start,omitempty"`
	End   *Position `json:"end,omitempty"`
}

// Location is a range inside a document.
type Location struct {
	URI   string `json:"uri"`
	Range *Range `json:"range,omitempty"`
}

// Generated Position source SHA-256
// 88a42ccf70e68446edef47aefdb2becbb9a56a03d67224203ebdf3064dc7417d.
// Direct metadata operations for the existing represented Java Int domain;
// the public fields and their current translated callers remain unchanged.
func NewPosition(line int, character int) *Position {
	return &Position{Line: line, Character: character}
}
func (x *Position) GetLine() int { return x.Line }
func (x *Position) SetLine(value int) { x.Line = value }
func (x *Position) GetCharacter() int { return x.Character }
func (x *Position) SetCharacter(value int) { x.Character = value }

// Generated Range source SHA-256
// 1812c89aee93c414868cae5a85bb1548d7e3a2c0c6d2480c058de10d4c7d43d7.
// Original non-null endpoint constructor/setters coexist with the no-argument
// record's null endpoints. No ordering restriction is imposed by that source.
func NewRange(start *Position, end *Position) *Range {
	return &Range{Start: required(start, "start"), End: required(end, "end")}
}
func (x *Range) GetStart() *Position { return x.Start }
func (x *Range) SetStart(value *Position) { x.Start = required(value, "start") }
func (x *Range) GetEnd() *Position { return x.End }
func (x *Range) SetEnd(value *Position) { x.End = required(value, "end") }

// Generated Location source SHA-256
// 26711f63facb9fc0630a003ecf9cf3a44613065fec6ab52f78054731d23e116c.
// Existing public URI string representation cannot express Java null;
// these operations cover non-null strings and required ranges only.
func NewLocation(uri string, range_ *Range) *Location {
	return &Location{URI: uri, Range: required(range_, "range")}
}
func (x *Location) GetUri() string { return x.URI }
func (x *Location) SetUri(value string) { x.URI = value }
func (x *Location) GetRange() *Range { return x.Range }
func (x *Location) SetRange(value *Range) { x.Range = required(value, "range") }

// Generated JsonRpcData hashCode from the official LSP4J 0.20.1 source
// artifact (SHA-256 99c9b4a360aefaa1d4ab999600fd3635b45ee1ae014d62bd53dc42b9b029cc65).
// These three actual protocol classes include fields in declaration order,
// seed 1 and prime 31, with Java Int overflow and null referenced fields 0.
func (x *Position) Equals(other any) bool { return dataEquals(x, other) }
func (x *Position) HashCode() int32 {
	return 31*(31+int32(x.Line)) + int32(x.Character)
}
func (x *Position) ScalaHashCode() (uint32, bool) {
	return uint32(x.HashCode()), int(int32(x.Line)) == x.Line && int(int32(x.Character)) == x.Character
}
func (x *Position) String() string { return dataString(x) }

func (x *Range) Equals(other any) bool { return dataEquals(x, other) }
func (x *Range) HashCode() int32 {
	var start, end int32
	if x.Start != nil {
		start = x.Start.HashCode()
	}
	if x.End != nil {
		end = x.End.HashCode()
	}
	return 31*(31+start) + end
}
func (x *Range) ScalaHashCode() (uint32, bool) {
	if x.Start != nil {
		if _, ok := x.Start.ScalaHashCode(); !ok {
			return 0, false
		}
	}
	if x.End != nil {
		if _, ok := x.End.ScalaHashCode(); !ok {
			return 0, false
		}
	}
	return uint32(x.HashCode()), true
}
func (x *Range) String() string { return dataString(x) }

func (x *Location) Equals(other any) bool { return dataEquals(x, other) }
func (x *Location) HashCode() int32 {
	uri, ok := rt.ScalaStringHash(x.URI)
	if !ok {
		// Keep the existing native hash for an unqualified Go string;
		// ScalaHashCode must not attest it as a Java String.
		return dataHash(x)
	}
	var rangeHash int32
	if x.Range != nil {
		rangeHash = x.Range.HashCode()
	}
	return 31*(31+int32(uri)) + rangeHash
}
func (x *Location) ScalaHashCode() (uint32, bool) {
	if _, ok := rt.ScalaStringHash(x.URI); !ok {
		return 0, false
	}
	if x.Range != nil {
		if _, ok := x.Range.ScalaHashCode(); !ok {
			return 0, false
		}
	}
	return uint32(x.HashCode()), true
}
func (x *Location) String() string { return dataString(x) }

// The document records below use the same pinned generated Java hashCode
// source as Position/Range/Location above. VersionedTextDocumentIdentifier
// starts with its superclass result, not seed 1. Nullable Integer and
// Range fields contribute zero when absent. Invalid native strings retain
// the prior opaque native fallback; no new ScalaHash qualification is asserted.

// TextDocumentIdentifier identifies a text document by its URI.
type TextDocumentIdentifier struct {
	uri string
}

// Generated TextDocumentIdentifier source SHA-256
// 4d0ba2d4327086040258ad0e5665a4ad5abad857f8f01ce1c0bb0e1c0c1eb1e5.
// The existing native string representation covers non-null Java URI values.
func NewTextDocumentIdentifier(uri string) *TextDocumentIdentifier {
	return &TextDocumentIdentifier{uri: uri}
}
func (x *TextDocumentIdentifier) GetUri() string { return x.uri }
func (x *TextDocumentIdentifier) SetUri(value string) { x.uri = value }

func (x *TextDocumentIdentifier) Equals(other any) bool { return dataEquals(x, other) }
func (x *TextDocumentIdentifier) HashCode() int32 {
	uri, ok := rt.ScalaStringHash(x.uri)
	if !ok {
		return dataHash(x)
	}
	return 31 + int32(uri)
}
func (x *TextDocumentIdentifier) String() string        { return dataString(x) }

// VersionedTextDocumentIdentifier is a TextDocumentIdentifier with a nullable version.
type VersionedTextDocumentIdentifier struct {
	version *int `gson:"null"`
	uri     string
}

// Generated VersionedTextDocumentIdentifier source SHA-256
// 81f06a262915d1a03aa423cc1c15e9f1a6ebd19b253e7553b8d1227ccc9443a7.
// URI is inherited and required in the original named URI constructor;
// version is a nullable boxed Integer. The original noarg/version-only
// null URI is not expressible by the existing native string field.
func NewVersionedTextDocumentIdentifier(uri string, version *int) *VersionedTextDocumentIdentifier {
	return &VersionedTextDocumentIdentifier{uri: uri, version: version}
}
func (x *VersionedTextDocumentIdentifier) GetUri() string { return x.uri }
func (x *VersionedTextDocumentIdentifier) SetUri(value string) { x.uri = value }
func (x *VersionedTextDocumentIdentifier) GetVersion() *int { return x.version }
func (x *VersionedTextDocumentIdentifier) SetVersion(value *int) { x.version = value }

func (x *VersionedTextDocumentIdentifier) Equals(other any) bool { return dataEquals(x, other) }
func (x *VersionedTextDocumentIdentifier) HashCode() int32 {
	uri, ok := rt.ScalaStringHash(x.uri)
	if !ok {
		return dataHash(x)
	}
	var version int32
	if x.version != nil {
		version = int32(*x.version)
	}
	return 31*(31+int32(uri)) + version
}
func (x *VersionedTextDocumentIdentifier) String() string        { return dataString(x) }

// TextDocumentItem is a document transferred from the client.
type TextDocumentItem struct {
	uri        string
	languageId string
	version    int
	text       string
}

// Generated TextDocumentItem source SHA-256
// b012cdce345a254f02fa845810db8fb6ec4bafdbeafb60af388319a10c993cc1.
// Named constructor and string setters cover the existing non-null Java
// string representation, with canonical Java Int version.
func NewTextDocumentItem(uri string, languageId string, version int, text string) *TextDocumentItem {
	return &TextDocumentItem{uri: uri, languageId: languageId, version: version, text: text}
}
func (x *TextDocumentItem) GetUri() string { return x.uri }
func (x *TextDocumentItem) SetUri(value string) { x.uri = value }
func (x *TextDocumentItem) GetLanguageId() string { return x.languageId }
func (x *TextDocumentItem) SetLanguageId(value string) { x.languageId = value }
func (x *TextDocumentItem) GetVersion() int { return x.version }
func (x *TextDocumentItem) SetVersion(value int) { x.version = value }
func (x *TextDocumentItem) GetText() string { return x.text }
func (x *TextDocumentItem) SetText(value string) { x.text = value }

func (x *TextDocumentItem) Equals(other any) bool { return dataEquals(x, other) }
func (x *TextDocumentItem) HashCode() int32 {
	uri, uriOK := rt.ScalaStringHash(x.uri)
	language, languageOK := rt.ScalaStringHash(x.languageId)
	text, textOK := rt.ScalaStringHash(x.text)
	if !uriOK || !languageOK || !textOK {
		return dataHash(x)
	}
	return 31*(31*(31*(31+int32(uri))+int32(language))+int32(x.version)) + int32(text)
}
func (x *TextDocumentItem) String() string        { return dataString(x) }

// TextDocumentContentChangeEvent is one change; a nil range replaces the whole document.
type TextDocumentContentChangeEvent struct {
	range_      *Range
	rangeLength *int
	text        string
}

// Generated TextDocumentContentChangeEvent source SHA-256
// f68c6a829cfa2e015ea00f7212377ee6815c8e205e07dbf2df7b2c4f48024fb0.
// These operations construct/update metadata records only. Existing
// non-null text representation and nullable range/length are preserved.
func NewTextDocumentContentChangeEvent(text string) *TextDocumentContentChangeEvent {
	return &TextDocumentContentChangeEvent{text: text}
}
func NewTextDocumentContentChangeEventWithRange(range_ *Range, text string) *TextDocumentContentChangeEvent {
	x := NewTextDocumentContentChangeEvent(text)
	x.range_ = range_
	return x
}
func NewTextDocumentContentChangeEventWithLength(range_ *Range, rangeLength *int, text string) *TextDocumentContentChangeEvent {
	x := NewTextDocumentContentChangeEventWithRange(range_, text)
	x.rangeLength = rangeLength
	return x
}
func (x *TextDocumentContentChangeEvent) GetRange() *Range { return x.range_ }
func (x *TextDocumentContentChangeEvent) SetRange(value *Range) { x.range_ = value }
func (x *TextDocumentContentChangeEvent) GetRangeLength() *int { return x.rangeLength }
func (x *TextDocumentContentChangeEvent) SetRangeLength(value *int) { x.rangeLength = value }
func (x *TextDocumentContentChangeEvent) GetText() string { return x.text }
func (x *TextDocumentContentChangeEvent) SetText(value string) { x.text = value }

func (x *TextDocumentContentChangeEvent) Equals(other any) bool { return dataEquals(x, other) }
func (x *TextDocumentContentChangeEvent) HashCode() int32 {
	text, ok := rt.ScalaStringHash(x.text)
	if !ok {
		return dataHash(x)
	}
	var rangeHash, length int32
	if x.range_ != nil {
		rangeHash = x.range_.HashCode()
	}
	if x.rangeLength != nil {
		length = int32(*x.rangeLength)
	}
	return 31*(31*(31+rangeHash)+length) + int32(text)
}
func (x *TextDocumentContentChangeEvent) String() string        { return dataString(x) }

// TextEdit is a textual edit of a document.
type TextEdit struct {
	range_  *Range
	newText string
}

func NewTextEdit(range_ *Range, newText string) *TextEdit {
	return &TextEdit{range_: required(range_, "range"), newText: newText}
}

// Generated TextEdit source SHA-256
// 6af100e001772c5798d5546e6f82c43f07a8d8ac5ad3e4f7cbb00b7c6240f0fc.
// Required range and represented non-null newText metadata only.
func (x *TextEdit) GetRange() *Range { return x.range_ }
func (x *TextEdit) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *TextEdit) GetNewText() string { return x.newText }
func (x *TextEdit) SetNewText(value string) { x.newText = value }

func (x *TextEdit) Equals(other any) bool { return dataEquals(x, other) }
func (x *TextEdit) HashCode() int32 {
	text, ok := rt.ScalaStringHash(x.newText)
	if !ok {
		return dataHash(x)
	}
	var rangeHash int32
	if x.range_ != nil {
		rangeHash = x.range_.HashCode()
	}
	return 31*(31+rangeHash) + int32(text)
}
func (x *TextEdit) String() string        { return dataString(x) }

// WorkspaceEdit holds the changes for each document URI.
type WorkspaceEdit struct {
	changes rt.Map[string, []*TextEdit]
}

func NewWorkspaceEdit(changes rt.Map[string, []*TextEdit]) *WorkspaceEdit {
	return &WorkspaceEdit{changes: changes}
}

// Generated WorkspaceEdit 0.20.1 (source SHA-256
// 7b67a8ed28bf6842d8623e4c2f39a6a21fdf913772045e5c08cf7571f8af04c4)
// compares its Map by associations, not insertion history. This port's actual
// rename constructor represents changes only; documentChanges and
// changeAnnotations remain Java null in that represented subset.
func (x *WorkspaceEdit) Equals(other any) bool {
	y, ok := other.(*WorkspaceEdit)
	if !ok {
		return false
	}
	if x == y {
		return true
	}
	if x == nil || y == nil || x.changes.Len() != y.changes.Len() {
		return false
	}
	for _, change := range x.changes.Entries() {
		edits, present := y.changes.Lookup(change.F1)
		if !present || !dataEquals(change.F2, edits) {
			return false
		}
	}
	return true
}

func (x *WorkspaceEdit) HashCode() int32 {
	// Java Map and List value contracts: sum key/value XOR per association;
	// ordered list accumulation from 1. See JDK 11 java.util.Map,
	// AbstractMap and AbstractList. No underlying rt.Map hash change.
	var changes int32
	for _, change := range x.changes.Entries() {
		key, ok := rt.ScalaStringHash(change.F1)
		if !ok {
			// Unqualified native string, outside Java representation.
			key = uint32(rt.Hash(change.F1))
		}
		var edits int32
		if change.F2 != nil {
			edits = 1
			for _, edit := range change.F2 {
				var value int32
				if edit != nil {
					value = edit.HashCode()
				}
				edits = 31*edits + value
			}
		}
		changes += int32(key) ^ edits
	}
	return 31 * 31 * (31 + changes)
}
func (x *WorkspaceEdit) String() string        { return dataString(x) }

// Command is a reference to a command.
type Command struct {
	title     string
	command   string
	arguments []any
}

func NewCommand(title string, command string) *Command {
	return &Command{title: title, command: command}
}

// Generated Command source SHA-256
// 8f8a953671a88cfc9910c4f441c676ab0494bf6dfa6eb278bb7d0bf49f213f35.
// These are value metadata operations for represented non-null strings
// and nullable argument list; no command is executed.
func NewCommandWithArguments(title string, command string, arguments []any) *Command {
	x := NewCommand(title, command)
	x.arguments = arguments
	return x
}
func (x *Command) GetTitle() string { return x.title }
func (x *Command) SetTitle(value string) { x.title = value }
func (x *Command) GetCommand() string { return x.command }
func (x *Command) SetCommand(value string) { x.command = value }
func (x *Command) GetArguments() []any { return x.arguments }
func (x *Command) SetArguments(value []any) { x.arguments = value }

func (x *Command) Equals(other any) bool { return dataEquals(x, other) }
func (x *Command) HashCode() int32       { return dataHash(x) }
func (x *Command) String() string        { return dataString(x) }

// MarkupContent is a string that the client renders according to kind.
type MarkupContent struct {
	kind  string
	value string
}

func NewMarkupContent(kind string, value string) *MarkupContent {
	return &MarkupContent{kind: kind, value: value}
}

// Generated MarkupContent source SHA-256
// 9ce894f748976ce0827fce8c0514d0481660f91d4135103de4d2aedad7129bc3.
// Both required fields use the existing represented non-null string domain.
func (x *MarkupContent) GetKind() string { return x.kind }
func (x *MarkupContent) SetKind(value string) { x.kind = value }
func (x *MarkupContent) GetValue() string { return x.value }
func (x *MarkupContent) SetValue(value string) { x.value = value }

func (x *MarkupContent) Equals(other any) bool { return dataEquals(x, other) }
func (x *MarkupContent) HashCode() int32 {
	kindHash, kindOK := nullableProtocolStringValueHash(&x.kind)
	valueHash, valueOK := nullableProtocolStringValueHash(&x.value)
	if !kindOK || !valueOK {
		return dataHash(x)
	}
	return 31*(31+kindHash) + valueHash
}
func (x *MarkupContent) String() string        { return dataString(x) }

// ClientInfo describes the client.
type ClientInfo struct {
	name    *string
	version *string
}

// Generated ClientInfo source SHA-256
// 407405d7f12227aab8753c0edbb2b82a404a1cc54e2ef2a7a9633b560603181a.
// Initial null name differs from a non-null empty client name.
func NewClientInfo(name *string) *ClientInfo {
	return &ClientInfo{name: required(name, "name")}
}
func NewClientInfoWithVersion(name *string, version *string) *ClientInfo {
	x := NewClientInfo(name)
	x.version = version
	return x
}
func (x *ClientInfo) GetName() *string { return x.name }
func (x *ClientInfo) SetName(value *string) { x.name = required(value, "name") }
func (x *ClientInfo) GetVersion() *string { return x.version }
func (x *ClientInfo) SetVersion(value *string) { x.version = value }

// Nominal generated equality for the represented non-null descriptor
// receiver and valid nullable strings, in original source field order.
// Retain the existing native nil-receiver behavior outside Java's domain.
func (x *ClientInfo) Equals(other any) bool {
	if x == nil {
		return dataEquals(x, other)
	}
	y, ok := other.(*ClientInfo)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalString(x.name, y.name) &&
		equalProtocolOptionalString(x.version, y.version)
}
// Generated nullable String fields contribute their Java UTF-16 value hash,
// with null contributing zero. Unrepresented native strings retain fallback.
func nullableProtocolStringValueHash(value *string) (int32, bool) {
	if value == nil {
		return 0, true
	}
	h, ok := rt.ScalaStringHash(*value)
	return int32(h), ok
}
func (x *ClientInfo) HashCode() int32 {
	name, nameOK := nullableProtocolStringValueHash(x.name)
	version, versionOK := nullableProtocolStringValueHash(x.version)
	if !nameOK || !versionOK {
		return dataHash(x)
	}
	return 31*(31+name) + version
}
func (x *ClientInfo) String() string        { return dataString(x) }

// WorkspaceFolder is an open workspace folder.
type WorkspaceFolder struct {
	uri  *string
	name *string
}

// Generated WorkspaceFolder source SHA-256
// dfb675f67467ad5b43e803d6604e6a5394bdf077935530176c3090296d8feec0.
// Required URI and optional folder label are metadata only. No filesystem
// operation or workspace selection is performed by these value methods.
func NewWorkspaceFolder(uri *string) *WorkspaceFolder {
	return &WorkspaceFolder{uri: required(uri, "uri")}
}
func NewWorkspaceFolderWithName(uri *string, name *string) *WorkspaceFolder {
	x := NewWorkspaceFolder(uri)
	x.name = name
	return x
}
func (x *WorkspaceFolder) GetUri() *string { return x.uri }
func (x *WorkspaceFolder) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *WorkspaceFolder) GetName() *string { return x.name }
func (x *WorkspaceFolder) SetName(value *string) { x.name = value }

// Nominal generated equality for the represented non-null descriptor
// receiver and valid nullable strings, in original source field order.
// Retain the existing native nil-receiver behavior outside Java's domain.
func (x *WorkspaceFolder) Equals(other any) bool {
	if x == nil {
		return dataEquals(x, other)
	}
	y, ok := other.(*WorkspaceFolder)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalString(x.uri, y.uri) &&
		equalProtocolOptionalString(x.name, y.name)
}
func (x *WorkspaceFolder) HashCode() int32 {
	uri, uriOK := nullableProtocolStringValueHash(x.uri)
	name, nameOK := nullableProtocolStringValueHash(x.name)
	if !uriOK || !nameOK {
		return dataHash(x)
	}
	return 31*(31+uri) + name
}
func (x *WorkspaceFolder) String() string        { return dataString(x) }

// InitializeParams is the parameter of initialize; the client capabilities are kept as JSON.
type InitializeParams struct {
	workDoneToken         *Either[string, int]
	processId             *int `gson:"null"`
	rootPath              *string
	rootUri               *string `gson:"null"`
	initializationOptions json.RawMessage
	capabilities          json.RawMessage
	clientInfo            *ClientInfo
	locale                *string
	trace                 *string
	workspaceFolders      []*WorkspaceFolder
}

// Generated InitializeParams source SHA-256 d34de0fd21eafd4b16223afb64ace37a2ad906b7fbb9db9a1b73cfd2d4eb5ca0.
// The represented metadata below follows the generated nullable accessors.
// ClientCapabilities and arbitrary initialization objects remain raw JSON;
// their Java object API is not represented by these accessors.
func (x *InitializeParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *InitializeParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *InitializeParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *InitializeParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *InitializeParams) GetProcessId() *int { return x.processId }
func (x *InitializeParams) SetProcessId(value *int) { x.processId = value }
func (x *InitializeParams) GetRootPath() *string { return x.rootPath }
func (x *InitializeParams) SetRootPath(value *string) { x.rootPath = value }
func (x *InitializeParams) GetRootUri() *string { return x.rootUri }
func (x *InitializeParams) SetRootUri(value *string) { x.rootUri = value }
func (x *InitializeParams) GetClientInfo() *ClientInfo { return x.clientInfo }
func (x *InitializeParams) SetClientInfo(value *ClientInfo) { x.clientInfo = value }
func (x *InitializeParams) GetLocale() *string { return x.locale }
func (x *InitializeParams) SetLocale(value *string) { x.locale = value }
func (x *InitializeParams) GetTrace() *string { return x.trace }
func (x *InitializeParams) SetTrace(value *string) { x.trace = value }
func (x *InitializeParams) GetWorkspaceFolders() []*WorkspaceFolder { return x.workspaceFolders }
func (x *InitializeParams) SetWorkspaceFolders(value []*WorkspaceFolder) { x.workspaceFolders = value }

func (x *InitializeParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *InitializeParams) HashCode() int32       { return dataHash(x) }
func (x *InitializeParams) String() string        { return dataString(x) }

// InitializedParams is the parameter of initialized.
type InitializedParams struct{}

func (x *InitializedParams) Equals(other any) bool { return dataEquals(x, other) }
// Generated empty record source SHA-256 e3e30c7f41b7de1c511067cd4676b02bfa40039825982ed867b9482704769f03.
func (x *InitializedParams) HashCode() int32 { return 1 }
func (x *InitializedParams) String() string        { return dataString(x) }

// ServerInfo is the generated optional name/version record of the server.
// LSP4J 0.20.1 source SHA-256 eedb04148ca31b4c68ae6a04f319bac4f9eb98dda52241baea34b8fac5dbf586.
// The Java no-argument constructor leaves name null; the named constructors
// and setter check non-null. A pointer represents that distinction from "".
type ServerInfo struct {
	name    *string
	version *string
}

func NewServerInfo(name *string) *ServerInfo {
	return &ServerInfo{name: required(name, "name")}
}
func NewServerInfoWithVersion(name *string, version *string) *ServerInfo {
	x := NewServerInfo(name)
	x.version = version
	return x
}
func (x *ServerInfo) GetName() *string { return x.name }
func (x *ServerInfo) SetName(name *string) { x.name = required(name, "name") }
func (x *ServerInfo) GetVersion() *string { return x.version }
func (x *ServerInfo) SetVersion(version *string) { x.version = version }
// These simple generated records compare their represented nullable values,
// not pointer identities. Null differs from the present zero value.
func equalProtocolOptionalString(left *string, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
func equalProtocolOptionalBoolean(left *bool, right *bool) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
func (x *ServerInfo) Equals(other any) bool {
	y, ok := other.(*ServerInfo)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalString(x.name, y.name) && equalProtocolOptionalString(x.version, y.version)
}
func (x *ServerInfo) HashCode() int32 {
	name, nameOK := nullableProtocolStringValueHash(x.name)
	version, versionOK := nullableProtocolStringValueHash(x.version)
	if !nameOK || !versionOK {
		return dataHash(x)
	}
	return 31*(31+name) + version
}
func (x *ServerInfo) String() string { return dataString(x) }

// InitializeResult is the result of initialize.
// Generated source SHA-256 a7ae888482f454b2c161123b890ceb0219bec908f86477457450b7d0455e1640.
type InitializeResult struct {
	capabilities *ServerCapabilities
	serverInfo   *ServerInfo
}

func NewInitializeResult(capabilities *ServerCapabilities) *InitializeResult {
	return &InitializeResult{capabilities: required(capabilities, "capabilities")}
}
func NewInitializeResultWithServerInfo(capabilities *ServerCapabilities, serverInfo *ServerInfo) *InitializeResult {
	x := NewInitializeResult(capabilities)
	x.serverInfo = serverInfo
	return x
}
func (x *InitializeResult) GetCapabilities() *ServerCapabilities { return x.capabilities }
func (x *InitializeResult) SetCapabilities(capabilities *ServerCapabilities) {
	x.capabilities = required(capabilities, "capabilities")
}
func (x *InitializeResult) GetServerInfo() *ServerInfo { return x.serverInfo }
func (x *InitializeResult) SetServerInfo(serverInfo *ServerInfo) { x.serverInfo = serverInfo }

func (x *InitializeResult) Equals(other any) bool { return dataEquals(x, other) }
func (x *InitializeResult) HashCode() int32       { return dataHash(x) }
func (x *InitializeResult) String() string        { return dataString(x) }

// SetTraceParams is the parameter of $/setTrace.
// Generated source SHA-256 59ec68efe4e7abf04ada1ce8f47ac49c3751b0dfafbc61d8a40664f404e5b305.
// The no-argument constructor leaves value null; the named constructor and
// setter require a non-null value. This is metadata, not trace configuration.
type SetTraceParams struct {
	value *string
}

func NewSetTraceParams(value *string) *SetTraceParams {
	return &SetTraceParams{value: required(value, "value")}
}
func (x *SetTraceParams) GetValue() *string { return x.value }
func (x *SetTraceParams) SetValue(value *string) { x.value = required(value, "value") }

func (x *SetTraceParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *SetTraceParams) HashCode() int32 {
	value, ok := nullableProtocolStringValueHash(x.value)
	if !ok {
		return dataHash(x)
	}
	return 31 + value
}
func (x *SetTraceParams) String() string        { return dataString(x) }

// WorkDoneProgressCancelParams is the parameter of window/workDoneProgress/cancel.
// Generated source SHA-256 2225da147031ab346eb33003a1ba4ffb37e856c78da1bc1bd7e2907740d35715.
// The zero value has a null token. Named construction and all setters require
// a non-null token; null overload arguments throw before changing the field.
// This is inert metadata only, not progress cancellation.
type WorkDoneProgressCancelParams struct {
	token *Either[string, int]
}

func NewWorkDoneProgressCancelParams(token *Either[string, int]) *WorkDoneProgressCancelParams {
	return &WorkDoneProgressCancelParams{token: required(token, "token")}
}
func (x *WorkDoneProgressCancelParams) GetToken() *Either[string, int] { return x.token }
func (x *WorkDoneProgressCancelParams) SetToken(value *Either[string, int]) { x.token = required(value, "token") }
func (x *WorkDoneProgressCancelParams) SetTokenString(value *string) {
	x.token = EitherForLeft[string, int](*required(value, "token"))
}
func (x *WorkDoneProgressCancelParams) SetTokenInteger(value *int) {
	x.token = EitherForRight[string, int](*required(value, "token"))
}

func (x *WorkDoneProgressCancelParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *WorkDoneProgressCancelParams) HashCode() int32       { return dataHash(x) }
func (x *WorkDoneProgressCancelParams) String() string        { return dataString(x) }

// LSP4J 0.20.1 generated options contain inherited nullable progress
// and registration properties. The flattened order below follows their
// explicit toString builder calls; absent properties remain nil, as in
// the original constructors actually used by ViperServer. Source artifact
// SHA-256 99c9b4a360aefaa1d4ab999600fd3635b45ee1ae014d62bd53dc42b9b029cc65.
//
// CompletionItemOptions is the optional descriptor of server-supported
// completion-item features.
type CompletionItemOptions struct {
	labelDetailsSupport *bool
}

// Generated constructor source SHA-256 54b783c95faaf1a88bfba11abfcf50c05e718fc475614139c5abba88060e8327.
func NewCompletionItemOptions(labelDetailsSupport *bool) *CompletionItemOptions { return &CompletionItemOptions{labelDetailsSupport: labelDetailsSupport} }
func (x *CompletionItemOptions) GetLabelDetailsSupport() *bool { return x.labelDetailsSupport }
func (x *CompletionItemOptions) SetLabelDetailsSupport(value *bool) {
	x.labelDetailsSupport = value
}
// Generated Boolean value fields use Java Boolean.hashCode, with null zero.
func nullableProtocolBooleanValueHash(value *bool) int32 {
	if value == nil {
		return 0
	}
	if *value {
		return 1231
	}
	return 1237
}
func (x *CompletionItemOptions) Equals(other any) bool {
	y, ok := other.(*CompletionItemOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.labelDetailsSupport, y.labelDetailsSupport)
}
func (x *CompletionItemOptions) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.labelDetailsSupport) }
func (x *CompletionItemOptions) String() string { return dataString(x) }

// DocumentFilter is the optional language/scheme/pattern registration filter.
type DocumentFilter struct {
	language *string
	scheme   *string
	pattern  *string
}

// Generated constructor source SHA-256 a79bc2e3ae4e737ffa297439880d9b5ff6d0de894a9601977064972eb7aa6e94.
func NewDocumentFilter(language *string, scheme *string, pattern *string) *DocumentFilter {
	return &DocumentFilter{language: language, scheme: scheme, pattern: pattern}
}
func (x *DocumentFilter) GetLanguage() *string { return x.language }
func (x *DocumentFilter) SetLanguage(value *string) { x.language = value }
func (x *DocumentFilter) GetScheme() *string { return x.scheme }
func (x *DocumentFilter) SetScheme(value *string) { x.scheme = value }
func (x *DocumentFilter) GetPattern() *string { return x.pattern }
func (x *DocumentFilter) SetPattern(value *string) { x.pattern = value }
func (x *DocumentFilter) representedValueHash() (int32, bool) {
	language, languageOK := nullableProtocolStringValueHash(x.language)
	scheme, schemeOK := nullableProtocolStringValueHash(x.scheme)
	pattern, patternOK := nullableProtocolStringValueHash(x.pattern)
	if !languageOK || !schemeOK || !patternOK {
		return 0, false
	}
	return 31*(31*(31+language)+scheme) + pattern, true
}
func (x *DocumentFilter) Equals(other any) bool {
	y, ok := other.(*DocumentFilter)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalString(x.language, y.language) && equalProtocolOptionalString(x.scheme, y.scheme) && equalProtocolOptionalString(x.pattern, y.pattern)
}
func (x *DocumentFilter) HashCode() int32 {
	h, ok := x.representedValueHash()
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *DocumentFilter) String() string { return dataString(x) }

// DocumentLinkOptions configures textDocument/documentLink.
type DocumentLinkOptions struct {
	resolveProvider  *bool
	workDoneProgress *bool
}

func NewDocumentLinkOptions(resolveProvider bool) *DocumentLinkOptions {
	return NewDocumentLinkOptionsNullable(&resolveProvider)
}

// Generated source SHA-256 719fae319df61b89dcca9e1f658615a35d9c7255c83bdfd20d9f7078d0d06db6.
func NewDocumentLinkOptionsNullable(resolveProvider *bool) *DocumentLinkOptions {
	return &DocumentLinkOptions{resolveProvider: resolveProvider}
}
func (x *DocumentLinkOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *DocumentLinkOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }

func (x *DocumentLinkOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentLinkOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }

func (x *DocumentLinkOptions) Equals(other any) bool { return dataEquals(x, other) }
// Generated AbstractWorkDoneProgressOptions source SHA-256
// ad6479cb3997dbd23f25537e2f3d247295dc3aff1a73b9f5868fe81499c6d060.
// The generated subclass hash folds its own fields after this superclass.
func workDoneOptionValueHash(value *bool) int32 {
	return 31 + nullableProtocolBooleanValueHash(value)
}
func (x *DocumentLinkOptions) HashCode() int32 {
	return 31*workDoneOptionValueHash(x.workDoneProgress) + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *DocumentLinkOptions) String() string        { return dataString(x) }

// CodeLensOptions configures textDocument/codeLens.
type CodeLensOptions struct {
	resolveProvider  *bool
	workDoneProgress *bool
}

func NewCodeLensOptions(resolveProvider bool) *CodeLensOptions {
	return NewCodeLensOptionsNullable(&resolveProvider)
}

// Generated source SHA-256 0b8defc5349e4a54ca173b81d6d2a2dfb53a939b64d964e36ea399f31f2e197a.
func NewCodeLensOptionsNullable(resolveProvider *bool) *CodeLensOptions {
	return &CodeLensOptions{resolveProvider: resolveProvider}
}
func (x *CodeLensOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *CodeLensOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }

func (x *CodeLensOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *CodeLensOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }

func (x *CodeLensOptions) Equals(other any) bool { return dataEquals(x, other) }
func (x *CodeLensOptions) HashCode() int32 {
	return 31*workDoneOptionValueHash(x.workDoneProgress) + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *CodeLensOptions) String() string        { return dataString(x) }

// CompletionOptions configures textDocument/completion.
type CompletionOptions struct {
	resolveProvider     *bool
	triggerCharacters   []string
	allCommitCharacters []string
	completionItem      *CompletionItemOptions
	workDoneProgress    *bool
}

func NewCompletionOptions(resolveProvider bool, triggerCharacters []string) *CompletionOptions {
	return NewCompletionOptionsNullable(&resolveProvider, nonNull(triggerCharacters))
}

// Generated source SHA-256 96b44001b5581f775d6ae95873bf447dcb25df07beb26ae564219acc31e17540.
// The existing Scala adapter above supplies a non-null list; the original
// Java constructor preserves a nullable list and boxed provider flag.
func NewCompletionOptionsNullable(resolveProvider *bool, triggerCharacters []string) *CompletionOptions {
	return &CompletionOptions{resolveProvider: resolveProvider, triggerCharacters: triggerCharacters}
}
func (x *CompletionOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *CompletionOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *CompletionOptions) GetTriggerCharacters() []string { return x.triggerCharacters }
func (x *CompletionOptions) SetTriggerCharacters(value []string) { x.triggerCharacters = value }

func (x *CompletionOptions) GetAllCommitCharacters() []string { return x.allCommitCharacters }
func (x *CompletionOptions) SetAllCommitCharacters(value []string) { x.allCommitCharacters = value }
func (x *CompletionOptions) GetCompletionItem() *CompletionItemOptions { return x.completionItem }
func (x *CompletionOptions) SetCompletionItem(value *CompletionItemOptions) { x.completionItem = value }

func (x *CompletionOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *CompletionOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }

func (x *CompletionOptions) Equals(other any) bool { return dataEquals(x, other) }
func (x *CompletionOptions) HashCode() int32 {
	triggers, triggerOK := protocolStringListValueHash(x.triggerCharacters)
	commits, commitOK := protocolStringListValueHash(x.allCommitCharacters)
	if !triggerOK || !commitOK {
		return dataHash(x)
	}
	var item int32
	if x.completionItem != nil {
		item = x.completionItem.HashCode()
	}
	result := workDoneOptionValueHash(x.workDoneProgress)
	result = 31*result + nullableProtocolBooleanValueHash(x.resolveProvider)
	result = 31*result + triggers
	result = 31*result + commits
	return 31*result + item
}
func (x *CompletionOptions) String() string        { return dataString(x) }

// SignatureHelpOptions configures textDocument/signatureHelp.
type SignatureHelpOptions struct {
	triggerCharacters   []string
	retriggerCharacters []string
	workDoneProgress    *bool
}

func NewSignatureHelpOptions(triggerCharacters []string, retriggerCharacters []string) *SignatureHelpOptions {
	return NewSignatureHelpOptionsNullable(nonNull(triggerCharacters), nonNull(retriggerCharacters))
}

// Generated source SHA-256 dbb3514a01a2fbd04c70d032497fce6f14c9f1b6ad9820c70ac0e18f42ed9da4.
func NewSignatureHelpOptionsWithTriggerCharacters(triggerCharacters []string) *SignatureHelpOptions {
	return &SignatureHelpOptions{triggerCharacters: triggerCharacters}
}
func NewSignatureHelpOptionsNullable(triggerCharacters []string, retriggerCharacters []string) *SignatureHelpOptions {
	x := NewSignatureHelpOptionsWithTriggerCharacters(triggerCharacters)
	x.retriggerCharacters = retriggerCharacters
	return x
}
func (x *SignatureHelpOptions) GetTriggerCharacters() []string { return x.triggerCharacters }
func (x *SignatureHelpOptions) SetTriggerCharacters(value []string) { x.triggerCharacters = value }
func (x *SignatureHelpOptions) GetRetriggerCharacters() []string { return x.retriggerCharacters }
func (x *SignatureHelpOptions) SetRetriggerCharacters(value []string) { x.retriggerCharacters = value }

func (x *SignatureHelpOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *SignatureHelpOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }

func (x *SignatureHelpOptions) Equals(other any) bool { return dataEquals(x, other) }
func (x *SignatureHelpOptions) HashCode() int32 {
	triggers, triggerOK := protocolStringListValueHash(x.triggerCharacters)
	retriggers, retriggerOK := protocolStringListValueHash(x.retriggerCharacters)
	if !triggerOK || !retriggerOK {
		return dataHash(x)
	}
	result := workDoneOptionValueHash(x.workDoneProgress)
	result = 31*result + triggers
	return 31*result + retriggers
}
func (x *SignatureHelpOptions) String() string        { return dataString(x) }

// RenameOptions configures textDocument/rename.
type RenameOptions struct {
	prepareProvider  *bool
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func NewRenameOptions(prepareProvider bool) *RenameOptions {
	return NewRenameOptionsNullable(&prepareProvider)
}

// Generated source SHA-256 20b9630628172a12a2b7f501e8cc09f4cb3b9bd312a84f55363dccbf57f93fee.
func NewRenameOptionsNullable(prepareProvider *bool) *RenameOptions {
	return &RenameOptions{prepareProvider: prepareProvider}
}
func (x *RenameOptions) GetPrepareProvider() *bool { return x.prepareProvider }
func (x *RenameOptions) SetPrepareProvider(value *bool) { x.prepareProvider = value }

func (x *RenameOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *RenameOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }

func (x *RenameOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *RenameOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }

func (x *RenameOptions) Equals(other any) bool { return dataEquals(x, other) }
// Generated TextDocumentRegistrationOptions source SHA-256
// 559388788a3b0ccbc77e742357ffd4f39ca39db362e34191adc82a4c1e5170cb.
// Generated AbstractTextDocumentRegistrationAndWorkDoneProgressOptions source
// a445c547f8137c4b4e0a1ff3790c51ab036a58f5a42b717c0088d8b748c1f01f.
// The superclass folds documentSelector before workDoneProgress; the
// flattened fields in the native struct are not the original hash order.
func registrationOptionValueHash(selector []*DocumentFilter, progress *bool) (int32, bool) {
	var list int32
	if selector != nil {
		list = 1
		for _, filter := range selector {
			var h int32
			if filter != nil {
				var ok bool
				h, ok = filter.representedValueHash()
				if !ok {
					return 0, false
				}
			}
			list = 31*list + h
		}
	}
	return 31*(31+list) + nullableProtocolBooleanValueHash(progress), true
}
func (x *RenameOptions) HashCode() int32 {
	base, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return 31*base + nullableProtocolBooleanValueHash(x.prepareProvider)
}
func (x *RenameOptions) String() string        { return dataString(x) }

// SemanticTokensLegend names the token types and modifiers by index.
type SemanticTokensLegend struct {
	tokenTypes     []string
	tokenModifiers []string
}

func NewSemanticTokensLegend(tokenTypes []string, tokenModifiers []string) *SemanticTokensLegend {
	return &SemanticTokensLegend{tokenTypes: nonNull(tokenTypes), tokenModifiers: nonNull(tokenModifiers)}
}

// Generated SemanticTokensLegend source SHA-256
// ebf62ebe87b16489cd34e223ac3d3c155dfec78ccfa3373210f6fda0e41503d0.
// The original named constructor/setters require both list references;
// retain the current Viper Scala-list adapter above.
func NewSemanticTokensLegendRequired(tokenTypes []string, tokenModifiers []string) *SemanticTokensLegend {
	x := &SemanticTokensLegend{}
	x.SetTokenTypes(tokenTypes)
	x.SetTokenModifiers(tokenModifiers)
	return x
}
func (x *SemanticTokensLegend) GetTokenTypes() []string { return x.tokenTypes }
func (x *SemanticTokensLegend) SetTokenTypes(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: tokenTypes")
	}
	x.tokenTypes = value
}
func (x *SemanticTokensLegend) GetTokenModifiers() []string { return x.tokenModifiers }
func (x *SemanticTokensLegend) SetTokenModifiers(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: tokenModifiers")
	}
	x.tokenModifiers = value
}

func (x *SemanticTokensLegend) Equals(other any) bool { return dataEquals(x, other) }
// The represented string lists follow the Java List.hashCode value contract:
// nil list contributes zero, an empty present list has seed 1, and element
// order matters. Native []string cannot represent a null element.
func protocolStringListValueHash(values []string) (int32, bool) {
	if values == nil {
		return 0, true
	}
	var result int32 = 1
	for _, value := range values {
		h, ok := nullableProtocolStringValueHash(&value)
		if !ok {
			return 0, false
		}
		result = 31*result + h
	}
	return result, true
}
func (x *SemanticTokensLegend) HashCode() int32 {
	types, typesOK := protocolStringListValueHash(x.tokenTypes)
	modifiers, modifiersOK := protocolStringListValueHash(x.tokenModifiers)
	if !typesOK || !modifiersOK {
		return dataHash(x)
	}
	return 31*(31+types) + modifiers
}
func (x *SemanticTokensLegend) String() string        { return dataString(x) }

// SemanticTokensServerFull is the generated full-request metadata record
// (LSP4J 0.20.1 source SHA-256 60db029925adfae19d38b193f9cbfdffb6e7e859e9d49020924e7e2d857ac677).
type SemanticTokensServerFull struct {
	delta *bool
}

func NewSemanticTokensServerFull(delta *bool) *SemanticTokensServerFull {
	return &SemanticTokensServerFull{delta: delta}
}
func (x *SemanticTokensServerFull) GetDelta() *bool { return x.delta }
func (x *SemanticTokensServerFull) SetDelta(delta *bool) { x.delta = delta }
func (x *SemanticTokensServerFull) Equals(other any) bool {
	y, ok := other.(*SemanticTokensServerFull)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.delta, y.delta)
}
func (x *SemanticTokensServerFull) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.delta) }
func (x *SemanticTokensServerFull) String() string { return dataString(x) }

// SemanticTokensWithRegistrationOptions configures textDocument/semanticTokens.
// Generated source SHA-256 0cae1f8ba47f66367aad58737ba7d719a273a6ed4d4f25e5f01fae0c3cb6d81e.
// Nullable union fields preserve the explicit alternative used by the original
// constructor. The current server uses only the full Boolean alternative.
// Arbitrary Java Object representations and complete alternate codec behavior
// are not qualified by this field-level translation.
type SemanticTokensWithRegistrationOptions struct {
	legend           *SemanticTokensLegend
	range_           *Either[bool, any]
	full             *Either[bool, *SemanticTokensServerFull]
	id               *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func NewSemanticTokensWithRegistrationOptions(legend *SemanticTokensLegend, full bool) *SemanticTokensWithRegistrationOptions {
	return NewSemanticTokensWithRegistrationOptionsBoolean(legend, &full)
}
func NewSemanticTokensWithRegistrationOptionsLegend(legend *SemanticTokensLegend) *SemanticTokensWithRegistrationOptions {
	return &SemanticTokensWithRegistrationOptions{legend: required(legend, "legend")}
}
func NewSemanticTokensWithRegistrationOptionsBoolean(legend *SemanticTokensLegend, full *bool) *SemanticTokensWithRegistrationOptions {
	x := NewSemanticTokensWithRegistrationOptionsLegend(legend)
	x.SetFullBoolean(full)
	return x
}
func NewSemanticTokensWithRegistrationOptionsObject(legend *SemanticTokensLegend, full *SemanticTokensServerFull) *SemanticTokensWithRegistrationOptions {
	x := NewSemanticTokensWithRegistrationOptionsLegend(legend)
	x.SetFullObject(full)
	return x
}
func NewSemanticTokensWithRegistrationOptionsBooleanRange(legend *SemanticTokensLegend, full *bool, range_ *bool) *SemanticTokensWithRegistrationOptions {
	x := NewSemanticTokensWithRegistrationOptionsBoolean(legend, full)
	x.SetRangeBoolean(range_)
	return x
}
func NewSemanticTokensWithRegistrationOptionsObjectRange(legend *SemanticTokensLegend, full *SemanticTokensServerFull, range_ *bool) *SemanticTokensWithRegistrationOptions {
	x := NewSemanticTokensWithRegistrationOptionsObject(legend, full)
	x.SetRangeBoolean(range_)
	return x
}
func NewSemanticTokensWithRegistrationOptionsSelector(legend *SemanticTokensLegend, full *SemanticTokensServerFull, range_ *bool, documentSelector []*DocumentFilter) *SemanticTokensWithRegistrationOptions {
	x := NewSemanticTokensWithRegistrationOptionsObjectRange(legend, full, range_)
	x.SetDocumentSelector(documentSelector)
	return x
}
func (x *SemanticTokensWithRegistrationOptions) GetLegend() *SemanticTokensLegend { return x.legend }
func (x *SemanticTokensWithRegistrationOptions) SetLegend(legend *SemanticTokensLegend) {
	x.legend = required(legend, "legend")
}
func (x *SemanticTokensWithRegistrationOptions) GetRange() *Either[bool, any] { return x.range_ }
func (x *SemanticTokensWithRegistrationOptions) SetRange(value *Either[bool, any]) { x.range_ = value }
func (x *SemanticTokensWithRegistrationOptions) SetRangeBoolean(value *bool) {
	if value == nil {
		x.range_ = nil
		return
	}
	x.range_ = EitherForLeft[bool, any](*value)
}
func (x *SemanticTokensWithRegistrationOptions) GetFull() *Either[bool, *SemanticTokensServerFull] { return x.full }
func (x *SemanticTokensWithRegistrationOptions) SetFull(value *Either[bool, *SemanticTokensServerFull]) { x.full = value }
func (x *SemanticTokensWithRegistrationOptions) SetFullBoolean(value *bool) {
	if value == nil {
		x.full = nil
		return
	}
	x.full = EitherForLeft[bool, *SemanticTokensServerFull](*value)
}
func (x *SemanticTokensWithRegistrationOptions) SetFullObject(value *SemanticTokensServerFull) {
	if value == nil {
		x.full = nil
		return
	}
	x.full = EitherForRight[bool, *SemanticTokensServerFull](value)
}
func (x *SemanticTokensWithRegistrationOptions) GetId() *string { return x.id }
func (x *SemanticTokensWithRegistrationOptions) SetId(value *string) { x.id = value }
func (x *SemanticTokensWithRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *SemanticTokensWithRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *SemanticTokensWithRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *SemanticTokensWithRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }

func (x *SemanticTokensWithRegistrationOptions) Equals(other any) bool { return dataEquals(x, other) }
func (x *SemanticTokensWithRegistrationOptions) HashCode() int32       { return dataHash(x) }
func (x *SemanticTokensWithRegistrationOptions) String() string        { return dataString(x) }

// SaveOptions represents the generated optional save notification metadata.
// LSP4J 0.20.1 source SHA-256 b1a3f7ff0512aa0f3dadef9678ccc2eb72a22fae841a9748d5082f8873f3eed5.
type SaveOptions struct {
	includeText *bool
}

func NewSaveOptions(includeText *bool) *SaveOptions { return &SaveOptions{includeText: includeText} }
func (x *SaveOptions) GetIncludeText() *bool { return x.includeText }
func (x *SaveOptions) SetIncludeText(value *bool) { x.includeText = value }
func (x *SaveOptions) Equals(other any) bool {
	y, ok := other.(*SaveOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.includeText, y.includeText)
}
func (x *SaveOptions) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.includeText) }
func (x *SaveOptions) String() string { return dataString(x) }

// TextDocumentSyncOptions represents the generated detailed form of
// textDocumentSync. Source SHA-256 7c1c9fcfafbad31e3cec45c86d1d6afe020003ebef28704b9cb64b8ba3954e1b.
// All fields and union alternatives are nullable in the original.
type TextDocumentSyncOptions struct {
	openClose         *bool
	change            *TextDocumentSyncKindValue
	willSave          *bool
	willSaveWaitUntil *bool
	save              *Either[bool, *SaveOptions]
}

func (x *TextDocumentSyncOptions) GetOpenClose() *bool { return x.openClose }
func (x *TextDocumentSyncOptions) SetOpenClose(value *bool) { x.openClose = value }
func (x *TextDocumentSyncOptions) GetChange() *TextDocumentSyncKindValue { return x.change }
func (x *TextDocumentSyncOptions) SetChange(value *TextDocumentSyncKindValue) { x.change = value }
func (x *TextDocumentSyncOptions) GetWillSave() *bool { return x.willSave }
func (x *TextDocumentSyncOptions) SetWillSave(value *bool) { x.willSave = value }
func (x *TextDocumentSyncOptions) GetWillSaveWaitUntil() *bool { return x.willSaveWaitUntil }
func (x *TextDocumentSyncOptions) SetWillSaveWaitUntil(value *bool) { x.willSaveWaitUntil = value }
func (x *TextDocumentSyncOptions) GetSave() *Either[bool, *SaveOptions] { return x.save }
func (x *TextDocumentSyncOptions) SetSave(value *Either[bool, *SaveOptions]) { x.save = value }
func (x *TextDocumentSyncOptions) SetSaveBoolean(value *bool) {
	if value == nil {
		x.save = nil
		return
	}
	x.save = EitherForLeft[bool, *SaveOptions](*value)
}
func (x *TextDocumentSyncOptions) SetSaveOptions(value *SaveOptions) {
	if value == nil {
		x.save = nil
		return
	}
	x.save = EitherForRight[bool, *SaveOptions](value)
}
// For the represented Boolean/SaveOptions alternatives, the pinned JSON-RPC
// Either.equals compares the selected non-null value (source SHA-256
// 2eecfb3c8e15f1ee819236986b7005c58ae664eac0a7340dea2990be7864f1fc).
// This is only the sync metadata field's nominal value comparison; the
// shared generic Either implementation and wire handling are untouched.
func equalProtocolSaveOption(left *Either[bool, *SaveOptions], right *Either[bool, *SaveOptions]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if !left.isRight {
		return left.left == right.left
	}
	if left.right == nil || right.right == nil {
		return left.right == nil && right.right == nil
	}
	return left.right.Equals(right.right)
}
func (x *TextDocumentSyncOptions) Equals(other any) bool {
	y, ok := other.(*TextDocumentSyncOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.openClose, y.openClose) {
		return false
	}
	if x.change == nil || y.change == nil {
		if x.change != nil || y.change != nil {
			return false
		}
	} else if *x.change != *y.change {
		return false
	}
	return equalProtocolOptionalBoolean(x.willSave, y.willSave) &&
		equalProtocolOptionalBoolean(x.willSaveWaitUntil, y.willSaveWaitUntil) &&
		equalProtocolSaveOption(x.save, y.save)
}
func (x *TextDocumentSyncOptions) String() string { return dataString(x) }

// HoverOptions is the generated work-done-only option record.
// LSP4J 0.20.1 source SHA-256 48851d309d45fd5952c8550d74cff190a3ceb1619e0c06e0f37040c2892175ee.
type HoverOptions struct {
	workDoneProgress *bool
}

func (x *HoverOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *HoverOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *HoverOptions) Equals(other any) bool {
	y, ok := other.(*HoverOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *HoverOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *HoverOptions) String() string { return dataString(x) }

// DefinitionOptions is the generated work-done-only option record.
// LSP4J 0.20.1 source SHA-256 c3a851da22379e09e7967e7d1e182432b6d0da5ff58293666379d11f6b5ff3ce.
type DefinitionOptions struct {
	workDoneProgress *bool
}

func (x *DefinitionOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DefinitionOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DefinitionOptions) Equals(other any) bool {
	y, ok := other.(*DefinitionOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *DefinitionOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *DefinitionOptions) String() string { return dataString(x) }

// ReferenceOptions is the generated work-done-only option record.
// LSP4J 0.20.1 source SHA-256 5a04c8d19c64d060e8640dd0c85ebf41709d44703086f3db4e30163888cfbc96.
type ReferenceOptions struct {
	workDoneProgress *bool
}

func (x *ReferenceOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *ReferenceOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *ReferenceOptions) Equals(other any) bool {
	y, ok := other.(*ReferenceOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *ReferenceOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *ReferenceOptions) String() string { return dataString(x) }

// DocumentHighlightOptions is the generated work-done-only option record.
// LSP4J 0.20.1 source SHA-256 1ae79f574c3aa8c545a21348ffbb58b0f4840d70740b419b3f94b9e0d9332ffe.
type DocumentHighlightOptions struct {
	workDoneProgress *bool
}

func (x *DocumentHighlightOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentHighlightOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentHighlightOptions) Equals(other any) bool {
	y, ok := other.(*DocumentHighlightOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *DocumentHighlightOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *DocumentHighlightOptions) String() string { return dataString(x) }

// DocumentFormattingOptions is the generated work-done-only option record.
// LSP4J 0.20.1 source SHA-256 326e15a289e846deca0e4bce812a31ac43a425ed1665f2f7286cbd496142129e.
type DocumentFormattingOptions struct {
	workDoneProgress *bool
}

func (x *DocumentFormattingOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentFormattingOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentFormattingOptions) Equals(other any) bool {
	y, ok := other.(*DocumentFormattingOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *DocumentFormattingOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *DocumentFormattingOptions) String() string { return dataString(x) }

// DocumentSymbolOptions is the generated symbol provider metadata.
// LSP4J 0.20.1 source SHA-256 4e22714dce054494e3e34441e3458c1413635809ad93d98c87acf289c77b4861.
type DocumentSymbolOptions struct {
	label            *string
	workDoneProgress *bool
}

// Generated constructor source SHA-256 4e22714dce054494e3e34441e3458c1413635809ad93d98c87acf289c77b4861.
func NewDocumentSymbolOptions(label *string) *DocumentSymbolOptions { return &DocumentSymbolOptions{label: label} }
func (x *DocumentSymbolOptions) GetLabel() *string { return x.label }
func (x *DocumentSymbolOptions) SetLabel(value *string) { x.label = value }
func (x *DocumentSymbolOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentSymbolOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentSymbolOptions) Equals(other any) bool {
	y, ok := other.(*DocumentSymbolOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalString(x.label, y.label)
}
func (x *DocumentSymbolOptions) HashCode() int32 {
	label, ok := nullableProtocolStringValueHash(x.label)
	if !ok {
		return dataHash(x)
	}
	return 31*workDoneOptionValueHash(x.workDoneProgress) + label
}
func (x *DocumentSymbolOptions) String() string { return dataString(x) }

// CodeActionOptions is the generated action provider metadata.
// LSP4J 0.20.1 source SHA-256 75769a4f4f6d9ea310b1578f3b61a233393a82705e921628dd1bee7a016057d3.
type CodeActionOptions struct {
	codeActionKinds  []string
	resolveProvider  *bool
	workDoneProgress *bool
}

// Generated constructor source SHA-256 75769a4f4f6d9ea310b1578f3b61a233393a82705e921628dd1bee7a016057d3.
func NewCodeActionOptions(codeActionKinds []string) *CodeActionOptions { return &CodeActionOptions{codeActionKinds: codeActionKinds} }
func (x *CodeActionOptions) GetCodeActionKinds() []string { return x.codeActionKinds }
func (x *CodeActionOptions) SetCodeActionKinds(value []string) { x.codeActionKinds = value }
func (x *CodeActionOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *CodeActionOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *CodeActionOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *CodeActionOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
// Java Lists compare each represented String value in order. A null list is
// distinct from an allocated empty list; native []string has no null entries.
func equalProtocolStringList(left []string, right []string) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, value := range left {
		if value != right[i] {
			return false
		}
	}
	return true
}
func (x *CodeActionOptions) Equals(other any) bool {
	y, ok := other.(*CodeActionOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolStringList(x.codeActionKinds, y.codeActionKinds) && equalProtocolOptionalBoolean(x.resolveProvider, y.resolveProvider)
}
func (x *CodeActionOptions) HashCode() int32 {
	kinds, ok := protocolStringListValueHash(x.codeActionKinds)
	if !ok {
		return dataHash(x)
	}
	return 31*(31*workDoneOptionValueHash(x.workDoneProgress)+kinds) + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *CodeActionOptions) String() string { return dataString(x) }

// FoldingRangeProviderOptions is the generated registration metadata.
// LSP4J 0.20.1 source SHA-256 0e9db3985c37fbe67cd728c0b50edaec1ee4c8de4612d0c70b24cfe2cee96732.
type FoldingRangeProviderOptions struct {
	id               *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func NewFoldingRangeProviderOptions(id *string) *FoldingRangeProviderOptions { return &FoldingRangeProviderOptions{id: id} }
func (x *FoldingRangeProviderOptions) GetId() *string { return x.id }
func (x *FoldingRangeProviderOptions) SetId(value *string) { x.id = value }
func (x *FoldingRangeProviderOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *FoldingRangeProviderOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *FoldingRangeProviderOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *FoldingRangeProviderOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
// The registration superclass compares selector list values first and then
// the nullable workDone flag. A null selector list or element retains its
// own meaning; a present filter compares its nominal metadata value.
func equalProtocolDocumentSelector(left []*DocumentFilter, right []*DocumentFilter) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, value := range left {
		if value == nil {
			if right[i] != nil {
				return false
			}
		} else if !value.Equals(right[i]) {
			return false
		}
	}
	return true
}
func (x *FoldingRangeProviderOptions) Equals(other any) bool {
	y, ok := other.(*FoldingRangeProviderOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalString(x.id, y.id)
}
func (x *FoldingRangeProviderOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *FoldingRangeProviderOptions) String() string { return dataString(x) }

// LinkedEditingRangeRegistrationOptions is the generated registration metadata.
// LSP4J 0.20.1 source SHA-256 e2f2bd49e27e43989eda6ae4065822e01183d40deab86ae74c2c65421c7d98f4.
type LinkedEditingRangeRegistrationOptions struct {
	id               *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func NewLinkedEditingRangeRegistrationOptions(id *string) *LinkedEditingRangeRegistrationOptions { return &LinkedEditingRangeRegistrationOptions{id: id} }
func (x *LinkedEditingRangeRegistrationOptions) GetId() *string { return x.id }
func (x *LinkedEditingRangeRegistrationOptions) SetId(value *string) { x.id = value }
func (x *LinkedEditingRangeRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *LinkedEditingRangeRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *LinkedEditingRangeRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *LinkedEditingRangeRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *LinkedEditingRangeRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*LinkedEditingRangeRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalString(x.id, y.id)
}
func (x *LinkedEditingRangeRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *LinkedEditingRangeRegistrationOptions) String() string { return dataString(x) }

// InlayHintRegistrationOptions is the generated registration metadata.
// LSP4J 0.20.1 source SHA-256 9f46cddf7c7a5c9e0e2d8c71159a09c09b20a20f651d907f74dbd424597a1e6b.
type InlayHintRegistrationOptions struct {
	id               *string
	resolveProvider  *bool
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func NewInlayHintRegistrationOptions(id *string) *InlayHintRegistrationOptions { return &InlayHintRegistrationOptions{id: id} }
func (x *InlayHintRegistrationOptions) GetId() *string { return x.id }
func (x *InlayHintRegistrationOptions) SetId(value *string) { x.id = value }
func (x *InlayHintRegistrationOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *InlayHintRegistrationOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *InlayHintRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *InlayHintRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *InlayHintRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *InlayHintRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *InlayHintRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*InlayHintRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalString(x.id, y.id) && equalProtocolOptionalBoolean(x.resolveProvider, y.resolveProvider)
}
func (x *InlayHintRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*(31*base+id) + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *InlayHintRegistrationOptions) String() string { return dataString(x) }

// DynamicRegistrationCapabilities is a dormant generated metadata class.
// Source SHA-256 f44d115f64515f829f84c84b5d7bd1f04c36f406e83e8a2b5361946a548540dd.
// These descriptors are not wired into the existing raw client capabilities.
type DynamicRegistrationCapabilities struct {
	dynamicRegistration *bool
}

func NewDynamicRegistrationCapabilities(dynamicRegistration *bool) *DynamicRegistrationCapabilities {
	return &DynamicRegistrationCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *DynamicRegistrationCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DynamicRegistrationCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DynamicRegistrationCapabilities) Equals(other any) bool {
	y, ok := other.(*DynamicRegistrationCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration)
}
func (x *DynamicRegistrationCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *DynamicRegistrationCapabilities) String() string { return dataString(x) }

// DiagnosticCapabilities is the dormant generated client metadata class.
// Source SHA-256 da53db83e61952f270bff0293de0044606a9f06a1acd1d26fdcd3fdacd657e18.
// Flattened field order follows its original toString builder.
type DiagnosticCapabilities struct {
	relatedDocumentSupport *bool
	dynamicRegistration    *bool
}

func NewDiagnosticCapabilities(dynamicRegistration *bool) *DiagnosticCapabilities {
	x := &DiagnosticCapabilities{}
	x.SetDynamicRegistration(dynamicRegistration)
	return x
}
func NewDiagnosticCapabilitiesWithRelatedDocumentSupport(dynamicRegistration *bool, relatedDocumentSupport *bool) *DiagnosticCapabilities {
	x := NewDiagnosticCapabilities(dynamicRegistration)
	x.relatedDocumentSupport = relatedDocumentSupport
	return x
}
func (x *DiagnosticCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DiagnosticCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DiagnosticCapabilities) GetRelatedDocumentSupport() *bool { return x.relatedDocumentSupport }
func (x *DiagnosticCapabilities) SetRelatedDocumentSupport(value *bool) { x.relatedDocumentSupport = value }
func (x *DiagnosticCapabilities) Equals(other any) bool {
	y, ok := other.(*DiagnosticCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.relatedDocumentSupport, y.relatedDocumentSupport))
}
func (x *DiagnosticCapabilities) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + nullableProtocolBooleanValueHash(x.relatedDocumentSupport)
}
func (x *DiagnosticCapabilities) String() string { return dataString(x) }

// DiagnosticWorkspaceCapabilities is a dormant generated metadata record.
// Source SHA-256 0ac27ef745eb67e2dc7aaba507fa2b9e96944b0d7319583f6285565a08b110c6.
// No diagnostics refresh request is implemented or sent.
type DiagnosticWorkspaceCapabilities struct {
	refreshSupport *bool
}

func NewDiagnosticWorkspaceCapabilities(refreshSupport *bool) *DiagnosticWorkspaceCapabilities {
	return &DiagnosticWorkspaceCapabilities{refreshSupport: refreshSupport}
}
func (x *DiagnosticWorkspaceCapabilities) GetRefreshSupport() *bool { return x.refreshSupport }
func (x *DiagnosticWorkspaceCapabilities) SetRefreshSupport(value *bool) { x.refreshSupport = value }
func (x *DiagnosticWorkspaceCapabilities) Equals(other any) bool {
	y, ok := other.(*DiagnosticWorkspaceCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.refreshSupport, y.refreshSupport)
}
func (x *DiagnosticWorkspaceCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.refreshSupport) }
func (x *DiagnosticWorkspaceCapabilities) String() string { return dataString(x) }

// DiagnosticsTagSupport is a dormant generated client value descriptor.
// Source SHA-256 9f5df596276c953e65051156a98255f2505bd9bc60a9883f8a229ee7fe6259bf.
// Only the represented enum list constructor and accessors are included;
// Java enum identity hashes and nullable enum list entries are not qualified.
type DiagnosticsTagSupport struct {
	valueSet []DiagnosticTag
}

func NewDiagnosticsTagSupport(valueSet []DiagnosticTag) *DiagnosticsTagSupport {
	x := &DiagnosticsTagSupport{}
	x.SetValueSet(valueSet)
	return x
}
func NewEmptyDiagnosticsTagSupport() *DiagnosticsTagSupport {
	return NewDiagnosticsTagSupport(make([]DiagnosticTag, 0))
}
func (x *DiagnosticsTagSupport) GetValueSet() []DiagnosticTag { return x.valueSet }
func (x *DiagnosticsTagSupport) SetValueSet(value []DiagnosticTag) {
	if value == nil {
		throw(nullPointer, "Property must not be null: valueSet")
	}
	x.valueSet = value
}
func (x *DiagnosticsTagSupport) String() string { return dataString(x) }

// PublishDiagnosticsCapabilities is a dormant generated client descriptor.
// Source SHA-256 b534a70182b7539d8ad7be1b73825bd596b371acc33ac66215be987b91ea521d.
// No existing raw ClientCapabilities or publishing route is changed.
type PublishDiagnosticsCapabilities struct {
	relatedInformation     *bool
	tagSupport             *Either[bool, *DiagnosticsTagSupport]
	versionSupport         *bool
	codeDescriptionSupport *bool
	dataSupport            *bool
}

func NewPublishDiagnosticsCapabilities(relatedInformation *bool) *PublishDiagnosticsCapabilities {
	return &PublishDiagnosticsCapabilities{relatedInformation: relatedInformation}
}
func NewPublishDiagnosticsCapabilitiesWithTagSupport(relatedInformation *bool, tagSupport *DiagnosticsTagSupport) *PublishDiagnosticsCapabilities {
	x := NewPublishDiagnosticsCapabilities(relatedInformation)
	x.SetTagSupportObject(tagSupport)
	return x
}
func NewPublishDiagnosticsCapabilitiesWithVersionSupport(relatedInformation *bool, tagSupport *DiagnosticsTagSupport, versionSupport *bool) *PublishDiagnosticsCapabilities {
	x := NewPublishDiagnosticsCapabilitiesWithTagSupport(relatedInformation, tagSupport)
	x.versionSupport = versionSupport
	return x
}
func (x *PublishDiagnosticsCapabilities) GetRelatedInformation() *bool { return x.relatedInformation }
func (x *PublishDiagnosticsCapabilities) SetRelatedInformation(value *bool) { x.relatedInformation = value }
func (x *PublishDiagnosticsCapabilities) GetTagSupport() *Either[bool, *DiagnosticsTagSupport] { return x.tagSupport }
func (x *PublishDiagnosticsCapabilities) SetTagSupport(value *Either[bool, *DiagnosticsTagSupport]) { x.tagSupport = value }
func (x *PublishDiagnosticsCapabilities) SetTagSupportBoolean(value *bool) {
	if value == nil {
		x.tagSupport = nil
		return
	}
	x.tagSupport = EitherForLeft[bool, *DiagnosticsTagSupport](*value)
}
func (x *PublishDiagnosticsCapabilities) SetTagSupportObject(value *DiagnosticsTagSupport) {
	if value == nil {
		x.tagSupport = nil
		return
	}
	x.tagSupport = EitherForRight[bool, *DiagnosticsTagSupport](value)
}
func (x *PublishDiagnosticsCapabilities) GetVersionSupport() *bool { return x.versionSupport }
func (x *PublishDiagnosticsCapabilities) SetVersionSupport(value *bool) { x.versionSupport = value }
func (x *PublishDiagnosticsCapabilities) GetCodeDescriptionSupport() *bool { return x.codeDescriptionSupport }
func (x *PublishDiagnosticsCapabilities) SetCodeDescriptionSupport(value *bool) { x.codeDescriptionSupport = value }
func (x *PublishDiagnosticsCapabilities) GetDataSupport() *bool { return x.dataSupport }
func (x *PublishDiagnosticsCapabilities) SetDataSupport(value *bool) { x.dataSupport = value }
func (x *PublishDiagnosticsCapabilities) String() string { return dataString(x) }

// DiagnosticRegistrationOptions is a dormant generated metadata record.
// Source SHA-256 c2d409cef8cef988e98c0198b019f5e761f67ea9134788df5425da34a9140e54.
// The flattened field order follows the original toString builder. No
// ServerCapabilities field, registration, request, or diagnostics producer
// is wired by this declaration.
type DiagnosticRegistrationOptions struct {
	id                    *string
	identifier            *string
	interFileDependencies bool
	workspaceDiagnostics  bool
	workDoneProgress      *bool
	documentSelector      []*DocumentFilter
}

func NewDiagnosticRegistrationOptions(id *string) *DiagnosticRegistrationOptions {
	return &DiagnosticRegistrationOptions{id: id}
}
func NewDiagnosticRegistrationOptionsDependencies(interFileDependencies bool, workspaceDiagnostics bool) *DiagnosticRegistrationOptions {
	return &DiagnosticRegistrationOptions{interFileDependencies: interFileDependencies, workspaceDiagnostics: workspaceDiagnostics}
}
func (x *DiagnosticRegistrationOptions) GetId() *string { return x.id }
func (x *DiagnosticRegistrationOptions) SetId(value *string) { x.id = value }
func (x *DiagnosticRegistrationOptions) GetIdentifier() *string { return x.identifier }
func (x *DiagnosticRegistrationOptions) SetIdentifier(value *string) { x.identifier = value }
func (x *DiagnosticRegistrationOptions) IsInterFileDependencies() bool { return x.interFileDependencies }
func (x *DiagnosticRegistrationOptions) SetInterFileDependencies(value bool) { x.interFileDependencies = value }
func (x *DiagnosticRegistrationOptions) IsWorkspaceDiagnostics() bool { return x.workspaceDiagnostics }
func (x *DiagnosticRegistrationOptions) SetWorkspaceDiagnostics(value bool) { x.workspaceDiagnostics = value }
func (x *DiagnosticRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DiagnosticRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DiagnosticRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DiagnosticRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DiagnosticRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DiagnosticRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalString(x.id, y.id) &&
		equalProtocolOptionalString(x.identifier, y.identifier) &&
		x.interFileDependencies == y.interFileDependencies &&
		x.workspaceDiagnostics == y.workspaceDiagnostics
}
func (x *DiagnosticRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	identifier, identifierOK := nullableProtocolStringValueHash(x.identifier)
	if !baseOK || !idOK || !identifierOK {
		return dataHash(x)
	}
	result := 31*base + id
	result = 31*result + identifier
	result = 31*result + nullableProtocolBooleanValueHash(&x.interFileDependencies)
	return 31*result + nullableProtocolBooleanValueHash(&x.workspaceDiagnostics)
}
func (x *DiagnosticRegistrationOptions) String() string { return dataString(x) }

// ServerCapabilities lists what the server provides.
type ServerCapabilities struct {
	textDocumentSync           *Either[TextDocumentSyncKindValue, *TextDocumentSyncOptions]
	hoverProvider              *Either[bool, *HoverOptions]
	completionProvider         *CompletionOptions
	signatureHelpProvider      *SignatureHelpOptions
	definitionProvider         *Either[bool, *DefinitionOptions]
	referencesProvider         *Either[bool, *ReferenceOptions]
	documentHighlightProvider  *Either[bool, *DocumentHighlightOptions]
	documentSymbolProvider     *Either[bool, *DocumentSymbolOptions]
	codeActionProvider         *Either[bool, *CodeActionOptions]
	codeLensProvider           *CodeLensOptions
	documentFormattingProvider *Either[bool, *DocumentFormattingOptions]
	renameProvider             *Either[bool, *RenameOptions]
	documentLinkProvider       *DocumentLinkOptions
	foldingRangeProvider       *Either[bool, *FoldingRangeProviderOptions]
	linkedEditingRangeProvider *Either[bool, *LinkedEditingRangeRegistrationOptions]
	semanticTokensProvider     *SemanticTokensWithRegistrationOptions
	inlayHintProvider          *Either[bool, *InlayHintRegistrationOptions]
}

func NewServerCapabilities() *ServerCapabilities {
	return &ServerCapabilities{}
}

// Generated ServerCapabilities (source SHA-256
// eda6a7a3190b8bf62b2fcd5109e7afc55d7e8a1558b9b1cda67ca99d637f6005)
// uses Either<Kind, Options>. Current ViperServer sets the enum alternative;
// the existing JSON delegate retains its numeric representation.
func (x *ServerCapabilities) SetTextDocumentSync(textDocumentSync TextDocumentSyncKindValue) {
	x.SetTextDocumentSyncKind(&textDocumentSync)
}
func (x *ServerCapabilities) GetTextDocumentSync() *Either[TextDocumentSyncKindValue, *TextDocumentSyncOptions] {
	return x.textDocumentSync
}
func (x *ServerCapabilities) SetTextDocumentSyncEither(value *Either[TextDocumentSyncKindValue, *TextDocumentSyncOptions]) {
	x.textDocumentSync = value
}
func (x *ServerCapabilities) SetTextDocumentSyncKind(value *TextDocumentSyncKindValue) {
	if value == nil {
		x.textDocumentSync = nil
		return
	}
	x.textDocumentSync = EitherForLeft[TextDocumentSyncKindValue, *TextDocumentSyncOptions](*value)
}
func (x *ServerCapabilities) SetTextDocumentSyncOptions(value *TextDocumentSyncOptions) {
	if value == nil {
		x.textDocumentSync = nil
		return
	}
	x.textDocumentSync = EitherForRight[TextDocumentSyncKindValue, *TextDocumentSyncOptions](value)
}
func (x *ServerCapabilities) SetHoverProvider(hoverProvider bool) {
	x.SetHoverProviderBoolean(&hoverProvider)
}
func (x *ServerCapabilities) GetHoverProvider() *Either[bool, *HoverOptions] {
	return x.hoverProvider
}
func (x *ServerCapabilities) SetHoverProviderEither(value *Either[bool, *HoverOptions]) {
	x.hoverProvider = value
}
func (x *ServerCapabilities) SetHoverProviderBoolean(value *bool) {
	if value == nil {
		x.hoverProvider = nil
		return
	}
	x.hoverProvider = EitherForLeft[bool, *HoverOptions](*value)
}
func (x *ServerCapabilities) SetHoverProviderOptions(value *HoverOptions) {
	if value == nil {
		x.hoverProvider = nil
		return
	}
	x.hoverProvider = EitherForRight[bool, *HoverOptions](value)
}
func (x *ServerCapabilities) GetCompletionProvider() *CompletionOptions { return x.completionProvider }
func (x *ServerCapabilities) SetCompletionProvider(completionProvider *CompletionOptions) {
	x.completionProvider = completionProvider
}
func (x *ServerCapabilities) GetSignatureHelpProvider() *SignatureHelpOptions { return x.signatureHelpProvider }
func (x *ServerCapabilities) SetSignatureHelpProvider(signatureHelpProvider *SignatureHelpOptions) {
	x.signatureHelpProvider = signatureHelpProvider
}
func (x *ServerCapabilities) SetDefinitionProvider(definitionProvider bool) {
	x.SetDefinitionProviderBoolean(&definitionProvider)
}
func (x *ServerCapabilities) GetDefinitionProvider() *Either[bool, *DefinitionOptions] {
	return x.definitionProvider
}
func (x *ServerCapabilities) SetDefinitionProviderEither(value *Either[bool, *DefinitionOptions]) {
	x.definitionProvider = value
}
func (x *ServerCapabilities) SetDefinitionProviderBoolean(value *bool) {
	if value == nil {
		x.definitionProvider = nil
		return
	}
	x.definitionProvider = EitherForLeft[bool, *DefinitionOptions](*value)
}
func (x *ServerCapabilities) SetDefinitionProviderOptions(value *DefinitionOptions) {
	if value == nil {
		x.definitionProvider = nil
		return
	}
	x.definitionProvider = EitherForRight[bool, *DefinitionOptions](value)
}
func (x *ServerCapabilities) SetReferencesProvider(referencesProvider bool) {
	x.SetReferencesProviderBoolean(&referencesProvider)
}
func (x *ServerCapabilities) GetReferencesProvider() *Either[bool, *ReferenceOptions] {
	return x.referencesProvider
}
func (x *ServerCapabilities) SetReferencesProviderEither(value *Either[bool, *ReferenceOptions]) {
	x.referencesProvider = value
}
func (x *ServerCapabilities) SetReferencesProviderBoolean(value *bool) {
	if value == nil {
		x.referencesProvider = nil
		return
	}
	x.referencesProvider = EitherForLeft[bool, *ReferenceOptions](*value)
}
func (x *ServerCapabilities) SetReferencesProviderOptions(value *ReferenceOptions) {
	if value == nil {
		x.referencesProvider = nil
		return
	}
	x.referencesProvider = EitherForRight[bool, *ReferenceOptions](value)
}
func (x *ServerCapabilities) SetDocumentHighlightProvider(documentHighlightProvider bool) {
	x.SetDocumentHighlightProviderBoolean(&documentHighlightProvider)
}
func (x *ServerCapabilities) GetDocumentHighlightProvider() *Either[bool, *DocumentHighlightOptions] {
	return x.documentHighlightProvider
}
func (x *ServerCapabilities) SetDocumentHighlightProviderEither(value *Either[bool, *DocumentHighlightOptions]) {
	x.documentHighlightProvider = value
}
func (x *ServerCapabilities) SetDocumentHighlightProviderBoolean(value *bool) {
	if value == nil {
		x.documentHighlightProvider = nil
		return
	}
	x.documentHighlightProvider = EitherForLeft[bool, *DocumentHighlightOptions](*value)
}
func (x *ServerCapabilities) SetDocumentHighlightProviderOptions(value *DocumentHighlightOptions) {
	if value == nil {
		x.documentHighlightProvider = nil
		return
	}
	x.documentHighlightProvider = EitherForRight[bool, *DocumentHighlightOptions](value)
}
func (x *ServerCapabilities) SetDocumentSymbolProvider(documentSymbolProvider bool) {
	x.SetDocumentSymbolProviderBoolean(&documentSymbolProvider)
}
func (x *ServerCapabilities) GetDocumentSymbolProvider() *Either[bool, *DocumentSymbolOptions] {
	return x.documentSymbolProvider
}
func (x *ServerCapabilities) SetDocumentSymbolProviderEither(value *Either[bool, *DocumentSymbolOptions]) {
	x.documentSymbolProvider = value
}
func (x *ServerCapabilities) SetDocumentSymbolProviderBoolean(value *bool) {
	if value == nil {
		x.documentSymbolProvider = nil
		return
	}
	x.documentSymbolProvider = EitherForLeft[bool, *DocumentSymbolOptions](*value)
}
func (x *ServerCapabilities) SetDocumentSymbolProviderOptions(value *DocumentSymbolOptions) {
	if value == nil {
		x.documentSymbolProvider = nil
		return
	}
	x.documentSymbolProvider = EitherForRight[bool, *DocumentSymbolOptions](value)
}
func (x *ServerCapabilities) SetCodeActionProvider(codeActionProvider bool) {
	x.SetCodeActionProviderBoolean(&codeActionProvider)
}
func (x *ServerCapabilities) GetCodeActionProvider() *Either[bool, *CodeActionOptions] {
	return x.codeActionProvider
}
func (x *ServerCapabilities) SetCodeActionProviderEither(value *Either[bool, *CodeActionOptions]) {
	x.codeActionProvider = value
}
func (x *ServerCapabilities) SetCodeActionProviderBoolean(value *bool) {
	if value == nil {
		x.codeActionProvider = nil
		return
	}
	x.codeActionProvider = EitherForLeft[bool, *CodeActionOptions](*value)
}
func (x *ServerCapabilities) SetCodeActionProviderOptions(value *CodeActionOptions) {
	if value == nil {
		x.codeActionProvider = nil
		return
	}
	x.codeActionProvider = EitherForRight[bool, *CodeActionOptions](value)
}
func (x *ServerCapabilities) GetCodeLensProvider() *CodeLensOptions { return x.codeLensProvider }
func (x *ServerCapabilities) SetCodeLensProvider(codeLensProvider *CodeLensOptions) {
	x.codeLensProvider = codeLensProvider
}
func (x *ServerCapabilities) SetDocumentFormattingProvider(documentFormattingProvider bool) {
	x.SetDocumentFormattingProviderBoolean(&documentFormattingProvider)
}
func (x *ServerCapabilities) GetDocumentFormattingProvider() *Either[bool, *DocumentFormattingOptions] {
	return x.documentFormattingProvider
}
func (x *ServerCapabilities) SetDocumentFormattingProviderEither(value *Either[bool, *DocumentFormattingOptions]) {
	x.documentFormattingProvider = value
}
func (x *ServerCapabilities) SetDocumentFormattingProviderBoolean(value *bool) {
	if value == nil {
		x.documentFormattingProvider = nil
		return
	}
	x.documentFormattingProvider = EitherForLeft[bool, *DocumentFormattingOptions](*value)
}
func (x *ServerCapabilities) SetDocumentFormattingProviderOptions(value *DocumentFormattingOptions) {
	if value == nil {
		x.documentFormattingProvider = nil
		return
	}
	x.documentFormattingProvider = EitherForRight[bool, *DocumentFormattingOptions](value)
}
func (x *ServerCapabilities) SetRenameProvider(renameProvider *RenameOptions) {
	x.SetRenameProviderOptions(renameProvider)
}
func (x *ServerCapabilities) GetRenameProvider() *Either[bool, *RenameOptions] {
	return x.renameProvider
}
func (x *ServerCapabilities) SetRenameProviderEither(value *Either[bool, *RenameOptions]) {
	x.renameProvider = value
}
func (x *ServerCapabilities) SetRenameProviderBoolean(value *bool) {
	if value == nil {
		x.renameProvider = nil
		return
	}
	x.renameProvider = EitherForLeft[bool, *RenameOptions](*value)
}
func (x *ServerCapabilities) SetRenameProviderOptions(value *RenameOptions) {
	if value == nil {
		x.renameProvider = nil
		return
	}
	x.renameProvider = EitherForRight[bool, *RenameOptions](value)
}
func (x *ServerCapabilities) GetDocumentLinkProvider() *DocumentLinkOptions { return x.documentLinkProvider }
func (x *ServerCapabilities) SetDocumentLinkProvider(documentLinkProvider *DocumentLinkOptions) {
	x.documentLinkProvider = documentLinkProvider
}
func (x *ServerCapabilities) SetFoldingRangeProvider(foldingRangeProvider bool) {
	x.SetFoldingRangeProviderBoolean(&foldingRangeProvider)
}
func (x *ServerCapabilities) GetFoldingRangeProvider() *Either[bool, *FoldingRangeProviderOptions] {
	return x.foldingRangeProvider
}
func (x *ServerCapabilities) SetFoldingRangeProviderEither(value *Either[bool, *FoldingRangeProviderOptions]) {
	x.foldingRangeProvider = value
}
func (x *ServerCapabilities) SetFoldingRangeProviderBoolean(value *bool) {
	if value == nil {
		x.foldingRangeProvider = nil
		return
	}
	x.foldingRangeProvider = EitherForLeft[bool, *FoldingRangeProviderOptions](*value)
}
func (x *ServerCapabilities) SetFoldingRangeProviderOptions(value *FoldingRangeProviderOptions) {
	if value == nil {
		x.foldingRangeProvider = nil
		return
	}
	x.foldingRangeProvider = EitherForRight[bool, *FoldingRangeProviderOptions](value)
}
func (x *ServerCapabilities) SetLinkedEditingRangeProvider(linkedEditingRangeProvider bool) {
	x.SetLinkedEditingRangeProviderBoolean(&linkedEditingRangeProvider)
}
func (x *ServerCapabilities) GetLinkedEditingRangeProvider() *Either[bool, *LinkedEditingRangeRegistrationOptions] {
	return x.linkedEditingRangeProvider
}
func (x *ServerCapabilities) SetLinkedEditingRangeProviderEither(value *Either[bool, *LinkedEditingRangeRegistrationOptions]) {
	x.linkedEditingRangeProvider = value
}
func (x *ServerCapabilities) SetLinkedEditingRangeProviderBoolean(value *bool) {
	if value == nil {
		x.linkedEditingRangeProvider = nil
		return
	}
	x.linkedEditingRangeProvider = EitherForLeft[bool, *LinkedEditingRangeRegistrationOptions](*value)
}
func (x *ServerCapabilities) SetLinkedEditingRangeProviderOptions(value *LinkedEditingRangeRegistrationOptions) {
	if value == nil {
		x.linkedEditingRangeProvider = nil
		return
	}
	x.linkedEditingRangeProvider = EitherForRight[bool, *LinkedEditingRangeRegistrationOptions](value)
}
func (x *ServerCapabilities) GetSemanticTokensProvider() *SemanticTokensWithRegistrationOptions { return x.semanticTokensProvider }
func (x *ServerCapabilities) SetSemanticTokensProvider(semanticTokensProvider *SemanticTokensWithRegistrationOptions) {
	x.semanticTokensProvider = semanticTokensProvider
}
func (x *ServerCapabilities) SetInlayHintProvider(inlayHintProvider bool) {
	x.SetInlayHintProviderBoolean(&inlayHintProvider)
}
func (x *ServerCapabilities) GetInlayHintProvider() *Either[bool, *InlayHintRegistrationOptions] {
	return x.inlayHintProvider
}
func (x *ServerCapabilities) SetInlayHintProviderEither(value *Either[bool, *InlayHintRegistrationOptions]) {
	x.inlayHintProvider = value
}
func (x *ServerCapabilities) SetInlayHintProviderBoolean(value *bool) {
	if value == nil {
		x.inlayHintProvider = nil
		return
	}
	x.inlayHintProvider = EitherForLeft[bool, *InlayHintRegistrationOptions](*value)
}
func (x *ServerCapabilities) SetInlayHintProviderOptions(value *InlayHintRegistrationOptions) {
	if value == nil {
		x.inlayHintProvider = nil
		return
	}
	x.inlayHintProvider = EitherForRight[bool, *InlayHintRegistrationOptions](value)
}

func (x *ServerCapabilities) Equals(other any) bool { return dataEquals(x, other) }
func (x *ServerCapabilities) HashCode() int32       { return dataHash(x) }
func (x *ServerCapabilities) String() string        { return dataString(x) }

// DidOpenTextDocumentParams is the parameter of textDocument/didOpen.
type DidOpenTextDocumentParams struct {
	textDocument *TextDocumentItem
}

// Generated DidOpenTextDocumentParams source SHA-256
// 83e46214c4f079e9f4a12e383241118a2b17258bcf9440ae2507819906e7c5db.
func NewDidOpenTextDocumentParams(textDocument *TextDocumentItem) *DidOpenTextDocumentParams {
	return &DidOpenTextDocumentParams{textDocument: required(textDocument, "textDocument")}
}
func (x *DidOpenTextDocumentParams) GetTextDocument() *TextDocumentItem { return x.textDocument }
func (x *DidOpenTextDocumentParams) SetTextDocument(value *TextDocumentItem) {
	x.textDocument = required(value, "textDocument")
}

func (x *DidOpenTextDocumentParams) Equals(other any) bool { return dataEquals(x, other) }
// Generated lifecycle metadata records delegate to their nested Java
// document value methods. Keep the parent fallback when a represented
// native string or integer/range is outside the original Java domain.
func protocolDocumentIdentifierValueHash(value *TextDocumentIdentifier) (int32, bool) {
	if value == nil {
		return 0, true
	}
	uri, ok := nullableProtocolStringValueHash(&value.uri)
	return 31 + uri, ok
}
func protocolVersionedDocumentValueHash(value *VersionedTextDocumentIdentifier) (int32, bool) {
	if value == nil {
		return 0, true
	}
	uri, uriOK := nullableProtocolStringValueHash(&value.uri)
	version, versionOK := nullableProtocolIntValueHash(value.version)
	return 31*(31+uri) + version, uriOK && versionOK
}
func protocolDocumentItemValueHash(value *TextDocumentItem) (int32, bool) {
	if value == nil {
		return 0, true
	}
	uri, uriOK := nullableProtocolStringValueHash(&value.uri)
	language, languageOK := nullableProtocolStringValueHash(&value.languageId)
	version, versionOK := nullableProtocolIntValueHash(&value.version)
	text, textOK := nullableProtocolStringValueHash(&value.text)
	return 31*(31*(31*(31+uri)+language)+version) + text, uriOK && languageOK && versionOK && textOK
}
func protocolDocumentChangeValueHash(value *TextDocumentContentChangeEvent) (int32, bool) {
	if value == nil {
		return 0, true
	}
	range_, rangeOK := nullableProtocolRangeValueHash(value.range_)
	length, lengthOK := nullableProtocolIntValueHash(value.rangeLength)
	text, textOK := nullableProtocolStringValueHash(&value.text)
	return 31*(31*(31+range_)+length) + text, rangeOK && lengthOK && textOK
}
func (x *DidOpenTextDocumentParams) HashCode() int32 {
	document, ok := protocolDocumentItemValueHash(x.textDocument)
	if !ok {
		return dataHash(x)
	}
	return 31 + document
}
func (x *DidOpenTextDocumentParams) String() string        { return dataString(x) }

// DidChangeTextDocumentParams is the parameter of textDocument/didChange.
type DidChangeTextDocumentParams struct {
	textDocument   *VersionedTextDocumentIdentifier
	contentChanges []*TextDocumentContentChangeEvent
}

// Generated DidChangeTextDocumentParams source SHA-256
// 1f789be2664437fadb1ad70eb61aa50693e4035858223ef2a682a72ae7aafa6b.
// Original no-argument record initializes its contentChanges list;
// this explicit constructor does not change current decoder behavior.
func NewEmptyDidChangeTextDocumentParams() *DidChangeTextDocumentParams {
	return &DidChangeTextDocumentParams{contentChanges: []*TextDocumentContentChangeEvent{}}
}
func NewDidChangeTextDocumentParams(textDocument *VersionedTextDocumentIdentifier, contentChanges []*TextDocumentContentChangeEvent) *DidChangeTextDocumentParams {
	x := NewEmptyDidChangeTextDocumentParams()
	x.SetTextDocument(textDocument)
	x.SetContentChanges(contentChanges)
	return x
}
func (x *DidChangeTextDocumentParams) SetTextDocument(value *VersionedTextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DidChangeTextDocumentParams) SetContentChanges(value []*TextDocumentContentChangeEvent) {
	if value == nil {
		throw(nullPointer, "Property must not be null: contentChanges")
	}
	x.contentChanges = value
}

func (x *DidChangeTextDocumentParams) GetTextDocument() *VersionedTextDocumentIdentifier {
	return x.textDocument
}
func (x *DidChangeTextDocumentParams) GetContentChanges() []*TextDocumentContentChangeEvent {
	return x.contentChanges
}

func (x *DidChangeTextDocumentParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DidChangeTextDocumentParams) HashCode() int32 {
	document, ok := protocolVersionedDocumentValueHash(x.textDocument)
	if !ok {
		return dataHash(x)
	}
	var changes int32
	if x.contentChanges != nil {
		changes = 1
		for _, change := range x.contentChanges {
			h, ok := protocolDocumentChangeValueHash(change)
			if !ok {
				return dataHash(x)
			}
			changes = 31*changes + h
		}
	}
	return 31*(31+document) + changes
}
func (x *DidChangeTextDocumentParams) String() string        { return dataString(x) }

// DidCloseTextDocumentParams is the parameter of textDocument/didClose.
type DidCloseTextDocumentParams struct {
	textDocument *TextDocumentIdentifier
}

// Generated DidCloseTextDocumentParams source SHA-256
// 6701b9b0904373c9f8469a6b47738568e9c9c7bce40ea9d08b9d055244affed3.
func NewDidCloseTextDocumentParams(textDocument *TextDocumentIdentifier) *DidCloseTextDocumentParams {
	return &DidCloseTextDocumentParams{textDocument: required(textDocument, "textDocument")}
}
func (x *DidCloseTextDocumentParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DidCloseTextDocumentParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}

func (x *DidCloseTextDocumentParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DidCloseTextDocumentParams) HashCode() int32 {
	document, ok := protocolDocumentIdentifierValueHash(x.textDocument)
	if !ok {
		return dataHash(x)
	}
	return 31 + document
}
func (x *DidCloseTextDocumentParams) String() string        { return dataString(x) }

// DidSaveTextDocumentParams is the parameter of textDocument/didSave.
type DidSaveTextDocumentParams struct {
	textDocument *TextDocumentIdentifier
	text         *string
}

// Generated DidSaveTextDocumentParams source SHA-256
// cdbfdab9c54ce00661cab707dc28ac2d51a69d0044a3fd273fb4e70169fec777.
func NewDidSaveTextDocumentParams(textDocument *TextDocumentIdentifier) *DidSaveTextDocumentParams {
	return &DidSaveTextDocumentParams{textDocument: required(textDocument, "textDocument")}
}
func NewDidSaveTextDocumentParamsWithText(textDocument *TextDocumentIdentifier, text *string) *DidSaveTextDocumentParams {
	x := NewDidSaveTextDocumentParams(textDocument)
	x.text = text
	return x
}
func (x *DidSaveTextDocumentParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DidSaveTextDocumentParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DidSaveTextDocumentParams) GetText() *string { return x.text }
func (x *DidSaveTextDocumentParams) SetText(value *string) { x.text = value }

func (x *DidSaveTextDocumentParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DidSaveTextDocumentParams) HashCode() int32 {
	document, documentOK := protocolDocumentIdentifierValueHash(x.textDocument)
	text, textOK := nullableProtocolStringValueHash(x.text)
	if !documentOK || !textOK {
		return dataHash(x)
	}
	return 31*(31+document) + text
}
func (x *DidSaveTextDocumentParams) String() string        { return dataString(x) }

// DidChangeConfigurationParams is the parameter of workspace/didChangeConfiguration.
type DidChangeConfigurationParams struct {
	settings json.RawMessage
}

func (x *DidChangeConfigurationParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DidChangeConfigurationParams) HashCode() int32       { return dataHash(x) }
func (x *DidChangeConfigurationParams) String() string        { return dataString(x) }

// FileEvent is one change of a watched file.
// Generated source SHA-256 12868a5047ac7d02e4c8e882e58899cbc2da8a0b6aef8c0bdd3c3cca38cde204.
// Metadata only: no-argument null URI and enum use pointer and zero sentinel.
type FileEvent struct {
	uri   *string
	type_ FileChangeType
}

func NewFileEvent(uri *string, type_ FileChangeType) *FileEvent {
	x := &FileEvent{}
	x.SetUri(uri)
	x.SetType(type_)
	return x
}
func (x *FileEvent) GetUri() *string { return x.uri }
func (x *FileEvent) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *FileEvent) GetType() FileChangeType { return x.type_ }
func (x *FileEvent) SetType(value FileChangeType) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: type")
	}
	x.type_ = value
}

func (x *FileEvent) Equals(other any) bool { return dataEquals(x, other) }
func (x *FileEvent) HashCode() int32       { return dataHash(x) }
func (x *FileEvent) String() string        { return dataString(x) }

// DidChangeWatchedFilesParams is the parameter of workspace/didChangeWatchedFiles.
// Generated source SHA-256 81d3e684ee079e6b904ac08cbd413e2b54ccff38666728b8996fa282557b208d.
// The Java no-argument constructor allocates an empty list.
type DidChangeWatchedFilesParams struct {
	changes []*FileEvent
}

func NewEmptyDidChangeWatchedFilesParams() *DidChangeWatchedFilesParams {
	return NewDidChangeWatchedFilesParams(make([]*FileEvent, 0))
}
func NewDidChangeWatchedFilesParams(changes []*FileEvent) *DidChangeWatchedFilesParams {
	x := &DidChangeWatchedFilesParams{}
	x.SetChanges(changes)
	return x
}
func (x *DidChangeWatchedFilesParams) GetChanges() []*FileEvent { return x.changes }
func (x *DidChangeWatchedFilesParams) SetChanges(value []*FileEvent) {
	if value == nil {
		throw(nullPointer, "Property must not be null: changes")
	}
	x.changes = value
}

func (x *DidChangeWatchedFilesParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DidChangeWatchedFilesParams) HashCode() int32       { return dataHash(x) }
func (x *DidChangeWatchedFilesParams) String() string        { return dataString(x) }

// DiagnosticRelatedInformation points at code related to a diagnostic.
// Generated source SHA-256
// 1abc0ba5e29d335ac50161b0e02f72d86ae9d7cbd223f62c1a8480a947596b92.
// The Java no-argument state has null fields; named constructor/setters
// require both metadata values, including a possibly empty message.
type DiagnosticRelatedInformation struct {
	location *Location
	message  *string
}

func NewDiagnosticRelatedInformation(location *Location, message *string) *DiagnosticRelatedInformation {
	return &DiagnosticRelatedInformation{location: required(location, "location"), message: required(message, "message")}
}
func (x *DiagnosticRelatedInformation) GetLocation() *Location { return x.location }
func (x *DiagnosticRelatedInformation) SetLocation(value *Location) { x.location = required(value, "location") }
func (x *DiagnosticRelatedInformation) GetMessage() *string { return x.message }
func (x *DiagnosticRelatedInformation) SetMessage(value *string) { x.message = required(value, "message") }

func (x *DiagnosticRelatedInformation) Equals(other any) bool { return dataEquals(x, other) }
// These generated reference fields use the existing qualified Java value
// methods for Locations and Ranges. Null contributes zero and unqualified
// native coordinates/strings retain the old class-local fallback.
func nullableProtocolRangeValueHash(value *Range) (int32, bool) {
	if value == nil {
		return 0, true
	}
	h, ok := value.ScalaHashCode()
	return int32(h), ok
}
func nullableProtocolLocationValueHash(value *Location) (int32, bool) {
	if value == nil {
		return 0, true
	}
	h, ok := value.ScalaHashCode()
	return int32(h), ok
}
func (x *DiagnosticRelatedInformation) HashCode() int32 {
	location, locationOK := nullableProtocolLocationValueHash(x.location)
	message, messageOK := nullableProtocolStringValueHash(x.message)
	if !locationOK || !messageOK {
		return dataHash(x)
	}
	return 31*(31+location) + message
}
func (x *DiagnosticRelatedInformation) String() string        { return dataString(x) }

// DiagnosticCodeDescription links to a description of a diagnostic code.
// Generated source SHA-256
// 38eec112641714a3cbf55411130fc65d6b268fa0e9a67a4a20cec64ffc75baa3.
// This record stores a reference string; it performs no navigation.
type DiagnosticCodeDescription struct {
	href *string
}

func NewDiagnosticCodeDescription(href *string) *DiagnosticCodeDescription {
	return &DiagnosticCodeDescription{href: required(href, "href")}
}
func (x *DiagnosticCodeDescription) GetHref() *string { return x.href }
func (x *DiagnosticCodeDescription) SetHref(value *string) { x.href = required(value, "href") }

func (x *DiagnosticCodeDescription) Equals(other any) bool { return dataEquals(x, other) }
func (x *DiagnosticCodeDescription) HashCode() int32 {
	hrefHash, hrefOK := nullableProtocolStringValueHash(x.href)
	if !hrefOK {
		return dataHash(x)
	}
	return 31 + hrefHash
}
func (x *DiagnosticCodeDescription) String() string        { return dataString(x) }

// Diagnostic is an error, a warning or another remark about a range.
type Diagnostic struct {
	range_             *Range
	severity           DiagnosticSeverity
	code               *Either[string, int]
	codeDescription    *DiagnosticCodeDescription
	source             *string
	message            *string
	tags               []DiagnosticTag
	relatedInformation []*DiagnosticRelatedInformation
	data               any
}

func NewDiagnostic(range_ *Range, message string, severity DiagnosticSeverity, source string) *Diagnostic {
	return &Diagnostic{range_: required(range_, "range"), message: &message, severity: severity, source: &source}
}

// Generated Diagnostic source SHA-256
// 7f93fa8602ac9ba9400f06987d674376aa6d9557b1dabb89f26bcd2b45e339e9.
// The no-argument Java record leaves message null; named constructors
// and setters require range and message. Current Viper uses the non-null
// message/source string constructor above.
func NewDiagnosticRangeMessage(range_ *Range, message *string) *Diagnostic {
	return &Diagnostic{range_: required(range_, "range"), message: required(message, "message")}
}
func NewDiagnosticWithSource(range_ *Range, message *string, severity DiagnosticSeverity, source *string) *Diagnostic {
	x := NewDiagnosticRangeMessage(range_, message)
	x.severity = severity
	x.source = source
	return x
}
func NewDiagnosticWithCode(range_ *Range, message *string, severity DiagnosticSeverity, source *string, code *string) *Diagnostic {
	x := NewDiagnosticWithSource(range_, message, severity, source)
	x.SetCodeString(code)
	return x
}
func (x *Diagnostic) GetRange() *Range { return x.range_ }
func (x *Diagnostic) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *Diagnostic) GetSeverity() DiagnosticSeverity { return x.severity }
func (x *Diagnostic) SetSeverity(value DiagnosticSeverity) { x.severity = value }
func (x *Diagnostic) GetCode() *Either[string, int] { return x.code }
func (x *Diagnostic) SetCode(value *Either[string, int]) { x.code = value }
func (x *Diagnostic) SetCodeString(value *string) {
	if value == nil {
		x.code = nil
		return
	}
	x.code = EitherForLeft[string, int](*value)
}
func (x *Diagnostic) SetCodeInteger(value *int) {
	if value == nil {
		x.code = nil
		return
	}
	x.code = EitherForRight[string, int](*value)
}
func (x *Diagnostic) GetCodeDescription() *DiagnosticCodeDescription { return x.codeDescription }
func (x *Diagnostic) SetCodeDescription(value *DiagnosticCodeDescription) { x.codeDescription = value }
func (x *Diagnostic) GetSource() *string { return x.source }
func (x *Diagnostic) SetSource(value *string) { x.source = value }
func (x *Diagnostic) GetMessage() *string { return x.message }
func (x *Diagnostic) SetMessage(value *string) { x.message = required(value, "message") }
func (x *Diagnostic) GetTags() []DiagnosticTag { return x.tags }
func (x *Diagnostic) SetTags(value []DiagnosticTag) { x.tags = value }
func (x *Diagnostic) GetRelatedInformation() []*DiagnosticRelatedInformation { return x.relatedInformation }
func (x *Diagnostic) SetRelatedInformation(value []*DiagnosticRelatedInformation) { x.relatedInformation = value }
func (x *Diagnostic) GetData() any { return x.data }
func (x *Diagnostic) SetData(value any) { x.data = value }

func (x *Diagnostic) Equals(other any) bool { return dataEquals(x, other) }
func (x *Diagnostic) HashCode() int32       { return dataHash(x) }
func (x *Diagnostic) String() string        { return dataString(x) }

// PublishDiagnosticsParams is the parameter of textDocument/publishDiagnostics.
// Generated source SHA-256 f3db326f310c8fb2ce3f17d887b9a10c4c1ce3151b0a384a7cef2e49ad6e7a22.
// Java's no-argument record initially has a null URI; named constructors
// and setters require non-null URI and diagnostics. A pointer distinguishes
// that initial null from an actual empty URI string.
type PublishDiagnosticsParams struct {
	uri         *string
	diagnostics []*Diagnostic
	version     *int
}

func NewPublishDiagnosticsParams(uri string, diagnostics []*Diagnostic) *PublishDiagnosticsParams {
	// Existing Scala list boundary retains its non-null empty-list adapter.
	return &PublishDiagnosticsParams{uri: &uri, diagnostics: nonNull(diagnostics)}
}
func NewEmptyPublishDiagnosticsParams() *PublishDiagnosticsParams {
	return &PublishDiagnosticsParams{diagnostics: []*Diagnostic{}}
}
func NewPublishDiagnosticsParamsWithVersion(uri *string, diagnostics []*Diagnostic, version *int) *PublishDiagnosticsParams {
	x := &PublishDiagnosticsParams{}
	x.SetUri(uri)
	x.SetDiagnostics(diagnostics)
	x.version = version
	return x
}
func (x *PublishDiagnosticsParams) GetUri() *string { return x.uri }
func (x *PublishDiagnosticsParams) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *PublishDiagnosticsParams) GetDiagnostics() []*Diagnostic { return x.diagnostics }
func (x *PublishDiagnosticsParams) SetDiagnostics(value []*Diagnostic) {
	if value == nil {
		throw(nullPointer, "Property must not be null: diagnostics")
	}
	x.diagnostics = value
}
func (x *PublishDiagnosticsParams) GetVersion() *int { return x.version }
func (x *PublishDiagnosticsParams) SetVersion(value *int) { x.version = value }

func (x *PublishDiagnosticsParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *PublishDiagnosticsParams) HashCode() int32       { return dataHash(x) }
func (x *PublishDiagnosticsParams) String() string        { return dataString(x) }

// DocumentDiagnosticParams is the parameter of textDocument/diagnostic.
type DocumentDiagnosticParams struct {
	textDocument       *TextDocumentIdentifier
	identifier         *string
	previousResultId   *string
	workDoneToken      *Either[string, int]
	partialResultToken *Either[string, int]
}

// Generated DocumentDiagnosticParams source SHA-256
// 013b17d81eeea43d08b65d975945bec2fd1b378d7bacede1423f047a305746cc.
// Inherited WorkDoneProgressAndPartialResultParams source SHA-256
// 1124c60ecb3d94c0f960c70b4b11415baaff3bfcfbf33bdee8e8dc272de80852.
// These are record operations only; they do not initiate progress or diagnostics.
func NewDocumentDiagnosticParams(textDocument *TextDocumentIdentifier) *DocumentDiagnosticParams {
	return &DocumentDiagnosticParams{textDocument: required(textDocument, "textDocument")}
}

func (x *DocumentDiagnosticParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DocumentDiagnosticParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DocumentDiagnosticParams) GetIdentifier() *string { return x.identifier }
func (x *DocumentDiagnosticParams) SetIdentifier(value *string) { x.identifier = value }
func (x *DocumentDiagnosticParams) GetPreviousResultId() *string { return x.previousResultId }
func (x *DocumentDiagnosticParams) SetPreviousResultId(value *string) { x.previousResultId = value }
func (x *DocumentDiagnosticParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DocumentDiagnosticParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DocumentDiagnosticParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DocumentDiagnosticParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *DocumentDiagnosticParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *DocumentDiagnosticParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *DocumentDiagnosticParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *DocumentDiagnosticParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}


func (x *DocumentDiagnosticParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentDiagnosticParams) HashCode() int32       { return dataHash(x) }
func (x *DocumentDiagnosticParams) String() string        { return dataString(x) }

// DocumentSymbolParams is the parameter of textDocument/documentSymbol.
type DocumentSymbolParams struct {
	textDocument       *TextDocumentIdentifier
	workDoneToken      *Either[string, int]
	partialResultToken *Either[string, int]
}

// Generated DocumentSymbolParams source SHA-256 95a896985c625aafad766f52ff887828ed2aa493943c4984ba282df8010594ac.
// Inherited progress/partial-result metadata follows the exact original
// WorkDoneProgressAndPartialResultParams source (1124c60e).
func NewDocumentSymbolParams(textDocument *TextDocumentIdentifier) *DocumentSymbolParams {
	return &DocumentSymbolParams{textDocument: required(textDocument, "textDocument")}
}
func (x *DocumentSymbolParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DocumentSymbolParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DocumentSymbolParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DocumentSymbolParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DocumentSymbolParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DocumentSymbolParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *DocumentSymbolParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *DocumentSymbolParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *DocumentSymbolParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *DocumentSymbolParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *DocumentSymbolParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentSymbolParams) HashCode() int32       { return dataHash(x) }
func (x *DocumentSymbolParams) String() string        { return dataString(x) }

// DocumentSymbol is a hierarchical symbol of a document.
type DocumentSymbol struct {
	name           *string
	kind           SymbolKind
	range_         *Range
	selectionRange *Range
	detail         *string
	tags           []SymbolTag
	deprecated     *bool
	children       []*DocumentSymbol
}

func NewDocumentSymbol(name string, kind SymbolKind, range_ *Range, selectionRange *Range, detail rt.Option[string], children []*DocumentSymbol) *DocumentSymbol {
	x := NewDocumentSymbolRequired(&name, kind, range_, selectionRange)
	x.detail = optionPointer(detail)
	x.children = nonNull(children)
	return x
}

// Generated DocumentSymbol source SHA-256
// 2395adfa92447e1edbe659bb14149cf99517b6088b814d6d8909746607665633.
// The no-argument Java record starts with null fields. Required enum kind
// uses the existing protocol enum's zero-as-null representation.
func NewDocumentSymbolRequired(name *string, kind SymbolKind, range_ *Range, selectionRange *Range) *DocumentSymbol {
	x := &DocumentSymbol{}
	x.SetName(name)
	x.SetKind(kind)
	x.SetRange(range_)
	x.SetSelectionRange(selectionRange)
	return x
}
func NewDocumentSymbolWithDetail(name *string, kind SymbolKind, range_ *Range, selectionRange *Range, detail *string) *DocumentSymbol {
	x := NewDocumentSymbolRequired(name, kind, range_, selectionRange)
	x.detail = detail
	return x
}
func NewDocumentSymbolWithChildren(name *string, kind SymbolKind, range_ *Range, selectionRange *Range, detail *string, children []*DocumentSymbol) *DocumentSymbol {
	x := NewDocumentSymbolWithDetail(name, kind, range_, selectionRange, detail)
	x.children = children
	return x
}
func (x *DocumentSymbol) GetName() *string { return x.name }
func (x *DocumentSymbol) SetName(value *string) { x.name = required(value, "name") }
func (x *DocumentSymbol) GetKind() SymbolKind { return x.kind }
func (x *DocumentSymbol) SetKind(value SymbolKind) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: kind")
	}
	x.kind = value
}
func (x *DocumentSymbol) GetRange() *Range { return x.range_ }
func (x *DocumentSymbol) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *DocumentSymbol) GetSelectionRange() *Range { return x.selectionRange }
func (x *DocumentSymbol) SetSelectionRange(value *Range) {
	x.selectionRange = required(value, "selectionRange")
}
func (x *DocumentSymbol) GetDetail() *string { return x.detail }
func (x *DocumentSymbol) SetDetail(value *string) { x.detail = value }
func (x *DocumentSymbol) GetTags() []SymbolTag { return x.tags }
func (x *DocumentSymbol) SetTags(value []SymbolTag) { x.tags = value }
func (x *DocumentSymbol) GetDeprecated() *bool { return x.deprecated }
func (x *DocumentSymbol) SetDeprecated(value *bool) { x.deprecated = value }
func (x *DocumentSymbol) GetChildren() []*DocumentSymbol { return x.children }
func (x *DocumentSymbol) SetChildren(value []*DocumentSymbol) { x.children = value }

func (x *DocumentSymbol) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentSymbol) HashCode() int32       { return dataHash(x) }
func (x *DocumentSymbol) String() string        { return dataString(x) }

// SymbolInformation is the deprecated flat form of DocumentSymbol.
// Generated source SHA-256 59d9d140bae51ca78b2c581e9a2624e9f3ea8e5a675f6774f9dd8ee7b16914f1.
// The no-argument state begins null; the required enum uses the existing
// zero-as-null representation. The current Viper result remains DocumentSymbol.
type SymbolInformation struct {
	name          *string
	kind          SymbolKind
	tags          []SymbolTag
	deprecated    *bool
	location      *Location
	containerName *string
}

func NewSymbolInformation(name *string, kind SymbolKind, location *Location) *SymbolInformation {
	x := &SymbolInformation{}
	x.SetName(name)
	x.SetKind(kind)
	x.SetLocation(location)
	return x
}
func NewSymbolInformationWithContainerName(name *string, kind SymbolKind, location *Location, containerName *string) *SymbolInformation {
	x := NewSymbolInformation(name, kind, location)
	x.containerName = containerName
	return x
}
func (x *SymbolInformation) GetName() *string { return x.name }
func (x *SymbolInformation) SetName(value *string) { x.name = required(value, "name") }
func (x *SymbolInformation) GetKind() SymbolKind { return x.kind }
func (x *SymbolInformation) SetKind(value SymbolKind) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: kind")
	}
	x.kind = value
}
func (x *SymbolInformation) GetTags() []SymbolTag { return x.tags }
func (x *SymbolInformation) SetTags(value []SymbolTag) { x.tags = value }
func (x *SymbolInformation) GetDeprecated() *bool { return x.deprecated }
func (x *SymbolInformation) SetDeprecated(value *bool) { x.deprecated = value }
func (x *SymbolInformation) GetLocation() *Location { return x.location }
func (x *SymbolInformation) SetLocation(value *Location) { x.location = required(value, "location") }
func (x *SymbolInformation) GetContainerName() *string { return x.containerName }
func (x *SymbolInformation) SetContainerName(value *string) { x.containerName = value }

// Literal nominal equality of the generated flat SymbolInformation
// descriptor, source SHA-256 59d9d140bae51ca78b2c581e9a2624e9f3ea8e5a675f6774f9dd8ee7b16914f1.
// Only represented valid strings, declared enum constants (kind zero is
// null; tag members non-null), canonical positions and non-null represented
// Location URI qualify. The current receiver produces only DocumentSymbol,
// not this flat alternative. Preserve native nil receiver comparison and
// leave hashes, rendering, lookup, navigation and codec unchanged.
func (x *SymbolInformation) Equals(other any) bool {
	if x == nil {
		return dataEquals(x, other)
	}
	y, ok := other.(*SymbolInformation)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalString(x.name, y.name) ||
		x.kind != y.kind ||
		!equalHierarchyItemTags(x.tags, y.tags) ||
		!equalProtocolOptionalBoolean(x.deprecated, y.deprecated) {
		return false
	}
	if x.location == nil || y.location == nil {
		if x.location != y.location {
			return false
		}
	} else if !x.location.Equals(y.location) {
		return false
	}
	return equalProtocolOptionalString(x.containerName, y.containerName)
}
func (x *SymbolInformation) HashCode() int32       { return dataHash(x) }
func (x *SymbolInformation) String() string        { return dataString(x) }

// DefinitionParams is the parameter of textDocument/definition.
type DefinitionParams struct {
	partialResultToken *Either[string, int]
	workDoneToken      *Either[string, int]
	textDocument       *TextDocumentIdentifier
	position           *Position
}

// Generated DefinitionParams source SHA-256 1e282581a59943d043cfabe44baa55c4a4565f9b18c3a4e71d0294eb5b25b020.
// Inherited position/progress metadata follows TextDocumentPositionParams
// (c06d3662), WorkDone base (4526157c), and partial-result base where present
// (15c45c1b). These constructors create metadata only.
func NewDefinitionParams(textDocument *TextDocumentIdentifier, position *Position) *DefinitionParams {
	return &DefinitionParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *DefinitionParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DefinitionParams) GetPosition() *Position                   { return x.position }
func (x *DefinitionParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DefinitionParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *DefinitionParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DefinitionParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DefinitionParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DefinitionParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *DefinitionParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *DefinitionParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *DefinitionParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *DefinitionParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *DefinitionParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DefinitionParams) HashCode() int32       { return dataHash(x) }
func (x *DefinitionParams) String() string        { return dataString(x) }

// LocationLink links an origin range to a target.
type LocationLink struct {
	originSelectionRange *Range
	targetUri            *string
	targetRange          *Range
	targetSelectionRange *Range
}

func NewLocationLink(targetUri string, targetRange *Range, targetSelectionRange *Range, originSelectionRange *Range) *LocationLink {
	x := NewLocationLinkRequired(&targetUri, targetRange, targetSelectionRange)
	x.originSelectionRange = originSelectionRange
	return x
}

// Generated LocationLink source SHA-256
// c971974188b32030fb0a490dec9a718577e1dd5451f1d490fa86982c6ca9f0f1.
// Original no-argument metadata has null fields; named constructors and
// target setters require URI, target range and selection range. The
// current Viper caller uses GetTargetUri's existing string adapter.
func NewLocationLinkRequired(targetUri *string, targetRange *Range, targetSelectionRange *Range) *LocationLink {
	return &LocationLink{
		targetUri: required(targetUri, "targetUri"),
		targetRange: required(targetRange, "targetRange"),
		targetSelectionRange: required(targetSelectionRange, "targetSelectionRange"),
	}
}
func (x *LocationLink) GetOriginSelectionRange() *Range { return x.originSelectionRange }
func (x *LocationLink) SetOriginSelectionRange(value *Range) { x.originSelectionRange = value }
func (x *LocationLink) GetTargetUri() string {
	if x.targetUri == nil {
		// Retain the existing native string adapter's empty default.
		return ""
	}
	return *x.targetUri
}
func (x *LocationLink) GetTargetUriNullable() *string { return x.targetUri }
func (x *LocationLink) SetTargetUri(value *string) { x.targetUri = required(value, "targetUri") }
func (x *LocationLink) GetTargetRange() *Range { return x.targetRange }
func (x *LocationLink) SetTargetRange(value *Range) { x.targetRange = required(value, "targetRange") }
func (x *LocationLink) GetTargetSelectionRange() *Range { return x.targetSelectionRange }
func (x *LocationLink) SetTargetSelectionRange(value *Range) {
	x.targetSelectionRange = required(value, "targetSelectionRange")
}

func (x *LocationLink) Equals(other any) bool { return dataEquals(x, other) }
func (x *LocationLink) HashCode() int32 {
	origin, originOK := nullableProtocolRangeValueHash(x.originSelectionRange)
	uri, uriOK := nullableProtocolStringValueHash(x.targetUri)
	target, targetOK := nullableProtocolRangeValueHash(x.targetRange)
	selection, selectionOK := nullableProtocolRangeValueHash(x.targetSelectionRange)
	if !originOK || !uriOK || !targetOK || !selectionOK {
		return dataHash(x)
	}
	var result int32 = 1
	result = 31*result + origin
	result = 31*result + uri
	result = 31*result + target
	result = 31*result + selection
	return result
}
func (x *LocationLink) String() string        { return dataString(x) }

// HoverParams is the parameter of textDocument/hover.
type HoverParams struct {
	workDoneToken *Either[string, int]
	textDocument  *TextDocumentIdentifier
	position      *Position
}

// Generated HoverParams source SHA-256 fcd8427237c49f74c36dc89b2b2aa3548f8b73f12474b027d5d483c0a2712d1d.
// Inherited position/progress metadata follows TextDocumentPositionParams
// (c06d3662), WorkDone base (4526157c), and partial-result base where present
// (15c45c1b). These constructors create metadata only.
func NewHoverParams(textDocument *TextDocumentIdentifier, position *Position) *HoverParams {
	return &HoverParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *HoverParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *HoverParams) GetPosition() *Position                   { return x.position }
func (x *HoverParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *HoverParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *HoverParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *HoverParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *HoverParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *HoverParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}

func (x *HoverParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *HoverParams) HashCode() int32       { return dataHash(x) }
func (x *HoverParams) String() string        { return dataString(x) }

// MarkedString is the generated legacy language/value hover alternative.
// LSP4J 0.20.1 source SHA-256 cb09d142e0608022a9f46995f2cd93b7f2ddc333005f9ee8eecca92240879269.
type MarkedString struct {
	language *string
	value    *string
}

func NewMarkedString(language *string, value *string) *MarkedString {
	return &MarkedString{language: required(language, "language"), value: required(value, "value")}
}
func (x *MarkedString) GetLanguage() *string { return x.language }
func (x *MarkedString) SetLanguage(value *string) { x.language = required(value, "language") }
func (x *MarkedString) GetValue() *string { return x.value }
func (x *MarkedString) SetValue(value *string) { x.value = required(value, "value") }
func (x *MarkedString) Equals(other any) bool {
	y, ok := other.(*MarkedString)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalString(x.language, y.language) && equalProtocolOptionalString(x.value, y.value)
}
func (x *MarkedString) HashCode() int32 {
	languageHash, languageOK := nullableProtocolStringValueHash(x.language)
	valueHash, valueOK := nullableProtocolStringValueHash(x.value)
	if !languageOK || !valueOK {
		return dataHash(x)
	}
	return 31*(31+languageHash) + valueHash
}
func (x *MarkedString) String() string { return dataString(x) }

// Hover is the result of textDocument/hover.
// Generated source SHA-256 ee54d0fe9ba55b04a2d621cf4539210d6afa149d3481d615c62d0a6abeec5881.
// The original Either contains a list of marked alternatives or MarkupContent.
// Current ViperServer uses the MarkupContent alternative, whose existing
// delegate retains the same object representation.
type Hover struct {
	contents *Either[[]*Either[string, *MarkedString], *MarkupContent]
	range_   *Range
}

func NewHover(contents *MarkupContent, range_ *Range) *Hover {
	x := &Hover{}
	x.SetContentsMarkup(contents)
	x.range_ = range_
	return x
}
func NewHoverMarkedList(contents []*Either[string, *MarkedString], range_ *Range) *Hover {
	x := &Hover{}
	x.SetContentsMarkedList(contents)
	x.range_ = range_
	return x
}
// Generated Hover source SHA-256 ee54d0fe9ba55b04a2d621cf4539210d6afa149d3481d615c62d0a6abeec5881.
// These constructor overloads leave range absent without evaluating the
// contents; the required list or markup check is the same as the two-arg form.
func NewHoverWithoutRange(contents *MarkupContent) *Hover {
	x := &Hover{}
	x.SetContentsMarkup(contents)
	return x
}
func NewHoverMarkedListWithoutRange(contents []*Either[string, *MarkedString]) *Hover {
	x := &Hover{}
	x.SetContentsMarkedList(contents)
	return x
}
func NewHoverMarked(contents *Either[string, *MarkedString]) *Hover {
	return NewHoverMarkedList([]*Either[string, *MarkedString]{required(contents, "contents")}, nil)
}
func (x *Hover) GetContents() *Either[[]*Either[string, *MarkedString], *MarkupContent] {
	return x.contents
}
func (x *Hover) SetContents(value *Either[[]*Either[string, *MarkedString], *MarkupContent]) {
	x.contents = required(value, "contents")
}
func (x *Hover) SetContentsMarkedList(value []*Either[string, *MarkedString]) {
	if value == nil {
		throw(nullPointer, "Property must not be null: contents")
	}
	x.contents = EitherForLeft[[]*Either[string, *MarkedString], *MarkupContent](value)
}
func (x *Hover) SetContentsMarkup(value *MarkupContent) {
	x.contents = EitherForRight[[]*Either[string, *MarkedString], *MarkupContent](required(value, "contents"))
}
func (x *Hover) GetRange() *Range { return x.range_ }
func (x *Hover) SetRange(value *Range) { x.range_ = value }

func (x *Hover) Equals(other any) bool { return dataEquals(x, other) }
func (x *Hover) HashCode() int32       { return dataHash(x) }
func (x *Hover) String() string        { return dataString(x) }

// FoldingRangeRequestParams is the parameter of textDocument/foldingRange.
type FoldingRangeRequestParams struct {
	textDocument       *TextDocumentIdentifier
	workDoneToken      *Either[string, int]
	partialResultToken *Either[string, int]
}

// Generated FoldingRangeRequestParams source SHA-256 092f470eb74cc7f9f5b36f7e358a6aac2e7b57429facc52c9f8914c850da0d9c.
// Inherited progress/partial-result metadata follows the exact original
// WorkDoneProgressAndPartialResultParams source (1124c60e).
func NewFoldingRangeRequestParams(textDocument *TextDocumentIdentifier) *FoldingRangeRequestParams {
	return &FoldingRangeRequestParams{textDocument: required(textDocument, "textDocument")}
}
func (x *FoldingRangeRequestParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *FoldingRangeRequestParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *FoldingRangeRequestParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *FoldingRangeRequestParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *FoldingRangeRequestParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *FoldingRangeRequestParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *FoldingRangeRequestParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *FoldingRangeRequestParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *FoldingRangeRequestParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *FoldingRangeRequestParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *FoldingRangeRequestParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *FoldingRangeRequestParams) HashCode() int32       { return dataHash(x) }
func (x *FoldingRangeRequestParams) String() string        { return dataString(x) }

// FoldingRange is a range that can be folded.
type FoldingRange struct {
	startLine      int
	endLine        int
	startCharacter *int
	endCharacter   *int
	kind           *string
	collapsedText  *string
}

func NewFoldingRange(startLine int, endLine int) *FoldingRange {
	return &FoldingRange{startLine: startLine, endLine: endLine}
}

func (x *FoldingRange) SetStartCharacter(startCharacter int) { x.startCharacter = &startCharacter }
func (x *FoldingRange) SetEndCharacter(endCharacter int)     { x.endCharacter = &endCharacter }
func (x *FoldingRange) SetKind(kind string)                  { x.kind = &kind }

// Generated FoldingRange source SHA-256
// a578bfb4b378f44e42eb4bb24e20652b287afb0232dc26d03f183da3b635ad4f.
// Original primitive lines have no sign/order checks; character, kind
// and collapsed text fields are nullable. Current non-null setters above
// retain their signatures for the actual Viper converter.
func (x *FoldingRange) GetStartLine() int { return x.startLine }
func (x *FoldingRange) SetStartLine(value int) { x.startLine = value }
func (x *FoldingRange) GetEndLine() int { return x.endLine }
func (x *FoldingRange) SetEndLine(value int) { x.endLine = value }
func (x *FoldingRange) GetStartCharacter() *int { return x.startCharacter }
func (x *FoldingRange) SetStartCharacterNullable(value *int) { x.startCharacter = value }
func (x *FoldingRange) GetEndCharacter() *int { return x.endCharacter }
func (x *FoldingRange) SetEndCharacterNullable(value *int) { x.endCharacter = value }
func (x *FoldingRange) GetKind() *string { return x.kind }
func (x *FoldingRange) SetKindNullable(value *string) { x.kind = value }
func (x *FoldingRange) GetCollapsedText() *string { return x.collapsedText }
func (x *FoldingRange) SetCollapsedText(value *string) { x.collapsedText = value }

func (x *FoldingRange) Equals(other any) bool { return dataEquals(x, other) }
func nullableProtocolIntValueHash(value *int) (int32, bool) {
	if value == nil {
		return 0, true
	}
	h := int32(*value)
	return h, int(h) == *value
}
func (x *FoldingRange) HashCode() int32 {
	startLine, startOK := nullableProtocolIntValueHash(&x.startLine)
	endLine, endOK := nullableProtocolIntValueHash(&x.endLine)
	startCharacter, startCharOK := nullableProtocolIntValueHash(x.startCharacter)
	endCharacter, endCharOK := nullableProtocolIntValueHash(x.endCharacter)
	kind, kindOK := nullableProtocolStringValueHash(x.kind)
	text, textOK := nullableProtocolStringValueHash(x.collapsedText)
	if !startOK || !endOK || !startCharOK || !endCharOK || !kindOK || !textOK {
		return dataHash(x)
	}
	var result int32 = 1
	result = 31*result + startLine
	result = 31*result + endLine
	result = 31*result + startCharacter
	result = 31*result + endCharacter
	result = 31*result + kind
	return 31*result + text
}
func (x *FoldingRange) String() string        { return dataString(x) }

// SemanticTokensParams is the parameter of textDocument/semanticTokens/full.
type SemanticTokensParams struct {
	textDocument       *TextDocumentIdentifier
	workDoneToken      *Either[string, int]
	partialResultToken *Either[string, int]
}

// Generated SemanticTokensParams source SHA-256 5f5d6a0f03dc9b860030be0444fba208bc15af0e608fafb8c78337fb7d064e22.
// Inherited progress/partial-result metadata follows the exact original
// WorkDoneProgressAndPartialResultParams source (1124c60e).
func NewSemanticTokensParams(textDocument *TextDocumentIdentifier) *SemanticTokensParams {
	return &SemanticTokensParams{textDocument: required(textDocument, "textDocument")}
}
func (x *SemanticTokensParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *SemanticTokensParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *SemanticTokensParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *SemanticTokensParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *SemanticTokensParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *SemanticTokensParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *SemanticTokensParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *SemanticTokensParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *SemanticTokensParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *SemanticTokensParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *SemanticTokensParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *SemanticTokensParams) HashCode() int32       { return dataHash(x) }
func (x *SemanticTokensParams) String() string        { return dataString(x) }

// SemanticTokens holds the encoded tokens, five integers for each.
type SemanticTokens struct {
	resultId *string
	data     []int
}

func NewSemanticTokens(data []int) *SemanticTokens {
	return &SemanticTokens{data: nonNull(data)}
}

// Generated SemanticTokens source SHA-256
// 07af6712dd92c89813a83384ec7a22eb8affaf9259858e53426abe693b645588.
// Original data list is required in named constructors and setter;
// resultId remains optional. The existing actual Scala adapter above
// still converts an empty native list to a non-null list.
func NewSemanticTokensRequired(data []int) *SemanticTokens {
	x := &SemanticTokens{}
	x.SetData(data)
	return x
}
func NewSemanticTokensWithResultId(resultId *string, data []int) *SemanticTokens {
	x := NewSemanticTokensRequired(data)
	x.resultId = resultId
	return x
}
func (x *SemanticTokens) GetResultId() *string { return x.resultId }
func (x *SemanticTokens) SetResultId(value *string) { x.resultId = value }
func (x *SemanticTokens) GetData() []int { return x.data }
func (x *SemanticTokens) SetData(value []int) {
	if value == nil {
		throw(nullPointer, "Property must not be null: data")
	}
	x.data = value
}

func (x *SemanticTokens) Equals(other any) bool { return dataEquals(x, other) }
func (x *SemanticTokens) HashCode() int32 {
	id, idOK := nullableProtocolStringValueHash(x.resultId)
	if !idOK {
		return dataHash(x)
	}
	var data int32
	if x.data != nil {
		data = 1
		for _, value := range x.data {
			h, ok := nullableProtocolIntValueHash(&value)
			if !ok {
				return dataHash(x)
			}
			data = 31*data + h
		}
	}
	return 31*(31+id) + data
}
func (x *SemanticTokens) String() string        { return dataString(x) }

// InlayHintParams is the parameter of textDocument/inlayHint.
type InlayHintParams struct {
	workDoneToken *Either[string, int]
	textDocument  *TextDocumentIdentifier
	range_        *Range
}

func (x *InlayHintParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *InlayHintParams) GetRange() *Range                         { return x.range_ }

// Generated InlayHintParams source SHA-256 79744145ad475f64e9aa2ee1a2e54a9def497dcf457ef24badb1f7d218529b68.
// Only ordinary metadata record operations; no request is initiated.

func NewInlayHintParams(textDocument *TextDocumentIdentifier, range_ *Range) *InlayHintParams {
	return &InlayHintParams{textDocument: required(textDocument, "textDocument"), range_: required(range_, "range")}
}
func (x *InlayHintParams) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *InlayHintParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *InlayHintParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *InlayHintParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *InlayHintParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *InlayHintParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}

func (x *InlayHintParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *InlayHintParams) HashCode() int32       { return dataHash(x) }
func (x *InlayHintParams) String() string        { return dataString(x) }

// InlayHintLabelPart is one part of an inlay hint label.
type InlayHintLabelPart struct {
	value    *string
	tooltip  *Either[string, *MarkupContent]
	location *Location
	command  *Command
}

func NewInlayHintLabelPart(value string) *InlayHintLabelPart {
	return &InlayHintLabelPart{value: &value}
}

// Generated InlayHintLabelPart source SHA-256
// b3f5c396c6feb2d9c1fd50f8727cd418d55a7cbbe36db4fc8dc8b1f5afa207b3.
// Original no-argument state has a null value; named constructor and
// setter require a string. This preserves the existing non-null Viper
// constructor above and adds only the direct metadata operations.
func NewInlayHintLabelPartRequired(value *string) *InlayHintLabelPart {
	return &InlayHintLabelPart{value: required(value, "value")}
}
func (x *InlayHintLabelPart) GetValue() *string { return x.value }
func (x *InlayHintLabelPart) SetValue(value *string) { x.value = required(value, "value") }
func (x *InlayHintLabelPart) GetTooltip() *Either[string, *MarkupContent] { return x.tooltip }
func (x *InlayHintLabelPart) SetTooltipEither(value *Either[string, *MarkupContent]) { x.tooltip = value }
func (x *InlayHintLabelPart) SetTooltipString(value *string) {
	if value == nil {
		x.tooltip = nil
		return
	}
	x.tooltip = EitherForLeft[string, *MarkupContent](*value)
}
func (x *InlayHintLabelPart) SetTooltipMarkup(value *MarkupContent) {
	if value == nil {
		x.tooltip = nil
		return
	}
	x.tooltip = EitherForRight[string, *MarkupContent](value)
}
func (x *InlayHintLabelPart) GetLocation() *Location { return x.location }
func (x *InlayHintLabelPart) GetCommand() *Command { return x.command }
func (x *InlayHintLabelPart) SetCommand(value *Command) { x.command = value }

func (x *InlayHintLabelPart) SetTooltip(tooltip rt.Either[string, *MarkupContent]) {
	x.tooltip = eitherOf(tooltip)
}
func (x *InlayHintLabelPart) SetLocation(location *Location) { x.location = location }

func (x *InlayHintLabelPart) Equals(other any) bool { return dataEquals(x, other) }
func (x *InlayHintLabelPart) HashCode() int32       { return dataHash(x) }
func (x *InlayHintLabelPart) String() string        { return dataString(x) }

// InlayHint is a hint shown between characters of the source.
type InlayHint struct {
	position     *Position
	label        *Either[string, []*InlayHintLabelPart]
	kind         InlayHintKind
	textEdits    []*TextEdit
	tooltip      *Either[string, *MarkupContent]
	paddingLeft  *bool
	paddingRight *bool
	data         any
}

func NewInlayHint(position *Position, label rt.Either[string, []*InlayHintLabelPart]) *InlayHint {
	return &InlayHint{position: required(position, "position"), label: eitherOf(label)}
}

func (x *InlayHint) GetPosition() *Position { return x.position }

func (x *InlayHint) SetKind(kind InlayHintKind)        { x.kind = kind }
func (x *InlayHint) SetPaddingLeft(paddingLeft bool)   { x.paddingLeft = &paddingLeft }
func (x *InlayHint) SetPaddingRight(paddingRight bool) { x.paddingRight = &paddingRight }

// Generated InlayHint source SHA-256
// 6eac9b7ad39eeba22a2c9b072068f497cf063bbbb231e493da1ec83274896922.
// Direct metadata operations preserve the required position/label and
// nullable tooltip, text-edits, padding and data properties. The original
// Viper Scala Either and primitive adapters above retain their signatures.
func NewInlayHintWithLabel(position *Position, label *Either[string, []*InlayHintLabelPart]) *InlayHint {
	return &InlayHint{position: required(position, "position"), label: required(label, "label")}
}
func (x *InlayHint) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *InlayHint) GetLabel() *Either[string, []*InlayHintLabelPart] { return x.label }
func (x *InlayHint) SetLabel(value *Either[string, []*InlayHintLabelPart]) {
	x.label = required(value, "label")
}
func (x *InlayHint) SetLabelString(value *string) {
	x.label = EitherForLeft[string, []*InlayHintLabelPart](*required(value, "label"))
}
func (x *InlayHint) SetLabelParts(value []*InlayHintLabelPart) {
	if value == nil {
		throw(nullPointer, "Property must not be null: label")
	}
	x.label = EitherForRight[string, []*InlayHintLabelPart](value)
}
func (x *InlayHint) GetKind() InlayHintKind { return x.kind }
func (x *InlayHint) GetTextEdits() []*TextEdit { return x.textEdits }
func (x *InlayHint) SetTextEdits(value []*TextEdit) { x.textEdits = value }
func (x *InlayHint) GetTooltip() *Either[string, *MarkupContent] { return x.tooltip }
func (x *InlayHint) SetTooltip(value *Either[string, *MarkupContent]) { x.tooltip = value }
func (x *InlayHint) SetTooltipString(value *string) {
	if value == nil {
		x.tooltip = nil
		return
	}
	x.tooltip = EitherForLeft[string, *MarkupContent](*value)
}
func (x *InlayHint) SetTooltipMarkup(value *MarkupContent) {
	if value == nil {
		x.tooltip = nil
		return
	}
	x.tooltip = EitherForRight[string, *MarkupContent](value)
}
func (x *InlayHint) GetPaddingLeft() *bool { return x.paddingLeft }
func (x *InlayHint) SetPaddingLeftNullable(value *bool) { x.paddingLeft = value }
func (x *InlayHint) GetPaddingRight() *bool { return x.paddingRight }
func (x *InlayHint) SetPaddingRightNullable(value *bool) { x.paddingRight = value }
func (x *InlayHint) GetData() any { return x.data }
func (x *InlayHint) SetData(value any) { x.data = value }

func (x *InlayHint) Equals(other any) bool { return dataEquals(x, other) }
func (x *InlayHint) HashCode() int32       { return dataHash(x) }
func (x *InlayHint) String() string        { return dataString(x) }

// CodeLensParams is the parameter of textDocument/codeLens.
type CodeLensParams struct {
	textDocument       *TextDocumentIdentifier
	workDoneToken      *Either[string, int]
	partialResultToken *Either[string, int]
}

// Generated CodeLensParams source SHA-256 ab2106a2f1d395163b363d40f130a017a4e378a5449bdac121f6f8de722b91c4.
// Inherited progress/partial-result metadata follows the exact original
// WorkDoneProgressAndPartialResultParams source (1124c60e).
func NewCodeLensParams(textDocument *TextDocumentIdentifier) *CodeLensParams {
	return &CodeLensParams{textDocument: required(textDocument, "textDocument")}
}
func (x *CodeLensParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *CodeLensParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *CodeLensParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *CodeLensParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *CodeLensParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *CodeLensParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *CodeLensParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *CodeLensParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *CodeLensParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *CodeLensParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *CodeLensParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *CodeLensParams) HashCode() int32       { return dataHash(x) }
func (x *CodeLensParams) String() string        { return dataString(x) }

// CodeLens is a command shown next to source text.
type CodeLens struct {
	range_  *Range
	command *Command
	data    any
}

func NewCodeLens(range_ *Range, command *Command, data any) *CodeLens {
	return &CodeLens{range_: required(range_, "range"), command: command, data: data}
}

// Generated CodeLens source SHA-256
// bdfcc630d1888ff62d72c1eaa21e085fae6df9af8a3d6c106f00e660ac054d30.
// The range-only constructor and direct metadata setters match the
// generated record; no command is invoked by these value operations.
func NewCodeLensRange(range_ *Range) *CodeLens {
	return &CodeLens{range_: required(range_, "range")}
}
func (x *CodeLens) GetRange() *Range { return x.range_ }
func (x *CodeLens) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *CodeLens) GetCommand() *Command { return x.command }
func (x *CodeLens) SetCommand(value *Command) { x.command = value }
func (x *CodeLens) GetData() any { return x.data }
func (x *CodeLens) SetData(value any) { x.data = value }

func (x *CodeLens) Equals(other any) bool { return dataEquals(x, other) }
func (x *CodeLens) HashCode() int32       { return dataHash(x) }
func (x *CodeLens) String() string        { return dataString(x) }

// SignatureHelpContext says how signature help was triggered.
type SignatureHelpContext struct {
	triggerKind         SignatureHelpTriggerKind
	triggerCharacter    *string
	isRetrigger         bool
	activeSignatureHelp *SignatureHelp
}

func (x *SignatureHelpContext) IsRetrigger() bool                      { return x.isRetrigger }
func (x *SignatureHelpContext) GetActiveSignatureHelp() *SignatureHelp { return x.activeSignatureHelp }

// Generated SignatureHelpContext source SHA-256
// aab32e48bdb311abc45bf9dd95d688bbcb5a9ebafc2dfba003b869658dd42c9c.
func NewSignatureHelpContext(triggerKind SignatureHelpTriggerKind, isRetrigger bool) *SignatureHelpContext {
	x := &SignatureHelpContext{}
	x.SetTriggerKind(triggerKind)
	x.isRetrigger = isRetrigger
	return x
}
func (x *SignatureHelpContext) GetTriggerKind() SignatureHelpTriggerKind { return x.triggerKind }
func (x *SignatureHelpContext) SetTriggerKind(value SignatureHelpTriggerKind) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: triggerKind")
	}
	x.triggerKind = value
}
func (x *SignatureHelpContext) GetTriggerCharacter() *string { return x.triggerCharacter }
func (x *SignatureHelpContext) SetTriggerCharacter(value *string) { x.triggerCharacter = value }
func (x *SignatureHelpContext) SetIsRetrigger(value bool) { x.isRetrigger = value }
func (x *SignatureHelpContext) SetActiveSignatureHelp(value *SignatureHelp) { x.activeSignatureHelp = value }

func (x *SignatureHelpContext) Equals(other any) bool { return dataEquals(x, other) }
func (x *SignatureHelpContext) HashCode() int32       { return dataHash(x) }
func (x *SignatureHelpContext) String() string        { return dataString(x) }

// SignatureHelpParams is the parameter of textDocument/signatureHelp.
type SignatureHelpParams struct {
	context       *SignatureHelpContext
	workDoneToken *Either[string, int]
	textDocument  *TextDocumentIdentifier
	position      *Position
}

func (x *SignatureHelpParams) GetContext() *SignatureHelpContext        { return x.context }
func (x *SignatureHelpParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *SignatureHelpParams) GetPosition() *Position                   { return x.position }

// Generated SignatureHelpParams source SHA-256 b302771d54b3423964c9af4daa7424a9f49afbd552dc8b728da4bcce7db8da94.
// The original inherited position/progress metadata follows the exact
// bases c06d3662/4526157c and 15c45c1b for partial-result requests.

func NewSignatureHelpParams(textDocument *TextDocumentIdentifier, position *Position) *SignatureHelpParams {
	return &SignatureHelpParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func NewSignatureHelpParamsWithContext(textDocument *TextDocumentIdentifier, position *Position, context *SignatureHelpContext) *SignatureHelpParams {
	x := NewSignatureHelpParams(textDocument, position)
	x.context = context
	return x
}
func (x *SignatureHelpParams) SetContext(value *SignatureHelpContext) { x.context = value }
func (x *SignatureHelpParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *SignatureHelpParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *SignatureHelpParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *SignatureHelpParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *SignatureHelpParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *SignatureHelpParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}

func (x *SignatureHelpParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *SignatureHelpParams) HashCode() int32       { return dataHash(x) }
func (x *SignatureHelpParams) String() string        { return dataString(x) }

// ParameterInformation is a parameter of a signature; the label is a text or its [start, end) offsets.
type ParameterInformation struct {
	label         *Either[string, rt.Tuple2[int, int]]
	documentation *Either[string, *MarkupContent]
}

func NewParameterInformation() *ParameterInformation {
	return &ParameterInformation{}
}

// Generated named String-label constructors retain the required label and
// nullable documentation overloads; the existing zero constructor remains.
func NewParameterInformationWithLabel(label *string) *ParameterInformation {
	x := NewParameterInformation()
	x.SetLabelString(label)
	return x
}
func NewParameterInformationWithStringDocumentation(label *string, documentation *string) *ParameterInformation {
	x := NewParameterInformationWithLabel(label)
	x.SetDocumentationString(documentation)
	return x
}
func NewParameterInformationWithMarkupDocumentation(label *string, documentation *MarkupContent) *ParameterInformation {
	x := NewParameterInformationWithLabel(label)
	x.SetDocumentationMarkup(documentation)
	return x
}

func (x *ParameterInformation) SetLabel(label rt.Either[string, rt.Tuple2[int, int]]) {
	x.label = eitherOf(label)
}
func (x *ParameterInformation) SetDocumentation(documentation rt.Either[string, *MarkupContent]) {
	x.documentation = eitherOf(documentation)
}

// Generated ParameterInformation source SHA-256
// 975bda34af141b92fe5ac995191d72f9575ac094d5ccee8ab937671c04341dd6.
// The original union setter rejects a null label; documentation is nullable.
// The current Viper methods above retain their Scala Either adapters.
func (x *ParameterInformation) GetLabel() *Either[string, rt.Tuple2[int, int]] { return x.label }
func (x *ParameterInformation) SetLabelEither(value *Either[string, rt.Tuple2[int, int]]) {
	x.label = required(value, "label")
}
func (x *ParameterInformation) SetLabelString(value *string) {
	x.label = EitherForLeft[string, rt.Tuple2[int, int]](*required(value, "label"))
}
func (x *ParameterInformation) SetLabelOffsets(value *rt.Tuple2[int, int]) {
	x.label = EitherForRight[string, rt.Tuple2[int, int]](*required(value, "label"))
}
func (x *ParameterInformation) GetDocumentation() *Either[string, *MarkupContent] { return x.documentation }
func (x *ParameterInformation) SetDocumentationEither(value *Either[string, *MarkupContent]) {
	x.documentation = value
}
func (x *ParameterInformation) SetDocumentationString(value *string) {
	if value == nil {
		x.documentation = nil
		return
	}
	x.documentation = EitherForLeft[string, *MarkupContent](*value)
}
func (x *ParameterInformation) SetDocumentationMarkup(value *MarkupContent) {
	if value == nil {
		x.documentation = nil
		return
	}
	x.documentation = EitherForRight[string, *MarkupContent](value)
}

func (x *ParameterInformation) Equals(other any) bool { return dataEquals(x, other) }
func (x *ParameterInformation) HashCode() int32       { return dataHash(x) }
func (x *ParameterInformation) String() string        { return dataString(x) }

// SignatureInformation is the signature of something callable.
type SignatureInformation struct {
	label           string
	documentation   *Either[string, *MarkupContent]
	parameters      []*ParameterInformation
	activeParameter *int
}

func NewSignatureInformation(label string) *SignatureInformation {
	return &SignatureInformation{label: label}
}

// Generated named constructors for represented non-null String labels use
// nullable documentation and preserve nullable parameter lists exactly.
func NewSignatureInformationWithStringDocumentation(label string, documentation *string, parameters []*ParameterInformation) *SignatureInformation {
	x := NewSignatureInformation(label)
	x.SetDocumentationString(documentation)
	x.parameters = parameters
	return x
}
func NewSignatureInformationWithMarkupDocumentation(label string, documentation *MarkupContent, parameters []*ParameterInformation) *SignatureInformation {
	x := NewSignatureInformation(label)
	x.SetDocumentationMarkup(documentation)
	x.parameters = parameters
	return x
}
func (x *SignatureInformation) GetLabel() string { return x.label }
func (x *SignatureInformation) SetLabel(value string) { x.label = value }

func (x *SignatureInformation) SetDocumentation(documentation rt.Either[string, *MarkupContent]) {
	x.documentation = eitherOf(documentation)
}
func (x *SignatureInformation) SetParameters(parameters []*ParameterInformation) {
	x.parameters = nonNull(parameters)
}
func (x *SignatureInformation) SetActiveParameter(activeParameter int) {
	x.activeParameter = &activeParameter
}

// Generated SignatureInformation source SHA-256
// db0656da251f32846e03e349a601afa5c248418413f5342c3fad5690c63ec604.
func (x *SignatureInformation) GetDocumentation() *Either[string, *MarkupContent] { return x.documentation }
func (x *SignatureInformation) SetDocumentationEither(value *Either[string, *MarkupContent]) {
	x.documentation = value
}
func (x *SignatureInformation) SetDocumentationString(value *string) {
	if value == nil {
		x.documentation = nil
		return
	}
	x.documentation = EitherForLeft[string, *MarkupContent](*value)
}
func (x *SignatureInformation) SetDocumentationMarkup(value *MarkupContent) {
	if value == nil {
		x.documentation = nil
		return
	}
	x.documentation = EitherForRight[string, *MarkupContent](value)
}
func (x *SignatureInformation) GetParameters() []*ParameterInformation { return x.parameters }
func (x *SignatureInformation) SetParametersNullable(value []*ParameterInformation) { x.parameters = value }
func (x *SignatureInformation) GetActiveParameter() *int { return x.activeParameter }
func (x *SignatureInformation) SetActiveParameterNullable(value *int) { x.activeParameter = value }

func (x *SignatureInformation) Equals(other any) bool { return dataEquals(x, other) }
func (x *SignatureInformation) HashCode() int32       { return dataHash(x) }
func (x *SignatureInformation) String() string        { return dataString(x) }

// SignatureHelp is the result of textDocument/signatureHelp.
type SignatureHelp struct {
	signatures      []*SignatureInformation
	activeSignature *int
	activeParameter *int
}

func NewSignatureHelp(signatures []*SignatureInformation, activeSignature int, activeParameter int) *SignatureHelp {
	return &SignatureHelp{signatures: nonNull(signatures), activeSignature: &activeSignature, activeParameter: &activeParameter}
}

func (x *SignatureHelp) GetSignatures() []*SignatureInformation { return x.signatures }

// GetActiveSignature unboxes the nullable Integer: null is a NullPointerException, as at the Scala call site.
func (x *SignatureHelp) GetActiveSignature() int { return unbox(x.activeSignature) }

func (x *SignatureHelp) SetActiveSignature(activeSignature int) { x.activeSignature = &activeSignature }

// Generated SignatureHelp source SHA-256
// 7e868b02920e4ea9e17a6c99d3d71e466dced29f7240ebf658ae5468eebe01a3.
// The original record has nullable boxed indices. The actual Scala receiver
// above intentionally unboxes activeSignature, so keep its existing adapter
// and expose the represented nullable record operations separately.
func NewSignatureHelpNullable(signatures []*SignatureInformation, activeSignature *int, activeParameter *int) *SignatureHelp {
	x := &SignatureHelp{activeSignature: activeSignature, activeParameter: activeParameter}
	x.SetSignatures(signatures)
	return x
}
func NewEmptySignatureHelp() *SignatureHelp {
	return NewSignatureHelpNullable([]*SignatureInformation{}, nil, nil)
}
func (x *SignatureHelp) SetSignatures(value []*SignatureInformation) {
	if value == nil {
		throw(nullPointer, "Property must not be null: signatures")
	}
	x.signatures = value
}
func (x *SignatureHelp) GetActiveSignatureNullable() *int { return x.activeSignature }
func (x *SignatureHelp) SetActiveSignatureNullable(value *int) { x.activeSignature = value }
func (x *SignatureHelp) GetActiveParameter() *int { return x.activeParameter }
func (x *SignatureHelp) SetActiveParameter(value *int) { x.activeParameter = value }

func (x *SignatureHelp) Equals(other any) bool { return dataEquals(x, other) }
func (x *SignatureHelp) HashCode() int32       { return dataHash(x) }
func (x *SignatureHelp) String() string        { return dataString(x) }

// ReferenceContext configures a reference search.
type ReferenceContext struct {
	includeDeclaration bool
}

func (x *ReferenceContext) IsIncludeDeclaration() bool { return x.includeDeclaration }

// Generated ReferenceContext source SHA-256
// 4d2f48c5d382d10ddb4a296e2f80b839e7303026824a5ba4626842b9c7305d3f.
func NewReferenceContext(includeDeclaration bool) *ReferenceContext {
	return &ReferenceContext{includeDeclaration: includeDeclaration}
}
func (x *ReferenceContext) SetIncludeDeclaration(value bool) { x.includeDeclaration = value }

func (x *ReferenceContext) Equals(other any) bool { return dataEquals(x, other) }
func (x *ReferenceContext) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(&x.includeDeclaration) }
func (x *ReferenceContext) String() string        { return dataString(x) }

// ReferenceParams is the parameter of textDocument/references.
type ReferenceParams struct {
	context            *ReferenceContext
	partialResultToken *Either[string, int]
	workDoneToken      *Either[string, int]
	textDocument       *TextDocumentIdentifier
	position           *Position
}

func (x *ReferenceParams) GetContext() *ReferenceContext            { return x.context }
func (x *ReferenceParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *ReferenceParams) GetPosition() *Position                   { return x.position }

// Generated ReferenceParams source SHA-256 6ea7365c9cbc10c13ca0a96cbfb0ba8e2558b3a34a4e41f4b52e8e473ef24aab.
// The original inherited position/progress metadata follows the exact
// bases c06d3662/4526157c and 15c45c1b for partial-result requests.

func NewReferenceParams(textDocument *TextDocumentIdentifier, position *Position, context *ReferenceContext) *ReferenceParams {
	return &ReferenceParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position"), context: required(context, "context")}
}
func NewReferenceParamsWithContext(context *ReferenceContext) *ReferenceParams {
	return &ReferenceParams{context: required(context, "context")}
}
func (x *ReferenceParams) SetContext(value *ReferenceContext) { x.context = required(value, "context") }
func (x *ReferenceParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *ReferenceParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *ReferenceParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *ReferenceParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *ReferenceParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *ReferenceParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *ReferenceParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *ReferenceParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *ReferenceParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *ReferenceParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *ReferenceParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *ReferenceParams) HashCode() int32       { return dataHash(x) }
func (x *ReferenceParams) String() string        { return dataString(x) }

// PrepareRenameParams is the parameter of textDocument/prepareRename.
type PrepareRenameParams struct {
	workDoneToken *Either[string, int]
	textDocument  *TextDocumentIdentifier
	position      *Position
}

// Generated PrepareRenameParams source SHA-256 ac947b48ccf6495adf9934978ee7bc977980cfbd17dcb0e65008b537a974033d.
// Inherited position/progress metadata follows TextDocumentPositionParams
// (c06d3662), WorkDone base (4526157c), and partial-result base where present
// (15c45c1b). These constructors create metadata only.
func NewPrepareRenameParams(textDocument *TextDocumentIdentifier, position *Position) *PrepareRenameParams {
	return &PrepareRenameParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *PrepareRenameParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *PrepareRenameParams) GetPosition() *Position                   { return x.position }
func (x *PrepareRenameParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *PrepareRenameParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *PrepareRenameParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *PrepareRenameParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *PrepareRenameParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *PrepareRenameParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}

func (x *PrepareRenameParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *PrepareRenameParams) HashCode() int32       { return dataHash(x) }
func (x *PrepareRenameParams) String() string        { return dataString(x) }

// PrepareRenameResult is the range and text to rename.
type PrepareRenameResult struct {
	range_      *Range
	placeholder string
}

// Generated PrepareRenameResult source SHA-256
// 6aa4e6610d5e3d74c08d75c46b4d9736b61cc22b6a89c7c3b83ca94f532ed9c0.
// Required placeholder is covered by the existing non-null string representation.
func NewPrepareRenameResult(range_ *Range, placeholder string) *PrepareRenameResult {
	return &PrepareRenameResult{range_: required(range_, "range"), placeholder: placeholder}
}
func (x *PrepareRenameResult) GetRange() *Range { return x.range_ }
func (x *PrepareRenameResult) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *PrepareRenameResult) GetPlaceholder() string { return x.placeholder }
func (x *PrepareRenameResult) SetPlaceholder(value string) { x.placeholder = value }

func (x *PrepareRenameResult) Equals(other any) bool { return dataEquals(x, other) }
func (x *PrepareRenameResult) HashCode() int32 {
	rangeHash, rangeHashOK := nullableProtocolRangeValueHash(x.range_)
	placeholder, placeholderOK := nullableProtocolStringValueHash(&x.placeholder)
	if !rangeHashOK || !placeholderOK {
		return dataHash(x)
	}
	var result int32 = 1
	result = 31*result + rangeHash
	result = 31*result + placeholder
	return result
}
func (x *PrepareRenameResult) String() string        { return dataString(x) }

// PrepareRenameDefaultBehavior lets the client determine the range to rename.
type PrepareRenameDefaultBehavior struct {
	defaultBehavior bool
}

// Generated PrepareRenameDefaultBehavior source SHA-256
// 299e4ebf3c3b6c9e1d60866eff8873e305f94d2b2b1a28ff3bd7ec98b4bd0363.
func NewPrepareRenameDefaultBehavior(defaultBehavior bool) *PrepareRenameDefaultBehavior {
	return &PrepareRenameDefaultBehavior{defaultBehavior: defaultBehavior}
}
func (x *PrepareRenameDefaultBehavior) IsDefaultBehavior() bool { return x.defaultBehavior }
func (x *PrepareRenameDefaultBehavior) SetDefaultBehavior(value bool) { x.defaultBehavior = value }

func (x *PrepareRenameDefaultBehavior) Equals(other any) bool { return dataEquals(x, other) }
func (x *PrepareRenameDefaultBehavior) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(&x.defaultBehavior) }
func (x *PrepareRenameDefaultBehavior) String() string        { return dataString(x) }

// RenameParams is the parameter of textDocument/rename.
type RenameParams struct {
	newName       string
	workDoneToken *Either[string, int]
	textDocument  *TextDocumentIdentifier
	position      *Position
}

func (x *RenameParams) GetNewName() string                       { return x.newName }
func (x *RenameParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *RenameParams) GetPosition() *Position                   { return x.position }

// Generated RenameParams source SHA-256 8f2402b03af663ea1e68969c61f4eb80184003d1ff31672aa8da4bc487492a46.
// The original inherited position/progress metadata follows the exact
// bases c06d3662/4526157c and 15c45c1b for partial-result requests.

// Required newName uses the existing non-null string representation.
func NewRenameParams(textDocument *TextDocumentIdentifier, position *Position, newName string) *RenameParams {
	return &RenameParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position"), newName: newName}
}
func (x *RenameParams) SetNewName(value string) { x.newName = value }
func (x *RenameParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *RenameParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *RenameParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *RenameParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *RenameParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *RenameParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}

func (x *RenameParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *RenameParams) HashCode() int32       { return dataHash(x) }
func (x *RenameParams) String() string        { return dataString(x) }

// DocumentHighlightParams is the parameter of textDocument/documentHighlight.
type DocumentHighlightParams struct {
	partialResultToken *Either[string, int]
	workDoneToken      *Either[string, int]
	textDocument       *TextDocumentIdentifier
	position           *Position
}

// Generated DocumentHighlightParams source SHA-256 54a9de7bc4fcae2fdbf4734be065bbe0ad0789df5fbb907721c2cac019f8328e.
// Inherited position/progress metadata follows TextDocumentPositionParams
// (c06d3662), WorkDone base (4526157c), and partial-result base where present
// (15c45c1b). These constructors create metadata only.
func NewDocumentHighlightParams(textDocument *TextDocumentIdentifier, position *Position) *DocumentHighlightParams {
	return &DocumentHighlightParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *DocumentHighlightParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DocumentHighlightParams) GetPosition() *Position                   { return x.position }
func (x *DocumentHighlightParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DocumentHighlightParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *DocumentHighlightParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DocumentHighlightParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DocumentHighlightParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DocumentHighlightParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *DocumentHighlightParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *DocumentHighlightParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *DocumentHighlightParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *DocumentHighlightParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *DocumentHighlightParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentHighlightParams) HashCode() int32       { return dataHash(x) }
func (x *DocumentHighlightParams) String() string        { return dataString(x) }

// DocumentHighlight is a highlighted range of a document.
type DocumentHighlight struct {
	range_ *Range
	kind   DocumentHighlightKindValue
}

func NewDocumentHighlight(range_ *Range, kind DocumentHighlightKindValue) *DocumentHighlight {
	return &DocumentHighlight{range_: required(range_, "range"), kind: kind}
}

// Generated DocumentHighlight source SHA-256
// ad7d0913648f62f6596ffec664451c6abbcb9b4ba1f50cb3b72fdda946713a53.
func NewDocumentHighlightRange(range_ *Range) *DocumentHighlight {
	return &DocumentHighlight{range_: required(range_, "range")}
}
func (x *DocumentHighlight) GetRange() *Range { return x.range_ }
func (x *DocumentHighlight) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *DocumentHighlight) GetKind() DocumentHighlightKindValue { return x.kind }
func (x *DocumentHighlight) SetKind(value DocumentHighlightKindValue) { x.kind = value }

func (x *DocumentHighlight) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentHighlight) HashCode() int32       { return dataHash(x) }
func (x *DocumentHighlight) String() string        { return dataString(x) }

// DocumentLinkParams is the parameter of textDocument/documentLink.
type DocumentLinkParams struct {
	textDocument       *TextDocumentIdentifier
	workDoneToken      *Either[string, int]
	partialResultToken *Either[string, int]
}

// Generated DocumentLinkParams source SHA-256 7d03105b0246c2c192f548acab164d9715be249da8e39431232843504f8756eb.
// Inherited progress/partial-result metadata follows the exact original
// WorkDoneProgressAndPartialResultParams source (1124c60e).
func NewDocumentLinkParams(textDocument *TextDocumentIdentifier) *DocumentLinkParams {
	return &DocumentLinkParams{textDocument: required(textDocument, "textDocument")}
}
func (x *DocumentLinkParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DocumentLinkParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DocumentLinkParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DocumentLinkParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DocumentLinkParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DocumentLinkParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *DocumentLinkParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *DocumentLinkParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *DocumentLinkParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *DocumentLinkParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *DocumentLinkParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentLinkParams) HashCode() int32       { return dataHash(x) }
func (x *DocumentLinkParams) String() string        { return dataString(x) }

// DocumentLink is a range that links to a resource.
type DocumentLink struct {
	range_  *Range
	target  *string
	tooltip *string
	data    any
}

func NewDocumentLink(range_ *Range, target string) *DocumentLink {
	return &DocumentLink{range_: required(range_, "range"), target: &target}
}

// Generated DocumentLink source SHA-256
// cc28fa26dcf83a38b09bb35c32b99027cb296c35392c111f16b3cc48ddf31e4f.
// These overloads represent optional link metadata only; the current
// Viper constructor above retains its ordinary non-null target string.
func NewDocumentLinkRange(range_ *Range) *DocumentLink {
	return &DocumentLink{range_: required(range_, "range")}
}
func NewDocumentLinkWithTarget(range_ *Range, target *string) *DocumentLink {
	x := NewDocumentLinkRange(range_)
	x.target = target
	return x
}
func NewDocumentLinkWithData(range_ *Range, target *string, data any) *DocumentLink {
	x := NewDocumentLinkWithTarget(range_, target)
	x.data = data
	return x
}
func NewDocumentLinkWithTooltip(range_ *Range, target *string, data any, tooltip *string) *DocumentLink {
	x := NewDocumentLinkWithData(range_, target, data)
	x.tooltip = tooltip
	return x
}
func (x *DocumentLink) GetRange() *Range { return x.range_ }
func (x *DocumentLink) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *DocumentLink) GetTarget() *string { return x.target }
func (x *DocumentLink) SetTarget(value *string) { x.target = value }
func (x *DocumentLink) GetTooltip() *string { return x.tooltip }
func (x *DocumentLink) SetTooltip(value *string) { x.tooltip = value }
func (x *DocumentLink) GetData() any { return x.data }
func (x *DocumentLink) SetData(value any) { x.data = value }

func (x *DocumentLink) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentLink) HashCode() int32       { return dataHash(x) }
func (x *DocumentLink) String() string        { return dataString(x) }

// CompletionContext says how completion was triggered.
type CompletionContext struct {
	triggerKind      CompletionTriggerKind
	triggerCharacter *string
}

func (x *CompletionContext) GetTriggerCharacter() *string { return x.triggerCharacter }

// Generated CompletionContext source SHA-256
// ee4713474b81e5627b8aff1b975ab7626c58becb70b4ee790027971caef6bbe5.
// Required enum kind uses the existing zero-as-null representation.
func NewCompletionContext(triggerKind CompletionTriggerKind) *CompletionContext {
	x := &CompletionContext{}
	x.SetTriggerKind(triggerKind)
	return x
}
func NewCompletionContextWithCharacter(triggerKind CompletionTriggerKind, triggerCharacter *string) *CompletionContext {
	x := NewCompletionContext(triggerKind)
	x.triggerCharacter = triggerCharacter
	return x
}
func (x *CompletionContext) GetTriggerKind() CompletionTriggerKind { return x.triggerKind }
func (x *CompletionContext) SetTriggerKind(value CompletionTriggerKind) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: triggerKind")
	}
	x.triggerKind = value
}
func (x *CompletionContext) SetTriggerCharacter(value *string) { x.triggerCharacter = value }

func (x *CompletionContext) Equals(other any) bool { return dataEquals(x, other) }
func (x *CompletionContext) HashCode() int32       { return dataHash(x) }
func (x *CompletionContext) String() string        { return dataString(x) }

// CompletionParams is the parameter of textDocument/completion.
type CompletionParams struct {
	context            *CompletionContext
	partialResultToken *Either[string, int]
	workDoneToken      *Either[string, int]
	textDocument       *TextDocumentIdentifier
	position           *Position
}

func (x *CompletionParams) GetContext() *CompletionContext           { return x.context }
func (x *CompletionParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *CompletionParams) GetPosition() *Position                   { return x.position }

// Generated CompletionParams source SHA-256 94eea0ebd6520cb0e65f4fc461be7b09d270682b8b7a9705b8d908f7b180c40b.
// The original inherited position/progress metadata follows the exact
// bases c06d3662/4526157c and 15c45c1b for partial-result requests.

func NewCompletionParams(textDocument *TextDocumentIdentifier, position *Position) *CompletionParams {
	return &CompletionParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func NewCompletionParamsWithContext(textDocument *TextDocumentIdentifier, position *Position, context *CompletionContext) *CompletionParams {
	x := NewCompletionParams(textDocument, position)
	x.context = context
	return x
}
func (x *CompletionParams) SetContext(value *CompletionContext) { x.context = value }
func (x *CompletionParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *CompletionParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *CompletionParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *CompletionParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *CompletionParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *CompletionParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *CompletionParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *CompletionParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *CompletionParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *CompletionParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *CompletionParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *CompletionParams) HashCode() int32       { return dataHash(x) }
func (x *CompletionParams) String() string        { return dataString(x) }

// CompletionItemLabelDetails is shown next to the label of a completion item.
type CompletionItemLabelDetails struct {
	detail      *string
	description *string
}

func NewCompletionItemLabelDetails() *CompletionItemLabelDetails {
	return &CompletionItemLabelDetails{}
}

func (x *CompletionItemLabelDetails) SetDetail(detail string)           { x.detail = &detail }
func (x *CompletionItemLabelDetails) SetDescription(description string) { x.description = &description }

// Generated CompletionItemLabelDetails source SHA-256
// f6a63747278e3861d68ff6220b4defc0bdfdfc075630cee5d564ee073ef8ec54.
// The original fields are nullable strings; retain existing non-null
// setter adapters for the actual Viper completion converter.
func (x *CompletionItemLabelDetails) GetDetail() *string { return x.detail }
func (x *CompletionItemLabelDetails) SetDetailNullable(value *string) { x.detail = value }
func (x *CompletionItemLabelDetails) GetDescription() *string { return x.description }
func (x *CompletionItemLabelDetails) SetDescriptionNullable(value *string) { x.description = value }

func (x *CompletionItemLabelDetails) Equals(other any) bool { return dataEquals(x, other) }
func (x *CompletionItemLabelDetails) HashCode() int32 {
	detailHash, detailOK := nullableProtocolStringValueHash(x.detail)
	descriptionHash, descriptionOK := nullableProtocolStringValueHash(x.description)
	if !detailOK || !descriptionOK {
		return dataHash(x)
	}
	return 31*(31+detailHash) + descriptionHash
}
func (x *CompletionItemLabelDetails) String() string        { return dataString(x) }

// InsertReplaceEdit is generated completion metadata, with the two distinct
// required ranges and replacement text. LSP4J 0.20.1 source SHA-256
// 3d63cb9a0e22604bd04a26f7cc1bf099937adb8337321edeab237d615afdeb0f.
type InsertReplaceEdit struct {
	newText *string
	insert  *Range
	replace *Range
}

func NewInsertReplaceEdit(newText *string, insert *Range, replace *Range) *InsertReplaceEdit {
	return &InsertReplaceEdit{newText: required(newText, "newText"), insert: required(insert, "insert"), replace: required(replace, "replace")}
}
func (x *InsertReplaceEdit) GetNewText() *string { return x.newText }
func (x *InsertReplaceEdit) SetNewText(value *string) { x.newText = required(value, "newText") }
func (x *InsertReplaceEdit) GetInsert() *Range { return x.insert }
func (x *InsertReplaceEdit) SetInsert(value *Range) { x.insert = required(value, "insert") }
func (x *InsertReplaceEdit) GetReplace() *Range { return x.replace }
func (x *InsertReplaceEdit) SetReplace(value *Range) { x.replace = required(value, "replace") }
// Nullable range references compare the represented Range value, not address.
func equalProtocolOptionalRange(left *Range, right *Range) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func (x *InsertReplaceEdit) Equals(other any) bool {
	y, ok := other.(*InsertReplaceEdit)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalString(x.newText, y.newText) && equalProtocolOptionalRange(x.insert, y.insert) && equalProtocolOptionalRange(x.replace, y.replace)
}
func (x *InsertReplaceEdit) HashCode() int32 {
	text, textOK := nullableProtocolStringValueHash(x.newText)
	insert, insertOK := nullableProtocolRangeValueHash(x.insert)
	replace, replaceOK := nullableProtocolRangeValueHash(x.replace)
	if !textOK || !insertOK || !replaceOK {
		return dataHash(x)
	}
	var result int32 = 1
	result = 31*result + text
	result = 31*result + insert
	result = 31*result + replace
	return result
}
func (x *InsertReplaceEdit) String() string { return dataString(x) }

// CompletionItem is one completion proposal.
// The full generated field order (source SHA-256
// 1e16a68065570c3377fd85f4bc960e39d73060f4d660ca19c46d1f6c1967f28c).
// Current Viper completion construction leaves the additional fields absent.
type CompletionItem struct {
	label               string
	labelDetails        *CompletionItemLabelDetails
	kind                CompletionItemKind
	tags                []CompletionItemTag
	detail              *string
	documentation       *Either[string, *MarkupContent]
	deprecated          *bool
	preselect           *bool
	sortText            *string
	filterText          *string
	insertText          *string
	insertTextFormat    InsertTextFormat
	insertTextMode      InsertTextMode
	textEdit            *Either[*TextEdit, *InsertReplaceEdit]
	textEditText        *string
	additionalTextEdits []*TextEdit
	commitCharacters   []string
	command             *Command
	data                any
}

func NewCompletionItem(label string) *CompletionItem {
	return &CompletionItem{label: label}
}

func (x *CompletionItem) SetLabelDetails(labelDetails *CompletionItemLabelDetails) {
	x.labelDetails = labelDetails
}
func (x *CompletionItem) SetKind(kind CompletionItemKind)  { x.kind = kind }
func (x *CompletionItem) SetTags(tags []CompletionItemTag) { x.tags = nonNull(tags) }
func (x *CompletionItem) SetDetail(detail string)          { x.detail = &detail }
func (x *CompletionItem) SetDocumentation(documentation rt.Either[string, *MarkupContent]) {
	x.documentation = eitherOf(documentation)
}
func (x *CompletionItem) SetSortText(sortText string)     { x.sortText = &sortText }
func (x *CompletionItem) SetInsertText(insertText string) { x.insertText = &insertText }
func (x *CompletionItem) SetInsertTextFormat(insertTextFormat InsertTextFormat) {
	x.insertTextFormat = insertTextFormat
}

// Remaining generated CompletionItem accessors use the existing non-null
// label string representation, nullable fields, and direct union metadata.
// The existing Scala convenience setters above are intentionally unchanged.
func (x *CompletionItem) GetLabel() string { return x.label }
func (x *CompletionItem) SetLabel(value string) { x.label = value }
func (x *CompletionItem) GetLabelDetails() *CompletionItemLabelDetails { return x.labelDetails }
func (x *CompletionItem) GetKind() CompletionItemKind { return x.kind }
func (x *CompletionItem) GetTags() []CompletionItemTag { return x.tags }
func (x *CompletionItem) SetTagsNullable(value []CompletionItemTag) { x.tags = value }
func (x *CompletionItem) GetDetail() *string { return x.detail }
func (x *CompletionItem) SetDetailNullable(value *string) { x.detail = value }
func (x *CompletionItem) GetDocumentation() *Either[string, *MarkupContent] { return x.documentation }
func (x *CompletionItem) SetDocumentationEither(value *Either[string, *MarkupContent]) { x.documentation = value }
func (x *CompletionItem) SetDocumentationString(value *string) {
	if value == nil {
		x.documentation = nil
		return
	}
	x.documentation = EitherForLeft[string, *MarkupContent](*value)
}
func (x *CompletionItem) SetDocumentationMarkup(value *MarkupContent) {
	if value == nil {
		x.documentation = nil
		return
	}
	x.documentation = EitherForRight[string, *MarkupContent](value)
}
func (x *CompletionItem) GetSortText() *string { return x.sortText }
func (x *CompletionItem) SetSortTextNullable(value *string) { x.sortText = value }
func (x *CompletionItem) GetInsertText() *string { return x.insertText }
func (x *CompletionItem) SetInsertTextNullable(value *string) { x.insertText = value }
func (x *CompletionItem) GetInsertTextFormat() InsertTextFormat { return x.insertTextFormat }

func (x *CompletionItem) GetDeprecated() *bool { return x.deprecated }
func (x *CompletionItem) SetDeprecated(value *bool) { x.deprecated = value }
func (x *CompletionItem) GetPreselect() *bool { return x.preselect }
func (x *CompletionItem) SetPreselect(value *bool) { x.preselect = value }
func (x *CompletionItem) GetFilterText() *string { return x.filterText }
func (x *CompletionItem) SetFilterText(value *string) { x.filterText = value }
func (x *CompletionItem) GetInsertTextMode() InsertTextMode { return x.insertTextMode }
func (x *CompletionItem) SetInsertTextMode(value InsertTextMode) { x.insertTextMode = value }
func (x *CompletionItem) GetTextEdit() *Either[*TextEdit, *InsertReplaceEdit] { return x.textEdit }
func (x *CompletionItem) SetTextEdit(value *Either[*TextEdit, *InsertReplaceEdit]) { x.textEdit = value }
func (x *CompletionItem) GetTextEditText() *string { return x.textEditText }
func (x *CompletionItem) SetTextEditText(value *string) { x.textEditText = value }
func (x *CompletionItem) GetAdditionalTextEdits() []*TextEdit { return x.additionalTextEdits }
func (x *CompletionItem) SetAdditionalTextEdits(value []*TextEdit) { x.additionalTextEdits = value }
func (x *CompletionItem) GetCommitCharacters() []string { return x.commitCharacters }
func (x *CompletionItem) SetCommitCharacters(value []string) { x.commitCharacters = value }
func (x *CompletionItem) GetCommand() *Command { return x.command }
func (x *CompletionItem) SetCommand(value *Command) { x.command = value }
func (x *CompletionItem) GetData() any { return x.data }
func (x *CompletionItem) SetData(value any) { x.data = value }

func (x *CompletionItem) Equals(other any) bool { return dataEquals(x, other) }
func (x *CompletionItem) HashCode() int32       { return dataHash(x) }
func (x *CompletionItem) String() string        { return dataString(x) }

// InsertReplaceRange is the generated two-range alternative of editRange.
// LSP4J 0.20.1 source SHA-256 1b00dc19ce69975d3e802d9aae35d50733bbbac9a47495a98fd7ebb91b5be052.
type InsertReplaceRange struct {
	insert  *Range
	replace *Range
}

func NewInsertReplaceRange(insert *Range, replace *Range) *InsertReplaceRange {
	return &InsertReplaceRange{insert: required(insert, "insert"), replace: required(replace, "replace")}
}
func (x *InsertReplaceRange) GetInsert() *Range { return x.insert }
func (x *InsertReplaceRange) SetInsert(value *Range) { x.insert = required(value, "insert") }
func (x *InsertReplaceRange) GetReplace() *Range { return x.replace }
func (x *InsertReplaceRange) SetReplace(value *Range) { x.replace = required(value, "replace") }
func (x *InsertReplaceRange) Equals(other any) bool {
	y, ok := other.(*InsertReplaceRange)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalProtocolOptionalRange(x.insert, y.insert) && equalProtocolOptionalRange(x.replace, y.replace)
}
func (x *InsertReplaceRange) HashCode() int32 {
	insert, insertOK := nullableProtocolRangeValueHash(x.insert)
	replace, replaceOK := nullableProtocolRangeValueHash(x.replace)
	if !insertOK || !replaceOK {
		return dataHash(x)
	}
	var result int32 = 1
	result = 31*result + insert
	result = 31*result + replace
	return result
}
func (x *InsertReplaceRange) String() string { return dataString(x) }

// CompletionItemDefaults is the generated common metadata for a completion list.
// Source SHA-256 02166e305de4c77ea197bbdd6314f424f616c1ced99b7e0fbfc6373043a4076e.
// The source uses a nullable Range/InsertReplaceRange union. Alternate
// object decoding and arbitrary data representations are not qualified here.
type CompletionItemDefaults struct {
	commitCharacters []string
	editRange        *Either[*Range, *InsertReplaceRange]
	insertTextFormat InsertTextFormat
	insertTextMode   InsertTextMode
	data             any
}

func (x *CompletionItemDefaults) GetCommitCharacters() []string { return x.commitCharacters }
func (x *CompletionItemDefaults) SetCommitCharacters(value []string) { x.commitCharacters = value }
func (x *CompletionItemDefaults) GetEditRange() *Either[*Range, *InsertReplaceRange] { return x.editRange }
func (x *CompletionItemDefaults) SetEditRange(value *Either[*Range, *InsertReplaceRange]) { x.editRange = value }
func (x *CompletionItemDefaults) GetInsertTextFormat() InsertTextFormat { return x.insertTextFormat }
func (x *CompletionItemDefaults) SetInsertTextFormat(value InsertTextFormat) { x.insertTextFormat = value }
func (x *CompletionItemDefaults) GetInsertTextMode() InsertTextMode { return x.insertTextMode }
func (x *CompletionItemDefaults) SetInsertTextMode(value InsertTextMode) { x.insertTextMode = value }
func (x *CompletionItemDefaults) GetData() any { return x.data }
func (x *CompletionItemDefaults) SetData(value any) { x.data = value }
func (x *CompletionItemDefaults) String() string { return dataString(x) }

// CompletionList is a possibly incomplete list of completion items.
// Generated source SHA-256 ead0d017c1d75b20f53114cb02e5ea9fc6fd0a308900484ed9a324da85fba6a2.
type CompletionList struct {
	isIncomplete bool
	items        []*CompletionItem
	itemDefaults *CompletionItemDefaults
}

func NewCompletionList(items []*CompletionItem) *CompletionList {
	x := &CompletionList{}
	x.SetItems(items)
	return x
}
func NewEmptyCompletionList() *CompletionList {
	return NewCompletionList([]*CompletionItem{})
}
func NewCompletionListWithIncomplete(incomplete bool, items []*CompletionItem) *CompletionList {
	x := NewCompletionList(items)
	x.isIncomplete = incomplete
	return x
}
func NewCompletionListWithDefaults(incomplete bool, items []*CompletionItem, defaults *CompletionItemDefaults) *CompletionList {
	x := NewCompletionListWithIncomplete(incomplete, items)
	x.itemDefaults = defaults
	return x
}
func (x *CompletionList) IsIncomplete() bool { return x.isIncomplete }
func (x *CompletionList) SetIsIncomplete(value bool) { x.isIncomplete = value }
func (x *CompletionList) GetItems() []*CompletionItem { return x.items }
func (x *CompletionList) SetItems(items []*CompletionItem) {
	if items == nil {
		throw(nullPointer, "Property must not be null: items")
	}
	x.items = items
}
func (x *CompletionList) GetItemDefaults() *CompletionItemDefaults { return x.itemDefaults }
func (x *CompletionList) SetItemDefaults(value *CompletionItemDefaults) { x.itemDefaults = value }

func (x *CompletionList) Equals(other any) bool { return dataEquals(x, other) }
func (x *CompletionList) HashCode() int32       { return dataHash(x) }
func (x *CompletionList) String() string        { return dataString(x) }

// CodeActionContext says for what code actions are requested.
type CodeActionContext struct {
	diagnostics []*Diagnostic
	only        []string
	triggerKind CodeActionTriggerKind
}

// Generated CodeActionContext source SHA-256
// d65bfbcfc189c2a76c89d0621054d4658c1d97c509930881889bab776dcebf67.
func NewCodeActionContext(diagnostics []*Diagnostic) *CodeActionContext {
	x := &CodeActionContext{}
	x.SetDiagnostics(diagnostics)
	return x
}
func NewCodeActionContextWithOnly(diagnostics []*Diagnostic, only []string) *CodeActionContext {
	x := NewCodeActionContext(diagnostics)
	x.only = only
	return x
}
func (x *CodeActionContext) GetDiagnostics() []*Diagnostic { return x.diagnostics }
func (x *CodeActionContext) SetDiagnostics(value []*Diagnostic) {
	if value == nil {
		throw(nullPointer, "Property must not be null: diagnostics")
	}
	x.diagnostics = value
}
func (x *CodeActionContext) GetOnly() []string { return x.only }
func (x *CodeActionContext) SetOnly(value []string) { x.only = value }
func (x *CodeActionContext) GetTriggerKind() CodeActionTriggerKind { return x.triggerKind }
func (x *CodeActionContext) SetTriggerKind(value CodeActionTriggerKind) { x.triggerKind = value }

func (x *CodeActionContext) Equals(other any) bool { return dataEquals(x, other) }
func (x *CodeActionContext) HashCode() int32       { return dataHash(x) }
func (x *CodeActionContext) String() string        { return dataString(x) }

// CodeActionParams is the parameter of textDocument/codeAction.
type CodeActionParams struct {
	textDocument       *TextDocumentIdentifier
	range_             *Range
	context            *CodeActionContext
	workDoneToken      *Either[string, int]
	partialResultToken *Either[string, int]
}

// Generated CodeActionParams source SHA-256 f289a71ef0067176b47c819de72f1b68149572606e6beb047f8fcf1ef6700471.
// Only ordinary metadata record operations; no request is initiated.

func NewCodeActionParams(textDocument *TextDocumentIdentifier, range_ *Range, context *CodeActionContext) *CodeActionParams {
	return &CodeActionParams{textDocument: required(textDocument, "textDocument"), range_: required(range_, "range"), context: required(context, "context")}
}
func (x *CodeActionParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *CodeActionParams) GetRange() *Range { return x.range_ }
func (x *CodeActionParams) GetContext() *CodeActionContext { return x.context }
func (x *CodeActionParams) SetContext(value *CodeActionContext) { x.context = required(value, "context") }
func (x *CodeActionParams) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *CodeActionParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *CodeActionParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *CodeActionParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *CodeActionParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *CodeActionParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *CodeActionParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *CodeActionParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *CodeActionParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *CodeActionParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *CodeActionParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *CodeActionParams) HashCode() int32       { return dataHash(x) }
func (x *CodeActionParams) String() string        { return dataString(x) }

// CodeActionDisabled says why a code action cannot be applied.
// Generated source SHA-256 33c111cc243f11768163c46ecef547be6d136b19d9e5d2bf7b5f4639621d48d7.
type CodeActionDisabled struct {
	reason *string
}

func NewCodeActionDisabled(reason *string) *CodeActionDisabled {
	return &CodeActionDisabled{reason: required(reason, "reason")}
}
func (x *CodeActionDisabled) GetReason() *string { return x.reason }
func (x *CodeActionDisabled) SetReason(value *string) { x.reason = required(value, "reason") }

func (x *CodeActionDisabled) Equals(other any) bool { return dataEquals(x, other) }
func (x *CodeActionDisabled) HashCode() int32 {
	reasonHash, reasonOK := nullableProtocolStringValueHash(x.reason)
	if !reasonOK {
		return dataHash(x)
	}
	return 31 + reasonHash
}
func (x *CodeActionDisabled) String() string        { return dataString(x) }

// CodeAction is a change that can be performed in code.
// Generated metadata source SHA-256 738779732273a74df5c38d07e46e2ec8a86433c8087a1db573ac8d4e6da8bc6c.
// Zero state has null title; the original named constructor requires a value.
// These accessors only hold descriptors, and do not apply edits or commands.
type CodeAction struct {
	title       *string
	kind        *string
	diagnostics []*Diagnostic
	isPreferred *bool
	disabled    *CodeActionDisabled
	edit        *WorkspaceEdit
	command     *Command
	data        any
}

func NewCodeAction(title *string) *CodeAction {
	return &CodeAction{title: required(title, "title")}
}
func (x *CodeAction) GetTitle() *string { return x.title }
func (x *CodeAction) SetTitle(value *string) { x.title = required(value, "title") }
func (x *CodeAction) GetKind() *string { return x.kind }
func (x *CodeAction) SetKind(value *string) { x.kind = value }
func (x *CodeAction) GetDiagnostics() []*Diagnostic { return x.diagnostics }
func (x *CodeAction) SetDiagnostics(value []*Diagnostic) { x.diagnostics = value }
func (x *CodeAction) GetIsPreferred() *bool { return x.isPreferred }
func (x *CodeAction) SetIsPreferred(value *bool) { x.isPreferred = value }
func (x *CodeAction) GetDisabled() *CodeActionDisabled { return x.disabled }
func (x *CodeAction) SetDisabled(value *CodeActionDisabled) { x.disabled = value }
func (x *CodeAction) GetEdit() *WorkspaceEdit { return x.edit }
func (x *CodeAction) SetEdit(value *WorkspaceEdit) { x.edit = value }
func (x *CodeAction) GetCommand() *Command { return x.command }
func (x *CodeAction) SetCommand(value *Command) { x.command = value }

func (x *CodeAction) Equals(other any) bool { return dataEquals(x, other) }
func (x *CodeAction) HashCode() int32       { return dataHash(x) }
func (x *CodeAction) String() string        { return dataString(x) }

// DocumentFormattingParams is the parameter of textDocument/formatting.
type DocumentFormattingParams struct {
	workDoneToken *Either[string, int]
	textDocument  *TextDocumentIdentifier
	options       json.RawMessage
}

// Generated source SHA-256 fab152f6fb2d5531266b731d0050568a53fe493a2f252d56cac43985dc92b386.
// The document and progress metadata are represented directly. FormattingOptions
// remains raw JSON; its typed map API and required named constructor are separate.
func (x *DocumentFormattingParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DocumentFormattingParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DocumentFormattingParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DocumentFormattingParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DocumentFormattingParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DocumentFormattingParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}

func (x *DocumentFormattingParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentFormattingParams) HashCode() int32       { return dataHash(x) }
func (x *DocumentFormattingParams) String() string        { return dataString(x) }

// LinkedEditingRangeParams is the parameter of textDocument/linkedEditingRange.
type LinkedEditingRangeParams struct {
	workDoneToken *Either[string, int]
	textDocument  *TextDocumentIdentifier
	position      *Position
}

func (x *LinkedEditingRangeParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *LinkedEditingRangeParams) GetPosition() *Position                   { return x.position }

// Generated LinkedEditingRangeParams source SHA-256 9106ad5af29d2a1107781520707a688ff58132938ea09bb815ad3e7f0cf2867d.
// Only ordinary metadata record operations; no request is initiated.

func NewLinkedEditingRangeParams(textDocument *TextDocumentIdentifier, position *Position) *LinkedEditingRangeParams {
	return &LinkedEditingRangeParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *LinkedEditingRangeParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *LinkedEditingRangeParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *LinkedEditingRangeParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *LinkedEditingRangeParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *LinkedEditingRangeParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *LinkedEditingRangeParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}

func (x *LinkedEditingRangeParams) Equals(other any) bool { return dataEquals(x, other) }
func (x *LinkedEditingRangeParams) HashCode() int32       { return dataHash(x) }
func (x *LinkedEditingRangeParams) String() string        { return dataString(x) }

// LinkedEditingRanges lists ranges with identical content.
type LinkedEditingRanges struct {
	ranges      []*Range
	wordPattern *string
}

func NewLinkedEditingRanges(ranges []*Range) *LinkedEditingRanges {
	return &LinkedEditingRanges{ranges: nonNull(ranges)}
}

// Generated LinkedEditingRanges source SHA-256
// 1d3ce6fcde0c10715fdc66e6f059c2098ab818227718a3dd6b83f1ba370d2006.
// Original non-null ranges list and optional word pattern metadata. The
// existing Viper Scala-list adapter above retains its signature.
func NewLinkedEditingRangesRequired(ranges []*Range) *LinkedEditingRanges {
	x := &LinkedEditingRanges{}
	x.SetRanges(ranges)
	return x
}
func NewEmptyLinkedEditingRanges() *LinkedEditingRanges {
	return NewLinkedEditingRangesRequired([]*Range{})
}
func NewLinkedEditingRangesWithPattern(ranges []*Range, wordPattern *string) *LinkedEditingRanges {
	x := NewLinkedEditingRangesRequired(ranges)
	x.wordPattern = wordPattern
	return x
}
func (x *LinkedEditingRanges) GetRanges() []*Range { return x.ranges }
func (x *LinkedEditingRanges) SetRanges(value []*Range) {
	if value == nil {
		throw(nullPointer, "Property must not be null: ranges")
	}
	x.ranges = value
}
func (x *LinkedEditingRanges) GetWordPattern() *string { return x.wordPattern }
func (x *LinkedEditingRanges) SetWordPattern(value *string) { x.wordPattern = value }

func (x *LinkedEditingRanges) Equals(other any) bool { return dataEquals(x, other) }
func (x *LinkedEditingRanges) HashCode() int32 {
	pattern, patternOK := nullableProtocolStringValueHash(x.wordPattern)
	if !patternOK {
		return dataHash(x)
	}
	var ranges int32
	if x.ranges != nil {
		ranges = 1
		for _, value := range x.ranges {
			h, ok := nullableProtocolRangeValueHash(value)
			if !ok {
				return dataHash(x)
			}
			ranges = 31*ranges + h
		}
	}
	return 31*(31+ranges) + pattern
}
func (x *LinkedEditingRanges) String() string        { return dataString(x) }


// Moniker is the dormant original nominal identifier metadata record.
// Source SHA-256 b2b54740ba00a1bfbc74f05d9039b633ebeee0a73c24e325f43302a370eb253e.
// No moniker lookup, navigation, registration, or service is wired here.
type Moniker struct {
	scheme     *string
	identifier *string
	unique     *string
	kind       *string
}

func NewMoniker(scheme *string, identifier *string, unique *string) *Moniker {
	return &Moniker{scheme: required(scheme, "scheme"), identifier: required(identifier, "identifier"), unique: required(unique, "unique")}
}
func NewMonikerWithKind(scheme *string, identifier *string, unique *string, kind *string) *Moniker {
	x := NewMoniker(scheme, identifier, unique)
	x.kind = kind
	return x
}
func (x *Moniker) GetScheme() *string { return x.scheme }
func (x *Moniker) SetScheme(value *string) { x.scheme = required(value, "scheme") }
func (x *Moniker) GetIdentifier() *string { return x.identifier }
func (x *Moniker) SetIdentifier(value *string) { x.identifier = required(value, "identifier") }
func (x *Moniker) GetUnique() *string { return x.unique }
func (x *Moniker) SetUnique(value *string) { x.unique = required(value, "unique") }
func (x *Moniker) GetKind() *string { return x.kind }
func (x *Moniker) SetKind(value *string) { x.kind = value }
func (x *Moniker) Equals(other any) bool {
	y, ok := other.(*Moniker)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalString(x.scheme, y.scheme) &&
		equalProtocolOptionalString(x.identifier, y.identifier) &&
		equalProtocolOptionalString(x.unique, y.unique) &&
		equalProtocolOptionalString(x.kind, y.kind))
}
func (x *Moniker) HashCode() int32 {
	scheme, schemeOK := nullableProtocolStringValueHash(x.scheme)
	identifier, identifierOK := nullableProtocolStringValueHash(x.identifier)
	unique, uniqueOK := nullableProtocolStringValueHash(x.unique)
	kind, kindOK := nullableProtocolStringValueHash(x.kind)
	if !schemeOK || !identifierOK || !uniqueOK || !kindOK {
		return dataHash(x)
	}
	return 31*(31*(31*(31+scheme)+identifier)+unique) + kind
}
func (x *Moniker) String() string { return dataString(x) }


// MonikerOptions is a dormant generated metadata class.
// Source SHA-256 06b474091eb05bbc42a684ca607186d82261a9463b9994f5feb77ab1302befe4.
// No corresponding service or capability is registered.
type MonikerOptions struct {
	workDoneProgress *bool
}

func (x *MonikerOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *MonikerOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *MonikerOptions) Equals(other any) bool {
	y, ok := other.(*MonikerOptions)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *MonikerOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *MonikerOptions) String() string { return dataString(x) }

// MonikerRegistrationOptions is the dormant registration metadata record.
// Source SHA-256 890c415e3af2a704e0d73ba4fde1dc6683a32d5e79b44e7b2362d11b2a6a508b.
// The field order follows toString; value comparison follows the superclass.
type MonikerRegistrationOptions struct {
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func (x *MonikerRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *MonikerRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *MonikerRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *MonikerRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *MonikerRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*MonikerRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress))
}
func (x *MonikerRegistrationOptions) HashCode() int32 {
	h, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *MonikerRegistrationOptions) String() string { return dataString(x) }

// MonikerCapabilities is the dormant generated client metadata descriptor.
// Source SHA-256 5428bb2d0ac9b97f21ff800fc93784efc1b22ed58620b9c346e6293404c37ac8.
type MonikerCapabilities struct {
	dynamicRegistration *bool
}

func NewMonikerCapabilities(dynamicRegistration *bool) *MonikerCapabilities {
	return &MonikerCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *MonikerCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *MonikerCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *MonikerCapabilities) Equals(other any) bool {
	y, ok := other.(*MonikerCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration)
}
func (x *MonikerCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *MonikerCapabilities) String() string { return dataString(x) }

// MonikerParams is the dormant nominal generated metadata record.
type MonikerParams struct {
	partialResultToken *Either[string, int]
	workDoneToken      *Either[string, int]
	textDocument       *TextDocumentIdentifier
	position           *Position
}

// Generated MonikerParams source SHA-256
// 606b41bf2f1f5c203e73586955bc27b834d93b34ee8807e73214788182cb82b6.
// Inherited position/progress metadata follows TextDocumentPositionParams
// (c06d3662), WorkDone base (4526157c), and partial-result base (15c45c1b).
// These constructors create metadata only; no service or lookup is wired.
func NewMonikerParams(textDocument *TextDocumentIdentifier, position *Position) *MonikerParams {
	return &MonikerParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *MonikerParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *MonikerParams) GetPosition() *Position                   { return x.position }
func (x *MonikerParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *MonikerParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *MonikerParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *MonikerParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *MonikerParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *MonikerParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *MonikerParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *MonikerParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *MonikerParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *MonikerParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

// For the legal represented String/Integer metadata alternatives, the
// pinned JSON-RPC Either value operations use the selected non-null value.
// Source SHA-256 2eecfb3c8e15f1ee819236986b7005c58ae664eac0a7340dea2990be7864f1fc.
// These helpers are local to the MonikerParams value-method scope.
func equalMonikerToken(left *Either[string, int], right *Either[string, int]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if left.isRight {
		return left.right == right.right
	}
	return left.left == right.left
}
func monikerTokenValueHash(token *Either[string, int]) (int32, bool) {
	if token == nil {
		return 0, true
	}
	if token.isRight {
		return nullableProtocolIntValueHash(&token.right)
	}
	return nullableProtocolStringValueHash(&token.left)
}
func (x *MonikerParams) Equals(other any) bool {
	y, ok := other.(*MonikerParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	// Superclass order is document then position, then workDone and partial.
	if x.textDocument == nil || y.textDocument == nil {
		if x.textDocument != nil || y.textDocument != nil {
			return false
		}
	} else if !x.textDocument.Equals(y.textDocument) {
		return false
	}
	if x.position == nil || y.position == nil {
		if x.position != nil || y.position != nil {
			return false
		}
	} else if !x.position.Equals(y.position) {
		return false
	}
	return equalMonikerToken(x.workDoneToken, y.workDoneToken) &&
		equalMonikerToken(x.partialResultToken, y.partialResultToken)
}
func (x *MonikerParams) HashCode() int32 {
	document, documentOK := protocolDocumentIdentifierValueHash(x.textDocument)
	var position int32
	positionOK := true
	if x.position != nil {
		h, ok := x.position.ScalaHashCode()
		position, positionOK = int32(h), ok
	}
	workDone, workDoneOK := monikerTokenValueHash(x.workDoneToken)
	partial, partialOK := monikerTokenValueHash(x.partialResultToken)
	if !documentOK || !positionOK || !workDoneOK || !partialOK {
		return dataHash(x)
	}
	return 31*(31*(31*(31+document)+position)+workDone) + partial
}
func (x *MonikerParams) String() string { return dataString(x) }

// TypeDefinitionParams is a dormant nominal generated metadata record.
type TypeDefinitionParams struct {
	partialResultToken *Either[string, int]
	workDoneToken      *Either[string, int]
	textDocument       *TextDocumentIdentifier
	position           *Position
}

// Generated TypeDefinitionParams source SHA-256
// 443368bf898824210f30620cb0601ba0e8650b076281904654c1cc5993a822d3.
// Inherited position/progress metadata follows TextDocumentPositionParams
// (c06d3662), WorkDone base (4526157c), and partial-result base (15c45c1b).
// These constructors create metadata only; no service or lookup is wired.
func NewTypeDefinitionParams(textDocument *TextDocumentIdentifier, position *Position) *TypeDefinitionParams {
	return &TypeDefinitionParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *TypeDefinitionParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *TypeDefinitionParams) GetPosition() *Position                   { return x.position }
func (x *TypeDefinitionParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *TypeDefinitionParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *TypeDefinitionParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *TypeDefinitionParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *TypeDefinitionParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *TypeDefinitionParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *TypeDefinitionParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *TypeDefinitionParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *TypeDefinitionParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *TypeDefinitionParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *TypeDefinitionParams) String() string { return dataString(x) }

// ImplementationParams is a dormant nominal generated metadata record.
type ImplementationParams struct {
	partialResultToken *Either[string, int]
	workDoneToken      *Either[string, int]
	textDocument       *TextDocumentIdentifier
	position           *Position
}

// Generated ImplementationParams source SHA-256
// f84e4f953af540886cefedf06010093734013a67e102afc61a91e9f2e877cf09.
// Inherited position/progress metadata follows TextDocumentPositionParams
// (c06d3662), WorkDone base (4526157c), and partial-result base (15c45c1b).
// These constructors create metadata only; no service or lookup is wired.
func NewImplementationParams(textDocument *TextDocumentIdentifier, position *Position) *ImplementationParams {
	return &ImplementationParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *ImplementationParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *ImplementationParams) GetPosition() *Position                   { return x.position }
func (x *ImplementationParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *ImplementationParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *ImplementationParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *ImplementationParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *ImplementationParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *ImplementationParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *ImplementationParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *ImplementationParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *ImplementationParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *ImplementationParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *ImplementationParams) String() string { return dataString(x) }

// DeclarationParams is a dormant nominal generated metadata record.
type DeclarationParams struct {
	partialResultToken *Either[string, int]
	workDoneToken      *Either[string, int]
	textDocument       *TextDocumentIdentifier
	position           *Position
}

// Generated DeclarationParams source SHA-256
// 4f881dd5a7a2d5ae15eed330deb1bac76f586352dd5efaed024b9ed542a0a31c.
// Inherited position/progress metadata follows TextDocumentPositionParams
// (c06d3662), WorkDone base (4526157c), and partial-result base (15c45c1b).
// These constructors create metadata only; no service or lookup is wired.
func NewDeclarationParams(textDocument *TextDocumentIdentifier, position *Position) *DeclarationParams {
	return &DeclarationParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *DeclarationParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DeclarationParams) GetPosition() *Position                   { return x.position }
func (x *DeclarationParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DeclarationParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *DeclarationParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DeclarationParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DeclarationParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DeclarationParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *DeclarationParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *DeclarationParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *DeclarationParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *DeclarationParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}

func (x *DeclarationParams) String() string { return dataString(x) }

// TypeDefinitionOptions is the dormant generated workDone metadata record.
// Source SHA-256 379bbb886cc950b487227dd5d64595e8f3f0dee7d177225f0343a528dfa56a87.
type TypeDefinitionOptions struct {
	workDoneProgress *bool
}

func (x *TypeDefinitionOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *TypeDefinitionOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *TypeDefinitionOptions) Equals(other any) bool {
	y, ok := other.(*TypeDefinitionOptions)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *TypeDefinitionOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *TypeDefinitionOptions) String() string { return dataString(x) }

// ImplementationOptions is the dormant generated workDone metadata record.
// Source SHA-256 2fca1251ba45c05595514facf68504c5731d894cfa87c0cd6a25f4507fdab548.
type ImplementationOptions struct {
	workDoneProgress *bool
}

func (x *ImplementationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *ImplementationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *ImplementationOptions) Equals(other any) bool {
	y, ok := other.(*ImplementationOptions)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *ImplementationOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *ImplementationOptions) String() string { return dataString(x) }

// DeclarationOptions is the dormant generated workDone metadata record.
// Source SHA-256 dffa95eb36a2cb62ef91fa649c9aefef31116142ae1d4930aac80fc7767e449a.
type DeclarationOptions struct {
	workDoneProgress *bool
}

func (x *DeclarationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DeclarationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DeclarationOptions) Equals(other any) bool {
	y, ok := other.(*DeclarationOptions)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)
}
func (x *DeclarationOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *DeclarationOptions) String() string { return dataString(x) }

// TypeDefinitionRegistrationOptions is a dormant generated registration descriptor.
// Source SHA-256 afe665a8c66135be33cbd7148e6b3dd01f92500c0aa8d098871e69cbe90e6847.
// No corresponding capability or service is enabled.
type TypeDefinitionRegistrationOptions struct {
	id               *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func NewTypeDefinitionRegistrationOptions(id *string) *TypeDefinitionRegistrationOptions { return &TypeDefinitionRegistrationOptions{id: id} }
func (x *TypeDefinitionRegistrationOptions) GetId() *string { return x.id }
func (x *TypeDefinitionRegistrationOptions) SetId(value *string) { x.id = value }
func (x *TypeDefinitionRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *TypeDefinitionRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *TypeDefinitionRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *TypeDefinitionRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *TypeDefinitionRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*TypeDefinitionRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalString(x.id, y.id))
}
func (x *TypeDefinitionRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *TypeDefinitionRegistrationOptions) String() string { return dataString(x) }

// ImplementationRegistrationOptions is a dormant generated registration descriptor.
// Source SHA-256 1a5cc3bfe2f78fd6fda7f400f83ccf15f00d16dafcccb030c77258e537142c57.
// No corresponding capability or service is enabled.
type ImplementationRegistrationOptions struct {
	id               *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func NewImplementationRegistrationOptions(id *string) *ImplementationRegistrationOptions { return &ImplementationRegistrationOptions{id: id} }
func (x *ImplementationRegistrationOptions) GetId() *string { return x.id }
func (x *ImplementationRegistrationOptions) SetId(value *string) { x.id = value }
func (x *ImplementationRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *ImplementationRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *ImplementationRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *ImplementationRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *ImplementationRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*ImplementationRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalString(x.id, y.id))
}
func (x *ImplementationRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *ImplementationRegistrationOptions) String() string { return dataString(x) }

// DeclarationRegistrationOptions is a dormant generated registration descriptor.
// Source SHA-256 8d2e6e313aaaafb13211c833f5f103deae7a1befa03a170e3370db9d401e4f8a.
// No corresponding capability or service is enabled.
type DeclarationRegistrationOptions struct {
	id               *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}

func NewDeclarationRegistrationOptions(id *string) *DeclarationRegistrationOptions { return &DeclarationRegistrationOptions{id: id} }
func (x *DeclarationRegistrationOptions) GetId() *string { return x.id }
func (x *DeclarationRegistrationOptions) SetId(value *string) { x.id = value }
func (x *DeclarationRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DeclarationRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DeclarationRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DeclarationRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DeclarationRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DeclarationRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalString(x.id, y.id))
}
func (x *DeclarationRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *DeclarationRegistrationOptions) String() string { return dataString(x) }

// DefinitionCapabilities is a dormant generated client metadata record.
// Source SHA-256 d9af4245091e20bfcf400155e1700d89bb1a852d4654e690fa2bd2589635dff9.
// Flattened field order follows toString; nominal value order follows the base.
type DefinitionCapabilities struct {
	linkSupport         *bool
	dynamicRegistration *bool
}

func NewDefinitionCapabilities(dynamicRegistration *bool) *DefinitionCapabilities {
	return &DefinitionCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewDefinitionCapabilitiesWithLinkSupport(dynamicRegistration *bool, linkSupport *bool) *DefinitionCapabilities {
	x := NewDefinitionCapabilities(dynamicRegistration)
	x.linkSupport = linkSupport
	return x
}
func (x *DefinitionCapabilities) GetLinkSupport() *bool { return x.linkSupport }
func (x *DefinitionCapabilities) SetLinkSupport(value *bool) { x.linkSupport = value }
func (x *DefinitionCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DefinitionCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DefinitionCapabilities) Equals(other any) bool {
	y, ok := other.(*DefinitionCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.linkSupport, y.linkSupport))
}
func (x *DefinitionCapabilities) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + nullableProtocolBooleanValueHash(x.linkSupport)
}
func (x *DefinitionCapabilities) String() string { return dataString(x) }

// TypeDefinitionCapabilities is a dormant generated client metadata record.
// Source SHA-256 0f538ba8102db25891292f2fa62c21bbf6fb598447359e8d96e75be8cfe86131.
// Flattened field order follows toString; nominal value order follows the base.
type TypeDefinitionCapabilities struct {
	linkSupport         *bool
	dynamicRegistration *bool
}

func NewTypeDefinitionCapabilities(dynamicRegistration *bool) *TypeDefinitionCapabilities {
	return &TypeDefinitionCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewTypeDefinitionCapabilitiesWithLinkSupport(dynamicRegistration *bool, linkSupport *bool) *TypeDefinitionCapabilities {
	x := NewTypeDefinitionCapabilities(dynamicRegistration)
	x.linkSupport = linkSupport
	return x
}
func (x *TypeDefinitionCapabilities) GetLinkSupport() *bool { return x.linkSupport }
func (x *TypeDefinitionCapabilities) SetLinkSupport(value *bool) { x.linkSupport = value }
func (x *TypeDefinitionCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *TypeDefinitionCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *TypeDefinitionCapabilities) Equals(other any) bool {
	y, ok := other.(*TypeDefinitionCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.linkSupport, y.linkSupport))
}
func (x *TypeDefinitionCapabilities) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + nullableProtocolBooleanValueHash(x.linkSupport)
}
func (x *TypeDefinitionCapabilities) String() string { return dataString(x) }

// ImplementationCapabilities is a dormant generated client metadata record.
// Source SHA-256 17171c4a46eed679d8e3d2b2ab33bb3d48fccc6ea0cbe8c81ac627e4a290546f.
// Flattened field order follows toString; nominal value order follows the base.
type ImplementationCapabilities struct {
	linkSupport         *bool
	dynamicRegistration *bool
}

func NewImplementationCapabilities(dynamicRegistration *bool) *ImplementationCapabilities {
	return &ImplementationCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewImplementationCapabilitiesWithLinkSupport(dynamicRegistration *bool, linkSupport *bool) *ImplementationCapabilities {
	x := NewImplementationCapabilities(dynamicRegistration)
	x.linkSupport = linkSupport
	return x
}
func (x *ImplementationCapabilities) GetLinkSupport() *bool { return x.linkSupport }
func (x *ImplementationCapabilities) SetLinkSupport(value *bool) { x.linkSupport = value }
func (x *ImplementationCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *ImplementationCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *ImplementationCapabilities) Equals(other any) bool {
	y, ok := other.(*ImplementationCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.linkSupport, y.linkSupport))
}
func (x *ImplementationCapabilities) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + nullableProtocolBooleanValueHash(x.linkSupport)
}
func (x *ImplementationCapabilities) String() string { return dataString(x) }

// DeclarationCapabilities is a dormant generated client metadata record.
// Source SHA-256 9caa2dc71208637f22d2ed7896d59b2359763997876b8a87fb3621b042ab7d9c.
// Flattened field order follows toString; nominal value order follows the base.
type DeclarationCapabilities struct {
	linkSupport         *bool
	dynamicRegistration *bool
}

func NewDeclarationCapabilities(dynamicRegistration *bool) *DeclarationCapabilities {
	return &DeclarationCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewDeclarationCapabilitiesWithLinkSupport(dynamicRegistration *bool, linkSupport *bool) *DeclarationCapabilities {
	x := NewDeclarationCapabilities(dynamicRegistration)
	x.linkSupport = linkSupport
	return x
}
func (x *DeclarationCapabilities) GetLinkSupport() *bool { return x.linkSupport }
func (x *DeclarationCapabilities) SetLinkSupport(value *bool) { x.linkSupport = value }
func (x *DeclarationCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DeclarationCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DeclarationCapabilities) Equals(other any) bool {
	y, ok := other.(*DeclarationCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.linkSupport, y.linkSupport))
}
func (x *DeclarationCapabilities) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + nullableProtocolBooleanValueHash(x.linkSupport)
}
func (x *DeclarationCapabilities) String() string { return dataString(x) }

// CodeLensCapabilities is a dormant generated client metadata record.
// Source SHA-256 4724f7bb0325e0b1ca85f5baac909a148bfd2c7549298086a8af82e1fae0f5cc.
type CodeLensCapabilities struct {
	dynamicRegistration *bool
}

func NewCodeLensCapabilities(dynamicRegistration *bool) *CodeLensCapabilities {
	return &CodeLensCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *CodeLensCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *CodeLensCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *CodeLensCapabilities) Equals(other any) bool {
	y, ok := other.(*CodeLensCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration)
}
func (x *CodeLensCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *CodeLensCapabilities) String() string { return dataString(x) }

// ReferencesCapabilities is a dormant generated client metadata record.
// Source SHA-256 76d0c7229c07b71d37d12bfcac9433b0a580fcb3b0efe07289a75e82d3206563.
type ReferencesCapabilities struct {
	dynamicRegistration *bool
}

func NewReferencesCapabilities(dynamicRegistration *bool) *ReferencesCapabilities {
	return &ReferencesCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *ReferencesCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *ReferencesCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *ReferencesCapabilities) Equals(other any) bool {
	y, ok := other.(*ReferencesCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration)
}
func (x *ReferencesCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *ReferencesCapabilities) String() string { return dataString(x) }

// DocumentHighlightCapabilities is a dormant generated client metadata record.
// Source SHA-256 bb0bf55a71c24cc06497cc99d07d334876af9b5a41a35c64496e94fa6860ad2a.
type DocumentHighlightCapabilities struct {
	dynamicRegistration *bool
}

func NewDocumentHighlightCapabilities(dynamicRegistration *bool) *DocumentHighlightCapabilities {
	return &DocumentHighlightCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *DocumentHighlightCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DocumentHighlightCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DocumentHighlightCapabilities) Equals(other any) bool {
	y, ok := other.(*DocumentHighlightCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration)
}
func (x *DocumentHighlightCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *DocumentHighlightCapabilities) String() string { return dataString(x) }

// FormattingCapabilities is a dormant generated client metadata record.
// Source SHA-256 9cf6e3a77778035d8dc3602f4b2f461de83853a41bbd5c8cb5acd1c674b0ee16.
type FormattingCapabilities struct {
	dynamicRegistration *bool
}

func NewFormattingCapabilities(dynamicRegistration *bool) *FormattingCapabilities {
	return &FormattingCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *FormattingCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *FormattingCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *FormattingCapabilities) Equals(other any) bool {
	y, ok := other.(*FormattingCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration)
}
func (x *FormattingCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *FormattingCapabilities) String() string { return dataString(x) }


// DocumentLinkCapabilities is a dormant generated client descriptor.
// Source SHA-256 a2c3ab806181527bfb7cc85c88e75537f4cc01220acd57b870d4db44c442955c.
type DocumentLinkCapabilities struct {
	tooltipSupport      *bool
	dynamicRegistration *bool
}

func NewDocumentLinkCapabilities(dynamicRegistration *bool) *DocumentLinkCapabilities {
	return &DocumentLinkCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewDocumentLinkCapabilitiesWithTooltipSupport(dynamicRegistration *bool, tooltipSupport *bool) *DocumentLinkCapabilities {
	x := NewDocumentLinkCapabilities(dynamicRegistration)
	x.tooltipSupport = tooltipSupport
	return x
}
func (x *DocumentLinkCapabilities) GetTooltipSupport() *bool { return x.tooltipSupport }
func (x *DocumentLinkCapabilities) SetTooltipSupport(value *bool) { x.tooltipSupport = value }
func (x *DocumentLinkCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DocumentLinkCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DocumentLinkCapabilities) Equals(other any) bool {
	y, ok := other.(*DocumentLinkCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.tooltipSupport, y.tooltipSupport))
}
func (x *DocumentLinkCapabilities) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + nullableProtocolBooleanValueHash(x.tooltipSupport)
}
func (x *DocumentLinkCapabilities) String() string { return dataString(x) }

// HoverCapabilities is a dormant generated client descriptor.
// Source SHA-256 5ee48ccf374c9fe27f035ddfec070b6c3516f88ccba1621c59d97928738befdd.
// The constructor's original list precedes the boxed registration flag.
type HoverCapabilities struct {
	contentFormat       []string
	dynamicRegistration *bool
}

func NewHoverCapabilities(dynamicRegistration *bool) *HoverCapabilities {
	return &HoverCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewHoverCapabilitiesWithContentFormat(contentFormat []string, dynamicRegistration *bool) *HoverCapabilities {
	x := NewHoverCapabilities(dynamicRegistration)
	x.contentFormat = contentFormat
	return x
}
func (x *HoverCapabilities) GetContentFormat() []string { return x.contentFormat }
func (x *HoverCapabilities) SetContentFormat(value []string) { x.contentFormat = value }
func (x *HoverCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *HoverCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *HoverCapabilities) Equals(other any) bool {
	y, ok := other.(*HoverCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolStringList(x.contentFormat, y.contentFormat))
}
func (x *HoverCapabilities) HashCode() int32 {
	format, ok := protocolStringListValueHash(x.contentFormat)
	if !ok {
		return dataHash(x)
	}
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + format
}
func (x *HoverCapabilities) String() string { return dataString(x) }


// InlayHintResolveSupportCapabilities is a dormant generated client descriptor.
// Source SHA-256 2cbcf32d5a95f4982df9eadfc0a65952ce92662788a9e9354727236e6f637782.
type InlayHintResolveSupportCapabilities struct {
	properties []string
}

func NewInlayHintResolveSupportCapabilities(properties []string) *InlayHintResolveSupportCapabilities {
	x := &InlayHintResolveSupportCapabilities{}
	x.SetProperties(properties)
	return x
}
func NewEmptyInlayHintResolveSupportCapabilities() *InlayHintResolveSupportCapabilities {
	return NewInlayHintResolveSupportCapabilities(make([]string, 0))
}
func (x *InlayHintResolveSupportCapabilities) GetProperties() []string { return x.properties }
func (x *InlayHintResolveSupportCapabilities) SetProperties(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: properties")
	}
	x.properties = value
}
func (x *InlayHintResolveSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*InlayHintResolveSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolStringList(x.properties, y.properties)
}
func inlayHintResolveSupportValueHash(value *InlayHintResolveSupportCapabilities) (int32, bool) {
	if value == nil {
		return 0, true
	}
	properties, ok := protocolStringListValueHash(value.properties)
	return 31 + properties, ok
}
func (x *InlayHintResolveSupportCapabilities) HashCode() int32 {
	h, ok := inlayHintResolveSupportValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *InlayHintResolveSupportCapabilities) String() string { return dataString(x) }

// InlayHintCapabilities is a dormant generated client descriptor.
// Source SHA-256 10b24a379eafaff7868c2fc106b5839b3aff88980e8163df22410be4dfe7cac6.
// No existing raw client capability or inlay request handler is changed.
type InlayHintCapabilities struct {
	resolveSupport      *InlayHintResolveSupportCapabilities
	dynamicRegistration *bool
}

func NewInlayHintCapabilities(dynamicRegistration *bool) *InlayHintCapabilities {
	return &InlayHintCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *InlayHintCapabilities) GetResolveSupport() *InlayHintResolveSupportCapabilities { return x.resolveSupport }
func (x *InlayHintCapabilities) SetResolveSupport(value *InlayHintResolveSupportCapabilities) { x.resolveSupport = value }
func (x *InlayHintCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *InlayHintCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *InlayHintCapabilities) Equals(other any) bool {
	y, ok := other.(*InlayHintCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) {
		return false
	}
	if x.resolveSupport == nil {
		return y.resolveSupport == nil
	}
	return x.resolveSupport.Equals(y.resolveSupport)
}
func (x *InlayHintCapabilities) HashCode() int32 {
	resolve, ok := inlayHintResolveSupportValueHash(x.resolveSupport)
	if !ok {
		return dataHash(x)
	}
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + resolve
}
func (x *InlayHintCapabilities) String() string { return dataString(x) }

// InlayHintWorkspaceCapabilities is a dormant generated refresh descriptor.
// Source SHA-256 bcbee953ca8d818708f19bf78ffdce92f3dc809bbad6834ddac7544f72428a93.
// No refresh is performed or made available by this metadata record.
type InlayHintWorkspaceCapabilities struct {
	refreshSupport *bool
}

func NewInlayHintWorkspaceCapabilities(refreshSupport *bool) *InlayHintWorkspaceCapabilities {
	return &InlayHintWorkspaceCapabilities{refreshSupport: refreshSupport}
}
func (x *InlayHintWorkspaceCapabilities) GetRefreshSupport() *bool { return x.refreshSupport }
func (x *InlayHintWorkspaceCapabilities) SetRefreshSupport(value *bool) { x.refreshSupport = value }
func (x *InlayHintWorkspaceCapabilities) Equals(other any) bool {
	y, ok := other.(*InlayHintWorkspaceCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.refreshSupport, y.refreshSupport)
}
func (x *InlayHintWorkspaceCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.refreshSupport) }
func (x *InlayHintWorkspaceCapabilities) String() string { return dataString(x) }


// ParameterInformationCapabilities is a dormant generated metadata record.
// Source SHA-256 24daa9d35464349db5e3dc4f7bbc82e62d608a3ef5fca77363d477960b251677.
type ParameterInformationCapabilities struct {
	labelOffsetSupport *bool
}

func NewParameterInformationCapabilities(labelOffsetSupport *bool) *ParameterInformationCapabilities {
	return &ParameterInformationCapabilities{labelOffsetSupport: labelOffsetSupport}
}
func (x *ParameterInformationCapabilities) GetLabelOffsetSupport() *bool { return x.labelOffsetSupport }
func (x *ParameterInformationCapabilities) SetLabelOffsetSupport(value *bool) { x.labelOffsetSupport = value }
func (x *ParameterInformationCapabilities) Equals(other any) bool {
	y, ok := other.(*ParameterInformationCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.labelOffsetSupport, y.labelOffsetSupport)
}
func (x *ParameterInformationCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.labelOffsetSupport) }
func (x *ParameterInformationCapabilities) String() string { return dataString(x) }

// SignatureInformationCapabilities is a dormant generated metadata record.
// Source SHA-256 c9489b3cde715554321f4560a222cb162fcded5c085b56484b3b3bcb5776d620.
type SignatureInformationCapabilities struct {
	documentationFormat    []string
	parameterInformation   *ParameterInformationCapabilities
	activeParameterSupport *bool
}

func NewSignatureInformationCapabilities(documentationFormat []string) *SignatureInformationCapabilities {
	return &SignatureInformationCapabilities{documentationFormat: documentationFormat}
}
func (x *SignatureInformationCapabilities) GetDocumentationFormat() []string { return x.documentationFormat }
func (x *SignatureInformationCapabilities) SetDocumentationFormat(value []string) { x.documentationFormat = value }
func (x *SignatureInformationCapabilities) GetParameterInformation() *ParameterInformationCapabilities { return x.parameterInformation }
func (x *SignatureInformationCapabilities) SetParameterInformation(value *ParameterInformationCapabilities) { x.parameterInformation = value }
func (x *SignatureInformationCapabilities) GetActiveParameterSupport() *bool { return x.activeParameterSupport }
func (x *SignatureInformationCapabilities) SetActiveParameterSupport(value *bool) { x.activeParameterSupport = value }
func (x *SignatureInformationCapabilities) Equals(other any) bool {
	y, ok := other.(*SignatureInformationCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolStringList(x.documentationFormat, y.documentationFormat) {
		return false
	}
	if x.parameterInformation == nil {
		if y.parameterInformation != nil {
			return false
		}
	} else if !x.parameterInformation.Equals(y.parameterInformation) {
		return false
	}
	return equalProtocolOptionalBoolean(x.activeParameterSupport, y.activeParameterSupport)
}
func signatureInformationCapabilityValueHash(value *SignatureInformationCapabilities) (int32, bool) {
	if value == nil {
		return 0, true
	}
	format, ok := protocolStringListValueHash(value.documentationFormat)
	if !ok {
		return 0, false
	}
	var parameter int32
	if value.parameterInformation != nil {
		parameter = value.parameterInformation.HashCode()
	}
	return 31*(31*(31+format)+parameter) + nullableProtocolBooleanValueHash(value.activeParameterSupport), true
}
func (x *SignatureInformationCapabilities) HashCode() int32 {
	h, ok := signatureInformationCapabilityValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *SignatureInformationCapabilities) String() string { return dataString(x) }

// SignatureHelpCapabilities is a dormant generated client descriptor.
// Source SHA-256 8349595696832c5df0313e4c5dd7ef1f6f016e261106731fbad2e5647ce6daab.
// No existing client capability or editor request route is changed.
type SignatureHelpCapabilities struct {
	signatureInformation *SignatureInformationCapabilities
	contextSupport       *bool
	dynamicRegistration  *bool
}

func NewSignatureHelpCapabilities(dynamicRegistration *bool) *SignatureHelpCapabilities {
	return &SignatureHelpCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewSignatureHelpCapabilitiesWithSignatureInformation(signatureInformation *SignatureInformationCapabilities, dynamicRegistration *bool) *SignatureHelpCapabilities {
	x := NewSignatureHelpCapabilities(dynamicRegistration)
	x.signatureInformation = signatureInformation
	return x
}
func (x *SignatureHelpCapabilities) GetSignatureInformation() *SignatureInformationCapabilities { return x.signatureInformation }
func (x *SignatureHelpCapabilities) SetSignatureInformation(value *SignatureInformationCapabilities) { x.signatureInformation = value }
func (x *SignatureHelpCapabilities) GetContextSupport() *bool { return x.contextSupport }
func (x *SignatureHelpCapabilities) SetContextSupport(value *bool) { x.contextSupport = value }
func (x *SignatureHelpCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *SignatureHelpCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *SignatureHelpCapabilities) Equals(other any) bool {
	y, ok := other.(*SignatureHelpCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) {
		return false
	}
	if x.signatureInformation == nil {
		if y.signatureInformation != nil {
			return false
		}
	} else if !x.signatureInformation.Equals(y.signatureInformation) {
		return false
	}
	return equalProtocolOptionalBoolean(x.contextSupport, y.contextSupport)
}
func (x *SignatureHelpCapabilities) HashCode() int32 {
	information, ok := signatureInformationCapabilityValueHash(x.signatureInformation)
	if !ok {
		return dataHash(x)
	}
	result := 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + information
	return 31*result + nullableProtocolBooleanValueHash(x.contextSupport)
}
func (x *SignatureHelpCapabilities) String() string { return dataString(x) }

// CompletionListCapabilities is a dormant generated completion metadata record.
// Source SHA-256 8be39b04fbd9aa6d8452eb0bb4e2dfc525751f5f8cb3b3f35c904f8d29585ad7.
type CompletionListCapabilities struct {
	itemDefaults []string
}

func NewCompletionListCapabilities(itemDefaults []string) *CompletionListCapabilities {
	return &CompletionListCapabilities{itemDefaults: itemDefaults}
}
func (x *CompletionListCapabilities) GetItemDefaults() []string { return x.itemDefaults }
func (x *CompletionListCapabilities) SetItemDefaults(value []string) { x.itemDefaults = value }
func (x *CompletionListCapabilities) Equals(other any) bool {
	y, ok := other.(*CompletionListCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolStringList(x.itemDefaults, y.itemDefaults)
}
func (x *CompletionListCapabilities) HashCode() int32 {
	h, ok := protocolStringListValueHash(x.itemDefaults)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}
func (x *CompletionListCapabilities) String() string { return dataString(x) }

// CompletionItemResolveSupportCapabilities is a dormant generated completion metadata record.
// Source SHA-256 f14b6f1d9015e9eee8f31488dd3e30107313ac6c5cc66aa269dd87109439c00f.
type CompletionItemResolveSupportCapabilities struct {
	properties []string
}

func NewCompletionItemResolveSupportCapabilities(properties []string) *CompletionItemResolveSupportCapabilities {
	x := &CompletionItemResolveSupportCapabilities{}
	x.SetProperties(properties)
	return x
}
func NewEmptyCompletionItemResolveSupportCapabilities() *CompletionItemResolveSupportCapabilities {
	return NewCompletionItemResolveSupportCapabilities(make([]string, 0))
}
func (x *CompletionItemResolveSupportCapabilities) GetProperties() []string { return x.properties }
func (x *CompletionItemResolveSupportCapabilities) SetProperties(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: properties")
	}
	x.properties = value
}
func (x *CompletionItemResolveSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*CompletionItemResolveSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolStringList(x.properties, y.properties)
}
func (x *CompletionItemResolveSupportCapabilities) HashCode() int32 {
	h, ok := protocolStringListValueHash(x.properties)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}
func (x *CompletionItemResolveSupportCapabilities) String() string { return dataString(x) }

// CompletionItemKindCapabilities is a dormant generated completion metadata record.
// Source SHA-256 efcf39f529551304b83b62b0cf102ba2cdddadd867837e9286d92203c163bce2.
// Java enum identity hashes and nullable enum list entries are not qualified.
type CompletionItemKindCapabilities struct {
	valueSet []CompletionItemKind
}

func NewCompletionItemKindCapabilities(valueSet []CompletionItemKind) *CompletionItemKindCapabilities {
	return &CompletionItemKindCapabilities{valueSet: valueSet}
}
func (x *CompletionItemKindCapabilities) GetValueSet() []CompletionItemKind { return x.valueSet }
func (x *CompletionItemKindCapabilities) SetValueSet(value []CompletionItemKind) { x.valueSet = value }
func (x *CompletionItemKindCapabilities) String() string { return dataString(x) }

// CompletionItemTagSupportCapabilities is a dormant generated completion metadata record.
// Source SHA-256 25687ad9fa862a9209917f7f62cd74c74f9391c844a9278f911557afc55b5bf1.
// Java enum identity hashes and nullable enum list entries are not qualified.
type CompletionItemTagSupportCapabilities struct {
	valueSet []CompletionItemTag
}

func NewCompletionItemTagSupportCapabilities(valueSet []CompletionItemTag) *CompletionItemTagSupportCapabilities {
	x := &CompletionItemTagSupportCapabilities{}
	x.SetValueSet(valueSet)
	return x
}
func NewEmptyCompletionItemTagSupportCapabilities() *CompletionItemTagSupportCapabilities {
	return NewCompletionItemTagSupportCapabilities(make([]CompletionItemTag, 0))
}
func (x *CompletionItemTagSupportCapabilities) GetValueSet() []CompletionItemTag { return x.valueSet }
func (x *CompletionItemTagSupportCapabilities) SetValueSet(value []CompletionItemTag) {
	if value == nil {
		throw(nullPointer, "Property must not be null: valueSet")
	}
	x.valueSet = value
}
func (x *CompletionItemTagSupportCapabilities) String() string { return dataString(x) }

// CompletionItemInsertTextModeSupportCapabilities is a dormant generated completion metadata record.
// Source SHA-256 9a146c3c304e06da332dc750f0270045d2bacb16b20b803ba5df0d45e1115dca.
// Java enum identity hashes and nullable enum list entries are not qualified.
type CompletionItemInsertTextModeSupportCapabilities struct {
	valueSet []InsertTextMode
}

func NewCompletionItemInsertTextModeSupportCapabilities(valueSet []InsertTextMode) *CompletionItemInsertTextModeSupportCapabilities {
	x := &CompletionItemInsertTextModeSupportCapabilities{}
	x.SetValueSet(valueSet)
	return x
}
func NewEmptyCompletionItemInsertTextModeSupportCapabilities() *CompletionItemInsertTextModeSupportCapabilities {
	return NewCompletionItemInsertTextModeSupportCapabilities(make([]InsertTextMode, 0))
}
func (x *CompletionItemInsertTextModeSupportCapabilities) GetValueSet() []InsertTextMode { return x.valueSet }
func (x *CompletionItemInsertTextModeSupportCapabilities) SetValueSet(value []InsertTextMode) {
	if value == nil {
		throw(nullPointer, "Property must not be null: valueSet")
	}
	x.valueSet = value
}
func (x *CompletionItemInsertTextModeSupportCapabilities) String() string { return dataString(x) }

// CompletionItemCapabilities is a dormant generated client metadata descriptor.
// Source SHA-256 4cf4fc7b947e6bd37336f7670b0435dd8238a78294cafb7897053512f2e86e22.
// These fields and named constructors are not wired into raw client capabilities.
// Java enum identity hash, arbitrary codec and full value API are not qualified.
type CompletionItemCapabilities struct {
	snippetSupport          *bool
	commitCharactersSupport *bool
	documentationFormat     []string
	deprecatedSupport       *bool
	preselectSupport        *bool
	tagSupport              *CompletionItemTagSupportCapabilities
	insertReplaceSupport    *bool
	resolveSupport          *CompletionItemResolveSupportCapabilities
	insertTextModeSupport   *CompletionItemInsertTextModeSupportCapabilities
	labelDetailsSupport     *bool
}

func NewCompletionItemCapabilities(snippetSupport *bool) *CompletionItemCapabilities {
	return &CompletionItemCapabilities{snippetSupport: snippetSupport}
}
func (x *CompletionItemCapabilities) GetSnippetSupport() *bool { return x.snippetSupport }
func (x *CompletionItemCapabilities) SetSnippetSupport(value *bool) { x.snippetSupport = value }
func (x *CompletionItemCapabilities) GetCommitCharactersSupport() *bool { return x.commitCharactersSupport }
func (x *CompletionItemCapabilities) SetCommitCharactersSupport(value *bool) { x.commitCharactersSupport = value }
func (x *CompletionItemCapabilities) GetDocumentationFormat() []string { return x.documentationFormat }
func (x *CompletionItemCapabilities) SetDocumentationFormat(value []string) { x.documentationFormat = value }
func (x *CompletionItemCapabilities) GetDeprecatedSupport() *bool { return x.deprecatedSupport }
func (x *CompletionItemCapabilities) SetDeprecatedSupport(value *bool) { x.deprecatedSupport = value }
func (x *CompletionItemCapabilities) GetPreselectSupport() *bool { return x.preselectSupport }
func (x *CompletionItemCapabilities) SetPreselectSupport(value *bool) { x.preselectSupport = value }
func (x *CompletionItemCapabilities) GetTagSupport() *CompletionItemTagSupportCapabilities { return x.tagSupport }
func (x *CompletionItemCapabilities) SetTagSupport(value *CompletionItemTagSupportCapabilities) { x.tagSupport = value }
func (x *CompletionItemCapabilities) GetInsertReplaceSupport() *bool { return x.insertReplaceSupport }
func (x *CompletionItemCapabilities) SetInsertReplaceSupport(value *bool) { x.insertReplaceSupport = value }
func (x *CompletionItemCapabilities) GetResolveSupport() *CompletionItemResolveSupportCapabilities { return x.resolveSupport }
func (x *CompletionItemCapabilities) SetResolveSupport(value *CompletionItemResolveSupportCapabilities) { x.resolveSupport = value }
func (x *CompletionItemCapabilities) GetInsertTextModeSupport() *CompletionItemInsertTextModeSupportCapabilities { return x.insertTextModeSupport }
func (x *CompletionItemCapabilities) SetInsertTextModeSupport(value *CompletionItemInsertTextModeSupportCapabilities) { x.insertTextModeSupport = value }
func (x *CompletionItemCapabilities) GetLabelDetailsSupport() *bool { return x.labelDetailsSupport }
func (x *CompletionItemCapabilities) SetLabelDetailsSupport(value *bool) { x.labelDetailsSupport = value }
func (x *CompletionItemCapabilities) String() string { return dataString(x) }

// CompletionCapabilities is a dormant generated client metadata descriptor.
// Source SHA-256 31267bb99e849cfc0a50a4fe000816929dde6ffb10e9b95b50e417be8d23dcb3.
// These fields and named constructors are not wired into raw client capabilities.
// Java enum identity hash, arbitrary codec and full value API are not qualified.
type CompletionCapabilities struct {
	completionItem      *CompletionItemCapabilities
	completionItemKind  *CompletionItemKindCapabilities
	contextSupport      *bool
	insertTextMode      InsertTextMode
	completionList      *CompletionListCapabilities
	dynamicRegistration *bool
}

func NewCompletionCapabilitiesWithItem(completionItem *CompletionItemCapabilities) *CompletionCapabilities {
	return &CompletionCapabilities{completionItem: completionItem}
}
func NewCompletionCapabilitiesWithItemKind(completionItemKind *CompletionItemKindCapabilities) *CompletionCapabilities {
	return &CompletionCapabilities{completionItemKind: completionItemKind}
}
func NewCompletionCapabilitiesWithContextSupport(contextSupport *bool) *CompletionCapabilities {
	return &CompletionCapabilities{contextSupport: contextSupport}
}
func (x *CompletionCapabilities) GetCompletionItem() *CompletionItemCapabilities { return x.completionItem }
func (x *CompletionCapabilities) SetCompletionItem(value *CompletionItemCapabilities) { x.completionItem = value }
func (x *CompletionCapabilities) GetCompletionItemKind() *CompletionItemKindCapabilities { return x.completionItemKind }
func (x *CompletionCapabilities) SetCompletionItemKind(value *CompletionItemKindCapabilities) { x.completionItemKind = value }
func (x *CompletionCapabilities) GetContextSupport() *bool { return x.contextSupport }
func (x *CompletionCapabilities) SetContextSupport(value *bool) { x.contextSupport = value }
func (x *CompletionCapabilities) GetInsertTextMode() InsertTextMode { return x.insertTextMode }
func (x *CompletionCapabilities) SetInsertTextMode(value InsertTextMode) { x.insertTextMode = value }
func (x *CompletionCapabilities) GetCompletionList() *CompletionListCapabilities { return x.completionList }
func (x *CompletionCapabilities) SetCompletionList(value *CompletionListCapabilities) { x.completionList = value }
func (x *CompletionCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *CompletionCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *CompletionCapabilities) String() string { return dataString(x) }


// FoldingRangeKindSupportCapabilities is a dormant generated client descriptor.
// Source SHA-256 ef27fcf802740bc6e4ea471dd55680ae0e1c115748ec979825533cf897522c36.
type FoldingRangeKindSupportCapabilities struct {
	valueSet []string
}

func NewFoldingRangeKindSupportCapabilities(valueSet []string) *FoldingRangeKindSupportCapabilities {
	return &FoldingRangeKindSupportCapabilities{valueSet: valueSet}
}
func (x *FoldingRangeKindSupportCapabilities) GetValueSet() []string { return x.valueSet }
func (x *FoldingRangeKindSupportCapabilities) SetValueSet(value []string) { x.valueSet = value }
func (x *FoldingRangeKindSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*FoldingRangeKindSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolStringList(x.valueSet, y.valueSet)
}
func foldingRangeKindSupportValueHash(value *FoldingRangeKindSupportCapabilities) (int32, bool) {
	if value == nil {
		return 0, true
	}
	h, ok := protocolStringListValueHash(value.valueSet)
	return 31 + h, ok
}
func (x *FoldingRangeKindSupportCapabilities) HashCode() int32 {
	h, ok := foldingRangeKindSupportValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *FoldingRangeKindSupportCapabilities) String() string { return dataString(x) }

// FoldingRangeSupportCapabilities is a dormant generated client descriptor.
// Source SHA-256 886fbea581566555232ef8bf60b77d1612f4ee3247c2bc15845529498d350341.
type FoldingRangeSupportCapabilities struct {
	collapsedText *bool
}

func NewFoldingRangeSupportCapabilities(collapsedText *bool) *FoldingRangeSupportCapabilities {
	return &FoldingRangeSupportCapabilities{collapsedText: collapsedText}
}
func (x *FoldingRangeSupportCapabilities) GetCollapsedText() *bool { return x.collapsedText }
func (x *FoldingRangeSupportCapabilities) SetCollapsedText(value *bool) { x.collapsedText = value }
func (x *FoldingRangeSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*FoldingRangeSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.collapsedText, y.collapsedText)
}
func (x *FoldingRangeSupportCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.collapsedText) }
func (x *FoldingRangeSupportCapabilities) String() string { return dataString(x) }

// FoldingRangeCapabilities is a dormant generated metadata record.
// Source SHA-256 93cf290d6d5cdf963d6bd24d1937d8c9dea7fd1fa02c10d75a21ee08d0c4ffb0.
// The source has only a no-argument constructor; the zero record preserves
// its nullable fields. No folded document or capability wiring is added.
type FoldingRangeCapabilities struct {
	rangeLimit          *int
	lineFoldingOnly     *bool
	foldingRangeKind    *FoldingRangeKindSupportCapabilities
	foldingRange        *FoldingRangeSupportCapabilities
	dynamicRegistration *bool
}

func (x *FoldingRangeCapabilities) GetRangeLimit() *int { return x.rangeLimit }
func (x *FoldingRangeCapabilities) SetRangeLimit(value *int) { x.rangeLimit = value }
func (x *FoldingRangeCapabilities) GetLineFoldingOnly() *bool { return x.lineFoldingOnly }
func (x *FoldingRangeCapabilities) SetLineFoldingOnly(value *bool) { x.lineFoldingOnly = value }
func (x *FoldingRangeCapabilities) GetFoldingRangeKind() *FoldingRangeKindSupportCapabilities { return x.foldingRangeKind }
func (x *FoldingRangeCapabilities) SetFoldingRangeKind(value *FoldingRangeKindSupportCapabilities) { x.foldingRangeKind = value }
func (x *FoldingRangeCapabilities) GetFoldingRange() *FoldingRangeSupportCapabilities { return x.foldingRange }
func (x *FoldingRangeCapabilities) SetFoldingRange(value *FoldingRangeSupportCapabilities) { x.foldingRange = value }
func (x *FoldingRangeCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *FoldingRangeCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *FoldingRangeCapabilities) Equals(other any) bool {
	y, ok := other.(*FoldingRangeCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) {
		return false
	}
	if x.rangeLimit == nil || y.rangeLimit == nil {
		if x.rangeLimit != nil || y.rangeLimit != nil {
			return false
		}
	} else if *x.rangeLimit != *y.rangeLimit {
		return false
	}
	if !equalProtocolOptionalBoolean(x.lineFoldingOnly, y.lineFoldingOnly) {
		return false
	}
	if x.foldingRangeKind == nil {
		if y.foldingRangeKind != nil {
			return false
		}
	} else if !x.foldingRangeKind.Equals(y.foldingRangeKind) {
		return false
	}
	if x.foldingRange == nil {
		return y.foldingRange == nil
	}
	return x.foldingRange.Equals(y.foldingRange)
}
func (x *FoldingRangeCapabilities) HashCode() int32 {
	limit, limitOK := nullableProtocolIntValueHash(x.rangeLimit)
	kind, kindOK := foldingRangeKindSupportValueHash(x.foldingRangeKind)
	if !limitOK || !kindOK {
		return dataHash(x)
	}
	var folding int32
	if x.foldingRange != nil {
		folding = x.foldingRange.HashCode()
	}
	result := 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + limit
	result = 31*result + nullableProtocolBooleanValueHash(x.lineFoldingOnly)
	result = 31*result + kind
	return 31*result + folding
}
func (x *FoldingRangeCapabilities) String() string { return dataString(x) }

// SemanticTokensClientCapabilitiesRequestsFull is a dormant generated metadata descriptor.
// Source SHA-256 765707ad9e3780d4a86d1e96171fc768dd6838980bf4e86de25acf5ee545afd0.
type SemanticTokensClientCapabilitiesRequestsFull struct {
	delta *bool
}

func NewSemanticTokensClientCapabilitiesRequestsFull(delta *bool) *SemanticTokensClientCapabilitiesRequestsFull { return &SemanticTokensClientCapabilitiesRequestsFull{delta: delta} }
func (x *SemanticTokensClientCapabilitiesRequestsFull) GetDelta() *bool { return x.delta }
func (x *SemanticTokensClientCapabilitiesRequestsFull) SetDelta(value *bool) { x.delta = value }
func (x *SemanticTokensClientCapabilitiesRequestsFull) Equals(other any) bool {
	y, ok := other.(*SemanticTokensClientCapabilitiesRequestsFull)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.delta, y.delta)
}
func (x *SemanticTokensClientCapabilitiesRequestsFull) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.delta) }
func (x *SemanticTokensClientCapabilitiesRequestsFull) String() string { return dataString(x) }

// SemanticTokensWorkspaceCapabilities is a dormant generated metadata descriptor.
// Source SHA-256 32f108667b0f958681ee1314438b1beb39f51a4675c29b9a6deaec696a09ea84.
type SemanticTokensWorkspaceCapabilities struct {
	refreshSupport *bool
}

func NewSemanticTokensWorkspaceCapabilities(refreshSupport *bool) *SemanticTokensWorkspaceCapabilities { return &SemanticTokensWorkspaceCapabilities{refreshSupport: refreshSupport} }
func (x *SemanticTokensWorkspaceCapabilities) GetRefreshSupport() *bool { return x.refreshSupport }
func (x *SemanticTokensWorkspaceCapabilities) SetRefreshSupport(value *bool) { x.refreshSupport = value }
func (x *SemanticTokensWorkspaceCapabilities) Equals(other any) bool {
	y, ok := other.(*SemanticTokensWorkspaceCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolOptionalBoolean(x.refreshSupport, y.refreshSupport)
}
func (x *SemanticTokensWorkspaceCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.refreshSupport) }
func (x *SemanticTokensWorkspaceCapabilities) String() string { return dataString(x) }


// SemanticTokensClientCapabilitiesRequests is dormant generated metadata.
// Source SHA-256 ab7b052fb60074b91e64b28eceb22ac2d57eb912bdb1593fd3d246d0552f2ff8.
// Range Object is retained as opaque direct metadata only. No arbitrary
// object overload, alternate codec, or full value API is qualified here.
type SemanticTokensClientCapabilitiesRequests struct {
	range_ *Either[bool, any]
	full   *Either[bool, *SemanticTokensClientCapabilitiesRequestsFull]
}

func NewSemanticTokensClientCapabilitiesRequestsBoolean(full *bool) *SemanticTokensClientCapabilitiesRequests {
	x := &SemanticTokensClientCapabilitiesRequests{}
	x.SetFullBoolean(full)
	return x
}
func NewSemanticTokensClientCapabilitiesRequestsObject(full *SemanticTokensClientCapabilitiesRequestsFull) *SemanticTokensClientCapabilitiesRequests {
	x := &SemanticTokensClientCapabilitiesRequests{}
	x.SetFullObject(full)
	return x
}
func NewSemanticTokensClientCapabilitiesRequestsBooleanRange(full *bool, range_ *bool) *SemanticTokensClientCapabilitiesRequests {
	x := NewSemanticTokensClientCapabilitiesRequestsBoolean(full)
	x.SetRangeBoolean(range_)
	return x
}
func NewSemanticTokensClientCapabilitiesRequestsObjectRange(full *SemanticTokensClientCapabilitiesRequestsFull, range_ *bool) *SemanticTokensClientCapabilitiesRequests {
	x := NewSemanticTokensClientCapabilitiesRequestsObject(full)
	x.SetRangeBoolean(range_)
	return x
}
func (x *SemanticTokensClientCapabilitiesRequests) GetRange() *Either[bool, any] { return x.range_ }
func (x *SemanticTokensClientCapabilitiesRequests) SetRange(value *Either[bool, any]) { x.range_ = value }
func (x *SemanticTokensClientCapabilitiesRequests) SetRangeBoolean(value *bool) {
	if value == nil {
		x.range_ = nil
		return
	}
	x.range_ = EitherForLeft[bool, any](*value)
}
func (x *SemanticTokensClientCapabilitiesRequests) GetFull() *Either[bool, *SemanticTokensClientCapabilitiesRequestsFull] { return x.full }
func (x *SemanticTokensClientCapabilitiesRequests) SetFull(value *Either[bool, *SemanticTokensClientCapabilitiesRequestsFull]) { x.full = value }
func (x *SemanticTokensClientCapabilitiesRequests) SetFullBoolean(value *bool) {
	if value == nil {
		x.full = nil
		return
	}
	x.full = EitherForLeft[bool, *SemanticTokensClientCapabilitiesRequestsFull](*value)
}
func (x *SemanticTokensClientCapabilitiesRequests) SetFullObject(value *SemanticTokensClientCapabilitiesRequestsFull) {
	if value == nil {
		x.full = nil
		return
	}
	x.full = EitherForRight[bool, *SemanticTokensClientCapabilitiesRequestsFull](value)
}
func (x *SemanticTokensClientCapabilitiesRequests) String() string { return dataString(x) }

// SemanticTokensCapabilities is a dormant generated client descriptor.
// Source SHA-256 5343f5c1e87920ceab4c9fbd139fc47d725ee4e8a1ed094a3d2620980ed072c7.
// The existing raw capability and semantic token routes are not changed.
type SemanticTokensCapabilities struct {
	requests                *SemanticTokensClientCapabilitiesRequests
	tokenTypes              []string
	tokenModifiers          []string
	formats                 []string
	overlappingTokenSupport *bool
	multilineTokenSupport   *bool
	serverCancelSupport     *bool
	augmentsSyntaxTokens    *bool
	dynamicRegistration     *bool
}

func NewSemanticTokensCapabilities(dynamicRegistration *bool) *SemanticTokensCapabilities {
	return &SemanticTokensCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewSemanticTokensCapabilitiesRequired(requests *SemanticTokensClientCapabilitiesRequests, tokenTypes []string, tokenModifiers []string, formats []string) *SemanticTokensCapabilities {
	x := &SemanticTokensCapabilities{}
	x.SetRequests(requests)
	x.SetTokenTypes(tokenTypes)
	x.SetTokenModifiers(tokenModifiers)
	x.SetFormats(formats)
	return x
}
func NewSemanticTokensCapabilitiesWithRegistration(dynamicRegistration *bool, requests *SemanticTokensClientCapabilitiesRequests, tokenTypes []string, tokenModifiers []string, formats []string) *SemanticTokensCapabilities {
	x := NewSemanticTokensCapabilities(dynamicRegistration)
	x.SetRequests(requests)
	x.SetTokenTypes(tokenTypes)
	x.SetTokenModifiers(tokenModifiers)
	x.SetFormats(formats)
	return x
}
func (x *SemanticTokensCapabilities) GetRequests() *SemanticTokensClientCapabilitiesRequests { return x.requests }
func (x *SemanticTokensCapabilities) SetRequests(value *SemanticTokensClientCapabilitiesRequests) { x.requests = required(value, "requests") }
func (x *SemanticTokensCapabilities) GetTokenTypes() []string { return x.tokenTypes }
func (x *SemanticTokensCapabilities) SetTokenTypes(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: tokenTypes")
	}
	x.tokenTypes = value
}
func (x *SemanticTokensCapabilities) GetTokenModifiers() []string { return x.tokenModifiers }
func (x *SemanticTokensCapabilities) SetTokenModifiers(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: tokenModifiers")
	}
	x.tokenModifiers = value
}
func (x *SemanticTokensCapabilities) GetFormats() []string { return x.formats }
func (x *SemanticTokensCapabilities) SetFormats(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: formats")
	}
	x.formats = value
}
func (x *SemanticTokensCapabilities) GetOverlappingTokenSupport() *bool { return x.overlappingTokenSupport }
func (x *SemanticTokensCapabilities) SetOverlappingTokenSupport(value *bool) { x.overlappingTokenSupport = value }
func (x *SemanticTokensCapabilities) GetMultilineTokenSupport() *bool { return x.multilineTokenSupport }
func (x *SemanticTokensCapabilities) SetMultilineTokenSupport(value *bool) { x.multilineTokenSupport = value }
func (x *SemanticTokensCapabilities) GetServerCancelSupport() *bool { return x.serverCancelSupport }
func (x *SemanticTokensCapabilities) SetServerCancelSupport(value *bool) { x.serverCancelSupport = value }
func (x *SemanticTokensCapabilities) GetAugmentsSyntaxTokens() *bool { return x.augmentsSyntaxTokens }
func (x *SemanticTokensCapabilities) SetAugmentsSyntaxTokens(value *bool) { x.augmentsSyntaxTokens = value }
func (x *SemanticTokensCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *SemanticTokensCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *SemanticTokensCapabilities) String() string { return dataString(x) }


// SymbolKindCapabilities is a dormant generated list metadata descriptor.
// Source SHA-256 cd871c0297ab7f3ffd5868b035681cb3eb2e3b3ef0eeaa88c70a7b1c2ebd001a.
// Java enum identity hash and nullable enum list entries are not qualified.
type SymbolKindCapabilities struct {
	valueSet []SymbolKind
}

func NewSymbolKindCapabilities(valueSet []SymbolKind) *SymbolKindCapabilities {
	return &SymbolKindCapabilities{valueSet: valueSet}
}
func (x *SymbolKindCapabilities) GetValueSet() []SymbolKind { return x.valueSet }
func (x *SymbolKindCapabilities) SetValueSet(value []SymbolKind) { x.valueSet = value }
func (x *SymbolKindCapabilities) String() string { return dataString(x) }

// SymbolTagSupportCapabilities is a dormant generated list metadata descriptor.
// Source SHA-256 3173caf5626bb125e579da55fab2e00b41f16888e9a8e8a5b7f5ba8f60bf3f77.
type SymbolTagSupportCapabilities struct {
	valueSet []SymbolTag
}

func NewSymbolTagSupportCapabilities(valueSet []SymbolTag) *SymbolTagSupportCapabilities {
	x := &SymbolTagSupportCapabilities{}
	x.SetValueSet(valueSet)
	return x
}
func NewEmptySymbolTagSupportCapabilities() *SymbolTagSupportCapabilities {
	return NewSymbolTagSupportCapabilities(make([]SymbolTag, 0))
}
func (x *SymbolTagSupportCapabilities) GetValueSet() []SymbolTag { return x.valueSet }
func (x *SymbolTagSupportCapabilities) SetValueSet(value []SymbolTag) {
	if value == nil {
		throw(nullPointer, "Property must not be null: valueSet")
	}
	x.valueSet = value
}
func (x *SymbolTagSupportCapabilities) String() string { return dataString(x) }

// DocumentSymbolCapabilities is a dormant generated client descriptor.
// Source SHA-256 8252dd60c5aa1a40a64eb99708350fdda3493dffaeeaaad6ad35edf68e31e7a9.
// No raw capability or symbol route is changed; full value/codec API unqualified.
type DocumentSymbolCapabilities struct {
	symbolKind                        *SymbolKindCapabilities
	hierarchicalDocumentSymbolSupport *bool
	tagSupport                        *SymbolTagSupportCapabilities
	labelSupport                      *bool
	dynamicRegistration               *bool
}

func NewDocumentSymbolCapabilities(dynamicRegistration *bool) *DocumentSymbolCapabilities {
	return &DocumentSymbolCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewDocumentSymbolCapabilitiesWithSymbolKind(symbolKind *SymbolKindCapabilities) *DocumentSymbolCapabilities {
	return &DocumentSymbolCapabilities{symbolKind: symbolKind}
}
func NewDocumentSymbolCapabilitiesWithKindRegistration(symbolKind *SymbolKindCapabilities, dynamicRegistration *bool) *DocumentSymbolCapabilities {
	x := NewDocumentSymbolCapabilities(dynamicRegistration)
	x.symbolKind = symbolKind
	return x
}
func NewDocumentSymbolCapabilitiesWithHierarchy(symbolKind *SymbolKindCapabilities, dynamicRegistration *bool, hierarchicalDocumentSymbolSupport *bool) *DocumentSymbolCapabilities {
	x := NewDocumentSymbolCapabilitiesWithKindRegistration(symbolKind, dynamicRegistration)
	x.hierarchicalDocumentSymbolSupport = hierarchicalDocumentSymbolSupport
	return x
}
func (x *DocumentSymbolCapabilities) GetSymbolKind() *SymbolKindCapabilities { return x.symbolKind }
func (x *DocumentSymbolCapabilities) SetSymbolKind(value *SymbolKindCapabilities) { x.symbolKind = value }
func (x *DocumentSymbolCapabilities) GetHierarchicalDocumentSymbolSupport() *bool { return x.hierarchicalDocumentSymbolSupport }
func (x *DocumentSymbolCapabilities) SetHierarchicalDocumentSymbolSupport(value *bool) { x.hierarchicalDocumentSymbolSupport = value }
func (x *DocumentSymbolCapabilities) GetTagSupport() *SymbolTagSupportCapabilities { return x.tagSupport }
func (x *DocumentSymbolCapabilities) SetTagSupport(value *SymbolTagSupportCapabilities) { x.tagSupport = value }
func (x *DocumentSymbolCapabilities) GetLabelSupport() *bool { return x.labelSupport }
func (x *DocumentSymbolCapabilities) SetLabelSupport(value *bool) { x.labelSupport = value }
func (x *DocumentSymbolCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DocumentSymbolCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DocumentSymbolCapabilities) String() string { return dataString(x) }


// RenameCapabilities is a dormant generated client metadata record.
// Source SHA-256 14b6e82c823952407d40178b4faaadc1693289c057ef9d7d75b7f75f637e33bf.
// No existing client capability or rename operation is wired by this type.
// The nullable enum uses its existing one-based zero-as-null representation;
// Java enum identity hash and full codec/value API remain unqualified.
type RenameCapabilities struct {
	prepareSupport                *bool
	prepareSupportDefaultBehavior PrepareSupportDefaultBehavior
	honorsChangeAnnotations       *bool
	dynamicRegistration           *bool
}

func NewRenameCapabilities(dynamicRegistration *bool) *RenameCapabilities {
	return &RenameCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewRenameCapabilitiesWithPrepareSupport(prepareSupport *bool, dynamicRegistration *bool) *RenameCapabilities {
	x := NewRenameCapabilities(dynamicRegistration)
	x.prepareSupport = prepareSupport
	return x
}
func (x *RenameCapabilities) GetPrepareSupport() *bool { return x.prepareSupport }
func (x *RenameCapabilities) SetPrepareSupport(value *bool) { x.prepareSupport = value }
func (x *RenameCapabilities) GetPrepareSupportDefaultBehavior() PrepareSupportDefaultBehavior { return x.prepareSupportDefaultBehavior }
func (x *RenameCapabilities) SetPrepareSupportDefaultBehavior(value PrepareSupportDefaultBehavior) { x.prepareSupportDefaultBehavior = value }
func (x *RenameCapabilities) GetHonorsChangeAnnotations() *bool { return x.honorsChangeAnnotations }
func (x *RenameCapabilities) SetHonorsChangeAnnotations(value *bool) { x.honorsChangeAnnotations = value }
func (x *RenameCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *RenameCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *RenameCapabilities) String() string { return dataString(x) }

// CodeActionKindCapabilities is a dormant generated string list metadata descriptor.
// Source SHA-256 647e4b61b7759b7ab7a1b31538648e3b38fede124c75153b1674e52fa29fd56d.
type CodeActionKindCapabilities struct {
	valueSet []string
}

func NewCodeActionKindCapabilities(valueSet []string) *CodeActionKindCapabilities {
	x := &CodeActionKindCapabilities{}
	x.SetValueSet(valueSet)
	return x
}
func NewEmptyCodeActionKindCapabilities() *CodeActionKindCapabilities {
	return NewCodeActionKindCapabilities(make([]string, 0))
}
func (x *CodeActionKindCapabilities) GetValueSet() []string { return x.valueSet }
func (x *CodeActionKindCapabilities) SetValueSet(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: valueSet")
	}
	x.valueSet = value
}
func (x *CodeActionKindCapabilities) Equals(other any) bool {
	y, ok := other.(*CodeActionKindCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolStringList(x.valueSet, y.valueSet)
}
func codeActionKindValueHash(value *CodeActionKindCapabilities) (int32, bool) {
	if value == nil {
		return 0, true
	}
	list, ok := protocolStringListValueHash(value.valueSet)
	return 31 + list, ok
}
func (x *CodeActionKindCapabilities) HashCode() int32 {
	h, ok := codeActionKindValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *CodeActionKindCapabilities) String() string { return dataString(x) }

// CodeActionResolveSupportCapabilities is a dormant generated string list metadata descriptor.
// Source SHA-256 82c5aa9c114aed2ab03c6204c132294ac713826ad641629d077c96c99e3d3696.
type CodeActionResolveSupportCapabilities struct {
	properties []string
}

func NewCodeActionResolveSupportCapabilities(properties []string) *CodeActionResolveSupportCapabilities {
	x := &CodeActionResolveSupportCapabilities{}
	x.SetProperties(properties)
	return x
}
func NewEmptyCodeActionResolveSupportCapabilities() *CodeActionResolveSupportCapabilities {
	return NewCodeActionResolveSupportCapabilities(make([]string, 0))
}
func (x *CodeActionResolveSupportCapabilities) GetProperties() []string { return x.properties }
func (x *CodeActionResolveSupportCapabilities) SetProperties(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: properties")
	}
	x.properties = value
}
func (x *CodeActionResolveSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*CodeActionResolveSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || equalProtocolStringList(x.properties, y.properties)
}
func codeActionResolveValueHash(value *CodeActionResolveSupportCapabilities) (int32, bool) {
	if value == nil {
		return 0, true
	}
	list, ok := protocolStringListValueHash(value.properties)
	return 31 + list, ok
}
func (x *CodeActionResolveSupportCapabilities) HashCode() int32 {
	h, ok := codeActionResolveValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *CodeActionResolveSupportCapabilities) String() string { return dataString(x) }


// CodeActionLiteralSupportCapabilities is a dormant generated descriptor.
// Source SHA-256 5eb8bdff1344ba9d95510ac34636f1021e52c001bb7a995bf259d3afabc1ac11.
type CodeActionLiteralSupportCapabilities struct {
	codeActionKind *CodeActionKindCapabilities
}

func NewCodeActionLiteralSupportCapabilities(codeActionKind *CodeActionKindCapabilities) *CodeActionLiteralSupportCapabilities {
	return &CodeActionLiteralSupportCapabilities{codeActionKind: codeActionKind}
}
func (x *CodeActionLiteralSupportCapabilities) GetCodeActionKind() *CodeActionKindCapabilities { return x.codeActionKind }
func (x *CodeActionLiteralSupportCapabilities) SetCodeActionKind(value *CodeActionKindCapabilities) { x.codeActionKind = value }
func (x *CodeActionLiteralSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*CodeActionLiteralSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.codeActionKind == nil {
		return y.codeActionKind == nil
	}
	return x.codeActionKind.Equals(y.codeActionKind)
}
func codeActionLiteralValueHash(value *CodeActionLiteralSupportCapabilities) (int32, bool) {
	if value == nil {
		return 0, true
	}
	kind, ok := codeActionKindValueHash(value.codeActionKind)
	return 31 + kind, ok
}
func (x *CodeActionLiteralSupportCapabilities) HashCode() int32 {
	h, ok := codeActionLiteralValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *CodeActionLiteralSupportCapabilities) String() string { return dataString(x) }

// CodeActionCapabilities is a dormant generated client metadata descriptor.
// Source SHA-256 c41db2bc8b8aec1584d8a8ff934de0021600eb9ca0b243122bcc8d57e3c20ad3.
// No actual action, raw client capability wiring, or codec is enabled here.
type CodeActionCapabilities struct {
	codeActionLiteralSupport *CodeActionLiteralSupportCapabilities
	isPreferredSupport       *bool
	disabledSupport          *bool
	dataSupport              *bool
	resolveSupport           *CodeActionResolveSupportCapabilities
	honorsChangeAnnotations  *bool
	dynamicRegistration      *bool
}

func NewCodeActionCapabilities(dynamicRegistration *bool) *CodeActionCapabilities {
	return &CodeActionCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewCodeActionCapabilitiesWithLiteralSupport(codeActionLiteralSupport *CodeActionLiteralSupportCapabilities, dynamicRegistration *bool) *CodeActionCapabilities {
	x := NewCodeActionCapabilities(dynamicRegistration)
	x.codeActionLiteralSupport = codeActionLiteralSupport
	return x
}
func NewCodeActionCapabilitiesWithPreferredSupport(codeActionLiteralSupport *CodeActionLiteralSupportCapabilities, dynamicRegistration *bool, isPreferredSupport *bool) *CodeActionCapabilities {
	x := NewCodeActionCapabilitiesWithLiteralSupport(codeActionLiteralSupport, dynamicRegistration)
	x.isPreferredSupport = isPreferredSupport
	return x
}
func (x *CodeActionCapabilities) GetCodeActionLiteralSupport() *CodeActionLiteralSupportCapabilities { return x.codeActionLiteralSupport }
func (x *CodeActionCapabilities) SetCodeActionLiteralSupport(value *CodeActionLiteralSupportCapabilities) { x.codeActionLiteralSupport = value }
func (x *CodeActionCapabilities) GetIsPreferredSupport() *bool { return x.isPreferredSupport }
func (x *CodeActionCapabilities) SetIsPreferredSupport(value *bool) { x.isPreferredSupport = value }
func (x *CodeActionCapabilities) GetDisabledSupport() *bool { return x.disabledSupport }
func (x *CodeActionCapabilities) SetDisabledSupport(value *bool) { x.disabledSupport = value }
func (x *CodeActionCapabilities) GetDataSupport() *bool { return x.dataSupport }
func (x *CodeActionCapabilities) SetDataSupport(value *bool) { x.dataSupport = value }
func (x *CodeActionCapabilities) GetResolveSupport() *CodeActionResolveSupportCapabilities { return x.resolveSupport }
func (x *CodeActionCapabilities) SetResolveSupport(value *CodeActionResolveSupportCapabilities) { x.resolveSupport = value }
func (x *CodeActionCapabilities) GetHonorsChangeAnnotations() *bool { return x.honorsChangeAnnotations }
func (x *CodeActionCapabilities) SetHonorsChangeAnnotations(value *bool) { x.honorsChangeAnnotations = value }
func (x *CodeActionCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *CodeActionCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
// Value methods are scoped to represented Boolean, nested record and valid
// string-list metadata (no Java null list elements or arbitrary codec values).
func (x *CodeActionCapabilities) Equals(other any) bool {
	y, ok := other.(*CodeActionCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) {
		return false
	}
	if x.codeActionLiteralSupport == nil {
		if y.codeActionLiteralSupport != nil {
			return false
		}
	} else if !x.codeActionLiteralSupport.Equals(y.codeActionLiteralSupport) {
		return false
	}
	if !equalProtocolOptionalBoolean(x.isPreferredSupport, y.isPreferredSupport) ||
		!equalProtocolOptionalBoolean(x.disabledSupport, y.disabledSupport) ||
		!equalProtocolOptionalBoolean(x.dataSupport, y.dataSupport) {
		return false
	}
	if x.resolveSupport == nil {
		if y.resolveSupport != nil {
			return false
		}
	} else if !x.resolveSupport.Equals(y.resolveSupport) {
		return false
	}
	return equalProtocolOptionalBoolean(x.honorsChangeAnnotations, y.honorsChangeAnnotations)
}
func (x *CodeActionCapabilities) HashCode() int32 {
	literal, ok := codeActionLiteralValueHash(x.codeActionLiteralSupport)
	if !ok {
		return dataHash(x)
	}
	resolve, ok := codeActionResolveValueHash(x.resolveSupport)
	if !ok {
		return dataHash(x)
	}
	result := 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration)
	result = 31*result + literal
	result = 31*result + nullableProtocolBooleanValueHash(x.isPreferredSupport)
	result = 31*result + nullableProtocolBooleanValueHash(x.disabledSupport)
	result = 31*result + nullableProtocolBooleanValueHash(x.dataSupport)
	result = 31*result + resolve
	return 31*result + nullableProtocolBooleanValueHash(x.honorsChangeAnnotations)
}
func (x *CodeActionCapabilities) String() string { return dataString(x) }

// SynchronizationCapabilities is dormant client metadata; no sync is enabled.
// Source SHA-256 52832890f553f2bcd1d07f08a1b145fd3f8c89acc222513dbf62c57a56afbb87.
type SynchronizationCapabilities struct {
	willSave *bool
	willSaveWaitUntil *bool
	didSave *bool
	dynamicRegistration *bool
}

func NewSynchronizationCapabilities(willSave, willSaveWaitUntil, didSave *bool) *SynchronizationCapabilities {
	return &SynchronizationCapabilities{willSave: willSave, willSaveWaitUntil: willSaveWaitUntil, didSave: didSave}
}
func NewSynchronizationCapabilitiesWithDynamicRegistration(willSave, willSaveWaitUntil, didSave, dynamicRegistration *bool) *SynchronizationCapabilities {
	return &SynchronizationCapabilities{willSave: willSave, willSaveWaitUntil: willSaveWaitUntil, didSave: didSave, dynamicRegistration: dynamicRegistration}
}
func (x *SynchronizationCapabilities) GetWillSave() *bool { return x.willSave }
func (x *SynchronizationCapabilities) SetWillSave(value *bool) { x.willSave = value }
func (x *SynchronizationCapabilities) GetWillSaveWaitUntil() *bool { return x.willSaveWaitUntil }
func (x *SynchronizationCapabilities) SetWillSaveWaitUntil(value *bool) { x.willSaveWaitUntil = value }
func (x *SynchronizationCapabilities) GetDidSave() *bool { return x.didSave }
func (x *SynchronizationCapabilities) SetDidSave(value *bool) { x.didSave = value }
func (x *SynchronizationCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *SynchronizationCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *SynchronizationCapabilities) Equals(other any) bool {
	y, ok := other.(*SynchronizationCapabilities)
	if !ok || y == nil {
		return false
	}
	return x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.willSave, y.willSave) &&
		equalProtocolOptionalBoolean(x.willSaveWaitUntil, y.willSaveWaitUntil) &&
		equalProtocolOptionalBoolean(x.didSave, y.didSave))
}
func (x *SynchronizationCapabilities) HashCode() int32 {
	result := 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration)
	result = 31*result + nullableProtocolBooleanValueHash(x.willSave)
	result = 31*result + nullableProtocolBooleanValueHash(x.willSaveWaitUntil)
	return 31*result + nullableProtocolBooleanValueHash(x.didSave)
}
func (x *SynchronizationCapabilities) String() string { return dataString(x) }

// LinkedEditingRangeCapabilities is dormant generated client metadata.
// Source SHA-256 28e1f17674be7212d7a8e4fe4e491c791db7f5876d5e7869aaaad8b95be08775.
type LinkedEditingRangeCapabilities struct {
	dynamicRegistration *bool
}
func NewLinkedEditingRangeCapabilities(dynamicRegistration *bool) *LinkedEditingRangeCapabilities {
	return &LinkedEditingRangeCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *LinkedEditingRangeCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *LinkedEditingRangeCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *LinkedEditingRangeCapabilities) Equals(other any) bool {
	y, ok := other.(*LinkedEditingRangeCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *LinkedEditingRangeCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *LinkedEditingRangeCapabilities) String() string { return dataString(x) }

// CodeLensWorkspaceCapabilities is dormant generated metadata, not a refresh.
// Source SHA-256 ad730896b99d2ce2860e3424eabe50855a14a753a2be5a549e68efd64ba487c6.
type CodeLensWorkspaceCapabilities struct {
	refreshSupport *bool
}
func NewCodeLensWorkspaceCapabilities(refreshSupport *bool) *CodeLensWorkspaceCapabilities {
	return &CodeLensWorkspaceCapabilities{refreshSupport: refreshSupport}
}
func (x *CodeLensWorkspaceCapabilities) GetRefreshSupport() *bool { return x.refreshSupport }
func (x *CodeLensWorkspaceCapabilities) SetRefreshSupport(value *bool) { x.refreshSupport = value }
func (x *CodeLensWorkspaceCapabilities) Equals(other any) bool {
	y, ok := other.(*CodeLensWorkspaceCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.refreshSupport, y.refreshSupport))
}
func (x *CodeLensWorkspaceCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.refreshSupport) }
func (x *CodeLensWorkspaceCapabilities) String() string { return dataString(x) }

// RangeFormattingCapabilities is dormant generated metadata.
// Source SHA-256 f151ccb30ba8b3ff64ec713bb9fc319f61508a1a31c3770b6cd17212cbb7b85e.
type RangeFormattingCapabilities struct {
	dynamicRegistration *bool
}
func NewRangeFormattingCapabilities(dynamicRegistration *bool) *RangeFormattingCapabilities {
	return &RangeFormattingCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *RangeFormattingCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *RangeFormattingCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *RangeFormattingCapabilities) Equals(other any) bool {
	y, ok := other.(*RangeFormattingCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *RangeFormattingCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *RangeFormattingCapabilities) String() string { return dataString(x) }

// OnTypeFormattingCapabilities is dormant generated metadata.
// Source SHA-256 d5e910c6c173b2e8d11798726955ba6a02f12182e5241e8ca4bf128b704e014a.
type OnTypeFormattingCapabilities struct {
	dynamicRegistration *bool
}
func NewOnTypeFormattingCapabilities(dynamicRegistration *bool) *OnTypeFormattingCapabilities {
	return &OnTypeFormattingCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *OnTypeFormattingCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *OnTypeFormattingCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *OnTypeFormattingCapabilities) Equals(other any) bool {
	y, ok := other.(*OnTypeFormattingCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *OnTypeFormattingCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *OnTypeFormattingCapabilities) String() string { return dataString(x) }

// ColorProviderCapabilities is dormant generated metadata.
// Source SHA-256 787e33a34c228fbe646309efb86763a25325a49a1d59305f4f99148a5588d1c5.
type ColorProviderCapabilities struct {
	dynamicRegistration *bool
}
func NewColorProviderCapabilities(dynamicRegistration *bool) *ColorProviderCapabilities {
	return &ColorProviderCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *ColorProviderCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *ColorProviderCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *ColorProviderCapabilities) Equals(other any) bool {
	y, ok := other.(*ColorProviderCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *ColorProviderCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *ColorProviderCapabilities) String() string { return dataString(x) }

// SelectionRangeCapabilities is dormant generated metadata.
// Source SHA-256 aae64f40e3e4e8182372d303219b3a079641e2e7fd3f63926bea91a243b3ff58.
type SelectionRangeCapabilities struct {
	dynamicRegistration *bool
}
func NewSelectionRangeCapabilities(dynamicRegistration *bool) *SelectionRangeCapabilities {
	return &SelectionRangeCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *SelectionRangeCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *SelectionRangeCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *SelectionRangeCapabilities) Equals(other any) bool {
	y, ok := other.(*SelectionRangeCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *SelectionRangeCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *SelectionRangeCapabilities) String() string { return dataString(x) }

// InlineValueCapabilities is dormant generated metadata.
// Source SHA-256 0dec10e0f4cd96592defd43f6ab74cbfd726f49c7386dce9a48fc80999d956db.
type InlineValueCapabilities struct {
	dynamicRegistration *bool
}
func NewInlineValueCapabilities(dynamicRegistration *bool) *InlineValueCapabilities {
	return &InlineValueCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *InlineValueCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *InlineValueCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *InlineValueCapabilities) Equals(other any) bool {
	y, ok := other.(*InlineValueCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *InlineValueCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *InlineValueCapabilities) String() string { return dataString(x) }

// TypeHierarchyCapabilities is dormant generated metadata.
// Source SHA-256 9f5baa8f189ba31a79762fbb6352817606e3e7a0326671af9f7020e89a23649b.
type TypeHierarchyCapabilities struct {
	dynamicRegistration *bool
}
func NewTypeHierarchyCapabilities(dynamicRegistration *bool) *TypeHierarchyCapabilities {
	return &TypeHierarchyCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *TypeHierarchyCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *TypeHierarchyCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *TypeHierarchyCapabilities) Equals(other any) bool {
	y, ok := other.(*TypeHierarchyCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *TypeHierarchyCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *TypeHierarchyCapabilities) String() string { return dataString(x) }

// CallHierarchyCapabilities is dormant generated metadata.
// Source SHA-256 b8e2689052b1f50a3163beddbb4ecab20ba718e982b866d11b3642563010e921.
type CallHierarchyCapabilities struct {
	dynamicRegistration *bool
}
func NewCallHierarchyCapabilities(dynamicRegistration *bool) *CallHierarchyCapabilities {
	return &CallHierarchyCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *CallHierarchyCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *CallHierarchyCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *CallHierarchyCapabilities) Equals(other any) bool {
	y, ok := other.(*CallHierarchyCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *CallHierarchyCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *CallHierarchyCapabilities) String() string { return dataString(x) }

// InlineValueWorkspaceCapabilities is dormant generated metadata.
// Source SHA-256 7f635852dc4d4274c4d70f07bfefda0f8f776e9e1c6b5e76dbffa007524a6ae2.
type InlineValueWorkspaceCapabilities struct {
	refreshSupport *bool
}
func NewInlineValueWorkspaceCapabilities(refreshSupport *bool) *InlineValueWorkspaceCapabilities {
	return &InlineValueWorkspaceCapabilities{refreshSupport: refreshSupport}
}
func (x *InlineValueWorkspaceCapabilities) GetRefreshSupport() *bool { return x.refreshSupport }
func (x *InlineValueWorkspaceCapabilities) SetRefreshSupport(value *bool) { x.refreshSupport = value }
func (x *InlineValueWorkspaceCapabilities) Equals(other any) bool {
	y, ok := other.(*InlineValueWorkspaceCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.refreshSupport, y.refreshSupport))
}
func (x *InlineValueWorkspaceCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.refreshSupport) }
func (x *InlineValueWorkspaceCapabilities) String() string { return dataString(x) }

// WorkspaceSymbolResolveSupportCapabilities is dormant generated string-list metadata.
// Source SHA-256 2ff9b345b386d494e3a795f29f2bc0f2c61884f655f3253d72367a6442914539.
// Value methods are scoped to represented valid strings, not nullable list elements.
type WorkspaceSymbolResolveSupportCapabilities struct {
	properties []string
}
func NewWorkspaceSymbolResolveSupportCapabilities(properties []string) *WorkspaceSymbolResolveSupportCapabilities {
	x := &WorkspaceSymbolResolveSupportCapabilities{}
	x.SetProperties(properties)
	return x
}
func NewEmptyWorkspaceSymbolResolveSupportCapabilities() *WorkspaceSymbolResolveSupportCapabilities {
	return NewWorkspaceSymbolResolveSupportCapabilities(make([]string, 0))
}
func (x *WorkspaceSymbolResolveSupportCapabilities) GetProperties() []string { return x.properties }
func (x *WorkspaceSymbolResolveSupportCapabilities) SetProperties(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: properties")
	}
	x.properties = value
}
func (x *WorkspaceSymbolResolveSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*WorkspaceSymbolResolveSupportCapabilities)
	return ok && y != nil && (x == y || equalProtocolStringList(x.properties, y.properties))
}
func (x *WorkspaceSymbolResolveSupportCapabilities) HashCode() int32 {
	h, ok := protocolStringListValueHash(x.properties)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}
func (x *WorkspaceSymbolResolveSupportCapabilities) String() string { return dataString(x) }

// RegularExpressionsCapabilities describes a parser name/version only.
// Source SHA-256 64a89f571a77323f594f3cbe1a9cf98e78b3ad32f6f52b2848e340be6acdb6c8.
type RegularExpressionsCapabilities struct {
	engine *string
	version *string
}
func NewRegularExpressionsCapabilities(engine *string) *RegularExpressionsCapabilities {
	x := &RegularExpressionsCapabilities{}
	x.SetEngine(engine)
	return x
}
func NewRegularExpressionsCapabilitiesWithVersion(engine, version *string) *RegularExpressionsCapabilities {
	x := NewRegularExpressionsCapabilities(engine)
	x.version = version
	return x
}
func (x *RegularExpressionsCapabilities) GetEngine() *string { return x.engine }
func (x *RegularExpressionsCapabilities) SetEngine(value *string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: engine")
	}
	x.engine = value
}
func (x *RegularExpressionsCapabilities) GetVersion() *string { return x.version }
func (x *RegularExpressionsCapabilities) SetVersion(value *string) { x.version = value }
func (x *RegularExpressionsCapabilities) Equals(other any) bool {
	y, ok := other.(*RegularExpressionsCapabilities)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.engine, y.engine) && equalProtocolOptionalString(x.version, y.version)))
}
func regularExpressionsDescriptorValueHash(x *RegularExpressionsCapabilities) (int32, bool) {
	engine, eOK := nullableProtocolStringValueHash(x.engine)
	version, vOK := nullableProtocolStringValueHash(x.version)
	return 31*(31+engine) + version, eOK && vOK
}
func (x *RegularExpressionsCapabilities) HashCode() int32 {
	h, ok := regularExpressionsDescriptorValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *RegularExpressionsCapabilities) String() string { return dataString(x) }

// MarkdownCapabilities is dormant generated parser metadata, not a rendering policy.
// Source SHA-256 75fe54c1bc62750d5074d257213f80455d13abf5c8403a65eee2ffcf958b3334.
// Value methods cover represented valid strings/lists, not nullable list elements.
type MarkdownCapabilities struct {
	parser *string
	version *string
	allowedTags []string
}
func NewMarkdownCapabilities(parser *string) *MarkdownCapabilities {
	x := &MarkdownCapabilities{}
	x.SetParser(parser)
	return x
}
func NewMarkdownCapabilitiesWithVersion(parser, version *string) *MarkdownCapabilities {
	x := NewMarkdownCapabilities(parser)
	x.version = version
	return x
}
func (x *MarkdownCapabilities) GetParser() *string { return x.parser }
func (x *MarkdownCapabilities) SetParser(value *string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: parser")
	}
	x.parser = value
}
func (x *MarkdownCapabilities) GetVersion() *string { return x.version }
func (x *MarkdownCapabilities) SetVersion(value *string) { x.version = value }
func (x *MarkdownCapabilities) GetAllowedTags() []string { return x.allowedTags }
func (x *MarkdownCapabilities) SetAllowedTags(value []string) { x.allowedTags = value }
func (x *MarkdownCapabilities) Equals(other any) bool {
	y, ok := other.(*MarkdownCapabilities)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.parser, y.parser) &&
		equalProtocolOptionalString(x.version, y.version) && equalProtocolStringList(x.allowedTags, y.allowedTags)))
}
func markdownDescriptorValueHash(x *MarkdownCapabilities) (int32, bool) {
	parser, pOK := nullableProtocolStringValueHash(x.parser)
	version, vOK := nullableProtocolStringValueHash(x.version)
	tags, tOK := protocolStringListValueHash(x.allowedTags)
	return 31*(31*(31+parser)+version) + tags, pOK && vOK && tOK
}
func (x *MarkdownCapabilities) HashCode() int32 {
	h, ok := markdownDescriptorValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *MarkdownCapabilities) String() string { return dataString(x) }

// WindowShowMessageRequestActionItemCapabilities is dormant descriptor metadata.
// Source SHA-256 ac95785c23c1d1867d41c8da8d9b48becdff4bad734d646e382a397e8cbce74a.
type WindowShowMessageRequestActionItemCapabilities struct {
	additionalPropertiesSupport *bool
}
func NewWindowShowMessageRequestActionItemCapabilities(additionalPropertiesSupport *bool) *WindowShowMessageRequestActionItemCapabilities {
	return &WindowShowMessageRequestActionItemCapabilities{additionalPropertiesSupport: additionalPropertiesSupport}
}
func (x *WindowShowMessageRequestActionItemCapabilities) GetAdditionalPropertiesSupport() *bool { return x.additionalPropertiesSupport }
func (x *WindowShowMessageRequestActionItemCapabilities) SetAdditionalPropertiesSupport(value *bool) { x.additionalPropertiesSupport = value }
func (x *WindowShowMessageRequestActionItemCapabilities) Equals(other any) bool {
	y, ok := other.(*WindowShowMessageRequestActionItemCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.additionalPropertiesSupport, y.additionalPropertiesSupport))
}
func (x *WindowShowMessageRequestActionItemCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.additionalPropertiesSupport) }
func (x *WindowShowMessageRequestActionItemCapabilities) String() string { return dataString(x) }

// WindowShowMessageRequestCapabilities is dormant descriptor metadata.
// Source SHA-256 8fa28d7a97dbec5cab368b583a1d48c0ba1e7273eb72e83d818efe50dcc3cfa2.
type WindowShowMessageRequestCapabilities struct {
	messageActionItem *WindowShowMessageRequestActionItemCapabilities
}
func NewWindowShowMessageRequestCapabilities() *WindowShowMessageRequestCapabilities {
	return &WindowShowMessageRequestCapabilities{}
}
func (x *WindowShowMessageRequestCapabilities) GetMessageActionItem() *WindowShowMessageRequestActionItemCapabilities { return x.messageActionItem }
func (x *WindowShowMessageRequestCapabilities) SetMessageActionItem(value *WindowShowMessageRequestActionItemCapabilities) { x.messageActionItem = value }
func (x *WindowShowMessageRequestCapabilities) Equals(other any) bool {
	y, ok := other.(*WindowShowMessageRequestCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.messageActionItem == nil {
		return y.messageActionItem == nil
	}
	return x.messageActionItem.Equals(y.messageActionItem)
}
func (x *WindowShowMessageRequestCapabilities) HashCode() int32 {
	if x.messageActionItem == nil {
		return 31
	}
	return 31 + x.messageActionItem.HashCode()
}
func (x *WindowShowMessageRequestCapabilities) String() string { return dataString(x) }

// ShowDocumentCapabilities is dormant metadata; no document is opened.
// Source SHA-256 1913e4f4b385170b8f3912c768d62a4926f917f0b0ca15ea52c2c56d07efdb1b.
type ShowDocumentCapabilities struct {
	support bool
}
func NewShowDocumentCapabilities(support bool) *ShowDocumentCapabilities {
	return &ShowDocumentCapabilities{support: support}
}
func (x *ShowDocumentCapabilities) IsSupport() bool { return x.support }
func (x *ShowDocumentCapabilities) SetSupport(value bool) { x.support = value }
func (x *ShowDocumentCapabilities) Equals(other any) bool {
	y, ok := other.(*ShowDocumentCapabilities)
	return ok && y != nil && (x == y || x.support == y.support)
}
func (x *ShowDocumentCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(&x.support) }
func (x *ShowDocumentCapabilities) String() string { return dataString(x) }

// WindowClientCapabilities is dormant generated metadata, not a client service.
// Source SHA-256 d2bc5a09f395beef3215e661009b59ff937b7a75a86fad2afed34da333187a08.
type WindowClientCapabilities struct {
	workDoneProgress *bool
	showMessage *WindowShowMessageRequestCapabilities
	showDocument *ShowDocumentCapabilities
}
func NewWindowClientCapabilities() *WindowClientCapabilities { return &WindowClientCapabilities{} }
func (x *WindowClientCapabilities) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *WindowClientCapabilities) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *WindowClientCapabilities) GetShowMessage() *WindowShowMessageRequestCapabilities { return x.showMessage }
func (x *WindowClientCapabilities) SetShowMessage(value *WindowShowMessageRequestCapabilities) { x.showMessage = value }
func (x *WindowClientCapabilities) GetShowDocument() *ShowDocumentCapabilities { return x.showDocument }
func (x *WindowClientCapabilities) SetShowDocument(value *ShowDocumentCapabilities) { x.showDocument = value }
func (x *WindowClientCapabilities) Equals(other any) bool {
	y, ok := other.(*WindowClientCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) {
		return false
	}
	if x.showMessage == nil {
		if y.showMessage != nil {
			return false
		}
	} else if !x.showMessage.Equals(y.showMessage) {
		return false
	}
	if x.showDocument == nil {
		return y.showDocument == nil
	}
	return x.showDocument.Equals(y.showDocument)
}
func (x *WindowClientCapabilities) HashCode() int32 {
	result := 31 + nullableProtocolBooleanValueHash(x.workDoneProgress)
	result *= 31
	if x.showMessage != nil {
		result += x.showMessage.HashCode()
	}
	result *= 31
	if x.showDocument != nil {
		result += x.showDocument.HashCode()
	}
	return result
}
func (x *WindowClientCapabilities) String() string { return dataString(x) }

// NotebookDocumentSyncClientCapabilities is dormant generated metadata.
// Source SHA-256 5f725828e9ca9357fb6412d2825e1de058e94d21e65630dc336da6ee2610d51d.
type NotebookDocumentSyncClientCapabilities struct {
	executionSummarySupport *bool
	dynamicRegistration *bool
}
func NewNotebookDocumentSyncClientCapabilities(dynamicRegistration *bool) *NotebookDocumentSyncClientCapabilities {
	return &NotebookDocumentSyncClientCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewNotebookDocumentSyncClientCapabilitiesWithExecutionSummarySupport(dynamicRegistration, executionSummarySupport *bool) *NotebookDocumentSyncClientCapabilities {
	x := NewNotebookDocumentSyncClientCapabilities(dynamicRegistration)
	x.executionSummarySupport = executionSummarySupport
	return x
}
func (x *NotebookDocumentSyncClientCapabilities) GetExecutionSummarySupport() *bool { return x.executionSummarySupport }
func (x *NotebookDocumentSyncClientCapabilities) SetExecutionSummarySupport(value *bool) { x.executionSummarySupport = value }
func (x *NotebookDocumentSyncClientCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *NotebookDocumentSyncClientCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *NotebookDocumentSyncClientCapabilities) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentSyncClientCapabilities)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.executionSummarySupport, y.executionSummarySupport)))
}
func (x *NotebookDocumentSyncClientCapabilities) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + nullableProtocolBooleanValueHash(x.executionSummarySupport)
}
func (x *NotebookDocumentSyncClientCapabilities) String() string { return dataString(x) }

// NotebookDocumentClientCapabilities is dormant generated metadata.
// Source SHA-256 18a609a5050adac4bd1acad2162f641b1f1ac99b08f75f94ab11d55d4d811e34.
type NotebookDocumentClientCapabilities struct {
	synchronization *NotebookDocumentSyncClientCapabilities
}
func NewNotebookDocumentClientCapabilities(synchronization *NotebookDocumentSyncClientCapabilities) *NotebookDocumentClientCapabilities {
	x := &NotebookDocumentClientCapabilities{}
	x.SetSynchronization(synchronization)
	return x
}
func (x *NotebookDocumentClientCapabilities) GetSynchronization() *NotebookDocumentSyncClientCapabilities { return x.synchronization }
func (x *NotebookDocumentClientCapabilities) SetSynchronization(value *NotebookDocumentSyncClientCapabilities) {
	if value == nil {
		throw(nullPointer, "Property must not be null: synchronization")
	}
	x.synchronization = value
}
func (x *NotebookDocumentClientCapabilities) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentClientCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.synchronization == nil {
		return y.synchronization == nil
	}
	return x.synchronization.Equals(y.synchronization)
}
func (x *NotebookDocumentClientCapabilities) HashCode() int32 {
	if x.synchronization == nil {
		return 31
	}
	return 31 + x.synchronization.HashCode()
}
func (x *NotebookDocumentClientCapabilities) String() string { return dataString(x) }

// WorkspaceEditChangeAnnotationSupportCapabilities is dormant metadata only.
// Source SHA-256 0ba24701aeb3714df6f21fc0ccbe726957ac035817faa65698ca9473b643dc99.
type WorkspaceEditChangeAnnotationSupportCapabilities struct {
	groupsOnLabel *bool
}
func NewWorkspaceEditChangeAnnotationSupportCapabilities(groupsOnLabel *bool) *WorkspaceEditChangeAnnotationSupportCapabilities {
	return &WorkspaceEditChangeAnnotationSupportCapabilities{groupsOnLabel: groupsOnLabel}
}
func (x *WorkspaceEditChangeAnnotationSupportCapabilities) GetGroupsOnLabel() *bool { return x.groupsOnLabel }
func (x *WorkspaceEditChangeAnnotationSupportCapabilities) SetGroupsOnLabel(value *bool) { x.groupsOnLabel = value }
func (x *WorkspaceEditChangeAnnotationSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*WorkspaceEditChangeAnnotationSupportCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.groupsOnLabel, y.groupsOnLabel))
}
func (x *WorkspaceEditChangeAnnotationSupportCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.groupsOnLabel) }
func (x *WorkspaceEditChangeAnnotationSupportCapabilities) String() string { return dataString(x) }

// StaleRequestCapabilities is dormant metadata, not request handling.
// Source SHA-256 a8dfe54ca548d74e2c6307c94330ec8b7750c5eeb446799607e68a24949d7792.
// Value methods are scoped to represented valid strings, not nullable list entries.
type StaleRequestCapabilities struct {
	cancel bool
	retryOnContentModified []string
}
func NewStaleRequestCapabilities(cancel bool, retryOnContentModified []string) *StaleRequestCapabilities {
	x := &StaleRequestCapabilities{cancel: cancel}
	x.SetRetryOnContentModified(retryOnContentModified)
	return x
}
func NewEmptyStaleRequestCapabilities() *StaleRequestCapabilities {
	return NewStaleRequestCapabilities(false, make([]string, 0))
}
func (x *StaleRequestCapabilities) IsCancel() bool { return x.cancel }
func (x *StaleRequestCapabilities) SetCancel(value bool) { x.cancel = value }
func (x *StaleRequestCapabilities) GetRetryOnContentModified() []string { return x.retryOnContentModified }
func (x *StaleRequestCapabilities) SetRetryOnContentModified(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: retryOnContentModified")
	}
	x.retryOnContentModified = value
}
func (x *StaleRequestCapabilities) Equals(other any) bool {
	y, ok := other.(*StaleRequestCapabilities)
	return ok && y != nil && (x == y || (x.cancel == y.cancel && equalProtocolStringList(x.retryOnContentModified, y.retryOnContentModified)))
}
func staleRequestDescriptorValueHash(x *StaleRequestCapabilities) (int32, bool) {
	retry, ok := protocolStringListValueHash(x.retryOnContentModified)
	return 31*(31+nullableProtocolBooleanValueHash(&x.cancel)) + retry, ok
}
func (x *StaleRequestCapabilities) HashCode() int32 {
	h, ok := staleRequestDescriptorValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *StaleRequestCapabilities) String() string { return dataString(x) }

// GeneralClientCapabilities retains dormant generated descriptor fields/accessors.
// Source SHA-256 943f16d85a3e64f7f8a41a3a0019fa4f59ef654c8dc85d7158407eeae06b3dab.
// No capability negotiation, request handling, parser or encoding behavior;
// value methods cover represented valid strings, Boolean and nested metadata only;
// codec integration is outside this scope.
type GeneralClientCapabilities struct {
	regularExpressions *RegularExpressionsCapabilities
	markdown *MarkdownCapabilities
	staleRequestSupport *StaleRequestCapabilities
	positionEncodings []string
}
func NewGeneralClientCapabilities() *GeneralClientCapabilities { return &GeneralClientCapabilities{} }
func (x *GeneralClientCapabilities) GetRegularExpressions() *RegularExpressionsCapabilities { return x.regularExpressions }
func (x *GeneralClientCapabilities) SetRegularExpressions(value *RegularExpressionsCapabilities) { x.regularExpressions = value }
func (x *GeneralClientCapabilities) GetMarkdown() *MarkdownCapabilities { return x.markdown }
func (x *GeneralClientCapabilities) SetMarkdown(value *MarkdownCapabilities) { x.markdown = value }
func (x *GeneralClientCapabilities) GetStaleRequestSupport() *StaleRequestCapabilities { return x.staleRequestSupport }
func (x *GeneralClientCapabilities) SetStaleRequestSupport(value *StaleRequestCapabilities) { x.staleRequestSupport = value }
func (x *GeneralClientCapabilities) GetPositionEncodings() []string { return x.positionEncodings }
func (x *GeneralClientCapabilities) SetPositionEncodings(value []string) { x.positionEncodings = value }
func (x *GeneralClientCapabilities) Equals(other any) bool {
	y, ok := other.(*GeneralClientCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.regularExpressions == nil {
		if y.regularExpressions != nil {
			return false
		}
	} else if !x.regularExpressions.Equals(y.regularExpressions) {
		return false
	}
	if x.markdown == nil {
		if y.markdown != nil {
			return false
		}
	} else if !x.markdown.Equals(y.markdown) {
		return false
	}
	if x.staleRequestSupport == nil {
		if y.staleRequestSupport != nil {
			return false
		}
	} else if !x.staleRequestSupport.Equals(y.staleRequestSupport) {
		return false
	}
	return equalProtocolStringList(x.positionEncodings, y.positionEncodings)
}
func (x *GeneralClientCapabilities) HashCode() int32 {
	result := int32(31)
	if x.regularExpressions != nil {
		h, ok := regularExpressionsDescriptorValueHash(x.regularExpressions)
		if !ok {
			return dataHash(x)
		}
		result += h
	}
	result *= 31
	if x.markdown != nil {
		h, ok := markdownDescriptorValueHash(x.markdown)
		if !ok {
			return dataHash(x)
		}
		result += h
	}
	result *= 31
	if x.staleRequestSupport != nil {
		h, ok := staleRequestDescriptorValueHash(x.staleRequestSupport)
		if !ok {
			return dataHash(x)
		}
		result += h
	}
	h, ok := protocolStringListValueHash(x.positionEncodings)
	if !ok {
		return dataHash(x)
	}
	return 31*result + h
}
func (x *GeneralClientCapabilities) String() string { return dataString(x) }

// SymbolCapabilities is dormant generated metadata. Enum identity-dependent
// nested value methods and codec integration are not covered here.
// Source SHA-256 e7b73b9f3f5352a49baa6de433cb4e68522fb388f65d3f8891342e4c99cc605d.
type SymbolCapabilities struct {
	symbolKind *SymbolKindCapabilities
	tagSupport *SymbolTagSupportCapabilities
	resolveSupport *WorkspaceSymbolResolveSupportCapabilities
	dynamicRegistration *bool
}
func NewSymbolCapabilities(dynamicRegistration *bool) *SymbolCapabilities {
	return &SymbolCapabilities{dynamicRegistration: dynamicRegistration}
}
func NewSymbolCapabilitiesWithKind(symbolKind *SymbolKindCapabilities) *SymbolCapabilities {
	return &SymbolCapabilities{symbolKind: symbolKind}
}
func NewSymbolCapabilitiesWithKindAndDynamicRegistration(symbolKind *SymbolKindCapabilities, dynamicRegistration *bool) *SymbolCapabilities {
	return &SymbolCapabilities{symbolKind: symbolKind, dynamicRegistration: dynamicRegistration}
}
func (x *SymbolCapabilities) GetSymbolKind() *SymbolKindCapabilities { return x.symbolKind }
func (x *SymbolCapabilities) SetSymbolKind(value *SymbolKindCapabilities) { x.symbolKind = value }
func (x *SymbolCapabilities) GetTagSupport() *SymbolTagSupportCapabilities { return x.tagSupport }
func (x *SymbolCapabilities) SetTagSupport(value *SymbolTagSupportCapabilities) { x.tagSupport = value }
func (x *SymbolCapabilities) GetResolveSupport() *WorkspaceSymbolResolveSupportCapabilities { return x.resolveSupport }
func (x *SymbolCapabilities) SetResolveSupport(value *WorkspaceSymbolResolveSupportCapabilities) { x.resolveSupport = value }
func (x *SymbolCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *SymbolCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *SymbolCapabilities) String() string { return dataString(x) }

// WorkspaceSymbolOptions is dormant generated metadata.
// Source SHA-256 14a016f5f54693e43fd703b6d715404a747ebb9f60393b4b578acd46226c9834.
type WorkspaceSymbolOptions struct {
	resolveProvider *bool
	workDoneProgress *bool
}
func NewWorkspaceSymbolOptions(resolveProvider *bool) *WorkspaceSymbolOptions {
	return &WorkspaceSymbolOptions{resolveProvider: resolveProvider}
}
func (x *WorkspaceSymbolOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *WorkspaceSymbolOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *WorkspaceSymbolOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *WorkspaceSymbolOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *WorkspaceSymbolOptions) Equals(other any) bool {
	y, ok := other.(*WorkspaceSymbolOptions)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalBoolean(x.resolveProvider, y.resolveProvider)))
}
func (x *WorkspaceSymbolOptions) HashCode() int32 {
	return 31*workDoneOptionValueHash(x.workDoneProgress) + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *WorkspaceSymbolOptions) String() string { return dataString(x) }

// WorkspaceSymbolRegistrationOptions is dormant nominal derived metadata.
// Source SHA-256 c511bc246bbcb1d6ad303d6e136d6ebc36c4102328e67c7b834bc2c04d4dfa90.
type WorkspaceSymbolRegistrationOptions struct {
	resolveProvider *bool
	workDoneProgress *bool
}
func NewWorkspaceSymbolRegistrationOptions() *WorkspaceSymbolRegistrationOptions {
	return &WorkspaceSymbolRegistrationOptions{}
}
func (x *WorkspaceSymbolRegistrationOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *WorkspaceSymbolRegistrationOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *WorkspaceSymbolRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *WorkspaceSymbolRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *WorkspaceSymbolRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*WorkspaceSymbolRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolOptionalBoolean(x.resolveProvider, y.resolveProvider)))
}
func (x *WorkspaceSymbolRegistrationOptions) HashCode() int32 {
	return 31*workDoneOptionValueHash(x.workDoneProgress) + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *WorkspaceSymbolRegistrationOptions) String() string { return dataString(x) }

// SelectionRangeOptions is dormant generated metadata.
// Source SHA-256 c63898e408ea6aed99541f6165161345db4ea278c3026045471fe98cd59e958a.
type SelectionRangeOptions struct {
	workDoneProgress *bool
}
func NewSelectionRangeOptions() *SelectionRangeOptions { return &SelectionRangeOptions{} }
func (x *SelectionRangeOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *SelectionRangeOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *SelectionRangeOptions) Equals(other any) bool {
	y, ok := other.(*SelectionRangeOptions)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress))
}
func (x *SelectionRangeOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *SelectionRangeOptions) String() string { return dataString(x) }

// LinkedEditingRangeOptions is dormant generated metadata.
// Source SHA-256 d098b132fa7fe680dcc9022b3a01edc9a0a3f0d187432be5a98cf675a3256a13.
type LinkedEditingRangeOptions struct {
	workDoneProgress *bool
}
func NewLinkedEditingRangeOptions() *LinkedEditingRangeOptions { return &LinkedEditingRangeOptions{} }
func (x *LinkedEditingRangeOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *LinkedEditingRangeOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *LinkedEditingRangeOptions) Equals(other any) bool {
	y, ok := other.(*LinkedEditingRangeOptions)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress))
}
func (x *LinkedEditingRangeOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *LinkedEditingRangeOptions) String() string { return dataString(x) }

// CallHierarchyOptions is dormant generated metadata.
// Source SHA-256 cf63731bc72d91aa10f74d28cc8452c3fe5e69c26034a24834dc450f5459c8e0.
type CallHierarchyOptions struct {
	workDoneProgress *bool
}
func NewCallHierarchyOptions() *CallHierarchyOptions { return &CallHierarchyOptions{} }
func (x *CallHierarchyOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *CallHierarchyOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *CallHierarchyOptions) Equals(other any) bool {
	y, ok := other.(*CallHierarchyOptions)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress))
}
func (x *CallHierarchyOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *CallHierarchyOptions) String() string { return dataString(x) }

// TypeHierarchyRegistrationOptions is dormant generated metadata, not a registration.
// Source SHA-256 84178288413d8d8050b0e3fb6dacb0582a7edfabecb4ee0f464512c3115df1fc.
type TypeHierarchyRegistrationOptions struct {
	id *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewTypeHierarchyRegistrationOptions(id *string) *TypeHierarchyRegistrationOptions {
	return &TypeHierarchyRegistrationOptions{id: id}
}
func (x *TypeHierarchyRegistrationOptions) GetId() *string { return x.id }
func (x *TypeHierarchyRegistrationOptions) SetId(value *string) { x.id = value }
func (x *TypeHierarchyRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *TypeHierarchyRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *TypeHierarchyRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *TypeHierarchyRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *TypeHierarchyRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*TypeHierarchyRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalString(x.id, y.id)))
}
func (x *TypeHierarchyRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *TypeHierarchyRegistrationOptions) String() string { return dataString(x) }

// CallHierarchyRegistrationOptions is dormant generated metadata, not a registration.
// Source SHA-256 61a4d364cc768ee23f0e8c2bef49b4a12847a355c42829d1397c43621d8a9add.
type CallHierarchyRegistrationOptions struct {
	id *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewCallHierarchyRegistrationOptions(id *string) *CallHierarchyRegistrationOptions {
	return &CallHierarchyRegistrationOptions{id: id}
}
func (x *CallHierarchyRegistrationOptions) GetId() *string { return x.id }
func (x *CallHierarchyRegistrationOptions) SetId(value *string) { x.id = value }
func (x *CallHierarchyRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *CallHierarchyRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *CallHierarchyRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *CallHierarchyRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *CallHierarchyRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*CallHierarchyRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalString(x.id, y.id)))
}
func (x *CallHierarchyRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *CallHierarchyRegistrationOptions) String() string { return dataString(x) }

// SelectionRangeRegistrationOptions is dormant generated metadata, not a registration.
// Source SHA-256 bc7c6dd74ab332479639d9052ea4f9e1894669922c83e19ddd303c8d37236235.
type SelectionRangeRegistrationOptions struct {
	id *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewSelectionRangeRegistrationOptions(id *string) *SelectionRangeRegistrationOptions {
	return &SelectionRangeRegistrationOptions{id: id}
}
func (x *SelectionRangeRegistrationOptions) GetId() *string { return x.id }
func (x *SelectionRangeRegistrationOptions) SetId(value *string) { x.id = value }
func (x *SelectionRangeRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *SelectionRangeRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *SelectionRangeRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *SelectionRangeRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *SelectionRangeRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*SelectionRangeRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalString(x.id, y.id)))
}
func (x *SelectionRangeRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *SelectionRangeRegistrationOptions) String() string { return dataString(x) }

// InlineValueRegistrationOptions is dormant generated metadata, not a registration.
// Source SHA-256 01b6bb46f7c11b3ff15ef118fc76726c3ac335fe671660a3886dea2a8941cf70.
type InlineValueRegistrationOptions struct {
	id *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewInlineValueRegistrationOptions(id *string) *InlineValueRegistrationOptions {
	return &InlineValueRegistrationOptions{id: id}
}
func (x *InlineValueRegistrationOptions) GetId() *string { return x.id }
func (x *InlineValueRegistrationOptions) SetId(value *string) { x.id = value }
func (x *InlineValueRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *InlineValueRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *InlineValueRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *InlineValueRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *InlineValueRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*InlineValueRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalString(x.id, y.id)))
}
func (x *InlineValueRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *InlineValueRegistrationOptions) String() string { return dataString(x) }

// ColorProviderOptions is dormant generated metadata, not a registration.
// Source SHA-256 40c212a560c3b0e64406abd4cd7c547b854fe2c13a538eaa36fe0c4c485fa4f1.
type ColorProviderOptions struct {
	id *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewColorProviderOptions(id *string) *ColorProviderOptions {
	return &ColorProviderOptions{id: id}
}
func (x *ColorProviderOptions) GetId() *string { return x.id }
func (x *ColorProviderOptions) SetId(value *string) { x.id = value }
func (x *ColorProviderOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *ColorProviderOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *ColorProviderOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *ColorProviderOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *ColorProviderOptions) Equals(other any) bool {
	y, ok := other.(*ColorProviderOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalString(x.id, y.id)))
}
func (x *ColorProviderOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	id, idOK := nullableProtocolStringValueHash(x.id)
	if !baseOK || !idOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *ColorProviderOptions) String() string { return dataString(x) }

// DocumentRangeFormattingOptions is dormant generated metadata.
// Source SHA-256 a8aae974bdbd820fffc8377d20a5450daae12830003c0f4b7b182a002e155388.
type DocumentRangeFormattingOptions struct {
	workDoneProgress *bool
}
func NewDocumentRangeFormattingOptions() *DocumentRangeFormattingOptions { return &DocumentRangeFormattingOptions{} }
func (x *DocumentRangeFormattingOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentRangeFormattingOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentRangeFormattingOptions) Equals(other any) bool {
	y, ok := other.(*DocumentRangeFormattingOptions)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress))
}
func (x *DocumentRangeFormattingOptions) HashCode() int32 { return workDoneOptionValueHash(x.workDoneProgress) }
func (x *DocumentRangeFormattingOptions) String() string { return dataString(x) }

// DocumentFormattingRegistrationOptions is dormant generated metadata.
// Source SHA-256 8a624732fd4363304d5fa56d0c3d929d17b1b38dfd03d4cdc5497062c5bdf758.
type DocumentFormattingRegistrationOptions struct {
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewDocumentFormattingRegistrationOptions() *DocumentFormattingRegistrationOptions { return &DocumentFormattingRegistrationOptions{} }
func (x *DocumentFormattingRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentFormattingRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentFormattingRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DocumentFormattingRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DocumentFormattingRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DocumentFormattingRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)))
}
func (x *DocumentFormattingRegistrationOptions) HashCode() int32 {
	h, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *DocumentFormattingRegistrationOptions) String() string { return dataString(x) }

// DocumentRangeFormattingRegistrationOptions is dormant generated metadata.
// Source SHA-256 83033a20c1ef92ad2a0b440c9fe3957ea23e3cbeb9e57531beb54b986808f76e.
type DocumentRangeFormattingRegistrationOptions struct {
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewDocumentRangeFormattingRegistrationOptions() *DocumentRangeFormattingRegistrationOptions { return &DocumentRangeFormattingRegistrationOptions{} }
func (x *DocumentRangeFormattingRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentRangeFormattingRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentRangeFormattingRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DocumentRangeFormattingRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DocumentRangeFormattingRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DocumentRangeFormattingRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)))
}
func (x *DocumentRangeFormattingRegistrationOptions) HashCode() int32 {
	h, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *DocumentRangeFormattingRegistrationOptions) String() string { return dataString(x) }

// HoverRegistrationOptions is dormant generated metadata.
// Source SHA-256 0bb266f5cbc1be36bd7ecad3a11395e7ed9926fb70e75f45b902445a866da6fb.
type HoverRegistrationOptions struct {
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewHoverRegistrationOptions() *HoverRegistrationOptions { return &HoverRegistrationOptions{} }
func (x *HoverRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *HoverRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *HoverRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *HoverRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *HoverRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*HoverRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)))
}
func (x *HoverRegistrationOptions) HashCode() int32 {
	h, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *HoverRegistrationOptions) String() string { return dataString(x) }

// ReferenceRegistrationOptions is dormant generated metadata.
// Source SHA-256 9a2313418a4701934e58f3898701934cfe77650203d10a6581dab0f044859c28.
type ReferenceRegistrationOptions struct {
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewReferenceRegistrationOptions() *ReferenceRegistrationOptions { return &ReferenceRegistrationOptions{} }
func (x *ReferenceRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *ReferenceRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *ReferenceRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *ReferenceRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *ReferenceRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*ReferenceRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)))
}
func (x *ReferenceRegistrationOptions) HashCode() int32 {
	h, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *ReferenceRegistrationOptions) String() string { return dataString(x) }

// DocumentHighlightRegistrationOptions is dormant generated metadata.
// Source SHA-256 1f153bdc4fefc520fa20fab1e987de8faaca9a76a82881ec12b6bcf21e4a74a1.
type DocumentHighlightRegistrationOptions struct {
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewDocumentHighlightRegistrationOptions() *DocumentHighlightRegistrationOptions { return &DocumentHighlightRegistrationOptions{} }
func (x *DocumentHighlightRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentHighlightRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentHighlightRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DocumentHighlightRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DocumentHighlightRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DocumentHighlightRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)))
}
func (x *DocumentHighlightRegistrationOptions) HashCode() int32 {
	h, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *DocumentHighlightRegistrationOptions) String() string { return dataString(x) }

// CodeLensRegistrationOptions is dormant generated metadata.
// Source SHA-256 948bb71b1fb48a1170949f466942ed4d3876b5fe97b70dc4b6b97156b4bec4b7.
type CodeLensRegistrationOptions struct {
	resolveProvider *bool
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewCodeLensRegistrationOptions(resolveProvider *bool) *CodeLensRegistrationOptions {
	return &CodeLensRegistrationOptions{resolveProvider: resolveProvider}
}
func (x *CodeLensRegistrationOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *CodeLensRegistrationOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *CodeLensRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *CodeLensRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *CodeLensRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *CodeLensRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *CodeLensRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*CodeLensRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalBoolean(x.resolveProvider, y.resolveProvider)))
}
func (x *CodeLensRegistrationOptions) HashCode() int32 {
	base, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return 31*base + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *CodeLensRegistrationOptions) String() string { return dataString(x) }

// DocumentLinkRegistrationOptions is dormant generated metadata.
// Source SHA-256 1218f951146181d502b0a7b2e050c742f8c3bbb13de05289ebffeb0837f3d157.
type DocumentLinkRegistrationOptions struct {
	resolveProvider *bool
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewDocumentLinkRegistrationOptions(resolveProvider *bool) *DocumentLinkRegistrationOptions {
	return &DocumentLinkRegistrationOptions{resolveProvider: resolveProvider}
}
func (x *DocumentLinkRegistrationOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *DocumentLinkRegistrationOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *DocumentLinkRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentLinkRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentLinkRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DocumentLinkRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DocumentLinkRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DocumentLinkRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalBoolean(x.resolveProvider, y.resolveProvider)))
}
func (x *DocumentLinkRegistrationOptions) HashCode() int32 {
	base, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return 31*base + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *DocumentLinkRegistrationOptions) String() string { return dataString(x) }

// DocumentSymbolRegistrationOptions is dormant generated metadata.
// Source SHA-256 0e37fbc280713645af2e41d5ab29c1844bf0610fbce6399cebff00433794ad03.
type DocumentSymbolRegistrationOptions struct {
	label *string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewDocumentSymbolRegistrationOptions(label *string) *DocumentSymbolRegistrationOptions {
	return &DocumentSymbolRegistrationOptions{label: label}
}
func (x *DocumentSymbolRegistrationOptions) GetLabel() *string { return x.label }
func (x *DocumentSymbolRegistrationOptions) SetLabel(value *string) { x.label = value }
func (x *DocumentSymbolRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DocumentSymbolRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DocumentSymbolRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DocumentSymbolRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DocumentSymbolRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DocumentSymbolRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) && equalProtocolOptionalString(x.label, y.label)))
}
func (x *DocumentSymbolRegistrationOptions) HashCode() int32 {
	base, baseOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	value, valueOK := nullableProtocolStringValueHash(x.label)
	if !baseOK || !valueOK {
		return dataHash(x)
	}
	return 31*base + value
}
func (x *DocumentSymbolRegistrationOptions) String() string { return dataString(x) }

// DefinitionRegistrationOptions is dormant generated metadata.
// Source SHA-256 ed67104085f8120501273d6bdad98f427f7b35054e6cdd593ee211e527421edd.
type DefinitionRegistrationOptions struct {
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewDefinitionRegistrationOptions() *DefinitionRegistrationOptions { return &DefinitionRegistrationOptions{} }
func (x *DefinitionRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *DefinitionRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *DefinitionRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DefinitionRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DefinitionRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DefinitionRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress)))
}
func (x *DefinitionRegistrationOptions) HashCode() int32 {
	h, ok := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *DefinitionRegistrationOptions) String() string { return dataString(x) }

// SignatureHelpRegistrationOptions is dormant metadata, not a request trigger.
// Source SHA-256 3c8987bbb8cbd8be5a77d2b4f47d40921e0843f0deea03761c8a9f4aefb23d47.
type SignatureHelpRegistrationOptions struct {
	triggerCharacters []string
	retriggerCharacters []string
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewSignatureHelpRegistrationOptions(triggerCharacters []string) *SignatureHelpRegistrationOptions {
	return &SignatureHelpRegistrationOptions{triggerCharacters: triggerCharacters}
}
func NewSignatureHelpRegistrationOptionsWithRetriggers(triggerCharacters, retriggerCharacters []string) *SignatureHelpRegistrationOptions {
	x := NewSignatureHelpRegistrationOptions(triggerCharacters)
	x.retriggerCharacters = retriggerCharacters
	return x
}
func (x *SignatureHelpRegistrationOptions) GetTriggerCharacters() []string { return x.triggerCharacters }
func (x *SignatureHelpRegistrationOptions) SetTriggerCharacters(value []string) { x.triggerCharacters = value }
func (x *SignatureHelpRegistrationOptions) GetRetriggerCharacters() []string { return x.retriggerCharacters }
func (x *SignatureHelpRegistrationOptions) SetRetriggerCharacters(value []string) { x.retriggerCharacters = value }
func (x *SignatureHelpRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *SignatureHelpRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *SignatureHelpRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *SignatureHelpRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *SignatureHelpRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*SignatureHelpRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolStringList(x.triggerCharacters, y.triggerCharacters) &&
		equalProtocolStringList(x.retriggerCharacters, y.retriggerCharacters)))
}
func (x *SignatureHelpRegistrationOptions) HashCode() int32 {
	base, bOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	trigger, tOK := protocolStringListValueHash(x.triggerCharacters)
	retrigger, rOK := protocolStringListValueHash(x.retriggerCharacters)
	if !bOK || !tOK || !rOK {
		return dataHash(x)
	}
	return 31*(31*base+trigger) + retrigger
}
func (x *SignatureHelpRegistrationOptions) String() string { return dataString(x) }

// CodeActionRegistrationOptions is dormant generated metadata.
// Source SHA-256 424d99fb5386ea137e7d41dc9ce42639dbf7c98066503bae7c551345b038061c.
// Value methods cover represented valid strings/lists, not nullable list entries.
type CodeActionRegistrationOptions struct {
	codeActionKinds []string
	resolveProvider *bool
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewCodeActionRegistrationOptions(codeActionKinds []string) *CodeActionRegistrationOptions {
	return &CodeActionRegistrationOptions{codeActionKinds: codeActionKinds}
}
func (x *CodeActionRegistrationOptions) GetCodeActionKinds() []string { return x.codeActionKinds }
func (x *CodeActionRegistrationOptions) SetCodeActionKinds(value []string) { x.codeActionKinds = value }
func (x *CodeActionRegistrationOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *CodeActionRegistrationOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *CodeActionRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *CodeActionRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *CodeActionRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *CodeActionRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *CodeActionRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*CodeActionRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolStringList(x.codeActionKinds, y.codeActionKinds) &&
		equalProtocolOptionalBoolean(x.resolveProvider, y.resolveProvider)))
}
func (x *CodeActionRegistrationOptions) HashCode() int32 {
	base, bOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	kinds, kOK := protocolStringListValueHash(x.codeActionKinds)
	if !bOK || !kOK {
		return dataHash(x)
	}
	return 31*(31*base+kinds) + nullableProtocolBooleanValueHash(x.resolveProvider)
}
func (x *CodeActionRegistrationOptions) String() string { return dataString(x) }

// TextDocumentRegistrationOptions is dormant descriptor metadata.
// Source SHA-256 559388788a3b0ccbc77e742357ffd4f39ca39db362e34191adc82a4c1e5170cb.
type TextDocumentRegistrationOptions struct {
	documentSelector []*DocumentFilter
}
func NewTextDocumentRegistrationOptions(documentSelector []*DocumentFilter) *TextDocumentRegistrationOptions {
	return &TextDocumentRegistrationOptions{documentSelector: documentSelector}
}
func (x *TextDocumentRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *TextDocumentRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *TextDocumentRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*TextDocumentRegistrationOptions)
	return ok && y != nil && (x == y || equalProtocolDocumentSelector(x.documentSelector, y.documentSelector))
}
func textDocumentRegistrationDescriptorValueHash(selector []*DocumentFilter) (int32, bool) {
	var list int32
	if selector != nil {
		list = 1
		for _, filter := range selector {
			var h int32
			if filter != nil {
				var ok bool
				h, ok = filter.representedValueHash()
				if !ok {
					return 0, false
				}
			}
			list = 31*list + h
		}
	}
	return 31 + list, true
}
func (x *TextDocumentRegistrationOptions) HashCode() int32 {
	h, ok := textDocumentRegistrationDescriptorValueHash(x.documentSelector)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *TextDocumentRegistrationOptions) String() string { return dataString(x) }

// DocumentOnTypeFormattingOptions is dormant descriptor metadata.
// Source SHA-256 ed6e1a5b63ac5d391dbfe4f18a9b02a01d0a281854a2300b8bcc699a21fadcdc.
type DocumentOnTypeFormattingOptions struct {
	firstTriggerCharacter *string
	moreTriggerCharacter []string
}
func NewDocumentOnTypeFormattingOptions(firstTriggerCharacter *string) *DocumentOnTypeFormattingOptions {
	// The original one-argument constructor directly assigns even nil.
	return &DocumentOnTypeFormattingOptions{firstTriggerCharacter: firstTriggerCharacter}
}
func NewDocumentOnTypeFormattingOptionsWithMore(firstTriggerCharacter *string, moreTriggerCharacter []string) *DocumentOnTypeFormattingOptions {
	x := &DocumentOnTypeFormattingOptions{}
	x.SetFirstTriggerCharacter(firstTriggerCharacter)
	x.moreTriggerCharacter = moreTriggerCharacter
	return x
}
func (x *DocumentOnTypeFormattingOptions) GetFirstTriggerCharacter() *string { return x.firstTriggerCharacter }
func (x *DocumentOnTypeFormattingOptions) SetFirstTriggerCharacter(value *string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: firstTriggerCharacter")
	}
	x.firstTriggerCharacter = value
}
func (x *DocumentOnTypeFormattingOptions) GetMoreTriggerCharacter() []string { return x.moreTriggerCharacter }
func (x *DocumentOnTypeFormattingOptions) SetMoreTriggerCharacter(value []string) { x.moreTriggerCharacter = value }
func (x *DocumentOnTypeFormattingOptions) Equals(other any) bool {
	y, ok := other.(*DocumentOnTypeFormattingOptions)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.firstTriggerCharacter, y.firstTriggerCharacter) &&
		equalProtocolStringList(x.moreTriggerCharacter, y.moreTriggerCharacter)))
}
func (x *DocumentOnTypeFormattingOptions) HashCode() int32 {
	first, fOK := nullableProtocolStringValueHash(x.firstTriggerCharacter)
	more, mOK := protocolStringListValueHash(x.moreTriggerCharacter)
	if !fOK || !mOK {
		return dataHash(x)
	}
	return 31*(31+first) + more
}
func (x *DocumentOnTypeFormattingOptions) String() string { return dataString(x) }

// DocumentOnTypeFormattingRegistrationOptions is dormant metadata, not a trigger.
// Source SHA-256 36c1b3a97b781ff132fa9c7089118b65ce5a6e64460c776dbc97660bfb79cac3.
type DocumentOnTypeFormattingRegistrationOptions struct {
	firstTriggerCharacter *string
	moreTriggerCharacter []string
	documentSelector []*DocumentFilter
}
func NewDocumentOnTypeFormattingRegistrationOptions(firstTriggerCharacter *string) *DocumentOnTypeFormattingRegistrationOptions {
	x := &DocumentOnTypeFormattingRegistrationOptions{}
	x.SetFirstTriggerCharacter(firstTriggerCharacter)
	return x
}
func NewDocumentOnTypeFormattingRegistrationOptionsWithMore(firstTriggerCharacter *string, moreTriggerCharacter []string) *DocumentOnTypeFormattingRegistrationOptions {
	x := NewDocumentOnTypeFormattingRegistrationOptions(firstTriggerCharacter)
	x.moreTriggerCharacter = moreTriggerCharacter
	return x
}
func (x *DocumentOnTypeFormattingRegistrationOptions) GetFirstTriggerCharacter() *string { return x.firstTriggerCharacter }
func (x *DocumentOnTypeFormattingRegistrationOptions) SetFirstTriggerCharacter(value *string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: firstTriggerCharacter")
	}
	x.firstTriggerCharacter = value
}
func (x *DocumentOnTypeFormattingRegistrationOptions) GetMoreTriggerCharacter() []string { return x.moreTriggerCharacter }
func (x *DocumentOnTypeFormattingRegistrationOptions) SetMoreTriggerCharacter(value []string) { x.moreTriggerCharacter = value }
func (x *DocumentOnTypeFormattingRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *DocumentOnTypeFormattingRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *DocumentOnTypeFormattingRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DocumentOnTypeFormattingRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalString(x.firstTriggerCharacter, y.firstTriggerCharacter) &&
		equalProtocolStringList(x.moreTriggerCharacter, y.moreTriggerCharacter)))
}
func (x *DocumentOnTypeFormattingRegistrationOptions) HashCode() int32 {
	base, bOK := textDocumentRegistrationDescriptorValueHash(x.documentSelector)
	first, fOK := nullableProtocolStringValueHash(x.firstTriggerCharacter)
	more, mOK := protocolStringListValueHash(x.moreTriggerCharacter)
	if !bOK || !fOK || !mOK {
		return dataHash(x)
	}
	return 31*(31*base+first) + more
}
func (x *DocumentOnTypeFormattingRegistrationOptions) String() string { return dataString(x) }

// TextDocumentSaveRegistrationOptions is dormant descriptor metadata.
// Source SHA-256 a9a0870f74d2b8dc75437fbec30ff0e9ec3e1fa149a97aee79507b963facde1b.
type TextDocumentSaveRegistrationOptions struct {
	includeText *bool
	documentSelector []*DocumentFilter
}
func NewTextDocumentSaveRegistrationOptions(includeText *bool) *TextDocumentSaveRegistrationOptions {
	return &TextDocumentSaveRegistrationOptions{includeText: includeText}
}
func (x *TextDocumentSaveRegistrationOptions) GetIncludeText() *bool { return x.includeText }
func (x *TextDocumentSaveRegistrationOptions) SetIncludeText(value *bool) { x.includeText = value }
func (x *TextDocumentSaveRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *TextDocumentSaveRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *TextDocumentSaveRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*TextDocumentSaveRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalBoolean(x.includeText, y.includeText)))
}
func (x *TextDocumentSaveRegistrationOptions) HashCode() int32 {
	base, ok := textDocumentRegistrationDescriptorValueHash(x.documentSelector)
	if !ok {
		return dataHash(x)
	}
	return 31*base + nullableProtocolBooleanValueHash(x.includeText)
}
func (x *TextDocumentSaveRegistrationOptions) String() string { return dataString(x) }

// StaticRegistrationOptions is dormant descriptor metadata.
// Source SHA-256 8e5e3546a8af9811b59bb714b4ebdc65313430c0ab42a271597fcd86017731c8.
type StaticRegistrationOptions struct {
	id *string
	documentSelector []*DocumentFilter
}
func NewStaticRegistrationOptions(id *string) *StaticRegistrationOptions {
	return &StaticRegistrationOptions{id: id}
}
func (x *StaticRegistrationOptions) GetId() *string { return x.id }
func (x *StaticRegistrationOptions) SetId(value *string) { x.id = value }
func (x *StaticRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *StaticRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *StaticRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*StaticRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) &&
		equalProtocolOptionalString(x.id, y.id)))
}
func (x *StaticRegistrationOptions) HashCode() int32 {
	base, bOK := textDocumentRegistrationDescriptorValueHash(x.documentSelector)
	id, iOK := nullableProtocolStringValueHash(x.id)
	if !bOK || !iOK {
		return dataHash(x)
	}
	return 31*base + id
}
func (x *StaticRegistrationOptions) String() string { return dataString(x) }

// TextDocumentChangeRegistrationOptions is dormant descriptor metadata.
// Source SHA-256 73856b338b8a6a2fc36f88453adc9624246287900be256cc262086671fbba7d0.
// A pointer distinguishes the original null from the legal None ordinal zero.
// Only constructors/accessors for represented enum values are covered, not enum
// identity hash or arbitrary native enum values.
type TextDocumentChangeRegistrationOptions struct {
	syncKind *TextDocumentSyncKindValue
	documentSelector []*DocumentFilter
}
func NewTextDocumentChangeRegistrationOptions(syncKind *TextDocumentSyncKindValue) *TextDocumentChangeRegistrationOptions {
	x := &TextDocumentChangeRegistrationOptions{}
	x.SetSyncKind(syncKind)
	return x
}
func (x *TextDocumentChangeRegistrationOptions) GetSyncKind() *TextDocumentSyncKindValue { return x.syncKind }
func (x *TextDocumentChangeRegistrationOptions) SetSyncKind(value *TextDocumentSyncKindValue) {
	if value == nil {
		throw(nullPointer, "Property must not be null: syncKind")
	}
	x.syncKind = value
}
func (x *TextDocumentChangeRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *TextDocumentChangeRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *TextDocumentChangeRegistrationOptions) String() string { return dataString(x) }

// TypeHierarchyPrepareParams retains dormant generated descriptor fields/accessors only.
// Source SHA-256 c71e6c4e17619af6e5d82bb07a71d900aef4b940f54ec50a3827f7d6707b34f9.
// No request is wired or issued.
type TypeHierarchyPrepareParams struct {
	workDoneToken *Either[string, int]
	textDocument *TextDocumentIdentifier
	position *Position
}
func NewTypeHierarchyPrepareParams(textDocument *TextDocumentIdentifier, position *Position) *TypeHierarchyPrepareParams {
	return &TypeHierarchyPrepareParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *TypeHierarchyPrepareParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *TypeHierarchyPrepareParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *TypeHierarchyPrepareParams) GetPosition() *Position { return x.position }
func (x *TypeHierarchyPrepareParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *TypeHierarchyPrepareParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *TypeHierarchyPrepareParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *TypeHierarchyPrepareParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *TypeHierarchyPrepareParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *TypeHierarchyPrepareParams) String() string { return dataString(x) }

// CallHierarchyPrepareParams retains dormant generated descriptor fields/accessors only.
// Source SHA-256 9020a9f252df765ec66b9144401de662a2a40b18529ea335ad4b3e5849cd7820.
// No request is wired or issued.
type CallHierarchyPrepareParams struct {
	workDoneToken *Either[string, int]
	textDocument *TextDocumentIdentifier
	position *Position
}
func NewCallHierarchyPrepareParams(textDocument *TextDocumentIdentifier, position *Position) *CallHierarchyPrepareParams {
	return &CallHierarchyPrepareParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *CallHierarchyPrepareParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *CallHierarchyPrepareParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *CallHierarchyPrepareParams) GetPosition() *Position { return x.position }
func (x *CallHierarchyPrepareParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *CallHierarchyPrepareParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *CallHierarchyPrepareParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *CallHierarchyPrepareParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *CallHierarchyPrepareParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *CallHierarchyPrepareParams) String() string { return dataString(x) }

// DocumentColorParams retains dormant generated descriptor fields/accessors only.
// Source SHA-256 5c0c47430996370d9325d932c864188882cbf74ae51934a53dcf9d5efd38051d.
// No request is wired or issued.
type DocumentColorParams struct {
	textDocument *TextDocumentIdentifier
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewDocumentColorParams(textDocument *TextDocumentIdentifier) *DocumentColorParams {
	return &DocumentColorParams{textDocument: required(textDocument, "textDocument")}
}
func (x *DocumentColorParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DocumentColorParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *DocumentColorParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DocumentColorParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DocumentColorParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DocumentColorParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *DocumentColorParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *DocumentColorParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *DocumentColorParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *DocumentColorParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *DocumentColorParams) String() string { return dataString(x) }

// Color is dormant generated component metadata, not a rendering operation.
// Source SHA-256 e89e242b20ba5344f29b886d16d1d44b6f271d7f8f4ddfbab6a65e1857f1a5e2.
type Color struct {
	red float64
	green float64
	blue float64
	alpha float64
}
func NewColor(red, green, blue, alpha float64) *Color {
	return &Color{red: red, green: green, blue: blue, alpha: alpha}
}
func (x *Color) GetRed() float64 { return x.red }
func (x *Color) SetRed(value float64) { x.red = value }
func (x *Color) GetGreen() float64 { return x.green }
func (x *Color) SetGreen(value float64) { x.green = value }
func (x *Color) GetBlue() float64 { return x.blue }
func (x *Color) SetBlue(value float64) { x.blue = value }
func (x *Color) GetAlpha() float64 { return x.alpha }
func (x *Color) SetAlpha(value float64) { x.alpha = value }

// The generated Color methods compare Java Double.doubleToLongBits, including
// canonical NaN and distinct signed zero. This helper is local to Color.
func colorComponentValueBits(value float64) uint64 {
	if math.IsNaN(value) {
		return 0x7ff8000000000000
	}
	return math.Float64bits(value)
}
func (x *Color) Equals(other any) bool {
	y, ok := other.(*Color)
	return ok && y != nil && (x == y || (colorComponentValueBits(x.red) == colorComponentValueBits(y.red) &&
		colorComponentValueBits(x.green) == colorComponentValueBits(y.green) &&
		colorComponentValueBits(x.blue) == colorComponentValueBits(y.blue) &&
		colorComponentValueBits(x.alpha) == colorComponentValueBits(y.alpha)))
}
func (x *Color) HashCode() int32 {
	result := int32(1)
	for _, value := range [...]float64{x.red, x.green, x.blue, x.alpha} {
		bits := colorComponentValueBits(value)
		result = 31*result + int32(bits ^ (bits >> 32))
	}
	return result
}
func (x *Color) String() string { return dataString(x) }

// ColorInformation is dormant generated descriptor metadata.
// Source SHA-256 35fefdc49cb31ec83e3e42564a35e9b454b0a9ab8fb8c2e555d8a5c80fb0a41b.
type ColorInformation struct {
	range_ *Range
	color *Color
}
func NewColorInformation(range_ *Range, color *Color) *ColorInformation {
	return &ColorInformation{range_: required(range_, "range"), color: required(color, "color")}
}
func (x *ColorInformation) GetRange() *Range { return x.range_ }
func (x *ColorInformation) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *ColorInformation) GetColor() *Color { return x.color }
func (x *ColorInformation) SetColor(value *Color) { x.color = required(value, "color") }
func (x *ColorInformation) Equals(other any) bool {
	y, ok := other.(*ColorInformation)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalRange(x.range_, y.range_) {
		return false
	}
	if x.color == nil {
		return y.color == nil
	}
	return x.color.Equals(y.color)
}
func (x *ColorInformation) HashCode() int32 {
	h, ok := nullableProtocolRangeValueHash(x.range_)
	if !ok {
		return dataHash(x)
	}
	result := 31*(31+h)
	if x.color != nil {
		result += x.color.HashCode()
	}
	return result
}
func (x *ColorInformation) String() string { return dataString(x) }

// ColorPresentation preserves dormant descriptor metadata only, not edits.
// Source SHA-256 3a9e54a14cf0cd29db449780e170ccd4594f2fd51fe2c630013dc777047bfe32.
// Nested value methods and codec integration are outside this scope.
type ColorPresentation struct {
	label *string
	textEdit *TextEdit
	additionalTextEdits []*TextEdit
}
func NewColorPresentation(label *string) *ColorPresentation {
	return &ColorPresentation{label: required(label, "label")}
}
func NewColorPresentationWithTextEdit(label *string, textEdit *TextEdit) *ColorPresentation {
	x := NewColorPresentation(label)
	x.textEdit = textEdit
	return x
}
func NewColorPresentationWithAdditionalTextEdits(label *string, textEdit *TextEdit, additionalTextEdits []*TextEdit) *ColorPresentation {
	x := NewColorPresentation(label)
	x.textEdit = textEdit
	x.additionalTextEdits = additionalTextEdits
	return x
}
func (x *ColorPresentation) GetLabel() *string { return x.label }
func (x *ColorPresentation) SetLabel(value *string) { x.label = required(value, "label") }
func (x *ColorPresentation) GetTextEdit() *TextEdit { return x.textEdit }
func (x *ColorPresentation) SetTextEdit(value *TextEdit) { x.textEdit = value }
func (x *ColorPresentation) GetAdditionalTextEdits() []*TextEdit { return x.additionalTextEdits }
func (x *ColorPresentation) SetAdditionalTextEdits(value []*TextEdit) { x.additionalTextEdits = value }
func (x *ColorPresentation) String() string { return dataString(x) }

// SemanticTokensDeltaParams is dormant descriptor metadata; no request is wired or issued.
// Source SHA-256 633865267f86b6531228a745de701e38eda622e772f3ac8acd0d7f4e369c5277.
type SemanticTokensDeltaParams struct {
	textDocument *TextDocumentIdentifier
	previousResultId *string
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewSemanticTokensDeltaParams(textDocument *TextDocumentIdentifier, previousResultId *string) *SemanticTokensDeltaParams {
	x := &SemanticTokensDeltaParams{textDocument: required(textDocument, "textDocument")}
	x.SetPreviousResultId(previousResultId)
	return x
}
func (x *SemanticTokensDeltaParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *SemanticTokensDeltaParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *SemanticTokensDeltaParams) GetPreviousResultId() *string { return x.previousResultId }
func (x *SemanticTokensDeltaParams) SetPreviousResultId(value *string) { x.previousResultId = required(value, "previousResultId") }
func (x *SemanticTokensDeltaParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *SemanticTokensDeltaParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *SemanticTokensDeltaParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *SemanticTokensDeltaParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *SemanticTokensDeltaParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *SemanticTokensDeltaParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *SemanticTokensDeltaParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *SemanticTokensDeltaParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *SemanticTokensDeltaParams) String() string { return dataString(x) }

// SemanticTokensRangeParams is dormant descriptor metadata; no request is wired or issued.
// Source SHA-256 8b4fdf3f4850a3cf4b1125c43017306d144dcbb8d4202e27c9c61c4d863667af.
type SemanticTokensRangeParams struct {
	textDocument *TextDocumentIdentifier
	range_ *Range
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewSemanticTokensRangeParams(textDocument *TextDocumentIdentifier, range_ *Range) *SemanticTokensRangeParams {
	x := &SemanticTokensRangeParams{textDocument: required(textDocument, "textDocument")}
	x.SetRange(range_)
	return x
}
func (x *SemanticTokensRangeParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *SemanticTokensRangeParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *SemanticTokensRangeParams) GetRange() *Range { return x.range_ }
func (x *SemanticTokensRangeParams) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *SemanticTokensRangeParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *SemanticTokensRangeParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *SemanticTokensRangeParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *SemanticTokensRangeParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *SemanticTokensRangeParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *SemanticTokensRangeParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *SemanticTokensRangeParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *SemanticTokensRangeParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *SemanticTokensRangeParams) String() string { return dataString(x) }

// SelectionRangeParams is dormant descriptor metadata; no request is wired or issued.
// Source SHA-256 e210c78b7ce4380a8f3a5643bd3a31449dc02c28bda60b85093b46023d74ab0f.
type SelectionRangeParams struct {
	textDocument *TextDocumentIdentifier
	positions []*Position
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewSelectionRangeParams(textDocument *TextDocumentIdentifier, positions []*Position) *SelectionRangeParams {
	x := &SelectionRangeParams{textDocument: required(textDocument, "textDocument")}
	x.SetPositions(positions)
	return x
}
func (x *SelectionRangeParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *SelectionRangeParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *SelectionRangeParams) GetPositions() []*Position { return x.positions }
func (x *SelectionRangeParams) SetPositions(value []*Position) {
	if value == nil {
		throw(nullPointer, "Property must not be null: positions")
	}
	x.positions = value
}
func (x *SelectionRangeParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *SelectionRangeParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *SelectionRangeParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *SelectionRangeParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *SelectionRangeParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *SelectionRangeParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *SelectionRangeParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *SelectionRangeParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *SelectionRangeParams) String() string { return dataString(x) }

// ColorPresentationParams is dormant descriptor metadata; no request is issued.
// Source SHA-256 497af33f6133b6d7b45a563a26a869ec7b14f594d3dd122454046eae29fbd028.
type ColorPresentationParams struct {
	textDocument *TextDocumentIdentifier
	color *Color
	range_ *Range
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewColorPresentationParams(textDocument *TextDocumentIdentifier, color *Color, range_ *Range) *ColorPresentationParams {
	return &ColorPresentationParams{textDocument: required(textDocument, "textDocument"), color: required(color, "color"), range_: required(range_, "range")}
}
func (x *ColorPresentationParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *ColorPresentationParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *ColorPresentationParams) GetColor() *Color { return x.color }
func (x *ColorPresentationParams) SetColor(value *Color) { x.color = required(value, "color") }
func (x *ColorPresentationParams) GetRange() *Range { return x.range_ }
func (x *ColorPresentationParams) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *ColorPresentationParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *ColorPresentationParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *ColorPresentationParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *ColorPresentationParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *ColorPresentationParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *ColorPresentationParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *ColorPresentationParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *ColorPresentationParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *ColorPresentationParams) String() string { return dataString(x) }

// WorkspaceSymbolParams is dormant descriptor metadata; no request is issued.
// Source SHA-256 648811aa404410e55512fad94ac93d634ffb64175bd3bd1443875fbcacce92ab.
type WorkspaceSymbolParams struct {
	query *string
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewWorkspaceSymbolParams(query *string) *WorkspaceSymbolParams {
	return &WorkspaceSymbolParams{query: required(query, "query")}
}
func (x *WorkspaceSymbolParams) GetQuery() *string { return x.query }
func (x *WorkspaceSymbolParams) SetQuery(value *string) { x.query = required(value, "query") }
func (x *WorkspaceSymbolParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *WorkspaceSymbolParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *WorkspaceSymbolParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *WorkspaceSymbolParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *WorkspaceSymbolParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *WorkspaceSymbolParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *WorkspaceSymbolParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *WorkspaceSymbolParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *WorkspaceSymbolParams) String() string { return dataString(x) }

// SelectionRange retains dormant generated recursive descriptor metadata.
// Source SHA-256 d6f73c5afb633f65087a0ff56dec1678a5e5494f72ba54e0410050dfa6411b71.
// Recursive value methods and codec are outside this scope.
type SelectionRange struct {
	range_ *Range
	parent *SelectionRange
}
func NewSelectionRange(range_ *Range, parent *SelectionRange) *SelectionRange {
	return &SelectionRange{range_: required(range_, "range"), parent: parent}
}
func (x *SelectionRange) GetRange() *Range { return x.range_ }
func (x *SelectionRange) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *SelectionRange) GetParent() *SelectionRange { return x.parent }
func (x *SelectionRange) SetParent(value *SelectionRange) { x.parent = value }
func (x *SelectionRange) String() string { return dataString(x) }

// SemanticTokensEdit is dormant generated descriptor metadata only.
// Source SHA-256 0657234ed1abb6cd304ba225f7a227112cad4bccd02e4828bf91acb4e1c9f642.
// Primitive values represent the Java Int domain. No edit is applied here.
type SemanticTokensEdit struct {
	start int
	deleteCount int
	data []int
}
func NewSemanticTokensEdit(start, deleteCount int, data []int) *SemanticTokensEdit {
	return &SemanticTokensEdit{start: start, deleteCount: deleteCount, data: data}
}
func (x *SemanticTokensEdit) GetStart() int { return x.start }
func (x *SemanticTokensEdit) SetStart(value int) { x.start = value }
func (x *SemanticTokensEdit) GetDeleteCount() int { return x.deleteCount }
func (x *SemanticTokensEdit) SetDeleteCount(value int) { x.deleteCount = value }
func (x *SemanticTokensEdit) GetData() []int { return x.data }
func (x *SemanticTokensEdit) SetData(value []int) { x.data = value }
func (x *SemanticTokensEdit) String() string { return dataString(x) }

// SemanticTokensDelta is dormant generated result metadata.
// Source SHA-256 3c5a439994dccda566409088225f017b95e1a258345f72d21688a26fbd3634f1.
type SemanticTokensDelta struct {
	resultId *string
	edits []*SemanticTokensEdit
}
func NewSemanticTokensDelta(edits []*SemanticTokensEdit) *SemanticTokensDelta {
	x := &SemanticTokensDelta{}
	x.SetEdits(edits)
	return x
}
func NewSemanticTokensDeltaWithResultId(edits []*SemanticTokensEdit, resultId *string) *SemanticTokensDelta {
	x := NewSemanticTokensDelta(edits)
	x.resultId = resultId
	return x
}
func (x *SemanticTokensDelta) GetResultId() *string { return x.resultId }
func (x *SemanticTokensDelta) SetResultId(value *string) { x.resultId = value }
func (x *SemanticTokensDelta) GetEdits() []*SemanticTokensEdit { return x.edits }
func (x *SemanticTokensDelta) SetEdits(value []*SemanticTokensEdit) {
	if value == nil {
		throw(nullPointer, "Property must not be null: edits")
	}
	x.edits = value
}
func (x *SemanticTokensDelta) String() string { return dataString(x) }

// SemanticTokensPartialResult is dormant generated result metadata.
// Source SHA-256 04b6d7a7468ec1092b9d63dcafc6b8d05d19da14c5f014e3338ce4f11364783c.
type SemanticTokensPartialResult struct {
	data []int
}
func NewSemanticTokensPartialResult(data []int) *SemanticTokensPartialResult {
	x := &SemanticTokensPartialResult{}
	x.SetData(data)
	return x
}
func (x *SemanticTokensPartialResult) GetData() []int { return x.data }
func (x *SemanticTokensPartialResult) SetData(value []int) {
	if value == nil {
		throw(nullPointer, "Property must not be null: data")
	}
	x.data = value
}
func (x *SemanticTokensPartialResult) String() string { return dataString(x) }

// SemanticTokensDeltaPartialResult is dormant generated result metadata.
// Source SHA-256 1c0f7a58982ee359aee3ec47ae29abc8005764c0f23c57adbc44e57453325adc.
// No result generation/delivery, edit application or codec integration here.
type SemanticTokensDeltaPartialResult struct {
	edits []*SemanticTokensEdit
}
func NewSemanticTokensDeltaPartialResult(edits []*SemanticTokensEdit) *SemanticTokensDeltaPartialResult {
	x := &SemanticTokensDeltaPartialResult{}
	x.SetEdits(edits)
	return x
}
func (x *SemanticTokensDeltaPartialResult) GetEdits() []*SemanticTokensEdit { return x.edits }
func (x *SemanticTokensDeltaPartialResult) SetEdits(value []*SemanticTokensEdit) {
	if value == nil {
		throw(nullPointer, "Property must not be null: edits")
	}
	x.edits = value
}
func (x *SemanticTokensDeltaPartialResult) String() string { return dataString(x) }

// The following value helpers are local to dormant semantic result records,
// for represented canonical Java int and non-null Integer list elements only.
func equalSemanticDescriptorData(left, right []int) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
func semanticDescriptorDataValueHash(data []int) (int32, bool) {
	if data == nil {
		return 0, true
	}
	result := int32(1)
	for _, value := range data {
		h, ok := nullableProtocolIntValueHash(&value)
		if !ok {
			return 0, false
		}
		result = 31*result + h
	}
	return result, true
}
func (x *SemanticTokensEdit) Equals(other any) bool {
	y, ok := other.(*SemanticTokensEdit)
	return ok && y != nil && (x == y || (x.start == y.start && x.deleteCount == y.deleteCount &&
		equalSemanticDescriptorData(x.data, y.data)))
}
func semanticDescriptorEditValueHash(x *SemanticTokensEdit) (int32, bool) {
	if x == nil {
		return 0, true
	}
	start, sOK := nullableProtocolIntValueHash(&x.start)
	count, cOK := nullableProtocolIntValueHash(&x.deleteCount)
	data, dOK := semanticDescriptorDataValueHash(x.data)
	return 31*(31*(31+start)+count) + data, sOK && cOK && dOK
}
func (x *SemanticTokensEdit) HashCode() int32 {
	h, ok := semanticDescriptorEditValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func equalSemanticDescriptorEdits(left, right []*SemanticTokensEdit) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, edit := range left {
		if edit == nil {
			if right[i] != nil {
				return false
			}
		} else if !edit.Equals(right[i]) {
			return false
		}
	}
	return true
}
func semanticDescriptorEditsValueHash(edits []*SemanticTokensEdit) (int32, bool) {
	if edits == nil {
		return 0, true
	}
	result := int32(1)
	for _, edit := range edits {
		h, ok := semanticDescriptorEditValueHash(edit)
		if !ok {
			return 0, false
		}
		result = 31*result + h
	}
	return result, true
}
func (x *SemanticTokensDelta) Equals(other any) bool {
	y, ok := other.(*SemanticTokensDelta)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.resultId, y.resultId) &&
		equalSemanticDescriptorEdits(x.edits, y.edits)))
}
func (x *SemanticTokensDelta) HashCode() int32 {
	id, iOK := nullableProtocolStringValueHash(x.resultId)
	edits, eOK := semanticDescriptorEditsValueHash(x.edits)
	if !iOK || !eOK {
		return dataHash(x)
	}
	return 31*(31+id) + edits
}
func (x *SemanticTokensPartialResult) Equals(other any) bool {
	y, ok := other.(*SemanticTokensPartialResult)
	return ok && y != nil && (x == y || equalSemanticDescriptorData(x.data, y.data))
}
func (x *SemanticTokensPartialResult) HashCode() int32 {
	h, ok := semanticDescriptorDataValueHash(x.data)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}
func (x *SemanticTokensDeltaPartialResult) Equals(other any) bool {
	y, ok := other.(*SemanticTokensDeltaPartialResult)
	return ok && y != nil && (x == y || equalSemanticDescriptorEdits(x.edits, y.edits))
}
func (x *SemanticTokensDeltaPartialResult) HashCode() int32 {
	h, ok := semanticDescriptorEditsValueHash(x.edits)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}

// TypeHierarchyItem is dormant generated descriptor metadata.
// Source SHA-256 abafbc6db6b2c8fd58b072fd260157cf4ee80b2c8b4a6bc7ea753bf64f78fe47.
// Metadata only; no lookup, opaque Object codec, enum identity values or service.
type TypeHierarchyItem struct {
	name *string
	detail *string
	kind SymbolKind
	tags []SymbolTag
	uri *string
	range_ *Range
	selectionRange *Range
	data any
}
func NewTypeHierarchyItem(name *string, kind SymbolKind, uri *string, range_ *Range, selectionRange *Range) *TypeHierarchyItem {
	x := &TypeHierarchyItem{}
	x.SetName(name)
	x.SetKind(kind)
	x.SetUri(uri)
	x.SetRange(range_)
	x.SetSelectionRange(selectionRange)
	return x
}
func NewTypeHierarchyItemWithDetail(name *string, kind SymbolKind, uri *string, range_ *Range, selectionRange *Range, detail *string) *TypeHierarchyItem {
	x := NewTypeHierarchyItem(name, kind, uri, range_, selectionRange)
	x.detail = detail
	return x
}
func (x *TypeHierarchyItem) GetName() *string { return x.name }
func (x *TypeHierarchyItem) SetName(value *string) { x.name = required(value, "name") }
func (x *TypeHierarchyItem) GetDetail() *string { return x.detail }
func (x *TypeHierarchyItem) SetDetail(value *string) { x.detail = value }
func (x *TypeHierarchyItem) GetKind() SymbolKind { return x.kind }
func (x *TypeHierarchyItem) SetKind(value SymbolKind) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: kind")
	}
	x.kind = value
}
func (x *TypeHierarchyItem) GetTags() []SymbolTag { return x.tags }
func (x *TypeHierarchyItem) SetTags(value []SymbolTag) { x.tags = value }
func (x *TypeHierarchyItem) GetUri() *string { return x.uri }
func (x *TypeHierarchyItem) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *TypeHierarchyItem) GetRange() *Range { return x.range_ }
func (x *TypeHierarchyItem) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *TypeHierarchyItem) GetSelectionRange() *Range { return x.selectionRange }
func (x *TypeHierarchyItem) SetSelectionRange(value *Range) { x.selectionRange = required(value, "selectionRange") }
func (x *TypeHierarchyItem) GetData() any { return x.data }
func (x *TypeHierarchyItem) SetData(value any) { x.data = value }
func (x *TypeHierarchyItem) String() string { return dataString(x) }

// CallHierarchyItem is dormant generated descriptor metadata.
// Source SHA-256 78e2ed7f408a3f7925e3b512279363281689e103d28894113efd9610a9eb7fc9.
// Metadata only; no lookup, opaque Object codec, enum identity values or service.
type CallHierarchyItem struct {
	name *string
	detail *string
	kind SymbolKind
	tags []SymbolTag
	uri *string
	range_ *Range
	selectionRange *Range
	data any
}
func NewCallHierarchyItem(name *string, kind SymbolKind, uri *string, range_ *Range, selectionRange *Range) *CallHierarchyItem {
	x := &CallHierarchyItem{}
	x.SetName(name)
	x.SetKind(kind)
	x.SetUri(uri)
	x.SetRange(range_)
	x.SetSelectionRange(selectionRange)
	return x
}
func (x *CallHierarchyItem) GetName() *string { return x.name }
func (x *CallHierarchyItem) SetName(value *string) { x.name = required(value, "name") }
func (x *CallHierarchyItem) GetDetail() *string { return x.detail }
func (x *CallHierarchyItem) SetDetail(value *string) { x.detail = value }
func (x *CallHierarchyItem) GetKind() SymbolKind { return x.kind }
func (x *CallHierarchyItem) SetKind(value SymbolKind) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: kind")
	}
	x.kind = value
}
func (x *CallHierarchyItem) GetTags() []SymbolTag { return x.tags }
func (x *CallHierarchyItem) SetTags(value []SymbolTag) { x.tags = value }
func (x *CallHierarchyItem) GetUri() *string { return x.uri }
func (x *CallHierarchyItem) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *CallHierarchyItem) GetRange() *Range { return x.range_ }
func (x *CallHierarchyItem) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *CallHierarchyItem) GetSelectionRange() *Range { return x.selectionRange }
func (x *CallHierarchyItem) SetSelectionRange(value *Range) { x.selectionRange = required(value, "selectionRange") }
func (x *CallHierarchyItem) GetData() any { return x.data }
func (x *CallHierarchyItem) SetData(value any) { x.data = value }
func (x *CallHierarchyItem) String() string { return dataString(x) }

// TypeHierarchySupertypesParams is dormant descriptor metadata.
// Source SHA-256 c97af087064ffa427d8e4937f97dd8dc373032d2ad73456fe872f5abeb55c06d.
// Nested value methods and codec are outside scope; no request is issued.
type TypeHierarchySupertypesParams struct {
	item *TypeHierarchyItem
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewTypeHierarchySupertypesParams(item *TypeHierarchyItem) *TypeHierarchySupertypesParams {
	return &TypeHierarchySupertypesParams{item: required(item, "item")}
}
func (x *TypeHierarchySupertypesParams) GetItem() *TypeHierarchyItem { return x.item }
func (x *TypeHierarchySupertypesParams) SetItem(value *TypeHierarchyItem) { x.item = required(value, "item") }
func (x *TypeHierarchySupertypesParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *TypeHierarchySupertypesParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *TypeHierarchySupertypesParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *TypeHierarchySupertypesParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *TypeHierarchySupertypesParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *TypeHierarchySupertypesParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *TypeHierarchySupertypesParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *TypeHierarchySupertypesParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *TypeHierarchySupertypesParams) String() string { return dataString(x) }

// TypeHierarchySubtypesParams is dormant descriptor metadata.
// Source SHA-256 525880a838bd66db649e7a8d9ba1dd6c87d9ce214aa1218bf64bc79566a2767b.
// Nested value methods and codec are outside scope; no request is issued.
type TypeHierarchySubtypesParams struct {
	item *TypeHierarchyItem
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewTypeHierarchySubtypesParams(item *TypeHierarchyItem) *TypeHierarchySubtypesParams {
	return &TypeHierarchySubtypesParams{item: required(item, "item")}
}
func (x *TypeHierarchySubtypesParams) GetItem() *TypeHierarchyItem { return x.item }
func (x *TypeHierarchySubtypesParams) SetItem(value *TypeHierarchyItem) { x.item = required(value, "item") }
func (x *TypeHierarchySubtypesParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *TypeHierarchySubtypesParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *TypeHierarchySubtypesParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *TypeHierarchySubtypesParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *TypeHierarchySubtypesParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *TypeHierarchySubtypesParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *TypeHierarchySubtypesParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *TypeHierarchySubtypesParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *TypeHierarchySubtypesParams) String() string { return dataString(x) }

// CallHierarchyIncomingCallsParams is dormant descriptor metadata.
// Source SHA-256 c88eea2c1150e1ff32eb9f0c8dc3f9cd372bd84c3c45dd1fe9b27350a09639c9.
// Nested value methods and codec are outside scope; no request is issued.
type CallHierarchyIncomingCallsParams struct {
	item *CallHierarchyItem
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewCallHierarchyIncomingCallsParams(item *CallHierarchyItem) *CallHierarchyIncomingCallsParams {
	return &CallHierarchyIncomingCallsParams{item: required(item, "item")}
}
func (x *CallHierarchyIncomingCallsParams) GetItem() *CallHierarchyItem { return x.item }
func (x *CallHierarchyIncomingCallsParams) SetItem(value *CallHierarchyItem) { x.item = required(value, "item") }
func (x *CallHierarchyIncomingCallsParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *CallHierarchyIncomingCallsParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *CallHierarchyIncomingCallsParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *CallHierarchyIncomingCallsParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *CallHierarchyIncomingCallsParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *CallHierarchyIncomingCallsParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *CallHierarchyIncomingCallsParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *CallHierarchyIncomingCallsParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *CallHierarchyIncomingCallsParams) String() string { return dataString(x) }

// CallHierarchyOutgoingCallsParams is dormant descriptor metadata.
// Source SHA-256 e5520f2034a9fa29bb5d3b842e96c5fb79f57b8b572c84a84b48695214c4d458.
// Nested value methods and codec are outside scope; no request is issued.
type CallHierarchyOutgoingCallsParams struct {
	item *CallHierarchyItem
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewCallHierarchyOutgoingCallsParams(item *CallHierarchyItem) *CallHierarchyOutgoingCallsParams {
	return &CallHierarchyOutgoingCallsParams{item: required(item, "item")}
}
func (x *CallHierarchyOutgoingCallsParams) GetItem() *CallHierarchyItem { return x.item }
func (x *CallHierarchyOutgoingCallsParams) SetItem(value *CallHierarchyItem) { x.item = required(value, "item") }
func (x *CallHierarchyOutgoingCallsParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *CallHierarchyOutgoingCallsParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *CallHierarchyOutgoingCallsParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *CallHierarchyOutgoingCallsParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *CallHierarchyOutgoingCallsParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *CallHierarchyOutgoingCallsParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *CallHierarchyOutgoingCallsParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *CallHierarchyOutgoingCallsParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *CallHierarchyOutgoingCallsParams) String() string { return dataString(x) }

// CallHierarchyIncomingCall is dormant result metadata.
// Source SHA-256 ad03f2c4fd94358478487dcf3515ab6ddbd7752bdbd75878968477c00010180f.
// Nested value/codec methods and call-graph computation are outside scope.
type CallHierarchyIncomingCall struct {
	from *CallHierarchyItem
	fromRanges []*Range
}
func NewCallHierarchyIncomingCall(from *CallHierarchyItem, fromRanges []*Range) *CallHierarchyIncomingCall {
	x := &CallHierarchyIncomingCall{from: required(from, "from")}
	x.SetFromRanges(fromRanges)
	return x
}
func (x *CallHierarchyIncomingCall) GetFrom() *CallHierarchyItem { return x.from }
func (x *CallHierarchyIncomingCall) SetFrom(value *CallHierarchyItem) { x.from = required(value, "from") }
func (x *CallHierarchyIncomingCall) GetFromRanges() []*Range { return x.fromRanges }
func (x *CallHierarchyIncomingCall) SetFromRanges(value []*Range) {
	if value == nil {
		throw(nullPointer, "Property must not be null: fromRanges")
	}
	x.fromRanges = value
}
func (x *CallHierarchyIncomingCall) String() string { return dataString(x) }

// CallHierarchyOutgoingCall is dormant result metadata.
// Source SHA-256 5781ec608430588d35ab5e40f6f55055260c72ae2aba3450c077ee680ed9c7a7.
// Nested value/codec methods and call-graph computation are outside scope.
type CallHierarchyOutgoingCall struct {
	to *CallHierarchyItem
	fromRanges []*Range
}
func NewCallHierarchyOutgoingCall(to *CallHierarchyItem, fromRanges []*Range) *CallHierarchyOutgoingCall {
	x := &CallHierarchyOutgoingCall{to: required(to, "to")}
	x.SetFromRanges(fromRanges)
	return x
}
func (x *CallHierarchyOutgoingCall) GetTo() *CallHierarchyItem { return x.to }
func (x *CallHierarchyOutgoingCall) SetTo(value *CallHierarchyItem) { x.to = required(value, "to") }
func (x *CallHierarchyOutgoingCall) GetFromRanges() []*Range { return x.fromRanges }
func (x *CallHierarchyOutgoingCall) SetFromRanges(value []*Range) {
	if value == nil {
		throw(nullPointer, "Property must not be null: fromRanges")
	}
	x.fromRanges = value
}
func (x *CallHierarchyOutgoingCall) String() string { return dataString(x) }

// WorkspaceSymbolLocation is dormant generated location metadata.
// Source SHA-256 6022f0184798ef64fe842da83f748355d3ba7f9000bee2b3d44b055a20bebda4.
type WorkspaceSymbolLocation struct {
	uri *string
}
func NewWorkspaceSymbolLocation(uri *string) *WorkspaceSymbolLocation {
	return &WorkspaceSymbolLocation{uri: required(uri, "uri")}
}
func (x *WorkspaceSymbolLocation) GetUri() *string { return x.uri }
func (x *WorkspaceSymbolLocation) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *WorkspaceSymbolLocation) Equals(other any) bool {
	y, ok := other.(*WorkspaceSymbolLocation)
	return ok && y != nil && (x == y || equalProtocolOptionalString(x.uri, y.uri))
}
func (x *WorkspaceSymbolLocation) HashCode() int32 {
	h, ok := nullableProtocolStringValueHash(x.uri)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}
func (x *WorkspaceSymbolLocation) String() string { return dataString(x) }

// WorkspaceSymbol is dormant generated descriptor metadata.
// Source SHA-256 dc6462815e2e74cf29ce435da5c4a8a522641782047dabedfbdc22f2f3195e5a.
// Direct location union metadata only; the original location type adapter,
// opaque data codec/value and enum identity value methods are outside scope.
type WorkspaceSymbol struct {
	name *string
	kind SymbolKind
	tags []SymbolTag
	location *Either[*Location, *WorkspaceSymbolLocation]
	containerName *string
	data any
}
func NewWorkspaceSymbol(name *string, kind SymbolKind, location *Either[*Location, *WorkspaceSymbolLocation]) *WorkspaceSymbol {
	x := &WorkspaceSymbol{}
	x.SetName(name)
	x.SetKind(kind)
	x.SetLocation(location)
	return x
}
func NewWorkspaceSymbolWithContainerName(name *string, kind SymbolKind, location *Either[*Location, *WorkspaceSymbolLocation], containerName *string) *WorkspaceSymbol {
	x := NewWorkspaceSymbol(name, kind, location)
	x.containerName = containerName
	return x
}
func (x *WorkspaceSymbol) GetName() *string { return x.name }
func (x *WorkspaceSymbol) SetName(value *string) { x.name = required(value, "name") }
func (x *WorkspaceSymbol) GetKind() SymbolKind { return x.kind }
func (x *WorkspaceSymbol) SetKind(value SymbolKind) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: kind")
	}
	x.kind = value
}
func (x *WorkspaceSymbol) GetTags() []SymbolTag { return x.tags }
func (x *WorkspaceSymbol) SetTags(value []SymbolTag) { x.tags = value }
func (x *WorkspaceSymbol) GetLocation() *Either[*Location, *WorkspaceSymbolLocation] { return x.location }
func (x *WorkspaceSymbol) SetLocation(value *Either[*Location, *WorkspaceSymbolLocation]) { x.location = required(value, "location") }
func (x *WorkspaceSymbol) GetContainerName() *string { return x.containerName }
func (x *WorkspaceSymbol) SetContainerName(value *string) { x.containerName = value }
func (x *WorkspaceSymbol) GetData() any { return x.data }
func (x *WorkspaceSymbol) SetData(value any) { x.data = value }
func (x *WorkspaceSymbol) String() string { return dataString(x) }

// WorkDoneProgressKindValue retains the three nominal generated symbols.
// Original copyright (c) 2020 TypeFox and others, EPL-2.0 OR BSD-3-Clause.
// Source SHA-256 d409471c6317d7d4d917696024e31386187c3ece3b3e3f88696f870ba377f789.
// This is descriptor identity only, not a codec or progress implementation.
type WorkDoneProgressKindValue int
const (
	WorkDoneProgressKindBegin WorkDoneProgressKindValue = iota
	WorkDoneProgressKindReport
	WorkDoneProgressKindEnd
)

// WorkDoneProgressNotification is a dormant metadata interface.
// Source SHA-256 3332042e29f4403f58478a09883df2f678af87e7ad6733443d687c9520a506ac.
type WorkDoneProgressNotification interface {
	GetKind() WorkDoneProgressKindValue
}

// WorkDoneProgressBegin is dormant metadata, not a notification.
// Source SHA-256 4f2eeed75b0aece16d7c6b9fc616e00ff7078661c7065db8aab8f1d4339fa00a.
type WorkDoneProgressBegin struct {
	title *string
	cancellable *bool
	message *string
	percentage *int
}
func NewWorkDoneProgressBegin() *WorkDoneProgressBegin { return &WorkDoneProgressBegin{} }
func (x *WorkDoneProgressBegin) GetKind() WorkDoneProgressKindValue { return WorkDoneProgressKindBegin }
func (x *WorkDoneProgressBegin) GetTitle() *string { return x.title }
func (x *WorkDoneProgressBegin) SetTitle(value *string) { x.title = required(value, "title") }
func (x *WorkDoneProgressBegin) GetCancellable() *bool { return x.cancellable }
func (x *WorkDoneProgressBegin) SetCancellable(value *bool) { x.cancellable = value }
func (x *WorkDoneProgressBegin) GetMessage() *string { return x.message }
func (x *WorkDoneProgressBegin) SetMessage(value *string) { x.message = value }
func (x *WorkDoneProgressBegin) GetPercentage() *int { return x.percentage }
func (x *WorkDoneProgressBegin) SetPercentage(value *int) { x.percentage = value }
func (x *WorkDoneProgressBegin) String() string { return dataString(x) }

// WorkDoneProgressReport is dormant metadata.
// Source SHA-256 f696b732e541f54fee80ef0efbb37da2858c7d5b128531d59ded97e2349fac74.
type WorkDoneProgressReport struct {
	cancellable *bool
	message *string
	percentage *int
}
func NewWorkDoneProgressReport() *WorkDoneProgressReport { return &WorkDoneProgressReport{} }
func (x *WorkDoneProgressReport) GetKind() WorkDoneProgressKindValue { return WorkDoneProgressKindReport }
func (x *WorkDoneProgressReport) GetCancellable() *bool { return x.cancellable }
func (x *WorkDoneProgressReport) SetCancellable(value *bool) { x.cancellable = value }
func (x *WorkDoneProgressReport) GetMessage() *string { return x.message }
func (x *WorkDoneProgressReport) SetMessage(value *string) { x.message = value }
func (x *WorkDoneProgressReport) GetPercentage() *int { return x.percentage }
func (x *WorkDoneProgressReport) SetPercentage(value *int) { x.percentage = value }
func (x *WorkDoneProgressReport) String() string { return dataString(x) }

// WorkDoneProgressEnd is dormant metadata only.
// Source SHA-256 03bd4476c5afbc61cdb25efb7c8e3cb0eedf4491f937c1929d82c6c862e7c39f.
// Codec, delivery and cancellation are outside this scope.
type WorkDoneProgressEnd struct {
	message *string
}
func NewWorkDoneProgressEnd() *WorkDoneProgressEnd { return &WorkDoneProgressEnd{} }
func (x *WorkDoneProgressEnd) GetKind() WorkDoneProgressKindValue { return WorkDoneProgressKindEnd }
func (x *WorkDoneProgressEnd) GetMessage() *string { return x.message }
func (x *WorkDoneProgressEnd) SetMessage(value *string) { x.message = value }
func (x *WorkDoneProgressEnd) String() string { return dataString(x) }

// These nominal value methods apply only to dormant descriptor values with
// represented valid strings and canonical Java Int percentages.
func equalProgressDescriptorPercentage(left, right *int) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
func (x *WorkDoneProgressBegin) Equals(other any) bool {
	y, ok := other.(*WorkDoneProgressBegin)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.title, y.title) &&
		equalProtocolOptionalBoolean(x.cancellable, y.cancellable) &&
		equalProtocolOptionalString(x.message, y.message) &&
		equalProgressDescriptorPercentage(x.percentage, y.percentage)))
}
func (x *WorkDoneProgressBegin) HashCode() int32 {
	title, tOK := nullableProtocolStringValueHash(x.title)
	message, mOK := nullableProtocolStringValueHash(x.message)
	percentage, pOK := nullableProtocolIntValueHash(x.percentage)
	if !tOK || !mOK || !pOK {
		return dataHash(x)
	}
	return 31*(31*(31*(31+title)+nullableProtocolBooleanValueHash(x.cancellable))+message) + percentage
}
func (x *WorkDoneProgressReport) Equals(other any) bool {
	y, ok := other.(*WorkDoneProgressReport)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.cancellable, y.cancellable) &&
		equalProtocolOptionalString(x.message, y.message) &&
		equalProgressDescriptorPercentage(x.percentage, y.percentage)))
}
func (x *WorkDoneProgressReport) HashCode() int32 {
	message, mOK := nullableProtocolStringValueHash(x.message)
	percentage, pOK := nullableProtocolIntValueHash(x.percentage)
	if !mOK || !pOK {
		return dataHash(x)
	}
	return 31*(31*(31+nullableProtocolBooleanValueHash(x.cancellable))+message) + percentage
}
func (x *WorkDoneProgressEnd) Equals(other any) bool {
	y, ok := other.(*WorkDoneProgressEnd)
	return ok && y != nil && (x == y || equalProtocolOptionalString(x.message, y.message))
}
func (x *WorkDoneProgressEnd) HashCode() int32 {
	h, ok := nullableProtocolStringValueHash(x.message)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}

// LogTraceParams is dormant generated metadata, not a log or notification.
// Source SHA-256 0acb18e3203250f9f9d539d984ab618e3a6df210c86ab2cbacf763180f9f9944.
type LogTraceParams struct {
	message *string
	verbose *string
}
func NewLogTraceParams(message *string) *LogTraceParams {
	return &LogTraceParams{message: required(message, "message")}
}
func NewLogTraceParamsWithVerbose(message, verbose *string) *LogTraceParams {
	return &LogTraceParams{message: required(message, "message"), verbose: verbose}
}
func (x *LogTraceParams) GetMessage() *string { return x.message }
func (x *LogTraceParams) SetMessage(value *string) { x.message = required(value, "message") }
func (x *LogTraceParams) GetVerbose() *string { return x.verbose }
func (x *LogTraceParams) SetVerbose(value *string) { x.verbose = value }
func (x *LogTraceParams) Equals(other any) bool {
	y, ok := other.(*LogTraceParams)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.message, y.message) &&
		equalProtocolOptionalString(x.verbose, y.verbose)))
}
func (x *LogTraceParams) HashCode() int32 {
	message, mOK := nullableProtocolStringValueHash(x.message)
	verbose, vOK := nullableProtocolStringValueHash(x.verbose)
	if !mOK || !vOK {
		return dataHash(x)
	}
	return 31*(31+message) + verbose
}
func (x *LogTraceParams) String() string { return dataString(x) }

// MessageType is dormant generated numeric metadata.
// Source SHA-256 0ce26fe0e464a41ac8e1c5e1bdbdbdb308a234228ec947c4af3686935f671a02.
// Only valid represented constants and checked forValue/getValue are qualified.
type MessageType int
const (
	MessageType_Error MessageType = 1
	MessageType_Warning MessageType = 2
	MessageType_Info MessageType = 3
	MessageType_Log MessageType = 4
)
func MessageType_ForValue(value int) MessageType {
	return MessageType(checkedValue([]string{"Error", "Warning", "Info", "Log"}, value))
}
func (v MessageType) GetValue() int { return int(v) }
func (v MessageType) String() string { return enumName([]string{"Error", "Warning", "Info", "Log"}, int(v)) }

// MessageActionItem is dormant title metadata, not an action.
// Source SHA-256 e786bdb1752f086e17babb9474099261d6ac8be698c07b2a800e52d348cb323d.
type MessageActionItem struct {
	title *string
}
func NewMessageActionItem(title *string) *MessageActionItem {
	return &MessageActionItem{title: required(title, "title")}
}
func (x *MessageActionItem) GetTitle() *string { return x.title }
func (x *MessageActionItem) SetTitle(value *string) { x.title = required(value, "title") }
func (x *MessageActionItem) Equals(other any) bool {
	y, ok := other.(*MessageActionItem)
	return ok && y != nil && (x == y || equalProtocolOptionalString(x.title, y.title))
}
func (x *MessageActionItem) HashCode() int32 {
	h, ok := nullableProtocolStringValueHash(x.title)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}
func (x *MessageActionItem) String() string { return dataString(x) }

// MessageParams is dormant descriptor metadata; no notification is sent.
// Source SHA-256 14bec6d0543b9309f11ea489a219fb552cb0f989867a3de0f641c9e1307613fc.
// Enum identity value methods, codec and transport are outside scope.
type MessageParams struct {
	type_ MessageType
	message *string
}
func NewMessageParams(type_ MessageType, message *string) *MessageParams {
	x := &MessageParams{}
	x.SetType(type_)
	x.SetMessage(message)
	return x
}
func (x *MessageParams) GetType() MessageType { return x.type_ }
func (x *MessageParams) SetType(value MessageType) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: type")
	}
	x.type_ = value
}
func (x *MessageParams) GetMessage() *string { return x.message }
func (x *MessageParams) SetMessage(value *string) { x.message = required(value, "message") }
func (x *MessageParams) String() string { return dataString(x) }

// WorkspaceFoldersOptions is dormant metadata, not a registration.
// Source SHA-256 2ec7ac3028ae2c421d46ecc018fd740ed7f95064ffd44772a39768532e52462d.
type WorkspaceFoldersOptions struct {
	supported *bool
	changeNotifications *Either[string, bool]
}
func NewWorkspaceFoldersOptions() *WorkspaceFoldersOptions { return &WorkspaceFoldersOptions{} }
func (x *WorkspaceFoldersOptions) GetSupported() *bool { return x.supported }
func (x *WorkspaceFoldersOptions) SetSupported(value *bool) { x.supported = value }
func (x *WorkspaceFoldersOptions) GetChangeNotifications() *Either[string, bool] { return x.changeNotifications }
func (x *WorkspaceFoldersOptions) SetChangeNotifications(value *Either[string, bool]) { x.changeNotifications = value }
func (x *WorkspaceFoldersOptions) SetChangeNotificationsString(value *string) {
	if value == nil {
		x.changeNotifications = nil
		return
	}
	x.changeNotifications = EitherForLeft[string, bool](*value)
}
func (x *WorkspaceFoldersOptions) SetChangeNotificationsBoolean(value *bool) {
	if value == nil {
		x.changeNotifications = nil
		return
	}
	x.changeNotifications = EitherForRight[string, bool](*value)
}
func (x *WorkspaceFoldersOptions) String() string { return dataString(x) }

// WorkspaceFoldersChangeEvent is dormant descriptor metadata.
// Source SHA-256 893229e9ec5e20bde643f94dcd3e32ac7b343f37fe963acebfd74cc631554e6b.
// No folder is actually opened, added, removed or accessed.
type WorkspaceFoldersChangeEvent struct {
	added []*WorkspaceFolder
	removed []*WorkspaceFolder
}
func NewWorkspaceFoldersChangeEvent(added, removed []*WorkspaceFolder) *WorkspaceFoldersChangeEvent {
	x := &WorkspaceFoldersChangeEvent{}
	x.SetAdded(added)
	x.SetRemoved(removed)
	return x
}
func NewEmptyWorkspaceFoldersChangeEvent() *WorkspaceFoldersChangeEvent {
	return NewWorkspaceFoldersChangeEvent(make([]*WorkspaceFolder, 0), make([]*WorkspaceFolder, 0))
}
func (x *WorkspaceFoldersChangeEvent) GetAdded() []*WorkspaceFolder { return x.added }
func (x *WorkspaceFoldersChangeEvent) SetAdded(value []*WorkspaceFolder) {
	if value == nil {
		throw(nullPointer, "Property must not be null: added")
	}
	x.added = value
}
func (x *WorkspaceFoldersChangeEvent) GetRemoved() []*WorkspaceFolder { return x.removed }
func (x *WorkspaceFoldersChangeEvent) SetRemoved(value []*WorkspaceFolder) {
	if value == nil {
		throw(nullPointer, "Property must not be null: removed")
	}
	x.removed = value
}
func (x *WorkspaceFoldersChangeEvent) String() string { return dataString(x) }

// DidChangeWorkspaceFoldersParams is dormant generated descriptor metadata.
// Source SHA-256 d9797af4bebce8bbd6094564a9e7f7cafb4fad58a699a2b369831412d60ea72a.
// No event is handled or emitted; codec integration is held.
type DidChangeWorkspaceFoldersParams struct {
	event *WorkspaceFoldersChangeEvent
}
func NewDidChangeWorkspaceFoldersParams(event *WorkspaceFoldersChangeEvent) *DidChangeWorkspaceFoldersParams {
	return &DidChangeWorkspaceFoldersParams{event: required(event, "event")}
}
func (x *DidChangeWorkspaceFoldersParams) GetEvent() *WorkspaceFoldersChangeEvent { return x.event }
func (x *DidChangeWorkspaceFoldersParams) SetEvent(value *WorkspaceFoldersChangeEvent) { x.event = required(value, "event") }
func (x *DidChangeWorkspaceFoldersParams) String() string { return dataString(x) }

// Local value operations for the dormant workspace folder descriptors.
// Only legal selected non-null String/Boolean Either alternatives and
// represented valid strings are qualified; no shared Either/codec changes.
func equalWorkspaceFolderNotificationValue(left, right *Either[string, bool]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if left.isRight {
		return left.right == right.right
	}
	return left.left == right.left
}
func workspaceFolderNotificationValueHash(value *Either[string, bool]) (int32, bool) {
	if value == nil {
		return 0, true
	}
	if value.isRight {
		return nullableProtocolBooleanValueHash(&value.right), true
	}
	return nullableProtocolStringValueHash(&value.left)
}
func (x *WorkspaceFoldersOptions) Equals(other any) bool {
	y, ok := other.(*WorkspaceFoldersOptions)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.supported, y.supported) &&
		equalWorkspaceFolderNotificationValue(x.changeNotifications, y.changeNotifications)))
}
func (x *WorkspaceFoldersOptions) HashCode() int32 {
	h, ok := workspaceFolderNotificationValueHash(x.changeNotifications)
	if !ok {
		return dataHash(x)
	}
	return 31*(31+nullableProtocolBooleanValueHash(x.supported)) + h
}
func equalWorkspaceFolderDescriptorList(left, right []*WorkspaceFolder) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, folder := range left {
		other := right[i]
		if folder == nil || other == nil {
			if folder != nil || other != nil {
				return false
			}
		} else if folder != other && (!equalProtocolOptionalString(folder.uri, other.uri) ||
			!equalProtocolOptionalString(folder.name, other.name)) {
			return false
		}
	}
	return true
}
func workspaceFolderDescriptorListValueHash(folders []*WorkspaceFolder) (int32, bool) {
	if folders == nil {
		return 0, true
	}
	result := int32(1)
	for _, folder := range folders {
		var h int32
		if folder != nil {
			uri, uOK := nullableProtocolStringValueHash(folder.uri)
			name, nOK := nullableProtocolStringValueHash(folder.name)
			if !uOK || !nOK {
				return 0, false
			}
			h = 31*(31+uri) + name
		}
		result = 31*result + h
	}
	return result, true
}
func (x *WorkspaceFoldersChangeEvent) Equals(other any) bool {
	y, ok := other.(*WorkspaceFoldersChangeEvent)
	return ok && y != nil && (x == y || (equalWorkspaceFolderDescriptorList(x.added, y.added) &&
		equalWorkspaceFolderDescriptorList(x.removed, y.removed)))
}
func workspaceFolderEventValueHash(event *WorkspaceFoldersChangeEvent) (int32, bool) {
	if event == nil {
		return 0, true
	}
	added, aOK := workspaceFolderDescriptorListValueHash(event.added)
	removed, rOK := workspaceFolderDescriptorListValueHash(event.removed)
	return 31*(31+added) + removed, aOK && rOK
}
func (x *WorkspaceFoldersChangeEvent) HashCode() int32 {
	h, ok := workspaceFolderEventValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *DidChangeWorkspaceFoldersParams) Equals(other any) bool {
	y, ok := other.(*DidChangeWorkspaceFoldersParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.event == nil {
		return y.event == nil
	}
	return x.event.Equals(y.event)
}
func (x *DidChangeWorkspaceFoldersParams) HashCode() int32 {
	h, ok := workspaceFolderEventValueHash(x.event)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}

// TextDocumentPositionParams is the dormant concrete generated base descriptor.
// Source SHA-256 c06d366233a51f04142d9ff51d36a7315cc58bed846c855e0ca0d554f3e14c47.
// Existing flattened translated derived records are untouched.
type TextDocumentPositionParams struct {
	textDocument *TextDocumentIdentifier
	position *Position
}
func NewTextDocumentPositionParams(textDocument *TextDocumentIdentifier, position *Position) *TextDocumentPositionParams {
	return &TextDocumentPositionParams{textDocument: required(textDocument, "textDocument"), position: required(position, "position")}
}
func (x *TextDocumentPositionParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *TextDocumentPositionParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *TextDocumentPositionParams) GetPosition() *Position { return x.position }
func (x *TextDocumentPositionParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *TextDocumentPositionParams) Equals(other any) bool {
	y, ok := other.(*TextDocumentPositionParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.textDocument == nil || y.textDocument == nil {
		if x.textDocument != nil || y.textDocument != nil {
			return false
		}
	} else if !x.textDocument.Equals(y.textDocument) {
		return false
	}
	if x.position == nil {
		return y.position == nil
	}
	return x.position.Equals(y.position)
}
func (x *TextDocumentPositionParams) HashCode() int32 {
	document, dOK := protocolDocumentIdentifierValueHash(x.textDocument)
	var position int32
	pOK := true
	if x.position != nil {
		h, ok := x.position.ScalaHashCode()
		position, pOK = int32(h), ok
	}
	if !dOK || !pOK {
		return dataHash(x)
	}
	return 31*(31+document) + position
}
func (x *TextDocumentPositionParams) String() string { return dataString(x) }

// WorkDoneProgressParams retains only the original two metadata method shapes.
// Source SHA-256 51f957f256fd57118753854ccc2056e4413d1e71a7db18091b757b85706dbd11.
// No assertion about arbitrary structural implementations or notification routing.
type WorkDoneProgressParams interface {
	GetWorkDoneToken() *Either[string, int]
	SetWorkDoneToken(token *Either[string, int])
}

// PartialResultParams retains only the original two metadata method shapes.
// Source SHA-256 8e7cb2b8b8799857e643751ebf9ecaebafb6c1fef0180fdda7d7884548292601.
// No progress or partial result is issued or handled here.
type PartialResultParams interface {
	GetPartialResultToken() *Either[string, int]
	SetPartialResultToken(token *Either[string, int])
}

// Value helpers limited to these three dormant hierarchy/color parameter
// descriptors and represented legal String/Integer Either alternatives.
// Original JSONRPC Either SHA-256 2eecfb3c8e15f1ee819236986b7005c58ae664eac0a7340dea2990be7864f1fc.
func equalHierarchyColorToken(left, right *Either[string, int]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if left.isRight {
		return left.right == right.right
	}
	return left.left == right.left
}
func hierarchyColorTokenValueHash(token *Either[string, int]) (int32, bool) {
	if token == nil {
		return 0, true
	}
	if token.isRight {
		return nullableProtocolIntValueHash(&token.right)
	}
	return nullableProtocolStringValueHash(&token.left)
}
func equalHierarchyColorDocument(left, right *TextDocumentIdentifier) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func equalHierarchyPreparePosition(left, right *Position) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func hierarchyPrepareBaseValueHash(document *TextDocumentIdentifier, position *Position, workDone *Either[string, int]) (int32, bool) {
	doc, dOK := protocolDocumentIdentifierValueHash(document)
	var pos int32
	pOK := true
	if position != nil {
		h, ok := position.ScalaHashCode()
		pos, pOK = int32(h), ok
	}
	work, wOK := hierarchyColorTokenValueHash(workDone)
	return 31*(31*(31+doc)+pos) + work, dOK && pOK && wOK
}
func (x *TypeHierarchyPrepareParams) Equals(other any) bool {
	y, ok := other.(*TypeHierarchyPrepareParams)
	return ok && y != nil && (x == y || (equalHierarchyColorDocument(x.textDocument, y.textDocument) &&
		equalHierarchyPreparePosition(x.position, y.position) &&
		equalHierarchyColorToken(x.workDoneToken, y.workDoneToken)))
}
func (x *TypeHierarchyPrepareParams) HashCode() int32 {
	h, ok := hierarchyPrepareBaseValueHash(x.textDocument, x.position, x.workDoneToken)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *CallHierarchyPrepareParams) Equals(other any) bool {
	y, ok := other.(*CallHierarchyPrepareParams)
	return ok && y != nil && (x == y || (equalHierarchyColorDocument(x.textDocument, y.textDocument) &&
		equalHierarchyPreparePosition(x.position, y.position) &&
		equalHierarchyColorToken(x.workDoneToken, y.workDoneToken)))
}
func (x *CallHierarchyPrepareParams) HashCode() int32 {
	h, ok := hierarchyPrepareBaseValueHash(x.textDocument, x.position, x.workDoneToken)
	if !ok {
		return dataHash(x)
	}
	return h
}

func (x *DocumentColorParams) Equals(other any) bool {
	y, ok := other.(*DocumentColorParams)
	return ok && y != nil && (x == y || (equalHierarchyColorToken(x.workDoneToken, y.workDoneToken) &&
		equalHierarchyColorToken(x.partialResultToken, y.partialResultToken) &&
		equalHierarchyColorDocument(x.textDocument, y.textDocument)))
}
func (x *DocumentColorParams) HashCode() int32 {
	work, wOK := hierarchyColorTokenValueHash(x.workDoneToken)
	partial, pOK := hierarchyColorTokenValueHash(x.partialResultToken)
	doc, dOK := protocolDocumentIdentifierValueHash(x.textDocument)
	if !wOK || !pOK || !dOK {
		return dataHash(x)
	}
	return 31*(31*(31+work)+partial) + doc
}

// Value helpers limited to dormant semantic/selection parameter descriptors.
// Represented legal String/Integer Either alternatives use selected values.
// Original JSONRPC Either SHA-256 2eecfb3c8e15f1ee819236986b7005c58ae664eac0a7340dea2990be7864f1fc.
func equalSemanticSelectionToken(left, right *Either[string, int]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if left.isRight {
		return left.right == right.right
	}
	return left.left == right.left
}
func semanticSelectionTokenValueHash(token *Either[string, int]) (int32, bool) {
	if token == nil {
		return 0, true
	}
	if token.isRight {
		return nullableProtocolIntValueHash(&token.right)
	}
	return nullableProtocolStringValueHash(&token.left)
}
func equalSemanticSelectionDocument(left, right *TextDocumentIdentifier) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func semanticSelectionBaseValueHash(workDone, partialResult *Either[string, int], document *TextDocumentIdentifier) (int32, bool) {
	work, wOK := semanticSelectionTokenValueHash(workDone)
	partial, pOK := semanticSelectionTokenValueHash(partialResult)
	doc, dOK := protocolDocumentIdentifierValueHash(document)
	return 31*(31*(31+work)+partial) + doc, wOK && pOK && dOK
}
func equalSelectionDescriptorPositions(left, right []*Position) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, position := range left {
		if position == nil {
			if right[i] != nil {
				return false
			}
		} else if !position.Equals(right[i]) {
			return false
		}
	}
	return true
}
func selectionDescriptorPositionsValueHash(positions []*Position) (int32, bool) {
	if positions == nil {
		return 0, true
	}
	result := int32(1)
	for _, position := range positions {
		var value int32
		if position != nil {
			h, ok := position.ScalaHashCode()
			if !ok {
				return 0, false
			}
			value = int32(h)
		}
		result = 31*result + value
	}
	return result, true
}
func (x *SemanticTokensDeltaParams) Equals(other any) bool {
	y, ok := other.(*SemanticTokensDeltaParams)
	return ok && y != nil && (x == y || (equalSemanticSelectionToken(x.workDoneToken, y.workDoneToken) &&
		equalSemanticSelectionToken(x.partialResultToken, y.partialResultToken) &&
		equalSemanticSelectionDocument(x.textDocument, y.textDocument) &&
		equalProtocolOptionalString(x.previousResultId, y.previousResultId)))
}
func (x *SemanticTokensDeltaParams) HashCode() int32 {
	base, bOK := semanticSelectionBaseValueHash(x.workDoneToken, x.partialResultToken, x.textDocument)
	value, vOK := nullableProtocolStringValueHash(x.previousResultId)
	if !bOK || !vOK {
		return dataHash(x)
	}
	return 31*base + value
}
func (x *SemanticTokensRangeParams) Equals(other any) bool {
	y, ok := other.(*SemanticTokensRangeParams)
	return ok && y != nil && (x == y || (equalSemanticSelectionToken(x.workDoneToken, y.workDoneToken) &&
		equalSemanticSelectionToken(x.partialResultToken, y.partialResultToken) &&
		equalSemanticSelectionDocument(x.textDocument, y.textDocument) &&
		equalProtocolOptionalRange(x.range_, y.range_)))
}
func (x *SemanticTokensRangeParams) HashCode() int32 {
	base, bOK := semanticSelectionBaseValueHash(x.workDoneToken, x.partialResultToken, x.textDocument)
	value, vOK := nullableProtocolRangeValueHash(x.range_)
	if !bOK || !vOK {
		return dataHash(x)
	}
	return 31*base + value
}
func (x *SelectionRangeParams) Equals(other any) bool {
	y, ok := other.(*SelectionRangeParams)
	return ok && y != nil && (x == y || (equalSemanticSelectionToken(x.workDoneToken, y.workDoneToken) &&
		equalSemanticSelectionToken(x.partialResultToken, y.partialResultToken) &&
		equalSemanticSelectionDocument(x.textDocument, y.textDocument) &&
		equalSelectionDescriptorPositions(x.positions, y.positions)))
}
func (x *SelectionRangeParams) HashCode() int32 {
	base, bOK := semanticSelectionBaseValueHash(x.workDoneToken, x.partialResultToken, x.textDocument)
	value, vOK := selectionDescriptorPositionsValueHash(x.positions)
	if !bOK || !vOK {
		return dataHash(x)
	}
	return 31*base + value
}

// Local nominal value helpers for dormant color presentation and workspace
// symbol parameters. Represented legal String/Integer selected alternatives.
// Original JSONRPC Either SHA-256 2eecfb3c8e15f1ee819236986b7005c58ae664eac0a7340dea2990be7864f1fc.
func equalColorSymbolToken(left, right *Either[string, int]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if left.isRight {
		return left.right == right.right
	}
	return left.left == right.left
}
func colorSymbolTokenValueHash(token *Either[string, int]) (int32, bool) {
	if token == nil {
		return 0, true
	}
	if token.isRight {
		return nullableProtocolIntValueHash(&token.right)
	}
	return nullableProtocolStringValueHash(&token.left)
}
func colorSymbolBaseValueHash(workDone, partialResult *Either[string, int]) (int32, bool) {
	work, wOK := colorSymbolTokenValueHash(workDone)
	partial, pOK := colorSymbolTokenValueHash(partialResult)
	return 31*(31+work) + partial, wOK && pOK
}
func (x *ColorPresentationParams) Equals(other any) bool {
	y, ok := other.(*ColorPresentationParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalColorSymbolToken(x.workDoneToken, y.workDoneToken) ||
		!equalColorSymbolToken(x.partialResultToken, y.partialResultToken) {
		return false
	}
	if x.textDocument == nil || y.textDocument == nil {
		if x.textDocument != nil || y.textDocument != nil {
			return false
		}
	} else if !x.textDocument.Equals(y.textDocument) {
		return false
	}
	if x.color == nil {
		if y.color != nil {
			return false
		}
	} else if !x.color.Equals(y.color) {
		return false
	}
	return equalProtocolOptionalRange(x.range_, y.range_)
}
func (x *ColorPresentationParams) HashCode() int32 {
	base, bOK := colorSymbolBaseValueHash(x.workDoneToken, x.partialResultToken)
	doc, dOK := protocolDocumentIdentifierValueHash(x.textDocument)
	r, rOK := nullableProtocolRangeValueHash(x.range_)
	if !bOK || !dOK || !rOK {
		return dataHash(x)
	}
	var color int32
	if x.color != nil {
		color = x.color.HashCode()
	}
	return 31*(31*(31*base+doc)+color) + r
}
func (x *WorkspaceSymbolParams) Equals(other any) bool {
	y, ok := other.(*WorkspaceSymbolParams)
	return ok && y != nil && (x == y || (equalColorSymbolToken(x.workDoneToken, y.workDoneToken) &&
		equalColorSymbolToken(x.partialResultToken, y.partialResultToken) &&
		equalProtocolOptionalString(x.query, y.query)))
}
func (x *WorkspaceSymbolParams) HashCode() int32 {
	base, bOK := colorSymbolBaseValueHash(x.workDoneToken, x.partialResultToken)
	query, qOK := nullableProtocolStringValueHash(x.query)
	if !bOK || !qOK {
		return dataHash(x)
	}
	return 31*base + query
}

// ShowMessageRequestParams is dormant descriptor metadata, never dispatched.
// Source SHA-256 b3eb73ee0f52d1c1b2c0e830ccf1ed2fe5a80a97760155f148daec599c1175a9.
// No enum identity value or codec/transport is supplied.
type ShowMessageRequestParams struct {
	actions []*MessageActionItem
	type_ MessageType
	message *string
}
func NewShowMessageRequestParams(actions []*MessageActionItem) *ShowMessageRequestParams {
	return &ShowMessageRequestParams{actions: actions}
}
func (x *ShowMessageRequestParams) GetActions() []*MessageActionItem { return x.actions }
func (x *ShowMessageRequestParams) SetActions(value []*MessageActionItem) { x.actions = value }
func (x *ShowMessageRequestParams) GetType() MessageType { return x.type_ }
func (x *ShowMessageRequestParams) SetType(value MessageType) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: type")
	}
	x.type_ = value
}
func (x *ShowMessageRequestParams) GetMessage() *string { return x.message }
func (x *ShowMessageRequestParams) SetMessage(value *string) { x.message = required(value, "message") }
func (x *ShowMessageRequestParams) String() string { return dataString(x) }

// ShowDocumentParams is dormant generated descriptor metadata only.
// Source SHA-256 02cadaf81a76ecad427c9377373b2366efce4aa37f5812d85a8a11450c6ca586.
// No URI is opened, document read, external program started or request sent.
type ShowDocumentParams struct {
	uri *string
	external *bool
	takeFocus *bool
	selection *Range
}
func NewShowDocumentParams(uri *string) *ShowDocumentParams {
	return &ShowDocumentParams{uri: required(uri, "uri")}
}
func (x *ShowDocumentParams) GetUri() *string { return x.uri }
func (x *ShowDocumentParams) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *ShowDocumentParams) GetExternal() *bool { return x.external }
func (x *ShowDocumentParams) SetExternal(value *bool) { x.external = value }
func (x *ShowDocumentParams) GetTakeFocus() *bool { return x.takeFocus }
func (x *ShowDocumentParams) SetTakeFocus(value *bool) { x.takeFocus = value }
func (x *ShowDocumentParams) GetSelection() *Range { return x.selection }
func (x *ShowDocumentParams) SetSelection(value *Range) { x.selection = value }
func (x *ShowDocumentParams) Equals(other any) bool {
	y, ok := other.(*ShowDocumentParams)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.uri, y.uri) &&
		equalProtocolOptionalBoolean(x.external, y.external) &&
		equalProtocolOptionalBoolean(x.takeFocus, y.takeFocus) &&
		equalProtocolOptionalRange(x.selection, y.selection)))
}
func (x *ShowDocumentParams) HashCode() int32 {
	uri, uOK := nullableProtocolStringValueHash(x.uri)
	selection, sOK := nullableProtocolRangeValueHash(x.selection)
	if !uOK || !sOK {
		return dataHash(x)
	}
	return 31*(31*(31*(31+uri)+nullableProtocolBooleanValueHash(x.external))+nullableProtocolBooleanValueHash(x.takeFocus)) + selection
}
func (x *ShowDocumentParams) String() string { return dataString(x) }

// ShowDocumentResult is dormant generated metadata, not an observed result.
// Source SHA-256 36d9ee672e1eaf0fe8ffe85bd1b3844371b3c58f0d61cc730f9808f29370fc0d.
type ShowDocumentResult struct {
	success bool
}
func NewShowDocumentResult(success bool) *ShowDocumentResult {
	return &ShowDocumentResult{success: success}
}
func (x *ShowDocumentResult) IsSuccess() bool { return x.success }
func (x *ShowDocumentResult) SetSuccess(value bool) { x.success = value }
func (x *ShowDocumentResult) Equals(other any) bool {
	y, ok := other.(*ShowDocumentResult)
	return ok && y != nil && (x == y || x.success == y.success)
}
func (x *ShowDocumentResult) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(&x.success) }
func (x *ShowDocumentResult) String() string { return dataString(x) }

// ConfigurationItem is dormant generated descriptor metadata.
// Source SHA-256 fd96e13158e7583c461eb4077ba1a51c24c752ed65dc2080c5401e888fb12e38.
// No configuration or URI is read, changed, or resolved here.
type ConfigurationItem struct {
	scopeUri *string
	section *string
}
func NewConfigurationItem() *ConfigurationItem { return &ConfigurationItem{} }
func (x *ConfigurationItem) GetScopeUri() *string { return x.scopeUri }
func (x *ConfigurationItem) SetScopeUri(value *string) { x.scopeUri = value }
func (x *ConfigurationItem) GetSection() *string { return x.section }
func (x *ConfigurationItem) SetSection(value *string) { x.section = value }
func (x *ConfigurationItem) Equals(other any) bool {
	y, ok := other.(*ConfigurationItem)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.scopeUri, y.scopeUri) &&
		equalProtocolOptionalString(x.section, y.section)))
}
func configurationDescriptorItemValueHash(item *ConfigurationItem) (int32, bool) {
	if item == nil {
		return 0, true
	}
	uri, uOK := nullableProtocolStringValueHash(item.scopeUri)
	section, sOK := nullableProtocolStringValueHash(item.section)
	return 31*(31+uri) + section, uOK && sOK
}
func (x *ConfigurationItem) HashCode() int32 {
	h, ok := configurationDescriptorItemValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *ConfigurationItem) String() string { return dataString(x) }

// ConfigurationParams is dormant generated metadata, not a configuration request.
// Source SHA-256 78efb41aceff235672a87150d3ff748c103f5e0b25891c91bcb98adb62e75b6f.
type ConfigurationParams struct {
	items []*ConfigurationItem
}
func NewConfigurationParams(items []*ConfigurationItem) *ConfigurationParams {
	x := &ConfigurationParams{}
	x.SetItems(items)
	return x
}
func (x *ConfigurationParams) GetItems() []*ConfigurationItem { return x.items }
func (x *ConfigurationParams) SetItems(value []*ConfigurationItem) {
	if value == nil {
		throw(nullPointer, "Property must not be null: items")
	}
	x.items = value
}
func (x *ConfigurationParams) Equals(other any) bool {
	y, ok := other.(*ConfigurationParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.items == nil) != (y.items == nil) || len(x.items) != len(y.items) {
		return false
	}
	for i, item := range x.items {
		if item == nil {
			if y.items[i] != nil {
				return false
			}
		} else if !item.Equals(y.items[i]) {
			return false
		}
	}
	return true
}
func (x *ConfigurationParams) HashCode() int32 {
	var hash int32
	if x.items != nil {
		hash = 1
		for _, item := range x.items {
			h, ok := configurationDescriptorItemValueHash(item)
			if !ok {
				return dataHash(x)
			}
			hash = 31*hash + h
		}
	}
	return 31 + hash
}
func (x *ConfigurationParams) String() string { return dataString(x) }

// DidChangeConfigurationCapabilities is dormant descriptor metadata.
// Source SHA-256 2205b2de3ed4f4eaf8a8952ec8b1e7747de7b30ebae0b28b99d8d669e61c5244.
type DidChangeConfigurationCapabilities struct {
	dynamicRegistration *bool
}
func NewDidChangeConfigurationCapabilities(dynamicRegistration *bool) *DidChangeConfigurationCapabilities {
	return &DidChangeConfigurationCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *DidChangeConfigurationCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DidChangeConfigurationCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DidChangeConfigurationCapabilities) Equals(other any) bool {
	y, ok := other.(*DidChangeConfigurationCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *DidChangeConfigurationCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *DidChangeConfigurationCapabilities) String() string { return dataString(x) }

// DidChangeWatchedFilesCapabilities is dormant descriptor metadata.
// Source SHA-256 dd53f1471e694ca596260fea458783169fe27617be9e815cd80e6d7317672253.
// No filesystem watching or pattern matching is implemented here.
type DidChangeWatchedFilesCapabilities struct {
	relativePatternSupport *bool
	dynamicRegistration *bool
}
func NewDidChangeWatchedFilesCapabilities(dynamicRegistration *bool) *DidChangeWatchedFilesCapabilities {
	return &DidChangeWatchedFilesCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *DidChangeWatchedFilesCapabilities) GetRelativePatternSupport() *bool { return x.relativePatternSupport }
func (x *DidChangeWatchedFilesCapabilities) SetRelativePatternSupport(value *bool) { x.relativePatternSupport = value }
func (x *DidChangeWatchedFilesCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *DidChangeWatchedFilesCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *DidChangeWatchedFilesCapabilities) Equals(other any) bool {
	y, ok := other.(*DidChangeWatchedFilesCapabilities)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.relativePatternSupport, y.relativePatternSupport)))
}
func (x *DidChangeWatchedFilesCapabilities) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.dynamicRegistration)) + nullableProtocolBooleanValueHash(x.relativePatternSupport)
}
func (x *DidChangeWatchedFilesCapabilities) String() string { return dataString(x) }

// WorkspaceEditCapabilities is dormant string/flag descriptor metadata only.
// Source SHA-256 2de74653f5df660dd10a5f085267ac1f9a7e2f3f8f834342febd26b465cbc938.
// No capability negotiation, edit or resource operation is enabled here.
type WorkspaceEditCapabilities struct {
	documentChanges *bool
	resourceOperations []string
	failureHandling *string
	normalizesLineEndings *bool
	changeAnnotationSupport *WorkspaceEditChangeAnnotationSupportCapabilities
}
func NewWorkspaceEditCapabilities(documentChanges *bool) *WorkspaceEditCapabilities {
	return &WorkspaceEditCapabilities{documentChanges: documentChanges}
}
func (x *WorkspaceEditCapabilities) GetDocumentChanges() *bool { return x.documentChanges }
func (x *WorkspaceEditCapabilities) SetDocumentChanges(value *bool) { x.documentChanges = value }
func (x *WorkspaceEditCapabilities) GetResourceOperations() []string { return x.resourceOperations }
func (x *WorkspaceEditCapabilities) SetResourceOperations(value []string) { x.resourceOperations = value }
func (x *WorkspaceEditCapabilities) GetFailureHandling() *string { return x.failureHandling }
func (x *WorkspaceEditCapabilities) SetFailureHandling(value *string) { x.failureHandling = value }
func (x *WorkspaceEditCapabilities) GetNormalizesLineEndings() *bool { return x.normalizesLineEndings }
func (x *WorkspaceEditCapabilities) SetNormalizesLineEndings(value *bool) { x.normalizesLineEndings = value }
func (x *WorkspaceEditCapabilities) GetChangeAnnotationSupport() *WorkspaceEditChangeAnnotationSupportCapabilities { return x.changeAnnotationSupport }
func (x *WorkspaceEditCapabilities) SetChangeAnnotationSupport(value *WorkspaceEditChangeAnnotationSupportCapabilities) { x.changeAnnotationSupport = value }
func (x *WorkspaceEditCapabilities) Equals(other any) bool {
	y, ok := other.(*WorkspaceEditCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.documentChanges, y.documentChanges) ||
		!equalProtocolStringList(x.resourceOperations, y.resourceOperations) ||
		!equalProtocolOptionalString(x.failureHandling, y.failureHandling) ||
		!equalProtocolOptionalBoolean(x.normalizesLineEndings, y.normalizesLineEndings) {
		return false
	}
	if x.changeAnnotationSupport == nil {
		return y.changeAnnotationSupport == nil
	}
	return x.changeAnnotationSupport.Equals(y.changeAnnotationSupport)
}
func (x *WorkspaceEditCapabilities) HashCode() int32 {
	resources, rOK := protocolStringListValueHash(x.resourceOperations)
	failure, fOK := nullableProtocolStringValueHash(x.failureHandling)
	if !rOK || !fOK {
		return dataHash(x)
	}
	result := 31 + nullableProtocolBooleanValueHash(x.documentChanges)
	result = 31*result + resources
	result = 31*result + failure
	result = 31*result + nullableProtocolBooleanValueHash(x.normalizesLineEndings)
	result *= 31
	if x.changeAnnotationSupport != nil {
		result += x.changeAnnotationSupport.HashCode()
	}
	return result
}
func (x *WorkspaceEditCapabilities) String() string { return dataString(x) }

// TextDocumentClientCapabilities is dormant generated aggregate metadata.
// Source SHA-256 d9e50ab502e444c47d59e855585515bff9e70a8079e286993a8b65eccc4c20e3.
// The original thirty fields are nullable and directly assigned. This
// does not replace the existing raw capabilities, negotiate any feature,
// wire a service, or supply nested value methods or codec integration.
type TextDocumentClientCapabilities struct {
	synchronization *SynchronizationCapabilities
	completion *CompletionCapabilities
	hover *HoverCapabilities
	signatureHelp *SignatureHelpCapabilities
	references *ReferencesCapabilities
	documentHighlight *DocumentHighlightCapabilities
	documentSymbol *DocumentSymbolCapabilities
	formatting *FormattingCapabilities
	rangeFormatting *RangeFormattingCapabilities
	onTypeFormatting *OnTypeFormattingCapabilities
	declaration *DeclarationCapabilities
	definition *DefinitionCapabilities
	typeDefinition *TypeDefinitionCapabilities
	implementation *ImplementationCapabilities
	codeAction *CodeActionCapabilities
	codeLens *CodeLensCapabilities
	documentLink *DocumentLinkCapabilities
	colorProvider *ColorProviderCapabilities
	rename *RenameCapabilities
	publishDiagnostics *PublishDiagnosticsCapabilities
	foldingRange *FoldingRangeCapabilities
	typeHierarchy *TypeHierarchyCapabilities
	callHierarchy *CallHierarchyCapabilities
	selectionRange *SelectionRangeCapabilities
	semanticTokens *SemanticTokensCapabilities
	moniker *MonikerCapabilities
	linkedEditingRange *LinkedEditingRangeCapabilities
	inlayHint *InlayHintCapabilities
	inlineValue *InlineValueCapabilities
	diagnostic *DiagnosticCapabilities
}
func NewTextDocumentClientCapabilities() *TextDocumentClientCapabilities { return &TextDocumentClientCapabilities{} }
func (x *TextDocumentClientCapabilities) GetSynchronization() *SynchronizationCapabilities { return x.synchronization }
func (x *TextDocumentClientCapabilities) SetSynchronization(value *SynchronizationCapabilities) { x.synchronization = value }
func (x *TextDocumentClientCapabilities) GetCompletion() *CompletionCapabilities { return x.completion }
func (x *TextDocumentClientCapabilities) SetCompletion(value *CompletionCapabilities) { x.completion = value }
func (x *TextDocumentClientCapabilities) GetHover() *HoverCapabilities { return x.hover }
func (x *TextDocumentClientCapabilities) SetHover(value *HoverCapabilities) { x.hover = value }
func (x *TextDocumentClientCapabilities) GetSignatureHelp() *SignatureHelpCapabilities { return x.signatureHelp }
func (x *TextDocumentClientCapabilities) SetSignatureHelp(value *SignatureHelpCapabilities) { x.signatureHelp = value }
func (x *TextDocumentClientCapabilities) GetReferences() *ReferencesCapabilities { return x.references }
func (x *TextDocumentClientCapabilities) SetReferences(value *ReferencesCapabilities) { x.references = value }
func (x *TextDocumentClientCapabilities) GetDocumentHighlight() *DocumentHighlightCapabilities { return x.documentHighlight }
func (x *TextDocumentClientCapabilities) SetDocumentHighlight(value *DocumentHighlightCapabilities) { x.documentHighlight = value }
func (x *TextDocumentClientCapabilities) GetDocumentSymbol() *DocumentSymbolCapabilities { return x.documentSymbol }
func (x *TextDocumentClientCapabilities) SetDocumentSymbol(value *DocumentSymbolCapabilities) { x.documentSymbol = value }
func (x *TextDocumentClientCapabilities) GetFormatting() *FormattingCapabilities { return x.formatting }
func (x *TextDocumentClientCapabilities) SetFormatting(value *FormattingCapabilities) { x.formatting = value }
func (x *TextDocumentClientCapabilities) GetRangeFormatting() *RangeFormattingCapabilities { return x.rangeFormatting }
func (x *TextDocumentClientCapabilities) SetRangeFormatting(value *RangeFormattingCapabilities) { x.rangeFormatting = value }
func (x *TextDocumentClientCapabilities) GetOnTypeFormatting() *OnTypeFormattingCapabilities { return x.onTypeFormatting }
func (x *TextDocumentClientCapabilities) SetOnTypeFormatting(value *OnTypeFormattingCapabilities) { x.onTypeFormatting = value }
func (x *TextDocumentClientCapabilities) GetDeclaration() *DeclarationCapabilities { return x.declaration }
func (x *TextDocumentClientCapabilities) SetDeclaration(value *DeclarationCapabilities) { x.declaration = value }
func (x *TextDocumentClientCapabilities) GetDefinition() *DefinitionCapabilities { return x.definition }
func (x *TextDocumentClientCapabilities) SetDefinition(value *DefinitionCapabilities) { x.definition = value }
func (x *TextDocumentClientCapabilities) GetTypeDefinition() *TypeDefinitionCapabilities { return x.typeDefinition }
func (x *TextDocumentClientCapabilities) SetTypeDefinition(value *TypeDefinitionCapabilities) { x.typeDefinition = value }
func (x *TextDocumentClientCapabilities) GetImplementation() *ImplementationCapabilities { return x.implementation }
func (x *TextDocumentClientCapabilities) SetImplementation(value *ImplementationCapabilities) { x.implementation = value }
func (x *TextDocumentClientCapabilities) GetCodeAction() *CodeActionCapabilities { return x.codeAction }
func (x *TextDocumentClientCapabilities) SetCodeAction(value *CodeActionCapabilities) { x.codeAction = value }
func (x *TextDocumentClientCapabilities) GetCodeLens() *CodeLensCapabilities { return x.codeLens }
func (x *TextDocumentClientCapabilities) SetCodeLens(value *CodeLensCapabilities) { x.codeLens = value }
func (x *TextDocumentClientCapabilities) GetDocumentLink() *DocumentLinkCapabilities { return x.documentLink }
func (x *TextDocumentClientCapabilities) SetDocumentLink(value *DocumentLinkCapabilities) { x.documentLink = value }
func (x *TextDocumentClientCapabilities) GetColorProvider() *ColorProviderCapabilities { return x.colorProvider }
func (x *TextDocumentClientCapabilities) SetColorProvider(value *ColorProviderCapabilities) { x.colorProvider = value }
func (x *TextDocumentClientCapabilities) GetRename() *RenameCapabilities { return x.rename }
func (x *TextDocumentClientCapabilities) SetRename(value *RenameCapabilities) { x.rename = value }
func (x *TextDocumentClientCapabilities) GetPublishDiagnostics() *PublishDiagnosticsCapabilities { return x.publishDiagnostics }
func (x *TextDocumentClientCapabilities) SetPublishDiagnostics(value *PublishDiagnosticsCapabilities) { x.publishDiagnostics = value }
func (x *TextDocumentClientCapabilities) GetFoldingRange() *FoldingRangeCapabilities { return x.foldingRange }
func (x *TextDocumentClientCapabilities) SetFoldingRange(value *FoldingRangeCapabilities) { x.foldingRange = value }
func (x *TextDocumentClientCapabilities) GetTypeHierarchy() *TypeHierarchyCapabilities { return x.typeHierarchy }
func (x *TextDocumentClientCapabilities) SetTypeHierarchy(value *TypeHierarchyCapabilities) { x.typeHierarchy = value }
func (x *TextDocumentClientCapabilities) GetCallHierarchy() *CallHierarchyCapabilities { return x.callHierarchy }
func (x *TextDocumentClientCapabilities) SetCallHierarchy(value *CallHierarchyCapabilities) { x.callHierarchy = value }
func (x *TextDocumentClientCapabilities) GetSelectionRange() *SelectionRangeCapabilities { return x.selectionRange }
func (x *TextDocumentClientCapabilities) SetSelectionRange(value *SelectionRangeCapabilities) { x.selectionRange = value }
func (x *TextDocumentClientCapabilities) GetSemanticTokens() *SemanticTokensCapabilities { return x.semanticTokens }
func (x *TextDocumentClientCapabilities) SetSemanticTokens(value *SemanticTokensCapabilities) { x.semanticTokens = value }
func (x *TextDocumentClientCapabilities) GetMoniker() *MonikerCapabilities { return x.moniker }
func (x *TextDocumentClientCapabilities) SetMoniker(value *MonikerCapabilities) { x.moniker = value }
func (x *TextDocumentClientCapabilities) GetLinkedEditingRange() *LinkedEditingRangeCapabilities { return x.linkedEditingRange }
func (x *TextDocumentClientCapabilities) SetLinkedEditingRange(value *LinkedEditingRangeCapabilities) { x.linkedEditingRange = value }
func (x *TextDocumentClientCapabilities) GetInlayHint() *InlayHintCapabilities { return x.inlayHint }
func (x *TextDocumentClientCapabilities) SetInlayHint(value *InlayHintCapabilities) { x.inlayHint = value }
func (x *TextDocumentClientCapabilities) GetInlineValue() *InlineValueCapabilities { return x.inlineValue }
func (x *TextDocumentClientCapabilities) SetInlineValue(value *InlineValueCapabilities) { x.inlineValue = value }
func (x *TextDocumentClientCapabilities) GetDiagnostic() *DiagnosticCapabilities { return x.diagnostic }
func (x *TextDocumentClientCapabilities) SetDiagnostic(value *DiagnosticCapabilities) { x.diagnostic = value }
func (x *TextDocumentClientCapabilities) String() string { return dataString(x) }

// ExecuteCommandCapabilities is dormant descriptor metadata only.
// Source SHA-256 aaec767d20114f35f5d820ea0c66d19bc4a0fbe8e0056f2459391c9dc0194a7f.
// No command is accepted, resolved or executed.
type ExecuteCommandCapabilities struct {
	dynamicRegistration *bool
}
func NewExecuteCommandCapabilities(dynamicRegistration *bool) *ExecuteCommandCapabilities {
	return &ExecuteCommandCapabilities{dynamicRegistration: dynamicRegistration}
}
func (x *ExecuteCommandCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *ExecuteCommandCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *ExecuteCommandCapabilities) Equals(other any) bool {
	y, ok := other.(*ExecuteCommandCapabilities)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration))
}
func (x *ExecuteCommandCapabilities) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration) }
func (x *ExecuteCommandCapabilities) String() string { return dataString(x) }

// FileOperationsWorkspaceCapabilities is dormant descriptor metadata only.
// Source SHA-256 d82cd4f0d70573aff76826045a2da6c52b3d4a5787b0be5aa57cf9136f8c3bc9.
// No resource operation or notification is enabled or performed.
type FileOperationsWorkspaceCapabilities struct {
	didCreate *bool
	willCreate *bool
	didRename *bool
	willRename *bool
	didDelete *bool
	willDelete *bool
	dynamicRegistration *bool
}
func NewFileOperationsWorkspaceCapabilities() *FileOperationsWorkspaceCapabilities { return &FileOperationsWorkspaceCapabilities{} }
func (x *FileOperationsWorkspaceCapabilities) GetDidCreate() *bool { return x.didCreate }
func (x *FileOperationsWorkspaceCapabilities) SetDidCreate(value *bool) { x.didCreate = value }
func (x *FileOperationsWorkspaceCapabilities) GetWillCreate() *bool { return x.willCreate }
func (x *FileOperationsWorkspaceCapabilities) SetWillCreate(value *bool) { x.willCreate = value }
func (x *FileOperationsWorkspaceCapabilities) GetDidRename() *bool { return x.didRename }
func (x *FileOperationsWorkspaceCapabilities) SetDidRename(value *bool) { x.didRename = value }
func (x *FileOperationsWorkspaceCapabilities) GetWillRename() *bool { return x.willRename }
func (x *FileOperationsWorkspaceCapabilities) SetWillRename(value *bool) { x.willRename = value }
func (x *FileOperationsWorkspaceCapabilities) GetDidDelete() *bool { return x.didDelete }
func (x *FileOperationsWorkspaceCapabilities) SetDidDelete(value *bool) { x.didDelete = value }
func (x *FileOperationsWorkspaceCapabilities) GetWillDelete() *bool { return x.willDelete }
func (x *FileOperationsWorkspaceCapabilities) SetWillDelete(value *bool) { x.willDelete = value }
func (x *FileOperationsWorkspaceCapabilities) GetDynamicRegistration() *bool { return x.dynamicRegistration }
func (x *FileOperationsWorkspaceCapabilities) SetDynamicRegistration(value *bool) { x.dynamicRegistration = value }
func (x *FileOperationsWorkspaceCapabilities) Equals(other any) bool {
	y, ok := other.(*FileOperationsWorkspaceCapabilities)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
		equalProtocolOptionalBoolean(x.didCreate, y.didCreate) &&
		equalProtocolOptionalBoolean(x.willCreate, y.willCreate) &&
		equalProtocolOptionalBoolean(x.didRename, y.didRename) &&
		equalProtocolOptionalBoolean(x.willRename, y.willRename) &&
		equalProtocolOptionalBoolean(x.didDelete, y.didDelete) &&
		equalProtocolOptionalBoolean(x.willDelete, y.willDelete)))
}
func (x *FileOperationsWorkspaceCapabilities) HashCode() int32 {
	result := 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration)
	result = 31*result + nullableProtocolBooleanValueHash(x.didCreate)
	result = 31*result + nullableProtocolBooleanValueHash(x.willCreate)
	result = 31*result + nullableProtocolBooleanValueHash(x.didRename)
	result = 31*result + nullableProtocolBooleanValueHash(x.willRename)
	result = 31*result + nullableProtocolBooleanValueHash(x.didDelete)
	result = 31*result + nullableProtocolBooleanValueHash(x.willDelete)
	return result
}
func (x *FileOperationsWorkspaceCapabilities) String() string { return dataString(x) }

// WorkspaceClientCapabilities is dormant generated aggregate metadata.
// Source SHA-256 c4888742c942e6f9c01ec7d25f64c1dace30757d5285f40c93cf4d2cda4d1f62.
// Original nullable fields and direct accessors only. No actual capability
// is negotiated, and no raw capability, nested value or codec is replaced.
type WorkspaceClientCapabilities struct {
	applyEdit *bool
	workspaceEdit *WorkspaceEditCapabilities
	didChangeConfiguration *DidChangeConfigurationCapabilities
	didChangeWatchedFiles *DidChangeWatchedFilesCapabilities
	symbol *SymbolCapabilities
	executeCommand *ExecuteCommandCapabilities
	workspaceFolders *bool
	configuration *bool
	semanticTokens *SemanticTokensWorkspaceCapabilities
	codeLens *CodeLensWorkspaceCapabilities
	fileOperations *FileOperationsWorkspaceCapabilities
	inlayHint *InlayHintWorkspaceCapabilities
	inlineValue *InlineValueWorkspaceCapabilities
	diagnostics *DiagnosticWorkspaceCapabilities
}
func NewWorkspaceClientCapabilities() *WorkspaceClientCapabilities { return &WorkspaceClientCapabilities{} }
func (x *WorkspaceClientCapabilities) GetApplyEdit() *bool { return x.applyEdit }
func (x *WorkspaceClientCapabilities) SetApplyEdit(value *bool) { x.applyEdit = value }
func (x *WorkspaceClientCapabilities) GetWorkspaceEdit() *WorkspaceEditCapabilities { return x.workspaceEdit }
func (x *WorkspaceClientCapabilities) SetWorkspaceEdit(value *WorkspaceEditCapabilities) { x.workspaceEdit = value }
func (x *WorkspaceClientCapabilities) GetDidChangeConfiguration() *DidChangeConfigurationCapabilities { return x.didChangeConfiguration }
func (x *WorkspaceClientCapabilities) SetDidChangeConfiguration(value *DidChangeConfigurationCapabilities) { x.didChangeConfiguration = value }
func (x *WorkspaceClientCapabilities) GetDidChangeWatchedFiles() *DidChangeWatchedFilesCapabilities { return x.didChangeWatchedFiles }
func (x *WorkspaceClientCapabilities) SetDidChangeWatchedFiles(value *DidChangeWatchedFilesCapabilities) { x.didChangeWatchedFiles = value }
func (x *WorkspaceClientCapabilities) GetSymbol() *SymbolCapabilities { return x.symbol }
func (x *WorkspaceClientCapabilities) SetSymbol(value *SymbolCapabilities) { x.symbol = value }
func (x *WorkspaceClientCapabilities) GetExecuteCommand() *ExecuteCommandCapabilities { return x.executeCommand }
func (x *WorkspaceClientCapabilities) SetExecuteCommand(value *ExecuteCommandCapabilities) { x.executeCommand = value }
func (x *WorkspaceClientCapabilities) GetWorkspaceFolders() *bool { return x.workspaceFolders }
func (x *WorkspaceClientCapabilities) SetWorkspaceFolders(value *bool) { x.workspaceFolders = value }
func (x *WorkspaceClientCapabilities) GetConfiguration() *bool { return x.configuration }
func (x *WorkspaceClientCapabilities) SetConfiguration(value *bool) { x.configuration = value }
func (x *WorkspaceClientCapabilities) GetSemanticTokens() *SemanticTokensWorkspaceCapabilities { return x.semanticTokens }
func (x *WorkspaceClientCapabilities) SetSemanticTokens(value *SemanticTokensWorkspaceCapabilities) { x.semanticTokens = value }
func (x *WorkspaceClientCapabilities) GetCodeLens() *CodeLensWorkspaceCapabilities { return x.codeLens }
func (x *WorkspaceClientCapabilities) SetCodeLens(value *CodeLensWorkspaceCapabilities) { x.codeLens = value }
func (x *WorkspaceClientCapabilities) GetFileOperations() *FileOperationsWorkspaceCapabilities { return x.fileOperations }
func (x *WorkspaceClientCapabilities) SetFileOperations(value *FileOperationsWorkspaceCapabilities) { x.fileOperations = value }
func (x *WorkspaceClientCapabilities) GetInlayHint() *InlayHintWorkspaceCapabilities { return x.inlayHint }
func (x *WorkspaceClientCapabilities) SetInlayHint(value *InlayHintWorkspaceCapabilities) { x.inlayHint = value }
func (x *WorkspaceClientCapabilities) GetInlineValue() *InlineValueWorkspaceCapabilities { return x.inlineValue }
func (x *WorkspaceClientCapabilities) SetInlineValue(value *InlineValueWorkspaceCapabilities) { x.inlineValue = value }
func (x *WorkspaceClientCapabilities) GetDiagnostics() *DiagnosticWorkspaceCapabilities { return x.diagnostics }
func (x *WorkspaceClientCapabilities) SetDiagnostics(value *DiagnosticWorkspaceCapabilities) { x.diagnostics = value }
func (x *WorkspaceClientCapabilities) String() string { return dataString(x) }

// ClientCapabilities is dormant generated aggregate metadata.
// Source SHA-256 c8f0869cf2336b80f02d85e6d4b4b3310c73b8c4236aa1f4ede9a6d8cd814c68.
// Existing raw InitializeParams capabilities remain untouched. Only direct
// nullable constructors/accessors are translated, not negotiated behavior,
// nested values, experimental Object adaptation or codec/transport.
type ClientCapabilities struct {
	workspace *WorkspaceClientCapabilities
	textDocument *TextDocumentClientCapabilities
	notebookDocument *NotebookDocumentClientCapabilities
	window *WindowClientCapabilities
	general *GeneralClientCapabilities
	experimental any
}
func NewClientCapabilities(workspace *WorkspaceClientCapabilities, textDocument *TextDocumentClientCapabilities, experimental any) *ClientCapabilities {
	return &ClientCapabilities{workspace: workspace, textDocument: textDocument, experimental: experimental}
}
func NewClientCapabilitiesWithWindow(workspace *WorkspaceClientCapabilities, textDocument *TextDocumentClientCapabilities, window *WindowClientCapabilities, experimental any) *ClientCapabilities {
	return &ClientCapabilities{workspace: workspace, textDocument: textDocument, window: window, experimental: experimental}
}
func (x *ClientCapabilities) GetWorkspace() *WorkspaceClientCapabilities { return x.workspace }
func (x *ClientCapabilities) SetWorkspace(value *WorkspaceClientCapabilities) { x.workspace = value }
func (x *ClientCapabilities) GetTextDocument() *TextDocumentClientCapabilities { return x.textDocument }
func (x *ClientCapabilities) SetTextDocument(value *TextDocumentClientCapabilities) { x.textDocument = value }
func (x *ClientCapabilities) GetNotebookDocument() *NotebookDocumentClientCapabilities { return x.notebookDocument }
func (x *ClientCapabilities) SetNotebookDocument(value *NotebookDocumentClientCapabilities) { x.notebookDocument = value }
func (x *ClientCapabilities) GetWindow() *WindowClientCapabilities { return x.window }
func (x *ClientCapabilities) SetWindow(value *WindowClientCapabilities) { x.window = value }
func (x *ClientCapabilities) GetGeneral() *GeneralClientCapabilities { return x.general }
func (x *ClientCapabilities) SetGeneral(value *GeneralClientCapabilities) { x.general = value }
func (x *ClientCapabilities) GetExperimental() any { return x.experimental }
func (x *ClientCapabilities) SetExperimental(value any) { x.experimental = value }
func (x *ClientCapabilities) String() string { return dataString(x) }

// FileOperationPatternOptions is dormant descriptor metadata.
// Source SHA-256 5293284312ef98277bbdc1f5aaaa1e8f13c8d7f2d908613ed909f426a7393001.
type FileOperationPatternOptions struct {
	ignoreCase *bool
}
func NewFileOperationPatternOptions(ignoreCase *bool) *FileOperationPatternOptions {
	return &FileOperationPatternOptions{ignoreCase: ignoreCase}
}
func (x *FileOperationPatternOptions) GetIgnoreCase() *bool { return x.ignoreCase }
func (x *FileOperationPatternOptions) SetIgnoreCase(value *bool) { x.ignoreCase = value }
func (x *FileOperationPatternOptions) Equals(other any) bool {
	y, ok := other.(*FileOperationPatternOptions)
	return ok && y != nil && (x == y || equalProtocolOptionalBoolean(x.ignoreCase, y.ignoreCase))
}
func (x *FileOperationPatternOptions) HashCode() int32 { return 31 + nullableProtocolBooleanValueHash(x.ignoreCase) }
func (x *FileOperationPatternOptions) String() string { return dataString(x) }

// FileOperationPattern is dormant descriptor metadata only.
// Source SHA-256 58887bd9888aee4af3c1bf1228ad814440205b22b148c3596ed7f903fb2ecf36.
// No pattern is evaluated, matched or used to access files.
type FileOperationPattern struct {
	glob *string
	matches *string
	options *FileOperationPatternOptions
}
func NewFileOperationPattern(glob *string) *FileOperationPattern {
	return &FileOperationPattern{glob: required(glob, "glob")}
}
func (x *FileOperationPattern) GetGlob() *string { return x.glob }
func (x *FileOperationPattern) SetGlob(value *string) { x.glob = required(value, "glob") }
func (x *FileOperationPattern) GetMatches() *string { return x.matches }
func (x *FileOperationPattern) SetMatches(value *string) { x.matches = value }
func (x *FileOperationPattern) GetOptions() *FileOperationPatternOptions { return x.options }
func (x *FileOperationPattern) SetOptions(value *FileOperationPatternOptions) { x.options = value }
func (x *FileOperationPattern) String() string { return dataString(x) }

// FileOperationFilter is dormant generated descriptor metadata only.
// Source SHA-256 dc14411c29257299b9f403fb165d1b21a16870584654cd0d5875798887deaf43.
// Nested value/codec methods are held; no filtering, URI resolution or
// resource operation is implemented here.
type FileOperationFilter struct {
	pattern *FileOperationPattern
	scheme *string
}
func NewFileOperationFilter(pattern *FileOperationPattern) *FileOperationFilter {
	return &FileOperationFilter{pattern: required(pattern, "pattern")}
}
func NewFileOperationFilterWithScheme(pattern *FileOperationPattern, scheme *string) *FileOperationFilter {
	x := NewFileOperationFilter(pattern)
	x.scheme = scheme
	return x
}
func (x *FileOperationFilter) GetPattern() *FileOperationPattern { return x.pattern }
func (x *FileOperationFilter) SetPattern(value *FileOperationPattern) { x.pattern = required(value, "pattern") }
func (x *FileOperationFilter) GetScheme() *string { return x.scheme }
func (x *FileOperationFilter) SetScheme(value *string) { x.scheme = value }
func (x *FileOperationFilter) String() string { return dataString(x) }

// FileOperationOptions is dormant generated metadata.
// Source SHA-256 61e49c2d566c114b057101cb06384ec68fe7e4b6da2d69e2cd0e706aadba926a.
// No filter is evaluated and no resource operation is performed.
type FileOperationOptions struct {
	filters []*FileOperationFilter
}
func NewFileOperationOptions(filters []*FileOperationFilter) *FileOperationOptions {
	x := &FileOperationOptions{}
	x.SetFilters(filters)
	return x
}
func NewEmptyFileOperationOptions() *FileOperationOptions {
	return NewFileOperationOptions(make([]*FileOperationFilter, 0))
}
func (x *FileOperationOptions) GetFilters() []*FileOperationFilter { return x.filters }
func (x *FileOperationOptions) SetFilters(value []*FileOperationFilter) {
	if value == nil {
		throw(nullPointer, "Property must not be null: filters")
	}
	x.filters = value
}
func (x *FileOperationOptions) String() string { return dataString(x) }

// FileOperationsServerCapabilities is dormant aggregate metadata only.
// Source SHA-256 c61752ececed9e36ad3179079bb24e5154e7f6d0a2a4567ac1e750676370b606.
// No operations or notifications are enabled; nested value/codec methods held.
type FileOperationsServerCapabilities struct {
	didCreate *FileOperationOptions
	willCreate *FileOperationOptions
	didRename *FileOperationOptions
	willRename *FileOperationOptions
	didDelete *FileOperationOptions
	willDelete *FileOperationOptions
}
func NewFileOperationsServerCapabilities() *FileOperationsServerCapabilities { return &FileOperationsServerCapabilities{} }
func (x *FileOperationsServerCapabilities) GetDidCreate() *FileOperationOptions { return x.didCreate }
func (x *FileOperationsServerCapabilities) SetDidCreate(value *FileOperationOptions) { x.didCreate = value }
func (x *FileOperationsServerCapabilities) GetWillCreate() *FileOperationOptions { return x.willCreate }
func (x *FileOperationsServerCapabilities) SetWillCreate(value *FileOperationOptions) { x.willCreate = value }
func (x *FileOperationsServerCapabilities) GetDidRename() *FileOperationOptions { return x.didRename }
func (x *FileOperationsServerCapabilities) SetDidRename(value *FileOperationOptions) { x.didRename = value }
func (x *FileOperationsServerCapabilities) GetWillRename() *FileOperationOptions { return x.willRename }
func (x *FileOperationsServerCapabilities) SetWillRename(value *FileOperationOptions) { x.willRename = value }
func (x *FileOperationsServerCapabilities) GetDidDelete() *FileOperationOptions { return x.didDelete }
func (x *FileOperationsServerCapabilities) SetDidDelete(value *FileOperationOptions) { x.didDelete = value }
func (x *FileOperationsServerCapabilities) GetWillDelete() *FileOperationOptions { return x.willDelete }
func (x *FileOperationsServerCapabilities) SetWillDelete(value *FileOperationOptions) { x.willDelete = value }
func (x *FileOperationsServerCapabilities) String() string { return dataString(x) }

// WorkspaceServerCapabilities is dormant generated aggregate metadata.
// Source SHA-256 4289a23c2aaa3c773d5e06a4a25b8c50e09e158392cae64307a59420c391e195.
// No actual workspace capability is negotiated or wired.
type WorkspaceServerCapabilities struct {
	workspaceFolders *WorkspaceFoldersOptions
	fileOperations *FileOperationsServerCapabilities
}
func NewWorkspaceServerCapabilities(workspaceFolders *WorkspaceFoldersOptions) *WorkspaceServerCapabilities {
	return &WorkspaceServerCapabilities{workspaceFolders: workspaceFolders}
}
func (x *WorkspaceServerCapabilities) GetWorkspaceFolders() *WorkspaceFoldersOptions { return x.workspaceFolders }
func (x *WorkspaceServerCapabilities) SetWorkspaceFolders(value *WorkspaceFoldersOptions) { x.workspaceFolders = value }
func (x *WorkspaceServerCapabilities) GetFileOperations() *FileOperationsServerCapabilities { return x.fileOperations }
func (x *WorkspaceServerCapabilities) SetFileOperations(value *FileOperationsServerCapabilities) { x.fileOperations = value }
func (x *WorkspaceServerCapabilities) String() string { return dataString(x) }

// WorkDoneProgressOptions retains only the original two metadata method shapes.
// Source SHA-256 827263ecff3e813a30c76fc17c0caf841ff76f79a82007a3952cc6a718dfcc99.
type WorkDoneProgressOptions interface {
	GetWorkDoneProgress() *bool
	SetWorkDoneProgress(workDoneProgress *bool)
}

// ExecuteCommandOptions is dormant generated descriptor metadata only.
// Source SHA-256 9fd695b4344d1277b698ad85fe9467185f9e5989e0303ad13eafcb578f78680b.
// No command is accepted, registered, resolved or executed.
type ExecuteCommandOptions struct {
	commands []string
	workDoneProgress *bool
}
func NewExecuteCommandOptions(commands []string) *ExecuteCommandOptions {
	x := &ExecuteCommandOptions{}
	x.SetCommands(commands)
	return x
}
func NewEmptyExecuteCommandOptions() *ExecuteCommandOptions {
	return NewExecuteCommandOptions(make([]string, 0))
}
func (x *ExecuteCommandOptions) GetCommands() []string { return x.commands }
func (x *ExecuteCommandOptions) SetCommands(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: commands")
	}
	x.commands = value
}
func (x *ExecuteCommandOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *ExecuteCommandOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *ExecuteCommandOptions) Equals(other any) bool {
	y, ok := other.(*ExecuteCommandOptions)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolStringList(x.commands, y.commands)))
}
func (x *ExecuteCommandOptions) HashCode() int32 {
	h, ok := protocolStringListValueHash(x.commands)
	if !ok {
		return dataHash(x)
	}
	return 31*workDoneOptionValueHash(x.workDoneProgress) + h
}
func (x *ExecuteCommandOptions) String() string { return dataString(x) }

// ExecuteCommandRegistrationOptions is dormant generated descriptor metadata only.
// Source SHA-256 f8e266db02b02e1a58d47536590c26d0f6cb0c946dfc2cdccd7002b6f7f85948.
// No command is accepted, registered, resolved or executed.
type ExecuteCommandRegistrationOptions struct {
	commands []string
	workDoneProgress *bool
}
func NewExecuteCommandRegistrationOptions() *ExecuteCommandRegistrationOptions {
	return &ExecuteCommandRegistrationOptions{commands: make([]string, 0)}
}
func (x *ExecuteCommandRegistrationOptions) GetCommands() []string { return x.commands }
func (x *ExecuteCommandRegistrationOptions) SetCommands(value []string) {
	if value == nil {
		throw(nullPointer, "Property must not be null: commands")
	}
	x.commands = value
}
func (x *ExecuteCommandRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *ExecuteCommandRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *ExecuteCommandRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*ExecuteCommandRegistrationOptions)
	return ok && y != nil && (x == y || (equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) &&
		equalProtocolStringList(x.commands, y.commands)))
}
func (x *ExecuteCommandRegistrationOptions) HashCode() int32 {
	h, ok := protocolStringListValueHash(x.commands)
	if !ok {
		return dataHash(x)
	}
	return 31*workDoneOptionValueHash(x.workDoneProgress) + h
}
func (x *ExecuteCommandRegistrationOptions) String() string { return dataString(x) }

// NotebookDocumentFilter is dormant generated descriptor metadata.
// Source SHA-256 68d1782477319930b01f07d64efe281344f0552a1492c5e08b19248aa901a6d1.
// No glob evaluation, matching or URI resolution is performed.
type NotebookDocumentFilter struct {
	notebookType *string
	scheme *string
	pattern *string
}
func NewNotebookDocumentFilter() *NotebookDocumentFilter { return &NotebookDocumentFilter{} }
func (x *NotebookDocumentFilter) GetNotebookType() *string { return x.notebookType }
func (x *NotebookDocumentFilter) SetNotebookType(value *string) { x.notebookType = value }
func (x *NotebookDocumentFilter) GetScheme() *string { return x.scheme }
func (x *NotebookDocumentFilter) SetScheme(value *string) { x.scheme = value }
func (x *NotebookDocumentFilter) GetPattern() *string { return x.pattern }
func (x *NotebookDocumentFilter) SetPattern(value *string) { x.pattern = value }
func (x *NotebookDocumentFilter) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentFilter)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.notebookType, y.notebookType) &&
		equalProtocolOptionalString(x.scheme, y.scheme) && equalProtocolOptionalString(x.pattern, y.pattern)))
}
func (x *NotebookDocumentFilter) HashCode() int32 {
	notebook, nOK := nullableProtocolStringValueHash(x.notebookType)
	scheme, sOK := nullableProtocolStringValueHash(x.scheme)
	pattern, pOK := nullableProtocolStringValueHash(x.pattern)
	if !nOK || !sOK || !pOK {
		return dataHash(x)
	}
	return 31*(31*(31+notebook)+scheme) + pattern
}
func (x *NotebookDocumentFilter) String() string { return dataString(x) }

// NotebookSelectorCell is dormant generated descriptor metadata.
// Source SHA-256 4d21c779fc9060e6460246e59b8643e163f63af5ea1ffceae9b971bca8f3f11c.
type NotebookSelectorCell struct {
	language *string
}
func NewNotebookSelectorCell(language *string) *NotebookSelectorCell {
	return &NotebookSelectorCell{language: required(language, "language")}
}
func (x *NotebookSelectorCell) GetLanguage() *string { return x.language }
func (x *NotebookSelectorCell) SetLanguage(value *string) { x.language = required(value, "language") }
func (x *NotebookSelectorCell) Equals(other any) bool {
	y, ok := other.(*NotebookSelectorCell)
	return ok && y != nil && (x == y || equalProtocolOptionalString(x.language, y.language))
}
func (x *NotebookSelectorCell) HashCode() int32 {
	h, ok := nullableProtocolStringValueHash(x.language)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}
func (x *NotebookSelectorCell) String() string { return dataString(x) }

// NotebookCellTextDocumentFilter is dormant descriptor metadata only.
// Source SHA-256 20b1a924f876f683cfaeb86689b8538c2923bf009a70f8eff10fc899474c8058.
// The required union's original typed setters reject nil before assignment.
type NotebookCellTextDocumentFilter struct {
	notebook *Either[string, *NotebookDocumentFilter]
	language *string
}
func NewNotebookCellTextDocumentFilter(notebook *Either[string, *NotebookDocumentFilter]) *NotebookCellTextDocumentFilter {
	return &NotebookCellTextDocumentFilter{notebook: required(notebook, "notebook")}
}
func NewNotebookCellTextDocumentFilterWithLanguage(notebook *Either[string, *NotebookDocumentFilter], language *string) *NotebookCellTextDocumentFilter {
	x := NewNotebookCellTextDocumentFilter(notebook)
	x.language = language
	return x
}
func (x *NotebookCellTextDocumentFilter) GetNotebook() *Either[string, *NotebookDocumentFilter] { return x.notebook }
func (x *NotebookCellTextDocumentFilter) SetNotebook(value *Either[string, *NotebookDocumentFilter]) { x.notebook = required(value, "notebook") }
func (x *NotebookCellTextDocumentFilter) SetNotebookString(value *string) {
	x.notebook = EitherForLeft[string, *NotebookDocumentFilter](*required(value, "notebook"))
}
func (x *NotebookCellTextDocumentFilter) SetNotebookFilter(value *NotebookDocumentFilter) {
	x.notebook = EitherForRight[string, *NotebookDocumentFilter](required(value, "notebook"))
}
func (x *NotebookCellTextDocumentFilter) GetLanguage() *string { return x.language }
func (x *NotebookCellTextDocumentFilter) SetLanguage(value *string) { x.language = value }
func (x *NotebookCellTextDocumentFilter) String() string { return dataString(x) }

// NotebookSelector is dormant descriptor metadata only.
// Source SHA-256 adcd8f0588f07be7ad1d032cf479bf942d8402542807cb0dfffd9442c88c0a13.
// Unlike the cell text filter, this union is nullable and typed nil clears.
// No nested value/codec, matching, sync, notebook access or execution.
type NotebookSelector struct {
	notebook *Either[string, *NotebookDocumentFilter]
	cells []*NotebookSelectorCell
}
func NewNotebookSelector() *NotebookSelector { return &NotebookSelector{} }
func (x *NotebookSelector) GetNotebook() *Either[string, *NotebookDocumentFilter] { return x.notebook }
func (x *NotebookSelector) SetNotebook(value *Either[string, *NotebookDocumentFilter]) { x.notebook = value }
func (x *NotebookSelector) SetNotebookString(value *string) {
	if value == nil {
		x.notebook = nil
		return
	}
	x.notebook = EitherForLeft[string, *NotebookDocumentFilter](*value)
}
func (x *NotebookSelector) SetNotebookFilter(value *NotebookDocumentFilter) {
	if value == nil {
		x.notebook = nil
		return
	}
	x.notebook = EitherForRight[string, *NotebookDocumentFilter](value)
}
func (x *NotebookSelector) GetCells() []*NotebookSelectorCell { return x.cells }
func (x *NotebookSelector) SetCells(value []*NotebookSelectorCell) { x.cells = value }
func (x *NotebookSelector) String() string { return dataString(x) }

// NotebookDocumentSyncOptions is dormant generated descriptor metadata.
// Source SHA-256 6c3a79ccf91572970da8da627c520108aec80ad08eefe54f8433d4357d1a6386.
// No selector is evaluated and no notebook is accessed, synced or registered.
// Nested value/codec methods and actual negotiation are outside scope.
type NotebookDocumentSyncOptions struct {
	notebookSelector []*NotebookSelector
	save *bool
}
func NewNotebookDocumentSyncOptions(notebookSelector []*NotebookSelector) *NotebookDocumentSyncOptions {
	x := &NotebookDocumentSyncOptions{}
	x.SetNotebookSelector(notebookSelector)
	return x
}
func NewEmptyNotebookDocumentSyncOptions() *NotebookDocumentSyncOptions {
	return NewNotebookDocumentSyncOptions(make([]*NotebookSelector, 0))
}
func NewNotebookDocumentSyncOptionsWithSave(notebookSelector []*NotebookSelector, save *bool) *NotebookDocumentSyncOptions {
	x := NewNotebookDocumentSyncOptions(notebookSelector)
	x.save = save
	return x
}
func (x *NotebookDocumentSyncOptions) GetNotebookSelector() []*NotebookSelector { return x.notebookSelector }
func (x *NotebookDocumentSyncOptions) SetNotebookSelector(value []*NotebookSelector) {
	if value == nil {
		throw(nullPointer, "Property must not be null: notebookSelector")
	}
	x.notebookSelector = value
}
func (x *NotebookDocumentSyncOptions) GetSave() *bool { return x.save }
func (x *NotebookDocumentSyncOptions) SetSave(value *bool) { x.save = value }
func (x *NotebookDocumentSyncOptions) String() string { return dataString(x) }

// NotebookDocumentSyncRegistrationOptions is dormant generated descriptor metadata.
// Source SHA-256 2a3d3875f9f068b3f513206552ad592615609c18b6618f6f9935ad820a369181.
// No selector is evaluated and no notebook is accessed, synced or registered.
// Nested value/codec methods and actual negotiation are outside scope.
type NotebookDocumentSyncRegistrationOptions struct {
	id *string
	notebookSelector []*NotebookSelector
	save *bool
}
func NewNotebookDocumentSyncRegistrationOptions(notebookSelector []*NotebookSelector) *NotebookDocumentSyncRegistrationOptions {
	x := &NotebookDocumentSyncRegistrationOptions{}
	x.SetNotebookSelector(notebookSelector)
	return x
}
func NewEmptyNotebookDocumentSyncRegistrationOptions() *NotebookDocumentSyncRegistrationOptions {
	return NewNotebookDocumentSyncRegistrationOptions(make([]*NotebookSelector, 0))
}
func NewNotebookDocumentSyncRegistrationOptionsWithSave(notebookSelector []*NotebookSelector, save *bool) *NotebookDocumentSyncRegistrationOptions {
	x := NewNotebookDocumentSyncRegistrationOptions(notebookSelector)
	x.save = save
	return x
}
func (x *NotebookDocumentSyncRegistrationOptions) GetId() *string { return x.id }
func (x *NotebookDocumentSyncRegistrationOptions) SetId(value *string) { x.id = value }
func (x *NotebookDocumentSyncRegistrationOptions) GetNotebookSelector() []*NotebookSelector { return x.notebookSelector }
func (x *NotebookDocumentSyncRegistrationOptions) SetNotebookSelector(value []*NotebookSelector) {
	if value == nil {
		throw(nullPointer, "Property must not be null: notebookSelector")
	}
	x.notebookSelector = value
}
func (x *NotebookDocumentSyncRegistrationOptions) GetSave() *bool { return x.save }
func (x *NotebookDocumentSyncRegistrationOptions) SetSave(value *bool) { x.save = value }
func (x *NotebookDocumentSyncRegistrationOptions) String() string { return dataString(x) }

// NotebookDocumentIdentifier is dormant generated identifier metadata.
// Source SHA-256 9d6f81881e58822f0135a66e56a19d77290d912070ccdb70cb725d27c1e20999.
type NotebookDocumentIdentifier struct {
	uri *string
}
func NewNotebookDocumentIdentifier(uri *string) *NotebookDocumentIdentifier {
	return &NotebookDocumentIdentifier{uri: required(uri, "uri")}
}
func (x *NotebookDocumentIdentifier) GetUri() *string { return x.uri }
func (x *NotebookDocumentIdentifier) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *NotebookDocumentIdentifier) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentIdentifier)
	return ok && y != nil && (x == y || equalProtocolOptionalString(x.uri, y.uri))
}
func (x *NotebookDocumentIdentifier) HashCode() int32 {
	h, ok := nullableProtocolStringValueHash(x.uri)
	if !ok {
		return dataHash(x)
	}
	return 31 + h
}
func (x *NotebookDocumentIdentifier) String() string { return dataString(x) }

// VersionedNotebookDocumentIdentifier is dormant generated metadata.
// Source SHA-256 f6f5b1cc2b0e8ebadf58add17526e5692889820a082a3758a4e71952d155eb6e.
// The primitive version is represented within the canonical Java Int domain.
type VersionedNotebookDocumentIdentifier struct {
	version int
	uri *string
}
func NewVersionedNotebookDocumentIdentifier(version int, uri *string) *VersionedNotebookDocumentIdentifier {
	return &VersionedNotebookDocumentIdentifier{version: version, uri: required(uri, "uri")}
}
func (x *VersionedNotebookDocumentIdentifier) GetVersion() int { return x.version }
func (x *VersionedNotebookDocumentIdentifier) SetVersion(value int) { x.version = value }
func (x *VersionedNotebookDocumentIdentifier) GetUri() *string { return x.uri }
func (x *VersionedNotebookDocumentIdentifier) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *VersionedNotebookDocumentIdentifier) Equals(other any) bool {
	y, ok := other.(*VersionedNotebookDocumentIdentifier)
	return ok && y != nil && (x == y || (x.version == y.version && equalProtocolOptionalString(x.uri, y.uri)))
}
func (x *VersionedNotebookDocumentIdentifier) HashCode() int32 {
	version, vOK := nullableProtocolIntValueHash(&x.version)
	uri, uOK := nullableProtocolStringValueHash(x.uri)
	if !vOK || !uOK {
		return dataHash(x)
	}
	return 31*(31+version) + uri
}
func (x *VersionedNotebookDocumentIdentifier) String() string { return dataString(x) }

// NotebookCellKind retains dormant numeric descriptor identities.
// Source SHA-256 f4ae0959c1b695c5b461fdaebef4df12f37216ea25c32ca5911dc46fe083effb.
// Valid represented enum metadata only; no codec protocolNames interface.
type NotebookCellKind int
const (
	NotebookCellKind_Markup NotebookCellKind = 1
	NotebookCellKind_Code NotebookCellKind = 2
)
func NotebookCellKind_ForValue(value int) NotebookCellKind {
	return NotebookCellKind(checkedValue([]string{"Markup", "Code"}, value))
}
func (v NotebookCellKind) GetValue() int { return int(v) }
func (v NotebookCellKind) String() string { return enumName([]string{"Markup", "Code"}, int(v)) }

// ExecutionSummary is dormant generated metadata, not an observed execution.
// Source SHA-256 125834b3ba6373b4d08a6549745edd29e00c36cb2943f52400c48bbb787ebd16.
// No cell is evaluated, executed, altered or marked successful here.
type ExecutionSummary struct {
	executionOrder int
	success *bool
}
func NewExecutionSummary(executionOrder int) *ExecutionSummary {
	return &ExecutionSummary{executionOrder: executionOrder}
}
func NewExecutionSummaryWithSuccess(executionOrder int, success *bool) *ExecutionSummary {
	x := NewExecutionSummary(executionOrder)
	x.success = success
	return x
}
func (x *ExecutionSummary) GetExecutionOrder() int { return x.executionOrder }
func (x *ExecutionSummary) SetExecutionOrder(value int) { x.executionOrder = value }
func (x *ExecutionSummary) GetSuccess() *bool { return x.success }
func (x *ExecutionSummary) SetSuccess(value *bool) { x.success = value }
func (x *ExecutionSummary) Equals(other any) bool {
	y, ok := other.(*ExecutionSummary)
	return ok && y != nil && (x == y || (x.executionOrder == y.executionOrder &&
		equalProtocolOptionalBoolean(x.success, y.success)))
}
func (x *ExecutionSummary) HashCode() int32 {
	order, ok := nullableProtocolIntValueHash(&x.executionOrder)
	if !ok {
		return dataHash(x)
	}
	return 31*(31+order) + nullableProtocolBooleanValueHash(x.success)
}
func (x *ExecutionSummary) String() string { return dataString(x) }

// NotebookCell is dormant generated descriptor metadata.
// Source SHA-256 e2225ff768f9a8979da42bd9ff57ca374476e760a5fc7415c59af05369fcfb9f.
// Valid represented kind and opaque metadata reference only, not nested
// values/codec. No cell content is accessed, evaluated or executed.
type NotebookCell struct {
	kind NotebookCellKind
	document *string
	metadata any
	executionSummary *ExecutionSummary
}
func NewNotebookCell(kind NotebookCellKind, document *string) *NotebookCell {
	x := &NotebookCell{}
	x.SetKind(kind)
	x.SetDocument(document)
	return x
}
func (x *NotebookCell) GetKind() NotebookCellKind { return x.kind }
func (x *NotebookCell) SetKind(value NotebookCellKind) {
	if value == 0 {
		throw(nullPointer, "Property must not be null: kind")
	}
	x.kind = value
}
func (x *NotebookCell) GetDocument() *string { return x.document }
func (x *NotebookCell) SetDocument(value *string) { x.document = required(value, "document") }
func (x *NotebookCell) GetMetadata() any { return x.metadata }
func (x *NotebookCell) SetMetadata(value any) { x.metadata = value }
func (x *NotebookCell) GetExecutionSummary() *ExecutionSummary { return x.executionSummary }
func (x *NotebookCell) SetExecutionSummary(value *ExecutionSummary) { x.executionSummary = value }
func (x *NotebookCell) String() string { return dataString(x) }

// NotebookDocument is dormant generated descriptor metadata.
// Source SHA-256 663783a7e6c8089970ad7ecc5037109f387c5559f69e5b7681596026da34b9ca.
// Primitive version is represented within the Java Int domain. No notebook
// is opened, modified, synced or executed; nested values/codec held.
type NotebookDocument struct {
	uri *string
	notebookType *string
	version int
	metadata any
	cells []*NotebookCell
}
func NewNotebookDocument(uri, notebookType *string, version int, cells []*NotebookCell) *NotebookDocument {
	x := &NotebookDocument{}
	x.SetUri(uri)
	x.SetNotebookType(notebookType)
	x.version = version
	x.SetCells(cells)
	return x
}
func NewEmptyNotebookDocument() *NotebookDocument {
	return &NotebookDocument{cells: make([]*NotebookCell, 0)}
}
func (x *NotebookDocument) GetUri() *string { return x.uri }
func (x *NotebookDocument) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *NotebookDocument) GetNotebookType() *string { return x.notebookType }
func (x *NotebookDocument) SetNotebookType(value *string) { x.notebookType = required(value, "notebookType") }
func (x *NotebookDocument) GetVersion() int { return x.version }
func (x *NotebookDocument) SetVersion(value int) { x.version = value }
func (x *NotebookDocument) GetMetadata() any { return x.metadata }
func (x *NotebookDocument) SetMetadata(value any) { x.metadata = value }
func (x *NotebookDocument) GetCells() []*NotebookCell { return x.cells }
func (x *NotebookDocument) SetCells(value []*NotebookCell) {
	if value == nil {
		throw(nullPointer, "Property must not be null: cells")
	}
	x.cells = value
}
func (x *NotebookDocument) String() string { return dataString(x) }

// DidOpenNotebookDocumentParams is dormant generated descriptor metadata only.
// Source SHA-256 2237d2748837e74ea72f0afb5d4885a261e84e195b56c4acc6175df64c946834.
// No notebook or cell is actually opened/closed/accessed or synchronized.
type DidOpenNotebookDocumentParams struct {
	notebookDocument *NotebookDocument
	cellTextDocuments []*TextDocumentItem
}
func NewDidOpenNotebookDocumentParams(notebookDocument *NotebookDocument, cellTextDocuments []*TextDocumentItem) *DidOpenNotebookDocumentParams {
	x := &DidOpenNotebookDocumentParams{notebookDocument: required(notebookDocument, "notebookDocument")}
	x.SetCellTextDocuments(cellTextDocuments)
	return x
}
func NewEmptyDidOpenNotebookDocumentParams() *DidOpenNotebookDocumentParams {
	return &DidOpenNotebookDocumentParams{cellTextDocuments: make([]*TextDocumentItem, 0)}
}
func (x *DidOpenNotebookDocumentParams) GetNotebookDocument() *NotebookDocument { return x.notebookDocument }
func (x *DidOpenNotebookDocumentParams) SetNotebookDocument(value *NotebookDocument) { x.notebookDocument = required(value, "notebookDocument") }
func (x *DidOpenNotebookDocumentParams) GetCellTextDocuments() []*TextDocumentItem { return x.cellTextDocuments }
func (x *DidOpenNotebookDocumentParams) SetCellTextDocuments(value []*TextDocumentItem) {
	if value == nil {
		throw(nullPointer, "Property must not be null: cellTextDocuments")
	}
	x.cellTextDocuments = value
}
func (x *DidOpenNotebookDocumentParams) String() string { return dataString(x) }

// DidCloseNotebookDocumentParams is dormant generated descriptor metadata only.
// Source SHA-256 0e7f54e9a9c3b251b8445eaf7f039b4c03e8b95670e2ffa353211db0d7d08ce8.
// No notebook or cell is actually opened/closed/accessed or synchronized.
type DidCloseNotebookDocumentParams struct {
	notebookDocument *NotebookDocumentIdentifier
	cellTextDocuments []*TextDocumentIdentifier
}
func NewDidCloseNotebookDocumentParams(notebookDocument *NotebookDocumentIdentifier, cellTextDocuments []*TextDocumentIdentifier) *DidCloseNotebookDocumentParams {
	x := &DidCloseNotebookDocumentParams{notebookDocument: required(notebookDocument, "notebookDocument")}
	x.SetCellTextDocuments(cellTextDocuments)
	return x
}
func (x *DidCloseNotebookDocumentParams) GetNotebookDocument() *NotebookDocumentIdentifier { return x.notebookDocument }
func (x *DidCloseNotebookDocumentParams) SetNotebookDocument(value *NotebookDocumentIdentifier) { x.notebookDocument = required(value, "notebookDocument") }
func (x *DidCloseNotebookDocumentParams) GetCellTextDocuments() []*TextDocumentIdentifier { return x.cellTextDocuments }
func (x *DidCloseNotebookDocumentParams) SetCellTextDocuments(value []*TextDocumentIdentifier) {
	if value == nil {
		throw(nullPointer, "Property must not be null: cellTextDocuments")
	}
	x.cellTextDocuments = value
}
func (x *DidCloseNotebookDocumentParams) String() string { return dataString(x) }

// DidSaveNotebookDocumentParams is dormant descriptor metadata only.
// Source SHA-256 f08c6413decae0b3cb713644b61bc007632c3ab50bc8e0188c3a67403869d8a3.
// Nested value/codec methods are held; no save or notification is performed.
type DidSaveNotebookDocumentParams struct {
	notebookDocument *NotebookDocumentIdentifier
}
func NewDidSaveNotebookDocumentParams(notebookDocument *NotebookDocumentIdentifier) *DidSaveNotebookDocumentParams {
	return &DidSaveNotebookDocumentParams{notebookDocument: required(notebookDocument, "notebookDocument")}
}
func (x *DidSaveNotebookDocumentParams) GetNotebookDocument() *NotebookDocumentIdentifier { return x.notebookDocument }
func (x *DidSaveNotebookDocumentParams) SetNotebookDocument(value *NotebookDocumentIdentifier) { x.notebookDocument = required(value, "notebookDocument") }
func (x *DidSaveNotebookDocumentParams) String() string { return dataString(x) }

// NotebookCellArrayChange is dormant generated descriptor metadata.
// Source SHA-256 1fca7434153f980ab58953205733180089d294037e7a2071a7d1d1b223f7befb.
// Canonical Java Int representation; no array modification is performed.
type NotebookCellArrayChange struct {
	start int
	deleteCount int
	cells []*NotebookCell
}
func NewNotebookCellArrayChange(start, deleteCount int) *NotebookCellArrayChange {
	return &NotebookCellArrayChange{start: start, deleteCount: deleteCount}
}
func NewNotebookCellArrayChangeWithCells(start, deleteCount int, cells []*NotebookCell) *NotebookCellArrayChange {
	x := NewNotebookCellArrayChange(start, deleteCount)
	x.cells = cells
	return x
}
func (x *NotebookCellArrayChange) GetStart() int { return x.start }
func (x *NotebookCellArrayChange) SetStart(value int) { x.start = value }
func (x *NotebookCellArrayChange) GetDeleteCount() int { return x.deleteCount }
func (x *NotebookCellArrayChange) SetDeleteCount(value int) { x.deleteCount = value }
func (x *NotebookCellArrayChange) GetCells() []*NotebookCell { return x.cells }
func (x *NotebookCellArrayChange) SetCells(value []*NotebookCell) { x.cells = value }
func (x *NotebookCellArrayChange) String() string { return dataString(x) }

// NotebookDocumentChangeEventCellStructure is dormant descriptor metadata.
// Source SHA-256 35fd05028b1ff7dbed48db87c940a148cdc6419150ba5ebc1df10f78714a974f.
// No change, open or close is applied to a notebook or cell.
type NotebookDocumentChangeEventCellStructure struct {
	array *NotebookCellArrayChange
	didOpen []*TextDocumentItem
	didClose []*TextDocumentIdentifier
}
func NewNotebookDocumentChangeEventCellStructure(array *NotebookCellArrayChange) *NotebookDocumentChangeEventCellStructure {
	return &NotebookDocumentChangeEventCellStructure{array: required(array, "array")}
}
func (x *NotebookDocumentChangeEventCellStructure) GetArray() *NotebookCellArrayChange { return x.array }
func (x *NotebookDocumentChangeEventCellStructure) SetArray(value *NotebookCellArrayChange) { x.array = required(value, "array") }
func (x *NotebookDocumentChangeEventCellStructure) GetDidOpen() []*TextDocumentItem { return x.didOpen }
func (x *NotebookDocumentChangeEventCellStructure) SetDidOpen(value []*TextDocumentItem) { x.didOpen = value }
func (x *NotebookDocumentChangeEventCellStructure) GetDidClose() []*TextDocumentIdentifier { return x.didClose }
func (x *NotebookDocumentChangeEventCellStructure) SetDidClose(value []*TextDocumentIdentifier) { x.didClose = value }
func (x *NotebookDocumentChangeEventCellStructure) String() string { return dataString(x) }

// NotebookDocumentChangeEventCellTextContent is dormant metadata only.
// Source SHA-256 016b5eba1fb2b059ca89fa8ba695ca8be3c228bf73307a8f6406eb106c8c889c.
// No text is accessed or changed; nested values/codec are held.
type NotebookDocumentChangeEventCellTextContent struct {
	document *VersionedTextDocumentIdentifier
	changes []*TextDocumentContentChangeEvent
}
func NewNotebookDocumentChangeEventCellTextContent(document *VersionedTextDocumentIdentifier, changes []*TextDocumentContentChangeEvent) *NotebookDocumentChangeEventCellTextContent {
	x := &NotebookDocumentChangeEventCellTextContent{document: required(document, "document")}
	x.SetChanges(changes)
	return x
}
func NewEmptyNotebookDocumentChangeEventCellTextContent() *NotebookDocumentChangeEventCellTextContent {
	return &NotebookDocumentChangeEventCellTextContent{changes: make([]*TextDocumentContentChangeEvent, 0)}
}
func (x *NotebookDocumentChangeEventCellTextContent) GetDocument() *VersionedTextDocumentIdentifier { return x.document }
func (x *NotebookDocumentChangeEventCellTextContent) SetDocument(value *VersionedTextDocumentIdentifier) { x.document = required(value, "document") }
func (x *NotebookDocumentChangeEventCellTextContent) GetChanges() []*TextDocumentContentChangeEvent { return x.changes }
func (x *NotebookDocumentChangeEventCellTextContent) SetChanges(value []*TextDocumentContentChangeEvent) {
	if value == nil {
		throw(nullPointer, "Property must not be null: changes")
	}
	x.changes = value
}
func (x *NotebookDocumentChangeEventCellTextContent) String() string { return dataString(x) }

// NotebookDocumentChangeEventCells is dormant metadata, not a state change.
// Source SHA-256 9a5ffc375106c7b9070688dc4c9da62a2b1d5c0678c27aaf58b9cd966f372605.
type NotebookDocumentChangeEventCells struct {
	structure *NotebookDocumentChangeEventCellStructure
	data []*NotebookCell
	textContent []*NotebookDocumentChangeEventCellTextContent
}
func NewNotebookDocumentChangeEventCells() *NotebookDocumentChangeEventCells {
	return &NotebookDocumentChangeEventCells{}
}
func (x *NotebookDocumentChangeEventCells) GetStructure() *NotebookDocumentChangeEventCellStructure { return x.structure }
func (x *NotebookDocumentChangeEventCells) SetStructure(value *NotebookDocumentChangeEventCellStructure) { x.structure = value }
func (x *NotebookDocumentChangeEventCells) GetData() []*NotebookCell { return x.data }
func (x *NotebookDocumentChangeEventCells) SetData(value []*NotebookCell) { x.data = value }
func (x *NotebookDocumentChangeEventCells) GetTextContent() []*NotebookDocumentChangeEventCellTextContent { return x.textContent }
func (x *NotebookDocumentChangeEventCells) SetTextContent(value []*NotebookDocumentChangeEventCellTextContent) { x.textContent = value }
func (x *NotebookDocumentChangeEventCells) String() string { return dataString(x) }

// NotebookDocumentChangeEvent is dormant generated descriptor metadata.
// Source SHA-256 a147e134b1b408e26c6280512719e92862b967e84e0b8c9936a8d075edf7bc02.
// Opaque reference metadata only; no adapted Object codec or nested values.
type NotebookDocumentChangeEvent struct {
	metadata any
	cells *NotebookDocumentChangeEventCells
}
func NewNotebookDocumentChangeEvent() *NotebookDocumentChangeEvent {
	return &NotebookDocumentChangeEvent{}
}
func (x *NotebookDocumentChangeEvent) GetMetadata() any { return x.metadata }
func (x *NotebookDocumentChangeEvent) SetMetadata(value any) { x.metadata = value }
func (x *NotebookDocumentChangeEvent) GetCells() *NotebookDocumentChangeEventCells { return x.cells }
func (x *NotebookDocumentChangeEvent) SetCells(value *NotebookDocumentChangeEventCells) { x.cells = value }
func (x *NotebookDocumentChangeEvent) String() string { return dataString(x) }

// DidChangeNotebookDocumentParams is dormant generated descriptor metadata.
// Source SHA-256 91a995c63da2ecd6a4995ce60a607bc5359493cfcef1993b2f5ad9c705b1d689.
// No state change is applied or notification emitted; nested values/codec held.
type DidChangeNotebookDocumentParams struct {
	notebookDocument *VersionedNotebookDocumentIdentifier
	change *NotebookDocumentChangeEvent
}
func NewDidChangeNotebookDocumentParams(notebookDocument *VersionedNotebookDocumentIdentifier, change *NotebookDocumentChangeEvent) *DidChangeNotebookDocumentParams {
	return &DidChangeNotebookDocumentParams{notebookDocument: required(notebookDocument, "notebookDocument"), change: required(change, "change")}
}
func (x *DidChangeNotebookDocumentParams) GetNotebookDocument() *VersionedNotebookDocumentIdentifier { return x.notebookDocument }
func (x *DidChangeNotebookDocumentParams) SetNotebookDocument(value *VersionedNotebookDocumentIdentifier) { x.notebookDocument = required(value, "notebookDocument") }
func (x *DidChangeNotebookDocumentParams) GetChange() *NotebookDocumentChangeEvent { return x.change }
func (x *DidChangeNotebookDocumentParams) SetChange(value *NotebookDocumentChangeEvent) { x.change = required(value, "change") }
func (x *DidChangeNotebookDocumentParams) String() string { return dataString(x) }

// TextDocumentEdit is dormant generated descriptor metadata only.
// Source SHA-256 8024a4e6ff6686e9fea57d3f27c08eee286ae3896f91f4509280044c1b0e2b11.
// No edits are applied; nested values and polymorphic TextEdit/codec are held.
type TextDocumentEdit struct {
	textDocument *VersionedTextDocumentIdentifier
	edits []*TextEdit
}
func NewTextDocumentEdit(textDocument *VersionedTextDocumentIdentifier, edits []*TextEdit) *TextDocumentEdit {
	x := &TextDocumentEdit{textDocument: required(textDocument, "textDocument")}
	x.SetEdits(edits)
	return x
}
func (x *TextDocumentEdit) GetTextDocument() *VersionedTextDocumentIdentifier { return x.textDocument }
func (x *TextDocumentEdit) SetTextDocument(value *VersionedTextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *TextDocumentEdit) GetEdits() []*TextEdit { return x.edits }
func (x *TextDocumentEdit) SetEdits(value []*TextEdit) {
	if value == nil {
		throw(nullPointer, "Property must not be null: edits")
	}
	x.edits = value
}
func (x *TextDocumentEdit) String() string { return dataString(x) }

// AnnotatedTextEdit is dormant generated descriptor metadata.
// Source SHA-256 1e1cacf9b9075203d66754f54d76ea45a1d3e7ef96dc4898a7902ba170ed1889.
// Original TextEdit superclass SHA-256 6af100e001772c5798d5546e6f82c43f07a8d8ac5ad3e4f7cbb00b7c6240f0fc.
// Inherited metadata is flattened; no native polymorphic routing, shared
// TextEdit changes, codec, confirmation or edit implementation.
type AnnotatedTextEdit struct {
	annotationId *string
	range_ *Range
	newText *string
}
func NewAnnotatedTextEdit(range_ *Range, newText, annotationId *string) *AnnotatedTextEdit {
	x := &AnnotatedTextEdit{}
	x.SetRange(range_)
	x.SetNewText(newText)
	x.SetAnnotationId(annotationId)
	return x
}
func (x *AnnotatedTextEdit) GetAnnotationId() *string { return x.annotationId }
func (x *AnnotatedTextEdit) SetAnnotationId(value *string) { x.annotationId = required(value, "annotationId") }
func (x *AnnotatedTextEdit) GetRange() *Range { return x.range_ }
func (x *AnnotatedTextEdit) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *AnnotatedTextEdit) GetNewText() *string { return x.newText }
func (x *AnnotatedTextEdit) SetNewText(value *string) { x.newText = required(value, "newText") }
func (x *AnnotatedTextEdit) String() string { return dataString(x) }

// ChangeAnnotation is dormant generated descriptor metadata only.
// Source SHA-256 73fc5d4417997e24a8eba095b6a9058faa188442fa82214f5dde172441bb69cd.
// No actual confirmation is requested, inferred, granted or bypassed.
type ChangeAnnotation struct {
	label *string
	needsConfirmation *bool
	description *string
}
func NewChangeAnnotation(label *string) *ChangeAnnotation {
	return &ChangeAnnotation{label: required(label, "label")}
}
func (x *ChangeAnnotation) GetLabel() *string { return x.label }
func (x *ChangeAnnotation) SetLabel(value *string) { x.label = required(value, "label") }
func (x *ChangeAnnotation) GetNeedsConfirmation() *bool { return x.needsConfirmation }
func (x *ChangeAnnotation) SetNeedsConfirmation(value *bool) { x.needsConfirmation = value }
func (x *ChangeAnnotation) GetDescription() *string { return x.description }
func (x *ChangeAnnotation) SetDescription(value *string) { x.description = value }
func (x *ChangeAnnotation) Equals(other any) bool {
	y, ok := other.(*ChangeAnnotation)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.label, y.label) &&
		equalProtocolOptionalBoolean(x.needsConfirmation, y.needsConfirmation) &&
		equalProtocolOptionalString(x.description, y.description)))
}
func (x *ChangeAnnotation) HashCode() int32 {
	label, lOK := nullableProtocolStringValueHash(x.label)
	description, dOK := nullableProtocolStringValueHash(x.description)
	if !lOK || !dOK {
		return dataHash(x)
	}
	return 31*(31*(31+label)+nullableProtocolBooleanValueHash(x.needsConfirmation)) + description
}
func (x *ChangeAnnotation) String() string { return dataString(x) }

// Local nominal value methods for dormant generated edit descriptors only.
// AnnotatedTextEdit and TextEdit source SHA-256:
// 1e1cacf9b9075203d66754f54d76ea45a1d3e7ef96dc4898a7902ba170ed1889
// 6af100e001772c5798d5546e6f82c43f07a8d8ac5ad3e4f7cbb00b7c6240f0fc
// No polymorphic insertion, edit application or shared value/codec changes.
func (x *AnnotatedTextEdit) Equals(other any) bool {
	y, ok := other.(*AnnotatedTextEdit)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalRange(x.range_, y.range_) &&
			equalProtocolOptionalString(x.newText, y.newText) &&
			equalProtocolOptionalString(x.annotationId, y.annotationId)))
}
func (x *AnnotatedTextEdit) HashCode() int32 {
	r, rOK := nullableProtocolRangeValueHash(x.range_)
	text, tOK := nullableProtocolStringValueHash(x.newText)
	id, iOK := nullableProtocolStringValueHash(x.annotationId)
	if !rOK || !tOK || !iOK {
		return dataHash(x)
	}
	return 31*(31*(31+r)+text) + id
}

// ColorPresentation source SHA-256:
// 3a9e54a14cf0cd29db449780e170ccd4594f2fd51fe2c630013dc777047bfe32.
// Plain TextEdit references only, with represented nonnull newText strings
// and canonical Range values. Preserve null list vs allocated empty list.
// No application of edits, rendering, or polymorphic/codec behavior.
func equalColorPresentationTextEdit(left, right *TextEdit) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left == right || (equalProtocolOptionalRange(left.range_, right.range_) &&
		left.newText == right.newText)
}
func colorPresentationTextEditHash(value *TextEdit) (int32, bool) {
	if value == nil {
		return 0, true
	}
	r, rOK := nullableProtocolRangeValueHash(value.range_)
	text, tOK := nullableProtocolStringValueHash(&value.newText)
	return 31*(31+r) + text, rOK && tOK
}
func (x *ColorPresentation) Equals(other any) bool {
	y, ok := other.(*ColorPresentation)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalString(x.label, y.label) ||
		!equalColorPresentationTextEdit(x.textEdit, y.textEdit) ||
		(x.additionalTextEdits == nil) != (y.additionalTextEdits == nil) ||
		len(x.additionalTextEdits) != len(y.additionalTextEdits) {
		return false
	}
	for i, edit := range x.additionalTextEdits {
		if !equalColorPresentationTextEdit(edit, y.additionalTextEdits[i]) {
			return false
		}
	}
	return true
}
func (x *ColorPresentation) HashCode() int32 {
	label, lOK := nullableProtocolStringValueHash(x.label)
	edit, eOK := colorPresentationTextEditHash(x.textEdit)
	if !lOK || !eOK {
		return dataHash(x)
	}
	var additional int32
	if x.additionalTextEdits != nil {
		additional = 1
		for _, item := range x.additionalTextEdits {
			h, ok := colorPresentationTextEditHash(item)
			if !ok {
				return dataHash(x)
			}
			additional = 31*additional + h
		}
	}
	return 31*(31*(31+label)+edit) + additional
}

// CreateFileOptions is independent dormant generated metadata only.
// Source SHA-256 8ea60ad06e770e0fdb60bd7662601420b132f99b6ca727e34c9c9e47f972f571.
// No resource operations, policy decisions, registration or codec wiring.
type CreateFileOptions struct {
	overwrite *bool
	ignoreIfExists *bool
}
func NewCreateFileOptions(overwrite, ignoreIfExists *bool) *CreateFileOptions {
	return &CreateFileOptions{overwrite: overwrite, ignoreIfExists: ignoreIfExists}
}
func (x *CreateFileOptions) GetOverwrite() *bool { return x.overwrite }
func (x *CreateFileOptions) SetOverwrite(value *bool) { x.overwrite = value }
func (x *CreateFileOptions) GetIgnoreIfExists() *bool { return x.ignoreIfExists }
func (x *CreateFileOptions) SetIgnoreIfExists(value *bool) { x.ignoreIfExists = value }
func (x *CreateFileOptions) Equals(other any) bool {
	y, ok := other.(*CreateFileOptions)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalBoolean(x.overwrite, y.overwrite) &&
			equalProtocolOptionalBoolean(x.ignoreIfExists, y.ignoreIfExists)))
}
func (x *CreateFileOptions) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.overwrite)) + nullableProtocolBooleanValueHash(x.ignoreIfExists)
}
func (x *CreateFileOptions) String() string { return dataString(x) }

// RenameFileOptions is independent dormant generated metadata only.
// Source SHA-256 73ee6b5a5983ade5ef80aba2c3e69e6deeebaaf6a263f93f0ccb6b270f6ac2f3.
// No resource operations, policy decisions, registration or codec wiring.
type RenameFileOptions struct {
	overwrite *bool
	ignoreIfExists *bool
}
func NewRenameFileOptions(overwrite, ignoreIfExists *bool) *RenameFileOptions {
	return &RenameFileOptions{overwrite: overwrite, ignoreIfExists: ignoreIfExists}
}
func (x *RenameFileOptions) GetOverwrite() *bool { return x.overwrite }
func (x *RenameFileOptions) SetOverwrite(value *bool) { x.overwrite = value }
func (x *RenameFileOptions) GetIgnoreIfExists() *bool { return x.ignoreIfExists }
func (x *RenameFileOptions) SetIgnoreIfExists(value *bool) { x.ignoreIfExists = value }
func (x *RenameFileOptions) Equals(other any) bool {
	y, ok := other.(*RenameFileOptions)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalBoolean(x.overwrite, y.overwrite) &&
			equalProtocolOptionalBoolean(x.ignoreIfExists, y.ignoreIfExists)))
}
func (x *RenameFileOptions) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.overwrite)) + nullableProtocolBooleanValueHash(x.ignoreIfExists)
}
func (x *RenameFileOptions) String() string { return dataString(x) }

// DeleteFileOptions is independent dormant generated metadata only.
// Source SHA-256 5ca3faf0ebdaa2c10870a77624475c7a2a062e0a615cbb08f8aa29ecef306069.
// No resource operations, policy decisions, registration or codec wiring.
type DeleteFileOptions struct {
	recursive *bool
	ignoreIfNotExists *bool
}
func NewDeleteFileOptions(recursive, ignoreIfNotExists *bool) *DeleteFileOptions {
	return &DeleteFileOptions{recursive: recursive, ignoreIfNotExists: ignoreIfNotExists}
}
func (x *DeleteFileOptions) GetRecursive() *bool { return x.recursive }
func (x *DeleteFileOptions) SetRecursive(value *bool) { x.recursive = value }
func (x *DeleteFileOptions) GetIgnoreIfNotExists() *bool { return x.ignoreIfNotExists }
func (x *DeleteFileOptions) SetIgnoreIfNotExists(value *bool) { x.ignoreIfNotExists = value }
func (x *DeleteFileOptions) Equals(other any) bool {
	y, ok := other.(*DeleteFileOptions)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalBoolean(x.recursive, y.recursive) &&
			equalProtocolOptionalBoolean(x.ignoreIfNotExists, y.ignoreIfNotExists)))
}
func (x *DeleteFileOptions) HashCode() int32 {
	return 31*(31+nullableProtocolBooleanValueHash(x.recursive)) + nullableProtocolBooleanValueHash(x.ignoreIfNotExists)
}
func (x *DeleteFileOptions) String() string { return dataString(x) }

// FileCreate is dormant generated metadata only.
// Source SHA-256 452e3abc886cdf0d6e9bc0925db297719994fc4f2b9f0bcd67336bf978b7ddef.
// No URI access, file operation or transport wiring.
type FileCreate struct {
	uri *string
}
func NewFileCreate(uri *string) *FileCreate {
	return &FileCreate{uri: required(uri, "uri")}
}
func (x *FileCreate) GetUri() *string { return x.uri }
func (x *FileCreate) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *FileCreate) Equals(other any) bool {
	y, ok := other.(*FileCreate)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.uri, y.uri)))
}
func (x *FileCreate) HashCode() int32 {
	uri, uriOK := nullableProtocolStringValueHash(x.uri)
	if !uriOK {
		return dataHash(x)
	}
	return 31*(1) + uri
}
func (x *FileCreate) String() string { return dataString(x) }

// FileRename is dormant generated metadata only.
// Source SHA-256 90ae1a080edfd1ff18184fadf3778165ea8929768c0764ed350ab414063338d7.
// No URI access, file operation or transport wiring.
type FileRename struct {
	oldUri *string
	newUri *string
}
func NewFileRename(oldUri, newUri *string) *FileRename {
	return &FileRename{oldUri: required(oldUri, "oldUri"), newUri: required(newUri, "newUri")}
}
func (x *FileRename) GetOldUri() *string { return x.oldUri }
func (x *FileRename) SetOldUri(value *string) { x.oldUri = required(value, "oldUri") }
func (x *FileRename) GetNewUri() *string { return x.newUri }
func (x *FileRename) SetNewUri(value *string) { x.newUri = required(value, "newUri") }
func (x *FileRename) Equals(other any) bool {
	y, ok := other.(*FileRename)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.oldUri, y.oldUri) &&
		equalProtocolOptionalString(x.newUri, y.newUri)))
}
func (x *FileRename) HashCode() int32 {
	oldUri, oldUriOK := nullableProtocolStringValueHash(x.oldUri)
	newUri, newUriOK := nullableProtocolStringValueHash(x.newUri)
	if !oldUriOK || !newUriOK {
		return dataHash(x)
	}
	return 31*(31*(1) + oldUri) + newUri
}
func (x *FileRename) String() string { return dataString(x) }

// FileDelete is dormant generated metadata only.
// Source SHA-256 03182ee15f2fc68fd14b4801ee77304c5cb86d63009e649715d2227d07f39060.
// No URI access, file operation or transport wiring.
type FileDelete struct {
	uri *string
}
func NewFileDelete(uri *string) *FileDelete {
	return &FileDelete{uri: required(uri, "uri")}
}
func (x *FileDelete) GetUri() *string { return x.uri }
func (x *FileDelete) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *FileDelete) Equals(other any) bool {
	y, ok := other.(*FileDelete)
	return ok && y != nil && (x == y || (equalProtocolOptionalString(x.uri, y.uri)))
}
func (x *FileDelete) HashCode() int32 {
	uri, uriOK := nullableProtocolStringValueHash(x.uri)
	if !uriOK {
		return dataHash(x)
	}
	return 31*(1) + uri
}
func (x *FileDelete) String() string { return dataString(x) }

// CreateFilesParams is dormant generated list metadata only.
// Source SHA-256 d97d1808b88b37682602aa4eaaa702ad690e23d055d1fefd822c28b6cc69023f.
// No operation, URI access, notification, request or transport wiring.
type CreateFilesParams struct {
	files []*FileCreate
}
func NewEmptyCreateFilesParams() *CreateFilesParams {
	return &CreateFilesParams{files: make([]*FileCreate, 0)}
}
func NewCreateFilesParams(files []*FileCreate) *CreateFilesParams {
	x := NewEmptyCreateFilesParams()
	x.SetFiles(files)
	return x
}
func (x *CreateFilesParams) GetFiles() []*FileCreate { return x.files }
func (x *CreateFilesParams) SetFiles(value []*FileCreate) {
	if value == nil {
		throw(nullPointer, "Property must not be null: files")
	}
	x.files = value
}
func (x *CreateFilesParams) Equals(other any) bool {
	y, ok := other.(*CreateFilesParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.files == nil) != (y.files == nil) || len(x.files) != len(y.files) {
		return false
	}
	for i, item := range x.files {
		otherItem := y.files[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}
func (x *CreateFilesParams) HashCode() int32 {
	if x.files == nil {
		return 31
	}
	var list int32 = 1
	for _, item := range x.files {
		var h int32
		if item != nil {
			uri, uriOK := nullableProtocolStringValueHash(item.uri)
			if !uriOK {
				return dataHash(x)
			}
			h = 31*(1) + uri
		}
		list = 31*list + h
	}
	return 31 + list
}
func (x *CreateFilesParams) String() string { return dataString(x) }

// RenameFilesParams is dormant generated list metadata only.
// Source SHA-256 14e739d3566fae31507bbfb9ef3eac7a627eb5a30aefd69cdc964abe50ab261d.
// No operation, URI access, notification, request or transport wiring.
type RenameFilesParams struct {
	files []*FileRename
}
func NewEmptyRenameFilesParams() *RenameFilesParams {
	return &RenameFilesParams{files: make([]*FileRename, 0)}
}
func NewRenameFilesParams(files []*FileRename) *RenameFilesParams {
	x := NewEmptyRenameFilesParams()
	x.SetFiles(files)
	return x
}
func (x *RenameFilesParams) GetFiles() []*FileRename { return x.files }
func (x *RenameFilesParams) SetFiles(value []*FileRename) {
	if value == nil {
		throw(nullPointer, "Property must not be null: files")
	}
	x.files = value
}
func (x *RenameFilesParams) Equals(other any) bool {
	y, ok := other.(*RenameFilesParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.files == nil) != (y.files == nil) || len(x.files) != len(y.files) {
		return false
	}
	for i, item := range x.files {
		otherItem := y.files[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}
func (x *RenameFilesParams) HashCode() int32 {
	if x.files == nil {
		return 31
	}
	var list int32 = 1
	for _, item := range x.files {
		var h int32
		if item != nil {
			oldUri, oldUriOK := nullableProtocolStringValueHash(item.oldUri)
			newUri, newUriOK := nullableProtocolStringValueHash(item.newUri)
			if !oldUriOK || !newUriOK {
				return dataHash(x)
			}
			h = 31*(31*(1) + oldUri) + newUri
		}
		list = 31*list + h
	}
	return 31 + list
}
func (x *RenameFilesParams) String() string { return dataString(x) }

// DeleteFilesParams is dormant generated list metadata only.
// Source SHA-256 07ca23d19e1dec03b78449987b48bbdcf0272a10851dcdd70c79429554091b73.
// No operation, URI access, notification, request or transport wiring.
type DeleteFilesParams struct {
	files []*FileDelete
}
func NewEmptyDeleteFilesParams() *DeleteFilesParams {
	return &DeleteFilesParams{files: make([]*FileDelete, 0)}
}
func NewDeleteFilesParams(files []*FileDelete) *DeleteFilesParams {
	x := NewEmptyDeleteFilesParams()
	x.SetFiles(files)
	return x
}
func (x *DeleteFilesParams) GetFiles() []*FileDelete { return x.files }
func (x *DeleteFilesParams) SetFiles(value []*FileDelete) {
	if value == nil {
		throw(nullPointer, "Property must not be null: files")
	}
	x.files = value
}
func (x *DeleteFilesParams) Equals(other any) bool {
	y, ok := other.(*DeleteFilesParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.files == nil) != (y.files == nil) || len(x.files) != len(y.files) {
		return false
	}
	for i, item := range x.files {
		otherItem := y.files[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}
func (x *DeleteFilesParams) HashCode() int32 {
	if x.files == nil {
		return 31
	}
	var list int32 = 1
	for _, item := range x.files {
		var h int32
		if item != nil {
			uri, uriOK := nullableProtocolStringValueHash(item.uri)
			if !uriOK {
				return dataHash(x)
			}
			h = 31*(1) + uri
		}
		list = 31*list + h
	}
	return 31 + list
}
func (x *DeleteFilesParams) String() string { return dataString(x) }

// Registration is dormant generated metadata only.
// Source SHA-256 b7379e9a38210fb10a592e76112e6d0d98a0c953f811124032a962ecddd236a4.
// No registration, dispatch, capability negotiation or opaque value/codec behavior.
type Registration struct {
	id *string
	method *string
	registerOptions any
}
func NewRegistration(id, method *string) *Registration {
	return &Registration{id: required(id, "id"), method: required(method, "method")}
}
func NewRegistrationWithOptions(id, method *string, registerOptions any) *Registration {
	x := NewRegistration(id, method)
	x.registerOptions = registerOptions
	return x
}
func (x *Registration) GetId() *string { return x.id }
func (x *Registration) SetId(value *string) { x.id = required(value, "id") }
func (x *Registration) GetMethod() *string { return x.method }
func (x *Registration) SetMethod(value *string) { x.method = required(value, "method") }
func (x *Registration) GetRegisterOptions() any { return x.registerOptions }
func (x *Registration) SetRegisterOptions(value any) { x.registerOptions = value }
func (x *Registration) String() string { return dataString(x) }

// Unregistration is dormant generated metadata only.
// Source SHA-256 7d21cfead2e3fd203fa08949b8e3f81604ec8ce1933128e7d98bac78b672b80d.
type Unregistration struct {
	id *string
	method *string
}
func NewUnregistration(id, method *string) *Unregistration {
	return &Unregistration{id: required(id, "id"), method: required(method, "method")}
}
func (x *Unregistration) GetId() *string { return x.id }
func (x *Unregistration) SetId(value *string) { x.id = required(value, "id") }
func (x *Unregistration) GetMethod() *string { return x.method }
func (x *Unregistration) SetMethod(value *string) { x.method = required(value, "method") }
func (x *Unregistration) Equals(other any) bool {
	y, ok := other.(*Unregistration)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalString(x.id, y.id) && equalProtocolOptionalString(x.method, y.method)))
}
func (x *Unregistration) HashCode() int32 {
	id, iOK := nullableProtocolStringValueHash(x.id)
	method, mOK := nullableProtocolStringValueHash(x.method)
	if !iOK || !mOK {
		return dataHash(x)
	}
	return 31*(31+id) + method
}
func (x *Unregistration) String() string { return dataString(x) }

// RegistrationParams is dormant generated list metadata only.
// Source SHA-256 d50f855ba1f49ec10f8d6e94a4cc37a2855755813331282ee6a22a659e61ac2c.
// Opaque nested value behavior remains unqualified.
type RegistrationParams struct {
	registrations []*Registration
}
func NewEmptyRegistrationParams() *RegistrationParams {
	return NewRegistrationParams(make([]*Registration, 0))
}
func NewRegistrationParams(registrations []*Registration) *RegistrationParams {
	x := &RegistrationParams{}
	x.SetRegistrations(registrations)
	return x
}
func (x *RegistrationParams) GetRegistrations() []*Registration { return x.registrations }
func (x *RegistrationParams) SetRegistrations(value []*Registration) {
	if value == nil {
		throw(nullPointer, "Property must not be null: registrations")
	}
	x.registrations = value
}
func (x *RegistrationParams) String() string { return dataString(x) }

// UnregistrationParams is dormant generated list metadata only.
// Source SHA-256 1ab5430acef754ebd0023bebb0d8c9cdda5317b00d2ac06bef1cb7048ba2d3a5.
// Preserve the original field and accessor spelling; no actual unregistration.
type UnregistrationParams struct {
	unregisterations []*Unregistration
}
func NewEmptyUnregistrationParams() *UnregistrationParams {
	return NewUnregistrationParams(make([]*Unregistration, 0))
}
func NewUnregistrationParams(unregisterations []*Unregistration) *UnregistrationParams {
	x := &UnregistrationParams{}
	x.SetUnregisterations(unregisterations)
	return x
}
func (x *UnregistrationParams) GetUnregisterations() []*Unregistration { return x.unregisterations }
func (x *UnregistrationParams) SetUnregisterations(value []*Unregistration) {
	if value == nil {
		throw(nullPointer, "Property must not be null: unregisterations")
	}
	x.unregisterations = value
}
func (x *UnregistrationParams) Equals(other any) bool {
	y, ok := other.(*UnregistrationParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.unregisterations == nil) != (y.unregisterations == nil) ||
		len(x.unregisterations) != len(y.unregisterations) {
		return false
	}
	for i, item := range x.unregisterations {
		otherItem := y.unregisterations[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}
func (x *UnregistrationParams) HashCode() int32 {
	if x.unregisterations == nil {
		return 31
	}
	var list int32 = 1
	for _, item := range x.unregisterations {
		var h int32
		if item != nil {
			id, iOK := nullableProtocolStringValueHash(item.id)
			method, mOK := nullableProtocolStringValueHash(item.method)
			if !iOK || !mOK {
				return dataHash(x)
			}
			h = 31*(31+id) + method
		}
		list = 31*list + h
	}
	return 31 + list
}
func (x *UnregistrationParams) String() string { return dataString(x) }

// WorkDoneProgressCreateParams is dormant generated metadata only.
// Source SHA-256 fea0f550f45aaeff9ab910e0d724a801389a7ca21a758baa041b5ab1d2014237.
// No progress creation, notification, request or dispatch.
type WorkDoneProgressCreateParams struct {
	token *Either[string, int]
}
func NewWorkDoneProgressCreateParams(token *Either[string, int]) *WorkDoneProgressCreateParams {
	return &WorkDoneProgressCreateParams{token: required(token, "token")}
}
func (x *WorkDoneProgressCreateParams) GetToken() *Either[string, int] { return x.token }
func (x *WorkDoneProgressCreateParams) SetToken(value *Either[string, int]) {
	x.token = required(value, "token")
}
func (x *WorkDoneProgressCreateParams) SetTokenString(value *string) {
	x.token = EitherForLeft[string, int](*required(value, "token"))
}
func (x *WorkDoneProgressCreateParams) SetTokenInteger(value *int) {
	x.token = EitherForRight[string, int](*required(value, "token"))
}
// Only the legal represented selected String/Integer alternatives are
// qualified; no shared Either behavior or codec changes.
func (x *WorkDoneProgressCreateParams) Equals(other any) bool {
	y, ok := other.(*WorkDoneProgressCreateParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	a, b := x.token, y.token
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if a == b {
		return true
	}
	if a.isRight != b.isRight {
		return false
	}
	if a.isRight {
		return a.right == b.right
	}
	return a.left == b.left
}
func (x *WorkDoneProgressCreateParams) HashCode() int32 {
	var h int32
	ok := true
	if x.token != nil {
		if x.token.isRight {
			h, ok = nullableProtocolIntValueHash(&x.token.right)
		} else {
			h, ok = nullableProtocolStringValueHash(&x.token.left)
		}
	}
	if !ok {
		return dataHash(x)
	}
	return 31+h
}
func (x *WorkDoneProgressCreateParams) String() string { return dataString(x) }

// ProgressParams is dormant generated metadata only.
// Source SHA-256 96be3d47624418728fa0893bfe7d22b2ca87f721c56c0326001b8940d4ab4f99.
// Required union references only; nested/opaque value and codec behavior
// remain unqualified. No notification, transport or runtime progress.
type ProgressParams struct {
	token *Either[string, int]
	value *Either[WorkDoneProgressNotification, any]
}
func NewProgressParams(token *Either[string, int], value *Either[WorkDoneProgressNotification, any]) *ProgressParams {
	return &ProgressParams{token: required(token, "token"), value: required(value, "value")}
}
func (x *ProgressParams) GetToken() *Either[string, int] { return x.token }
func (x *ProgressParams) SetToken(value *Either[string, int]) {
	x.token = required(value, "token")
}
func (x *ProgressParams) SetTokenString(value *string) {
	x.token = EitherForLeft[string, int](*required(value, "token"))
}
func (x *ProgressParams) SetTokenInteger(value *int) {
	x.token = EitherForRight[string, int](*required(value, "token"))
}
func (x *ProgressParams) GetValue() *Either[WorkDoneProgressNotification, any] { return x.value }
func (x *ProgressParams) SetValue(value *Either[WorkDoneProgressNotification, any]) {
	x.value = required(value, "value")
}
func (x *ProgressParams) String() string { return dataString(x) }

// InlineValueText is dormant generated metadata only.
// Source SHA-256 1baf6013a8dd1a5bc5b92a7109e546847dbff84fe09de4f87297bd8cae738576.
// No document access, rendering or evaluation.
type InlineValueText struct {
	range_ *Range
	text *string
}
func NewInlineValueText(range_ *Range, text *string) *InlineValueText {
	return &InlineValueText{range_: required(range_, "range"), text: required(text, "text")}
}
func (x *InlineValueText) GetRange() *Range { return x.range_ }
func (x *InlineValueText) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *InlineValueText) GetText() *string { return x.text }
func (x *InlineValueText) SetText(value *string) { x.text = required(value, "text") }
func (x *InlineValueText) Equals(other any) bool {
	y, ok := other.(*InlineValueText)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalRange(x.range_, y.range_) && equalProtocolOptionalString(x.text, y.text)))
}
func (x *InlineValueText) HashCode() int32 {
	r, rOK := nullableProtocolRangeValueHash(x.range_)
	text, tOK := nullableProtocolStringValueHash(x.text)
	if !rOK || !tOK {
		return dataHash(x)
	}
	return 31*(31+r) + text
}
func (x *InlineValueText) String() string { return dataString(x) }

// InlineValueVariableLookup is dormant generated descriptor metadata only.
// Source SHA-256 b05f88b7980ef159a1ea56bbf129825a2514803c6e55b1b0ccecf4c8d34f0a10.
// No variable lookup, extraction or document access.
type InlineValueVariableLookup struct {
	range_ *Range
	variableName *string
	caseSensitiveLookup bool
}
func NewInlineValueVariableLookup(range_ *Range, caseSensitiveLookup bool) *InlineValueVariableLookup {
	return &InlineValueVariableLookup{range_: required(range_, "range"), caseSensitiveLookup: caseSensitiveLookup}
}
func NewInlineValueVariableLookupWithName(range_ *Range, caseSensitiveLookup bool, variableName *string) *InlineValueVariableLookup {
	x := NewInlineValueVariableLookup(range_, caseSensitiveLookup)
	x.variableName = required(variableName, "variableName")
	return x
}
func (x *InlineValueVariableLookup) GetRange() *Range { return x.range_ }
func (x *InlineValueVariableLookup) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *InlineValueVariableLookup) GetVariableName() *string { return x.variableName }
func (x *InlineValueVariableLookup) SetVariableName(value *string) { x.variableName = value }
func (x *InlineValueVariableLookup) IsCaseSensitiveLookup() bool { return x.caseSensitiveLookup }
func (x *InlineValueVariableLookup) SetCaseSensitiveLookup(value bool) { x.caseSensitiveLookup = value }
func (x *InlineValueVariableLookup) Equals(other any) bool {
	y, ok := other.(*InlineValueVariableLookup)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalRange(x.range_, y.range_) &&
			equalProtocolOptionalString(x.variableName, y.variableName) && x.caseSensitiveLookup == y.caseSensitiveLookup))
}
func (x *InlineValueVariableLookup) HashCode() int32 {
	r, rOK := nullableProtocolRangeValueHash(x.range_)
	name, nOK := nullableProtocolStringValueHash(x.variableName)
	if !rOK || !nOK {
		return dataHash(x)
	}
	return 31*(31*(31+r)+name) + nullableProtocolBooleanValueHash(&x.caseSensitiveLookup)
}
func (x *InlineValueVariableLookup) String() string { return dataString(x) }

// InlineValueEvaluatableExpression is dormant generated descriptor metadata only.
// Source SHA-256 416ba21be6538bc5b82e0d845324ca25c84365648dc789113d303c888c8e02b2.
// No expression evaluation, extraction, parsing or document access.
type InlineValueEvaluatableExpression struct {
	range_ *Range
	expression *string
}
func NewInlineValueEvaluatableExpression(range_ *Range) *InlineValueEvaluatableExpression {
	return &InlineValueEvaluatableExpression{range_: required(range_, "range")}
}
func NewInlineValueEvaluatableExpressionWithExpression(range_ *Range, expression *string) *InlineValueEvaluatableExpression {
	x := NewInlineValueEvaluatableExpression(range_)
	x.expression = required(expression, "expression")
	return x
}
func (x *InlineValueEvaluatableExpression) GetRange() *Range { return x.range_ }
func (x *InlineValueEvaluatableExpression) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *InlineValueEvaluatableExpression) GetExpression() *string { return x.expression }
func (x *InlineValueEvaluatableExpression) SetExpression(value *string) { x.expression = value }
func (x *InlineValueEvaluatableExpression) Equals(other any) bool {
	y, ok := other.(*InlineValueEvaluatableExpression)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalRange(x.range_, y.range_) && equalProtocolOptionalString(x.expression, y.expression)))
}
func (x *InlineValueEvaluatableExpression) HashCode() int32 {
	r, rOK := nullableProtocolRangeValueHash(x.range_)
	expression, eOK := nullableProtocolStringValueHash(x.expression)
	if !rOK || !eOK {
		return dataHash(x)
	}
	return 31*(31+r) + expression
}
func (x *InlineValueEvaluatableExpression) String() string { return dataString(x) }

// InlineValueContext is dormant generated metadata only.
// Source SHA-256 3e26cb0490902e10c6fecdc5a91ba2ef0e3bd3db4323733b085bc7682e6065cb.
// Only canonical Java Int and represented Range values are qualified;
// no stack access, execution control or document access.
type InlineValueContext struct {
	frameId int
	stoppedLocation *Range
}
func NewInlineValueContext(frameId int, stoppedLocation *Range) *InlineValueContext {
	return &InlineValueContext{frameId: frameId, stoppedLocation: required(stoppedLocation, "stoppedLocation")}
}
func (x *InlineValueContext) GetFrameId() int { return x.frameId }
func (x *InlineValueContext) SetFrameId(value int) { x.frameId = value }
func (x *InlineValueContext) GetStoppedLocation() *Range { return x.stoppedLocation }
func (x *InlineValueContext) SetStoppedLocation(value *Range) {
	x.stoppedLocation = required(value, "stoppedLocation")
}
func (x *InlineValueContext) Equals(other any) bool {
	y, ok := other.(*InlineValueContext)
	return ok && y != nil && (x == y ||
		(x.frameId == y.frameId && equalProtocolOptionalRange(x.stoppedLocation, y.stoppedLocation)))
}
func inlineValueContextHash(value *InlineValueContext) (int32, bool) {
	if value == nil {
		return 0, true
	}
	frame, fOK := nullableProtocolIntValueHash(&value.frameId)
	r, rOK := nullableProtocolRangeValueHash(value.stoppedLocation)
	return 31*(31+frame) + r, fOK && rOK
}
func (x *InlineValueContext) HashCode() int32 {
	h, ok := inlineValueContextHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *InlineValueContext) String() string { return dataString(x) }

// InlineValueParams is dormant generated metadata only.
// Source SHA-256 28b9ebe9d2617e7b434643e3c6dbe104b4a78acbc5c9a1955e45f7dfa00b34ab.
// No actual inline request, progress reporting, access, evaluation or codec.
type InlineValueParams struct {
	workDoneToken *Either[string, int]
	textDocument *TextDocumentIdentifier
	range_ *Range
	context *InlineValueContext
}
func NewInlineValueParams(textDocument *TextDocumentIdentifier, range_ *Range, context *InlineValueContext) *InlineValueParams {
	return &InlineValueParams{textDocument: required(textDocument, "textDocument"), range_: required(range_, "range"), context: required(context, "context")}
}
func (x *InlineValueParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *InlineValueParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *InlineValueParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *InlineValueParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *InlineValueParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *InlineValueParams) SetTextDocument(value *TextDocumentIdentifier) { x.textDocument = required(value, "textDocument") }
func (x *InlineValueParams) GetRange() *Range { return x.range_ }
func (x *InlineValueParams) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *InlineValueParams) GetContext() *InlineValueContext { return x.context }
func (x *InlineValueParams) SetContext(value *InlineValueContext) { x.context = required(value, "context") }
func (x *InlineValueParams) Equals(other any) bool {
	y, ok := other.(*InlineValueParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalColorSymbolToken(x.workDoneToken, y.workDoneToken) {
		return false
	}
	if x.textDocument == nil || y.textDocument == nil {
		if x.textDocument != nil || y.textDocument != nil {
			return false
		}
	} else if !x.textDocument.Equals(y.textDocument) {
		return false
	}
	if !equalProtocolOptionalRange(x.range_, y.range_) {
		return false
	}
	if x.context == nil || y.context == nil {
		return x.context == nil && y.context == nil
	}
	return x.context.Equals(y.context)
}
func (x *InlineValueParams) HashCode() int32 {
	work, wOK := colorSymbolTokenValueHash(x.workDoneToken)
	doc, dOK := protocolDocumentIdentifierValueHash(x.textDocument)
	r, rOK := nullableProtocolRangeValueHash(x.range_)
	context, cOK := inlineValueContextHash(x.context)
	if !wOK || !dOK || !rOK || !cOK {
		return dataHash(x)
	}
	return 31*(31*(31*(31+work)+doc)+r) + context
}
func (x *InlineValueParams) String() string { return dataString(x) }

// TextDocumentSaveReason is dormant generated enum metadata only.
// Source SHA-256 1e3a141223aeecfc3f08e769f0b78cd70e7309381d88fd8084185e68ebd89b63.
// Valid represented enum values only; no enum identity hash or codec wiring.
type TextDocumentSaveReason int
const (
	TextDocumentSaveReason_Manual TextDocumentSaveReason = 1
	TextDocumentSaveReason_AfterDelay TextDocumentSaveReason = 2
	TextDocumentSaveReason_FocusOut TextDocumentSaveReason = 3
)
func TextDocumentSaveReason_ForValue(value int) TextDocumentSaveReason {
	return TextDocumentSaveReason(checkedValue([]string{"Manual", "AfterDelay", "FocusOut"}, value))
}
func (v TextDocumentSaveReason) GetValue() int { return int(v) }
func (v TextDocumentSaveReason) String() string { return enumName([]string{"Manual", "AfterDelay", "FocusOut"}, int(v)) }

// WillSaveTextDocumentParams is dormant generated metadata only.
// Source SHA-256 0e618e526e3c078bca29a9466dc2f9a80b37f95b626c9922bb459e2af2e17921.
// Required enum pointer preserves original null noarg state; only valid
// represented enum values are qualified. No save, request, notification,
// transport, document access, or enum identity value methods.
type WillSaveTextDocumentParams struct {
	textDocument *TextDocumentIdentifier
	reason *TextDocumentSaveReason
}
func NewWillSaveTextDocumentParams(textDocument *TextDocumentIdentifier, reason *TextDocumentSaveReason) *WillSaveTextDocumentParams {
	return &WillSaveTextDocumentParams{textDocument: required(textDocument, "textDocument"), reason: required(reason, "reason")}
}
func (x *WillSaveTextDocumentParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *WillSaveTextDocumentParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *WillSaveTextDocumentParams) GetReason() *TextDocumentSaveReason { return x.reason }
func (x *WillSaveTextDocumentParams) SetReason(value *TextDocumentSaveReason) {
	x.reason = required(value, "reason")
}
func (x *WillSaveTextDocumentParams) String() string { return dataString(x) }

// RelativePattern is dormant generated metadata only.
// Source SHA-256 4e2df32fa17cab6941eba90d7334ac33bbfed4de784f264d45c65412d7979a69.
// No URI resolution, glob processing, matching, access or codec.
type RelativePattern struct {
	baseUri *Either[*WorkspaceFolder, string]
	pattern *string
}
func NewRelativePattern(baseUri *Either[*WorkspaceFolder, string], pattern *string) *RelativePattern {
	return &RelativePattern{baseUri: required(baseUri, "baseUri"), pattern: required(pattern, "pattern")}
}
func (x *RelativePattern) GetBaseUri() *Either[*WorkspaceFolder, string] { return x.baseUri }
func (x *RelativePattern) SetBaseUri(value *Either[*WorkspaceFolder, string]) {
	x.baseUri = required(value, "baseUri")
}
func (x *RelativePattern) SetBaseUriWorkspaceFolder(value *WorkspaceFolder) {
	x.baseUri = EitherForLeft[*WorkspaceFolder, string](required(value, "baseUri"))
}
func (x *RelativePattern) SetBaseUriString(value *string) {
	x.baseUri = EitherForRight[*WorkspaceFolder, string](*required(value, "baseUri"))
}
func (x *RelativePattern) GetPattern() *string { return x.pattern }
func (x *RelativePattern) SetPattern(value *string) { x.pattern = required(value, "pattern") }
func (x *RelativePattern) String() string { return dataString(x) }

// FileSystemWatcher is dormant generated descriptor metadata only.
// Source SHA-256 038a5b860e55e1192e75498a2e0fcdbe9c6ee2f3e47974042c8e2cf7f511dc31.
// No watch, matching, URI access, registration or nested value/codec behavior.
type FileSystemWatcher struct {
	globPattern *Either[string, *RelativePattern]
	kind *int
}
func NewFileSystemWatcher(globPattern *Either[string, *RelativePattern]) *FileSystemWatcher {
	return &FileSystemWatcher{globPattern: required(globPattern, "globPattern")}
}
func NewFileSystemWatcherWithKind(globPattern *Either[string, *RelativePattern], kind *int) *FileSystemWatcher {
	x := NewFileSystemWatcher(globPattern)
	x.kind = kind
	return x
}
func (x *FileSystemWatcher) GetGlobPattern() *Either[string, *RelativePattern] { return x.globPattern }
func (x *FileSystemWatcher) SetGlobPattern(value *Either[string, *RelativePattern]) {
	x.globPattern = required(value, "globPattern")
}
func (x *FileSystemWatcher) SetGlobPatternString(value *string) {
	x.globPattern = EitherForLeft[string, *RelativePattern](*required(value, "globPattern"))
}
func (x *FileSystemWatcher) SetGlobPatternRelativePattern(value *RelativePattern) {
	x.globPattern = EitherForRight[string, *RelativePattern](required(value, "globPattern"))
}
func (x *FileSystemWatcher) GetKind() *int { return x.kind }
func (x *FileSystemWatcher) SetKind(value *int) { x.kind = value }
func (x *FileSystemWatcher) String() string { return dataString(x) }

// WatchKind original constant metadata only.
// Source SHA-256 d243736f9623d65b527cebc0c690937e54916b5257f4f43e1be6960e4f74a522.
const (
	WatchKind_Create = 1
	WatchKind_Change = 2
	WatchKind_Delete = 4
)

// DidChangeWatchedFilesRegistrationOptions is dormant generated metadata only.
// Source SHA-256 dde9114931951849380612850aeccb34eed753e2ada2eb4bc68bc48f924a058b.
// Original noarg nil state; no watch registration or nested value behavior.
type DidChangeWatchedFilesRegistrationOptions struct {
	watchers []*FileSystemWatcher
}
func NewDidChangeWatchedFilesRegistrationOptions(watchers []*FileSystemWatcher) *DidChangeWatchedFilesRegistrationOptions {
	x := &DidChangeWatchedFilesRegistrationOptions{}
	x.SetWatchers(watchers)
	return x
}
func (x *DidChangeWatchedFilesRegistrationOptions) GetWatchers() []*FileSystemWatcher { return x.watchers }
func (x *DidChangeWatchedFilesRegistrationOptions) SetWatchers(value []*FileSystemWatcher) {
	if value == nil {
		throw(nullPointer, "Property must not be null: watchers")
	}
	x.watchers = value
}
func (x *DidChangeWatchedFilesRegistrationOptions) String() string { return dataString(x) }

// Local nominal value methods for the dormant FileOperationPattern,
// FileOperationFilter and FileOperationOptions descriptors only.
// Original source SHA-256:
// 58887bd9888aee4af3c1bf1228ad814440205b22b148c3596ed7f903fb2ecf36
// dc14411c29257299b9f403fb16d1b21a16870584654cd0d5875798887deaf43
// 61e49c2d566c114b057101cb06384ec68fe7e4b6da2d69e2cd0e706aadba926a
// No matching, glob evaluation, policy, file operations or codec.
func (x *FileOperationPattern) Equals(other any) bool {
	y, ok := other.(*FileOperationPattern)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalString(x.glob, y.glob) || !equalProtocolOptionalString(x.matches, y.matches) {
		return false
	}
	if x.options == nil || y.options == nil {
		return x.options == nil && y.options == nil
	}
	return x.options.Equals(y.options)
}
func fileOperationPatternValueHash(value *FileOperationPattern) (int32, bool) {
	if value == nil {
		return 0, true
	}
	glob, gOK := nullableProtocolStringValueHash(value.glob)
	matches, mOK := nullableProtocolStringValueHash(value.matches)
	var options int32
	if value.options != nil {
		options = value.options.HashCode()
	}
	return 31*(31*(31+glob)+matches) + options, gOK && mOK
}
func (x *FileOperationPattern) HashCode() int32 {
	h, ok := fileOperationPatternValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *FileOperationFilter) Equals(other any) bool {
	y, ok := other.(*FileOperationFilter)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.pattern == nil || y.pattern == nil {
		if x.pattern != nil || y.pattern != nil {
			return false
		}
	} else if !x.pattern.Equals(y.pattern) {
		return false
	}
	return equalProtocolOptionalString(x.scheme, y.scheme)
}
func fileOperationFilterValueHash(value *FileOperationFilter) (int32, bool) {
	if value == nil {
		return 0, true
	}
	pattern, pOK := fileOperationPatternValueHash(value.pattern)
	scheme, sOK := nullableProtocolStringValueHash(value.scheme)
	return 31*(31+pattern) + scheme, pOK && sOK
}
func (x *FileOperationFilter) HashCode() int32 {
	h, ok := fileOperationFilterValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *FileOperationOptions) Equals(other any) bool {
	y, ok := other.(*FileOperationOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.filters == nil) != (y.filters == nil) || len(x.filters) != len(y.filters) {
		return false
	}
	for i, item := range x.filters {
		otherItem := y.filters[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}
func (x *FileOperationOptions) HashCode() int32 {
	if x.filters == nil {
		return 31
	}
	var list int32 = 1
	for _, item := range x.filters {
		h, ok := fileOperationFilterValueHash(item)
		if !ok {
			return dataHash(x)
		}
		list = 31*list + h
	}
	return 31 + list
}

// Local value methods for dormant generated server descriptor metadata.
// Source SHA-256 FileOperationsServerCapabilities:
// c61752ececed9e36ad3179079bb24e5154e7f6d0a2a4567ac1e750676370b606
// WorkspaceServerCapabilities:
// 4289a23c2aaa3c773d5e06a4a25b8c50e09e158392cae64307a59420c391e195
// No registration, capability negotiation, resource operation or codec.
func equalFileOperationOptions(left, right *FileOperationOptions) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func fileOperationOptionsDescriptorHash(value *FileOperationOptions) (int32, bool) {
	if value == nil {
		return 0, true
	}
	if value.filters == nil {
		return 31, true
	}
	var list int32 = 1
	for _, item := range value.filters {
		h, ok := fileOperationFilterValueHash(item)
		if !ok {
			return 0, false
		}
		list = 31*list + h
	}
	return 31 + list, true
}
func (x *FileOperationsServerCapabilities) Equals(other any) bool {
	y, ok := other.(*FileOperationsServerCapabilities)
	return ok && y != nil && (x == y ||
		(equalFileOperationOptions(x.didCreate, y.didCreate) &&
			equalFileOperationOptions(x.willCreate, y.willCreate) &&
			equalFileOperationOptions(x.didRename, y.didRename) &&
			equalFileOperationOptions(x.willRename, y.willRename) &&
			equalFileOperationOptions(x.didDelete, y.didDelete) &&
			equalFileOperationOptions(x.willDelete, y.willDelete)))
}
func fileOperationsServerDescriptorHash(value *FileOperationsServerCapabilities) (int32, bool) {
	if value == nil {
		return 0, true
	}
	var h int32 = 1
	for _, option := range []*FileOperationOptions{value.didCreate, value.willCreate,
		value.didRename, value.willRename, value.didDelete, value.willDelete} {
		v, ok := fileOperationOptionsDescriptorHash(option)
		if !ok {
			return 0, false
		}
		h = 31*h + v
	}
	return h, true
}
func (x *FileOperationsServerCapabilities) HashCode() int32 {
	h, ok := fileOperationsServerDescriptorHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *WorkspaceServerCapabilities) Equals(other any) bool {
	y, ok := other.(*WorkspaceServerCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.workspaceFolders == nil || y.workspaceFolders == nil {
		if x.workspaceFolders != nil || y.workspaceFolders != nil {
			return false
		}
	} else if !x.workspaceFolders.Equals(y.workspaceFolders) {
		return false
	}
	if x.fileOperations == nil || y.fileOperations == nil {
		return x.fileOperations == nil && y.fileOperations == nil
	}
	return x.fileOperations.Equals(y.fileOperations)
}
func (x *WorkspaceServerCapabilities) HashCode() int32 {
	var folders int32
	if x.workspaceFolders != nil {
		h, ok := workspaceFolderNotificationValueHash(x.workspaceFolders.changeNotifications)
		if !ok {
			return dataHash(x)
		}
		folders = 31*(31+nullableProtocolBooleanValueHash(x.workspaceFolders.supported)) + h
	}
	operations, ok := fileOperationsServerDescriptorHash(x.fileOperations)
	if !ok {
		return dataHash(x)
	}
	return 31*(31+folders) + operations
}

// Local nominal value methods for dormant notebook selector descriptors.
// NotebookCellTextDocumentFilter source SHA-256
// 20b1a924f876f683cfaeb86689b8538c2923bf009a70f8eff10fc899474c8058
// NotebookSelector source SHA-256
// adcd8f0588f07be7ad1d032cf479bf942d8402542807cb0dfffd9442c88c0a13
// Only legal represented selected nonnull Either alternatives are
// qualified, with valid strings. No actual matching, notebook access,
// execution, sync, registration, codec or shared Either changes.
func equalNotebookDescriptorUnion(left, right *Either[string, *NotebookDocumentFilter]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if !left.isRight {
		return left.left == right.left
	}
	if left.right == nil || right.right == nil {
		return left.right == nil && right.right == nil
	}
	return left.right.Equals(right.right)
}
func notebookDescriptorUnionValueHash(value *Either[string, *NotebookDocumentFilter]) (int32, bool) {
	if value == nil {
		return 0, true
	}
	if !value.isRight {
		return nullableProtocolStringValueHash(&value.left)
	}
	if value.right == nil {
		return 0, false
	}
	n, nOK := nullableProtocolStringValueHash(value.right.notebookType)
	s, sOK := nullableProtocolStringValueHash(value.right.scheme)
	p, pOK := nullableProtocolStringValueHash(value.right.pattern)
	return 31*(31*(31+n)+s) + p, nOK && sOK && pOK
}
func (x *NotebookCellTextDocumentFilter) Equals(other any) bool {
	y, ok := other.(*NotebookCellTextDocumentFilter)
	return ok && y != nil && (x == y ||
		(equalNotebookDescriptorUnion(x.notebook, y.notebook) && equalProtocolOptionalString(x.language, y.language)))
}
func (x *NotebookCellTextDocumentFilter) HashCode() int32 {
	notebook, nOK := notebookDescriptorUnionValueHash(x.notebook)
	language, lOK := nullableProtocolStringValueHash(x.language)
	if !nOK || !lOK {
		return dataHash(x)
	}
	return 31*(31+notebook) + language
}
func (x *NotebookSelector) Equals(other any) bool {
	y, ok := other.(*NotebookSelector)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalNotebookDescriptorUnion(x.notebook, y.notebook) ||
		(x.cells == nil) != (y.cells == nil) || len(x.cells) != len(y.cells) {
		return false
	}
	for i, item := range x.cells {
		otherItem := y.cells[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}
func (x *NotebookSelector) HashCode() int32 {
	notebook, nOK := notebookDescriptorUnionValueHash(x.notebook)
	if !nOK {
		return dataHash(x)
	}
	var cells int32
	if x.cells != nil {
		cells = 1
		for _, cell := range x.cells {
			var h int32
			if cell != nil {
				language, ok := nullableProtocolStringValueHash(cell.language)
				if !ok {
					return dataHash(x)
				}
				h = 31+language
			}
			cells = 31*cells + h
		}
	}
	return 31*(31+notebook) + cells
}

// Local nominal value methods for dormant generated notebook metadata only.
// NotebookDocumentSyncOptions SHA-256
// 6c3a79ccf91572970da8da627c520108aec80ad08eefe54f8433d4357d1a6386
// NotebookDocumentSyncRegistrationOptions SHA-256
// 2a3d3875f9f068b3f513206552ad592615609c18b6618f6f9935ad820a369181
// No actual selection/matching, access, operations, sync, save or registration.
func equalNotebookSelectorDescriptorList(left, right []*NotebookSelector) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, item := range left {
		other := right[i]
		if item == nil || other == nil {
			if item != other {
				return false
			}
		} else if !item.Equals(other) {
			return false
		}
	}
	return true
}
func notebookSelectorDescriptorHash(value *NotebookSelector) (int32, bool) {
	if value == nil {
		return 0, true
	}
	notebook, ok := notebookDescriptorUnionValueHash(value.notebook)
	if !ok {
		return 0, false
	}
	var cells int32
	if value.cells != nil {
		cells = 1
		for _, cell := range value.cells {
			var h int32
			if cell != nil {
				language, valid := nullableProtocolStringValueHash(cell.language)
				if !valid {
					return 0, false
				}
				h = 31+language
			}
			cells = 31*cells + h
		}
	}
	return 31*(31+notebook) + cells, true
}
func notebookSelectorDescriptorListHash(value []*NotebookSelector) (int32, bool) {
	if value == nil {
		return 0, true
	}
	var list int32 = 1
	for _, item := range value {
		h, ok := notebookSelectorDescriptorHash(item)
		if !ok {
			return 0, false
		}
		list = 31*list + h
	}
	return list, true
}
func (x *NotebookDocumentSyncOptions) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentSyncOptions)
	return ok && y != nil && (x == y ||
		(equalNotebookSelectorDescriptorList(x.notebookSelector, y.notebookSelector) &&
			equalProtocolOptionalBoolean(x.save, y.save)))
}
func (x *NotebookDocumentSyncOptions) HashCode() int32 {
	selector, ok := notebookSelectorDescriptorListHash(x.notebookSelector)
	if !ok {
		return dataHash(x)
	}
	return 31*(31+selector) + nullableProtocolBooleanValueHash(x.save)
}
func (x *NotebookDocumentSyncRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentSyncRegistrationOptions)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalString(x.id, y.id) &&
			equalNotebookSelectorDescriptorList(x.notebookSelector, y.notebookSelector) &&
			equalProtocolOptionalBoolean(x.save, y.save)))
}
func (x *NotebookDocumentSyncRegistrationOptions) HashCode() int32 {
	id, iOK := nullableProtocolStringValueHash(x.id)
	selector, sOK := notebookSelectorDescriptorListHash(x.notebookSelector)
	if !iOK || !sOK {
		return dataHash(x)
	}
	return 31*(31*(31+id)+selector) + nullableProtocolBooleanValueHash(x.save)
}

// Local nominal value methods for dormant generated notebook descriptors.
// DidCloseNotebookDocumentParams SHA-256
// 0e7f54e9a9c3b251b8445eaf7f039b4c03e8b95670e2ffa353211db0d7d08ce8
// DidSaveNotebookDocumentParams SHA-256
// f08c6413decae0b3cb713644b61bc007632c3ab50bc8e0188c3a67403869d8a3
// No actual notebook save/close, URI access, notification, or transport.
// Only represented document identifiers and valid strings are qualified.
func equalNotebookDocumentIdentity(left, right *NotebookDocumentIdentifier) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func notebookDocumentIdentityValueHash(value *NotebookDocumentIdentifier) (int32, bool) {
	if value == nil {
		return 0, true
	}
	uri, ok := nullableProtocolStringValueHash(value.uri)
	return 31+uri, ok
}
func (x *DidSaveNotebookDocumentParams) Equals(other any) bool {
	y, ok := other.(*DidSaveNotebookDocumentParams)
	return ok && y != nil && (x == y || equalNotebookDocumentIdentity(x.notebookDocument, y.notebookDocument))
}
func (x *DidSaveNotebookDocumentParams) HashCode() int32 {
	h, ok := notebookDocumentIdentityValueHash(x.notebookDocument)
	if !ok {
		return dataHash(x)
	}
	return 31+h
}
func (x *DidCloseNotebookDocumentParams) Equals(other any) bool {
	y, ok := other.(*DidCloseNotebookDocumentParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalNotebookDocumentIdentity(x.notebookDocument, y.notebookDocument) ||
		(x.cellTextDocuments == nil) != (y.cellTextDocuments == nil) ||
		len(x.cellTextDocuments) != len(y.cellTextDocuments) {
		return false
	}
	for i, item := range x.cellTextDocuments {
		if !equalHierarchyColorDocument(item, y.cellTextDocuments[i]) {
			return false
		}
	}
	return true
}
func (x *DidCloseNotebookDocumentParams) HashCode() int32 {
	notebook, nOK := notebookDocumentIdentityValueHash(x.notebookDocument)
	if !nOK {
		return dataHash(x)
	}
	var cells int32
	if x.cellTextDocuments != nil {
		cells = 1
		for _, cell := range x.cellTextDocuments {
			h, ok := protocolDocumentIdentifierValueHash(cell)
			if !ok {
				return dataHash(x)
			}
			cells = 31*cells + h
		}
	}
	return 31*(31+notebook) + cells
}

// Local nominal value methods for dormant position-result descriptors only.
// The three generated subclasses delegate to the pinned parent hierarchy:
// c06d366233a51f04142d9ff51d36a7315cc58bed846c855e0ca0d554f3e14c47
// 4526157c9078ad0b95e222d0af16ce74b4a16500247bbf0600f27eb513627fce
// 15c45c1bd2ac303f64eebf999748c88f959f82f446ba8f788c0d2b58f7009f05
// No lookup, navigation, requests, actual progress or codec.
func positionResultDescriptorHash(document *TextDocumentIdentifier, position *Position, workDone, partial *Either[string, int]) (int32, bool) {
	base, bOK := hierarchyPrepareBaseValueHash(document, position, workDone)
	p, pOK := hierarchyColorTokenValueHash(partial)
	return 31*base + p, bOK && pOK
}

// TypeDefinitionParams source SHA-256 443368bf898824210f30620cb0601ba0e8650b076281904654c1cc5993a822d3.
func (x *TypeDefinitionParams) Equals(other any) bool {
	y, ok := other.(*TypeDefinitionParams)
	return ok && y != nil && (x == y ||
		(equalHierarchyColorDocument(x.textDocument, y.textDocument) &&
			equalHierarchyPreparePosition(x.position, y.position) &&
			equalHierarchyColorToken(x.workDoneToken, y.workDoneToken) &&
			equalHierarchyColorToken(x.partialResultToken, y.partialResultToken)))
}
func (x *TypeDefinitionParams) HashCode() int32 {
	h, ok := positionResultDescriptorHash(x.textDocument, x.position, x.workDoneToken, x.partialResultToken)
	if !ok {
		return dataHash(x)
	}
	return h
}

// ImplementationParams source SHA-256 f84e4f953af540886cefedf06010093734013a67e102afc61a91e9f2e877cf09.
func (x *ImplementationParams) Equals(other any) bool {
	y, ok := other.(*ImplementationParams)
	return ok && y != nil && (x == y ||
		(equalHierarchyColorDocument(x.textDocument, y.textDocument) &&
			equalHierarchyPreparePosition(x.position, y.position) &&
			equalHierarchyColorToken(x.workDoneToken, y.workDoneToken) &&
			equalHierarchyColorToken(x.partialResultToken, y.partialResultToken)))
}
func (x *ImplementationParams) HashCode() int32 {
	h, ok := positionResultDescriptorHash(x.textDocument, x.position, x.workDoneToken, x.partialResultToken)
	if !ok {
		return dataHash(x)
	}
	return h
}

// DeclarationParams source SHA-256 4f881dd5a7a2d5ae15eed330deb1bac76f586352dd5efaed024b9ed542a0a31c.
func (x *DeclarationParams) Equals(other any) bool {
	y, ok := other.(*DeclarationParams)
	return ok && y != nil && (x == y ||
		(equalHierarchyColorDocument(x.textDocument, y.textDocument) &&
			equalHierarchyPreparePosition(x.position, y.position) &&
			equalHierarchyColorToken(x.workDoneToken, y.workDoneToken) &&
			equalHierarchyColorToken(x.partialResultToken, y.partialResultToken)))
}
func (x *DeclarationParams) HashCode() int32 {
	h, ok := positionResultDescriptorHash(x.textDocument, x.position, x.workDoneToken, x.partialResultToken)
	if !ok {
		return dataHash(x)
	}
	return h
}

// Local nominal value methods for dormant generated descriptor metadata.
// RelativePattern source SHA-256
// 4e2df32fa17cab6941eba90d7334ac33bbfed4de784f264d45c65412d7979a69
// FileSystemWatcher source SHA-256
// 038a5b860e55e1192e75498a2e0fcdbe9c6ee2f3e47974042c8e2cf7f511dc31
// DidChangeWatchedFilesRegistrationOptions source SHA-256
// dde9114931951849380612850aeccb34eed753e2ada2eb4bc68bc48f924a058b
// Only legal represented selected nonnull alternatives and canonical values
// are qualified. No watch, registration, URI access, matching or codec.
func equalRelativePatternBase(left, right *Either[*WorkspaceFolder, string]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if left.isRight {
		return left.right == right.right
	}
	if left.left == nil || right.left == nil {
		return left.left == nil && right.left == nil
	}
	return left.left.Equals(right.left)
}
func relativePatternBaseValueHash(value *Either[*WorkspaceFolder, string]) (int32, bool) {
	if value == nil {
		return 0, true
	}
	if value.isRight {
		return nullableProtocolStringValueHash(&value.right)
	}
	if value.left == nil {
		return 0, false
	}
	uri, uOK := nullableProtocolStringValueHash(value.left.uri)
	name, nOK := nullableProtocolStringValueHash(value.left.name)
	return 31*(31+uri) + name, uOK && nOK
}
func (x *RelativePattern) Equals(other any) bool {
	y, ok := other.(*RelativePattern)
	return ok && y != nil && (x == y ||
		(equalRelativePatternBase(x.baseUri, y.baseUri) && equalProtocolOptionalString(x.pattern, y.pattern)))
}
func relativePatternDescriptorHash(value *RelativePattern) (int32, bool) {
	if value == nil {
		return 0, true
	}
	base, bOK := relativePatternBaseValueHash(value.baseUri)
	pattern, pOK := nullableProtocolStringValueHash(value.pattern)
	return 31*(31+base) + pattern, bOK && pOK
}
func (x *RelativePattern) HashCode() int32 {
	h, ok := relativePatternDescriptorHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func equalWatcherPattern(left, right *Either[string, *RelativePattern]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if !left.isRight {
		return left.left == right.left
	}
	if left.right == nil || right.right == nil {
		return left.right == nil && right.right == nil
	}
	return left.right.Equals(right.right)
}
func watcherPatternValueHash(value *Either[string, *RelativePattern]) (int32, bool) {
	if value == nil {
		return 0, true
	}
	if !value.isRight {
		return nullableProtocolStringValueHash(&value.left)
	}
	if value.right == nil {
		return 0, false
	}
	return relativePatternDescriptorHash(value.right)
}
func (x *FileSystemWatcher) Equals(other any) bool {
	y, ok := other.(*FileSystemWatcher)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalWatcherPattern(x.globPattern, y.globPattern) {
		return false
	}
	if x.kind == nil || y.kind == nil {
		return x.kind == nil && y.kind == nil
	}
	return *x.kind == *y.kind
}
func watcherDescriptorValueHash(value *FileSystemWatcher) (int32, bool) {
	if value == nil {
		return 0, true
	}
	pattern, pOK := watcherPatternValueHash(value.globPattern)
	kind, kOK := nullableProtocolIntValueHash(value.kind)
	return 31*(31+pattern) + kind, pOK && kOK
}
func (x *FileSystemWatcher) HashCode() int32 {
	h, ok := watcherDescriptorValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}
func (x *DidChangeWatchedFilesRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*DidChangeWatchedFilesRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.watchers == nil) != (y.watchers == nil) || len(x.watchers) != len(y.watchers) {
		return false
	}
	for i, item := range x.watchers {
		otherItem := y.watchers[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}
func (x *DidChangeWatchedFilesRegistrationOptions) HashCode() int32 {
	if x.watchers == nil {
		return 31
	}
	var list int32 = 1
	for _, item := range x.watchers {
		h, ok := watcherDescriptorValueHash(item)
		if !ok {
			return dataHash(x)
		}
		list = 31*list + h
	}
	return 31+list
}

// PreviousResultId is dormant generated descriptor metadata only.
// Source SHA-256 7edfc330c28eb9d70226e7a9822c0511ee5501a7efbc21d462d2262cb66ad1da.
// No URI resolution or result lookup.
type PreviousResultId struct {
	uri *string
	value *string
}
func NewPreviousResultId(uri, value *string) *PreviousResultId {
	return &PreviousResultId{uri: required(uri, "uri"), value: required(value, "value")}
}
func (x *PreviousResultId) GetUri() *string { return x.uri }
func (x *PreviousResultId) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *PreviousResultId) GetValue() *string { return x.value }
func (x *PreviousResultId) SetValue(value *string) { x.value = required(value, "value") }
func (x *PreviousResultId) Equals(other any) bool {
	y, ok := other.(*PreviousResultId)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalString(x.uri, y.uri) && equalProtocolOptionalString(x.value, y.value)))
}
func (x *PreviousResultId) HashCode() int32 {
	uri, uOK := nullableProtocolStringValueHash(x.uri)
	value, vOK := nullableProtocolStringValueHash(x.value)
	if !uOK || !vOK {
		return dataHash(x)
	}
	return 31*(31+uri) + value
}
func (x *PreviousResultId) String() string { return dataString(x) }

// WorkspaceDiagnosticParams is dormant generated descriptor metadata only.
// Source SHA-256 06201dc6317f4a914e911f8482a309851ffeabff0973309c7cdb7b7e96cdd27c.
// Flattened original field order; no diagnostic request, access or delivery.
type WorkspaceDiagnosticParams struct {
	identifier *string
	previousResultIds []*PreviousResultId
	workDoneToken *Either[string, int]
	partialResultToken *Either[string, int]
}
func NewWorkspaceDiagnosticParams(previousResultIds []*PreviousResultId) *WorkspaceDiagnosticParams {
	x := &WorkspaceDiagnosticParams{}
	x.SetPreviousResultIds(previousResultIds)
	return x
}
func (x *WorkspaceDiagnosticParams) GetIdentifier() *string { return x.identifier }
func (x *WorkspaceDiagnosticParams) SetIdentifier(value *string) { x.identifier = value }
func (x *WorkspaceDiagnosticParams) GetPreviousResultIds() []*PreviousResultId { return x.previousResultIds }
func (x *WorkspaceDiagnosticParams) SetPreviousResultIds(value []*PreviousResultId) {
	if value == nil {
		throw(nullPointer, "Property must not be null: previousResultIds")
	}
	x.previousResultIds = value
}
func (x *WorkspaceDiagnosticParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *WorkspaceDiagnosticParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *WorkspaceDiagnosticParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *WorkspaceDiagnosticParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *WorkspaceDiagnosticParams) GetPartialResultToken() *Either[string, int] { return x.partialResultToken }
func (x *WorkspaceDiagnosticParams) SetPartialResultToken(value *Either[string, int]) { x.partialResultToken = value }
func (x *WorkspaceDiagnosticParams) SetPartialResultTokenString(value *string) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForLeft[string, int](*value)
}
func (x *WorkspaceDiagnosticParams) SetPartialResultTokenInteger(value *int) {
	if value == nil {
		x.partialResultToken = nil
		return
	}
	x.partialResultToken = EitherForRight[string, int](*value)
}
func (x *WorkspaceDiagnosticParams) String() string { return dataString(x) }

// Local nominal value methods for dormant WorkspaceDiagnosticParams metadata.
// Source SHA-256 06201dc6317f4a914e911f8482a309851ffeabff0973309c7cdb7b7e96cdd27c.
// Parent WorkDoneProgressAndPartialResultParams SHA-256
// 1124c60ecb3d94c0f960c70b4b11415baaff3bfcfbf33bdee8e8dc272de80852.
// Only legal represented token alternatives and qualified child strings.
// No diagnostic access, request, result delivery, URI resolution or codec.
func (x *WorkspaceDiagnosticParams) Equals(other any) bool {
	y, ok := other.(*WorkspaceDiagnosticParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalColorSymbolToken(x.workDoneToken, y.workDoneToken) ||
		!equalColorSymbolToken(x.partialResultToken, y.partialResultToken) ||
		!equalProtocolOptionalString(x.identifier, y.identifier) ||
		(x.previousResultIds == nil) != (y.previousResultIds == nil) ||
		len(x.previousResultIds) != len(y.previousResultIds) {
		return false
	}
	for i, item := range x.previousResultIds {
		otherItem := y.previousResultIds[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}
func (x *WorkspaceDiagnosticParams) HashCode() int32 {
	base, bOK := colorSymbolBaseValueHash(x.workDoneToken, x.partialResultToken)
	identifier, iOK := nullableProtocolStringValueHash(x.identifier)
	if !bOK || !iOK {
		return dataHash(x)
	}
	var list int32
	if x.previousResultIds != nil {
		list = 1
		for _, item := range x.previousResultIds {
			var h int32
			if item != nil {
				uri, uOK := nullableProtocolStringValueHash(item.uri)
				value, vOK := nullableProtocolStringValueHash(item.value)
				if !uOK || !vOK {
					return dataHash(x)
				}
				h = 31*(31+uri) + value
			}
			list = 31*list + h
		}
	}
	return 31*(31*base+identifier) + list
}

// WorkspaceFullDocumentDiagnosticReport is dormant generated metadata only.
// Source SHA-256 82ca10bf63bc54e5a0d2e243ed1b71a5659a769556fbed21bd4f063e8502eec5.
// Base FullDocumentDiagnosticReport SHA-256
// 3cf1daff9cfebc0d71453ac5bb7f9d50cf4cbedf08090ca80729268e981d68f4.
// Explicit constructors preserve fixed kind and original allocated empty
// list default. No nested diagnostic value, codec, generation or delivery.
type WorkspaceFullDocumentDiagnosticReport struct {
	uri *string
	version *int
	kind string
	resultId *string
	items []*Diagnostic
}
func NewEmptyWorkspaceFullDocumentDiagnosticReport() *WorkspaceFullDocumentDiagnosticReport {
	return &WorkspaceFullDocumentDiagnosticReport{kind: DocumentDiagnosticReportKind_Full, items: make([]*Diagnostic, 0)}
}
func NewWorkspaceFullDocumentDiagnosticReport(items []*Diagnostic, uri *string, version *int) *WorkspaceFullDocumentDiagnosticReport {
	x := &WorkspaceFullDocumentDiagnosticReport{kind: DocumentDiagnosticReportKind_Full}
	x.SetItems(items)
	x.SetUri(uri)
	x.version = version
	return x
}
func (x *WorkspaceFullDocumentDiagnosticReport) GetUri() *string { return x.uri }
func (x *WorkspaceFullDocumentDiagnosticReport) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *WorkspaceFullDocumentDiagnosticReport) GetVersion() *int { return x.version }
func (x *WorkspaceFullDocumentDiagnosticReport) SetVersion(value *int) { x.version = value }
func (x *WorkspaceFullDocumentDiagnosticReport) GetKind() string { return x.kind }
func (x *WorkspaceFullDocumentDiagnosticReport) GetResultId() *string { return x.resultId }
func (x *WorkspaceFullDocumentDiagnosticReport) SetResultId(value *string) { x.resultId = value }
func (x *WorkspaceFullDocumentDiagnosticReport) GetItems() []*Diagnostic { return x.items }
func (x *WorkspaceFullDocumentDiagnosticReport) SetItems(value []*Diagnostic) {
	if value == nil {
		throw(nullPointer, "Property must not be null: items")
	}
	x.items = value
}
func (x *WorkspaceFullDocumentDiagnosticReport) String() string { return dataString(x) }

// WorkspaceUnchangedDocumentDiagnosticReport is dormant generated metadata only.
// Source SHA-256 d1d90dc6a6ce0a4a0c8139899b31e42dbe43ed784d4347fbaf36c5862f60f274.
// Base UnchangedDocumentDiagnosticReport SHA-256
// 7eff032391d5dbc20612c1f42c7c6f6ed184aa3d67cd11fcaabe67601daa3db2.
// Constructor-initialized fixed kind and canonical local values only.
type WorkspaceUnchangedDocumentDiagnosticReport struct {
	uri *string
	version *int
	kind string
	resultId *string
}
func NewEmptyWorkspaceUnchangedDocumentDiagnosticReport() *WorkspaceUnchangedDocumentDiagnosticReport {
	return &WorkspaceUnchangedDocumentDiagnosticReport{kind: DocumentDiagnosticReportKind_Unchanged}
}
func NewWorkspaceUnchangedDocumentDiagnosticReport(resultId, uri *string, version *int) *WorkspaceUnchangedDocumentDiagnosticReport {
	x := NewEmptyWorkspaceUnchangedDocumentDiagnosticReport()
	x.SetResultId(resultId)
	x.SetUri(uri)
	x.version = version
	return x
}
func (x *WorkspaceUnchangedDocumentDiagnosticReport) GetUri() *string { return x.uri }
func (x *WorkspaceUnchangedDocumentDiagnosticReport) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *WorkspaceUnchangedDocumentDiagnosticReport) GetVersion() *int { return x.version }
func (x *WorkspaceUnchangedDocumentDiagnosticReport) SetVersion(value *int) { x.version = value }
func (x *WorkspaceUnchangedDocumentDiagnosticReport) GetKind() string { return x.kind }
func (x *WorkspaceUnchangedDocumentDiagnosticReport) GetResultId() *string { return x.resultId }
func (x *WorkspaceUnchangedDocumentDiagnosticReport) SetResultId(value *string) { x.resultId = required(value, "resultId") }
func (x *WorkspaceUnchangedDocumentDiagnosticReport) Equals(other any) bool {
	y, ok := other.(*WorkspaceUnchangedDocumentDiagnosticReport)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.kind != y.kind || !equalProtocolOptionalString(x.resultId, y.resultId) ||
		!equalProtocolOptionalString(x.uri, y.uri) {
		return false
	}
	if x.version == nil || y.version == nil {
		return x.version == nil && y.version == nil
	}
	return *x.version == *y.version
}
func (x *WorkspaceUnchangedDocumentDiagnosticReport) HashCode() int32 {
	kind, kOK := nullableProtocolStringValueHash(&x.kind)
	id, iOK := nullableProtocolStringValueHash(x.resultId)
	uri, uOK := nullableProtocolStringValueHash(x.uri)
	version, vOK := nullableProtocolIntValueHash(x.version)
	if !kOK || !iOK || !uOK || !vOK || x.kind != DocumentDiagnosticReportKind_Unchanged {
		return dataHash(x)
	}
	return 31*(31*(31*(31+kind)+id)+uri) + version
}
func (x *WorkspaceUnchangedDocumentDiagnosticReport) String() string { return dataString(x) }

// WorkspaceDocumentDiagnosticReport is dormant generated metadata only.
// Source SHA-256 08e73abdd5d5638551fab495addb214a5a004b10fafba0fe34f5e86d2e6392f1.
// Selected nonnull reference constructors and named getters/predicates.
// No shared Either, nested values, diagnostic generation or codec behavior.
type WorkspaceDocumentDiagnosticReport struct {
	left *WorkspaceFullDocumentDiagnosticReport
	right *WorkspaceUnchangedDocumentDiagnosticReport
}
func NewWorkspaceDocumentDiagnosticReport(full *WorkspaceFullDocumentDiagnosticReport) *WorkspaceDocumentDiagnosticReport {
	return &WorkspaceDocumentDiagnosticReport{left: required(full, "workspaceFullDocumentDiagnosticReport")}
}
func NewWorkspaceDocumentDiagnosticReportUnchanged(unchanged *WorkspaceUnchangedDocumentDiagnosticReport) *WorkspaceDocumentDiagnosticReport {
	return &WorkspaceDocumentDiagnosticReport{right: required(unchanged, "workspaceUnchangedDocumentDiagnosticReport")}
}
func (x *WorkspaceDocumentDiagnosticReport) GetLeft() *WorkspaceFullDocumentDiagnosticReport { return x.left }
func (x *WorkspaceDocumentDiagnosticReport) GetRight() *WorkspaceUnchangedDocumentDiagnosticReport { return x.right }
func (x *WorkspaceDocumentDiagnosticReport) IsLeft() bool { return x.left != nil }
func (x *WorkspaceDocumentDiagnosticReport) IsRight() bool { return x.right != nil }
func (x *WorkspaceDocumentDiagnosticReport) GetWorkspaceFullDocumentDiagnosticReport() *WorkspaceFullDocumentDiagnosticReport {
	return x.GetLeft()
}
func (x *WorkspaceDocumentDiagnosticReport) IsWorkspaceFullDocumentDiagnosticReport() bool { return x.IsLeft() }
func (x *WorkspaceDocumentDiagnosticReport) GetWorkspaceUnchangedDocumentDiagnosticReport() *WorkspaceUnchangedDocumentDiagnosticReport {
	return x.GetRight()
}
func (x *WorkspaceDocumentDiagnosticReport) IsWorkspaceUnchangedDocumentDiagnosticReport() bool { return x.IsRight() }
func (x *WorkspaceDocumentDiagnosticReport) String() string { return dataString(x) }

// WorkspaceDiagnosticReport is dormant generated list metadata only.
// Source SHA-256 61a19748afa11b59d2fa07d60b180846f412eb2489ceb366ab287e4d32ed720e.
// Original noarg nil state; no report delivery, nested values or codec.
type WorkspaceDiagnosticReport struct {
	items []*WorkspaceDocumentDiagnosticReport
}
func NewWorkspaceDiagnosticReport(items []*WorkspaceDocumentDiagnosticReport) *WorkspaceDiagnosticReport {
	x := &WorkspaceDiagnosticReport{}
	x.SetItems(items)
	return x
}
func (x *WorkspaceDiagnosticReport) GetItems() []*WorkspaceDocumentDiagnosticReport { return x.items }
func (x *WorkspaceDiagnosticReport) SetItems(value []*WorkspaceDocumentDiagnosticReport) {
	if value == nil {
		throw(nullPointer, "Property must not be null: items")
	}
	x.items = value
}
func (x *WorkspaceDiagnosticReport) String() string { return dataString(x) }

// WorkspaceDiagnosticReportPartialResult is independent nominal metadata.
// Source SHA-256 ac514af9c34b330cda8d2dd0e16af1a27bfe77002848559da5c1d49b7628da58.
// Original noarg nil state; no streaming, delivery, nested values or codec.
type WorkspaceDiagnosticReportPartialResult struct {
	items []*WorkspaceDocumentDiagnosticReport
}
func NewWorkspaceDiagnosticReportPartialResult(items []*WorkspaceDocumentDiagnosticReport) *WorkspaceDiagnosticReportPartialResult {
	x := &WorkspaceDiagnosticReportPartialResult{}
	x.SetItems(items)
	return x
}
func (x *WorkspaceDiagnosticReportPartialResult) GetItems() []*WorkspaceDocumentDiagnosticReport { return x.items }
func (x *WorkspaceDiagnosticReportPartialResult) SetItems(value []*WorkspaceDocumentDiagnosticReport) {
	if value == nil {
		throw(nullPointer, "Property must not be null: items")
	}
	x.items = value
}
func (x *WorkspaceDiagnosticReportPartialResult) String() string { return dataString(x) }

// DiagnosticServerCancellationData is dormant generated Boolean metadata only.
// Source SHA-256 19c3f09a43d3ae28270b163927eeaca189d40ee94c121f33bd8c86b34a7216cd.
// No cancellation, request, retry or dispatch behavior.
type DiagnosticServerCancellationData struct {
	retriggerRequest bool
}
func NewDiagnosticServerCancellationData(retriggerRequest bool) *DiagnosticServerCancellationData {
	return &DiagnosticServerCancellationData{retriggerRequest: retriggerRequest}
}
func (x *DiagnosticServerCancellationData) IsRetriggerRequest() bool { return x.retriggerRequest }
func (x *DiagnosticServerCancellationData) SetRetriggerRequest(value bool) { x.retriggerRequest = value }
func (x *DiagnosticServerCancellationData) Equals(other any) bool {
	y, ok := other.(*DiagnosticServerCancellationData)
	return ok && y != nil && (x == y || x.retriggerRequest == y.retriggerRequest)
}
func (x *DiagnosticServerCancellationData) HashCode() int32 {
	return 31 + nullableProtocolBooleanValueHash(&x.retriggerRequest)
}
func (x *DiagnosticServerCancellationData) String() string { return dataString(x) }

// DocumentDiagnosticReportPartialResult is dormant generated descriptor metadata.
// Source SHA-256 26e6a3fb78b3303fa3124f1f478c525f1f033339e61d26a370cb6bba766411a9.
// Retain the existing represented related-map reference type, required guard,
// and direct reference assignment. No shared map behavior, nested value
// semantics, diagnostic delivery, request, streaming or codec.
type DocumentDiagnosticReportPartialResult struct {
	relatedDocuments *relatedDiagnosticDocuments
}
func NewDocumentDiagnosticReportPartialResult(relatedDocuments *relatedDiagnosticDocuments) *DocumentDiagnosticReportPartialResult {
	return &DocumentDiagnosticReportPartialResult{relatedDocuments: required(relatedDocuments, "relatedDocuments")}
}
func (x *DocumentDiagnosticReportPartialResult) GetRelatedDocuments() *relatedDiagnosticDocuments { return x.relatedDocuments }
func (x *DocumentDiagnosticReportPartialResult) SetRelatedDocuments(value *relatedDiagnosticDocuments) {
	x.relatedDocuments = required(value, "relatedDocuments")
}
func (x *DocumentDiagnosticReportPartialResult) String() string { return dataString(x) }

// Local nominal value methods for dormant TextDocumentEdit metadata.
// Source SHA-256 8024a4e6ff6686e9fea57d3f27c08eee286ae3896f91f4509280044c1b0e2b11.
// Only represented plain TextEdit list entries with non-null text and
// represented versioned document identifiers are qualified. No actual
// edit, access, URI resolution, polymorphic insertion or codec.
func (x *TextDocumentEdit) Equals(other any) bool {
	y, ok := other.(*TextDocumentEdit)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.textDocument == nil || y.textDocument == nil {
		if x.textDocument != nil || y.textDocument != nil {
			return false
		}
	} else if !x.textDocument.Equals(y.textDocument) {
		return false
	}
	if (x.edits == nil) != (y.edits == nil) || len(x.edits) != len(y.edits) {
		return false
	}
	for i, item := range x.edits {
		if !equalColorPresentationTextEdit(item, y.edits[i]) {
			return false
		}
	}
	return true
}
func (x *TextDocumentEdit) HashCode() int32 {
	document, ok := protocolVersionedDocumentValueHash(x.textDocument)
	if !ok {
		return dataHash(x)
	}
	var list int32
	if x.edits != nil {
		list = 1
		for _, edit := range x.edits {
			h, valid := colorPresentationTextEditHash(edit)
			if !valid {
				return dataHash(x)
			}
			list = 31*list + h
		}
	}
	return 31*(31+document) + list
}

// Dormant generated ResourceOperation base metadata flattened into each
// independent nominal descriptor. Original source SHA-256
// 6b04042038b1cf3a8c19328de5f821fc09c6d532bcf057a90dfb54afc4b9f89a.
// The original base is abstract; no base instantiation, polymorphic
// codec, operation execution, approval or URI access is implemented.

// CreateFile source SHA-256 ad18defa37521b1ddbe7a443362e243f210ef3fce075f3b3226a8f59b5def2bd.
// Dormant descriptor metadata only; no file operation or policy.
type CreateFile struct {
	uri *string
	options *CreateFileOptions
	kind *string
	annotationId *string
}
func NewEmptyCreateFile() *CreateFile {
	kind := ResourceOperationKind_Create
	return &CreateFile{kind: &kind}
}
func NewCreateFile(uri *string) *CreateFile {
	x := NewEmptyCreateFile()
	x.uri = required(uri, "uri")
	return x
}
func NewCreateFileWithOptions(uri *string, options *CreateFileOptions) *CreateFile {
	x := NewCreateFile(uri)
	x.options = options
	return x
}
func (x *CreateFile) GetUri() *string { return x.uri }
func (x *CreateFile) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *CreateFile) GetKind() *string { return x.kind }
func (x *CreateFile) SetKind(value *string) { x.kind = required(value, "kind") }
func (x *CreateFile) GetAnnotationId() *string { return x.annotationId }
func (x *CreateFile) SetAnnotationId(value *string) { x.annotationId = value }
func (x *CreateFile) GetOptions() *CreateFileOptions { return x.options }
func (x *CreateFile) SetOptions(value *CreateFileOptions) { x.options = value }
func (x *CreateFile) String() string { return dataString(x) }

// RenameFile source SHA-256 bf00dabd25e6ea811ba956ba51b8593046f4dfc98f49d6c9c0b485a142556b90.
// Dormant descriptor metadata only; no file operation or policy.
type RenameFile struct {
	oldUri *string
	newUri *string
	options *RenameFileOptions
	kind *string
	annotationId *string
}
func NewEmptyRenameFile() *RenameFile {
	kind := ResourceOperationKind_Rename
	return &RenameFile{kind: &kind}
}
func NewRenameFile(oldUri, newUri *string) *RenameFile {
	x := NewEmptyRenameFile()
	x.oldUri = required(oldUri, "oldUri")
	x.newUri = required(newUri, "newUri")
	return x
}
func NewRenameFileWithOptions(oldUri, newUri *string, options *RenameFileOptions) *RenameFile {
	x := NewRenameFile(oldUri, newUri)
	x.options = options
	return x
}
func (x *RenameFile) GetOldUri() *string { return x.oldUri }
func (x *RenameFile) SetOldUri(value *string) { x.oldUri = required(value, "oldUri") }
func (x *RenameFile) GetNewUri() *string { return x.newUri }
func (x *RenameFile) SetNewUri(value *string) { x.newUri = required(value, "newUri") }
func (x *RenameFile) GetKind() *string { return x.kind }
func (x *RenameFile) SetKind(value *string) { x.kind = required(value, "kind") }
func (x *RenameFile) GetAnnotationId() *string { return x.annotationId }
func (x *RenameFile) SetAnnotationId(value *string) { x.annotationId = value }
func (x *RenameFile) GetOptions() *RenameFileOptions { return x.options }
func (x *RenameFile) SetOptions(value *RenameFileOptions) { x.options = value }
func (x *RenameFile) String() string { return dataString(x) }

// DeleteFile source SHA-256 704cb2a644f16e653bbdb1997efeffc400ea7b0e28682828cea61fa08b6b273f.
// Dormant descriptor metadata only; no file operation or policy.
type DeleteFile struct {
	uri *string
	options *DeleteFileOptions
	kind *string
	annotationId *string
}
func NewEmptyDeleteFile() *DeleteFile {
	kind := ResourceOperationKind_Delete
	return &DeleteFile{kind: &kind}
}
func NewDeleteFile(uri *string) *DeleteFile {
	x := NewEmptyDeleteFile()
	x.uri = required(uri, "uri")
	return x
}
func NewDeleteFileWithOptions(uri *string, options *DeleteFileOptions) *DeleteFile {
	x := NewDeleteFile(uri)
	x.options = options
	return x
}
func (x *DeleteFile) GetUri() *string { return x.uri }
func (x *DeleteFile) SetUri(value *string) { x.uri = required(value, "uri") }
func (x *DeleteFile) GetKind() *string { return x.kind }
func (x *DeleteFile) SetKind(value *string) { x.kind = required(value, "kind") }
func (x *DeleteFile) GetAnnotationId() *string { return x.annotationId }
func (x *DeleteFile) SetAnnotationId(value *string) { x.annotationId = value }
func (x *DeleteFile) GetOptions() *DeleteFileOptions { return x.options }
func (x *DeleteFile) SetOptions(value *DeleteFileOptions) { x.options = value }
func (x *DeleteFile) String() string { return dataString(x) }

// Local nominal value methods for dormant resource descriptor records only.
// Original abstract ResourceOperation source SHA-256
// 6b04042038b1cf3a8c19328de5f821fc09c6d532bcf057a90dfb54afc4b9f89a.
// No execution, authorization, policy, URI access, or shared codec.
func resourceRecordBaseHash(kind, annotationId *string) (int32, bool) {
	k, kOK := nullableProtocolStringValueHash(kind)
	a, aOK := nullableProtocolStringValueHash(annotationId)
	return 31*(31+k) + a, kOK && aOK
}

// CreateFile source SHA-256 ad18defa37521b1ddbe7a443362e243f210ef3fce075f3b3226a8f59b5def2bd.
func (x *CreateFile) Equals(other any) bool {
	y, ok := other.(*CreateFile)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalString(x.kind, y.kind) ||
		!equalProtocolOptionalString(x.annotationId, y.annotationId) ||
		!equalProtocolOptionalString(x.uri, y.uri) {
		return false
	}
	if x.options == nil || y.options == nil {
		return x.options == nil && y.options == nil
	}
	return x.options.Equals(y.options)
}
func (x *CreateFile) HashCode() int32 {
	base, bOK := resourceRecordBaseHash(x.kind, x.annotationId)
	uri, uriOK := nullableProtocolStringValueHash(x.uri)
	if !bOK || !uriOK {
		return dataHash(x)
	}
	var options int32
	if x.options != nil {
		options = x.options.HashCode()
	}
	return 31*(31*(base) + uri) + options
}

// RenameFile source SHA-256 bf00dabd25e6ea811ba956ba51b8593046f4dfc98f49d6c9c0b485a142556b90.
func (x *RenameFile) Equals(other any) bool {
	y, ok := other.(*RenameFile)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalString(x.kind, y.kind) ||
		!equalProtocolOptionalString(x.annotationId, y.annotationId) ||
		!equalProtocolOptionalString(x.oldUri, y.oldUri) ||
		!equalProtocolOptionalString(x.newUri, y.newUri) {
		return false
	}
	if x.options == nil || y.options == nil {
		return x.options == nil && y.options == nil
	}
	return x.options.Equals(y.options)
}
func (x *RenameFile) HashCode() int32 {
	base, bOK := resourceRecordBaseHash(x.kind, x.annotationId)
	oldUri, oldUriOK := nullableProtocolStringValueHash(x.oldUri)
	newUri, newUriOK := nullableProtocolStringValueHash(x.newUri)
	if !bOK || !oldUriOK || !newUriOK {
		return dataHash(x)
	}
	var options int32
	if x.options != nil {
		options = x.options.HashCode()
	}
	return 31*(31*(31*(base) + oldUri) + newUri) + options
}

// DeleteFile source SHA-256 704cb2a644f16e653bbdb1997efeffc400ea7b0e28682828cea61fa08b6b273f.
func (x *DeleteFile) Equals(other any) bool {
	y, ok := other.(*DeleteFile)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalString(x.kind, y.kind) ||
		!equalProtocolOptionalString(x.annotationId, y.annotationId) ||
		!equalProtocolOptionalString(x.uri, y.uri) {
		return false
	}
	if x.options == nil || y.options == nil {
		return x.options == nil && y.options == nil
	}
	return x.options.Equals(y.options)
}
func (x *DeleteFile) HashCode() int32 {
	base, bOK := resourceRecordBaseHash(x.kind, x.annotationId)
	uri, uriOK := nullableProtocolStringValueHash(x.uri)
	if !bOK || !uriOK {
		return dataHash(x)
	}
	var options int32
	if x.options != nil {
		options = x.options.HashCode()
	}
	return 31*(31*(base) + uri) + options
}

// ApplyWorkspaceEditParams is dormant generated descriptor metadata only.
// Source SHA-256 5a759929babb711d0f17a816d85a8bc79e8c70393ec0945fcc5cb7db26210cb1.
// Existing represented WorkspaceEdit reference only; no nested value
// or codec behavior, actual edit, approval, access or request.
type ApplyWorkspaceEditParams struct {
	edit *WorkspaceEdit
	label *string
}
func NewApplyWorkspaceEditParams(edit *WorkspaceEdit) *ApplyWorkspaceEditParams {
	return &ApplyWorkspaceEditParams{edit: required(edit, "edit")}
}
func NewApplyWorkspaceEditParamsWithLabel(edit *WorkspaceEdit, label *string) *ApplyWorkspaceEditParams {
	x := NewApplyWorkspaceEditParams(edit)
	x.label = label
	return x
}
func (x *ApplyWorkspaceEditParams) GetEdit() *WorkspaceEdit { return x.edit }
func (x *ApplyWorkspaceEditParams) SetEdit(value *WorkspaceEdit) { x.edit = required(value, "edit") }
func (x *ApplyWorkspaceEditParams) GetLabel() *string { return x.label }
func (x *ApplyWorkspaceEditParams) SetLabel(value *string) { x.label = value }
func (x *ApplyWorkspaceEditParams) String() string { return dataString(x) }

// ApplyWorkspaceEditResponse is dormant generated descriptor metadata only.
// Source SHA-256 819589450e478edd814240ad72193f6466e3dac6664972f3e79778bd6f489f86.
// This record is not an execution, acknowledgement or authorization.
// Only canonical Java Int and represented valid string values qualify.
type ApplyWorkspaceEditResponse struct {
	applied bool
	failureReason *string
	failedChange *int
}
func NewApplyWorkspaceEditResponse(applied bool) *ApplyWorkspaceEditResponse {
	return &ApplyWorkspaceEditResponse{applied: applied}
}
func (x *ApplyWorkspaceEditResponse) IsApplied() bool { return x.applied }
func (x *ApplyWorkspaceEditResponse) SetApplied(value bool) { x.applied = value }
func (x *ApplyWorkspaceEditResponse) GetFailureReason() *string { return x.failureReason }
func (x *ApplyWorkspaceEditResponse) SetFailureReason(value *string) { x.failureReason = value }
func (x *ApplyWorkspaceEditResponse) GetFailedChange() *int { return x.failedChange }
func (x *ApplyWorkspaceEditResponse) SetFailedChange(value *int) { x.failedChange = value }
func (x *ApplyWorkspaceEditResponse) Equals(other any) bool {
	y, ok := other.(*ApplyWorkspaceEditResponse)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.applied != y.applied || !equalProtocolOptionalString(x.failureReason, y.failureReason) {
		return false
	}
	if x.failedChange == nil || y.failedChange == nil {
		return x.failedChange == nil && y.failedChange == nil
	}
	return *x.failedChange == *y.failedChange
}
func (x *ApplyWorkspaceEditResponse) HashCode() int32 {
	reason, rOK := nullableProtocolStringValueHash(x.failureReason)
	change, cOK := nullableProtocolIntValueHash(x.failedChange)
	if !rOK || !cOK {
		return dataHash(x)
	}
	return 31*(31*(31+nullableProtocolBooleanValueHash(&x.applied))+reason) + change
}
func (x *ApplyWorkspaceEditResponse) String() string { return dataString(x) }

// ExecuteCommandParams is dormant generated descriptor metadata only.
// Source SHA-256 bd702c255107151c1ad203fb03f43befcefbbc3a9b26b6d3ae53a9f5b21d21c4.
// Opaque argument list is retained as metadata only. No command invocation,
// execution, dispatch, request, progress, edits, opaque value or codec behavior.
type ExecuteCommandParams struct {
	workDoneToken *Either[string, int]
	command *string
	arguments []any
}
func NewExecuteCommandParams(command *string, arguments []any) *ExecuteCommandParams {
	return &ExecuteCommandParams{command: required(command, "command"), arguments: arguments}
}
func NewExecuteCommandParamsWithWorkDoneToken(command *string, arguments []any, workDoneToken *Either[string, int]) *ExecuteCommandParams {
	x := NewExecuteCommandParams(command, arguments)
	x.workDoneToken = workDoneToken
	return x
}
func (x *ExecuteCommandParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *ExecuteCommandParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *ExecuteCommandParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *ExecuteCommandParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *ExecuteCommandParams) GetCommand() *string { return x.command }
func (x *ExecuteCommandParams) SetCommand(value *string) { x.command = required(value, "command") }
func (x *ExecuteCommandParams) GetArguments() []any { return x.arguments }
func (x *ExecuteCommandParams) SetArguments(value []any) { x.arguments = value }
func (x *ExecuteCommandParams) String() string { return dataString(x) }

// CompletionRegistrationOptions is dormant generated descriptor metadata only.
// Source SHA-256 1fd2a1e68e866e5deb3bf9734d986e59be01d3d4ddc8ab873ee56544da613611.
// AbstractTextDocumentRegistrationAndWorkDoneProgressOptions source
// a445c547f8137c4b4e0a1ff3790c51ab036a58f5a42b717c0088d8b748c1f01f.
// Independent nominal original flattened display order, no registration,
// completion request/commit, editor action, negotiation or codec.
type CompletionRegistrationOptions struct {
	triggerCharacters []string
	resolveProvider *bool
	allCommitCharacters []string
	completionItem *CompletionItemOptions
	workDoneProgress *bool
	documentSelector []*DocumentFilter
}
func NewEmptyCompletionRegistrationOptions() *CompletionRegistrationOptions { return &CompletionRegistrationOptions{} }
func NewCompletionRegistrationOptions(triggerCharacters []string, resolveProvider *bool) *CompletionRegistrationOptions {
	return &CompletionRegistrationOptions{triggerCharacters: triggerCharacters, resolveProvider: resolveProvider}
}
func (x *CompletionRegistrationOptions) GetTriggerCharacters() []string { return x.triggerCharacters }
func (x *CompletionRegistrationOptions) SetTriggerCharacters(value []string) { x.triggerCharacters = value }
func (x *CompletionRegistrationOptions) GetResolveProvider() *bool { return x.resolveProvider }
func (x *CompletionRegistrationOptions) SetResolveProvider(value *bool) { x.resolveProvider = value }
func (x *CompletionRegistrationOptions) GetAllCommitCharacters() []string { return x.allCommitCharacters }
func (x *CompletionRegistrationOptions) SetAllCommitCharacters(value []string) { x.allCommitCharacters = value }
func (x *CompletionRegistrationOptions) GetCompletionItem() *CompletionItemOptions { return x.completionItem }
func (x *CompletionRegistrationOptions) SetCompletionItem(value *CompletionItemOptions) { x.completionItem = value }
func (x *CompletionRegistrationOptions) GetWorkDoneProgress() *bool { return x.workDoneProgress }
func (x *CompletionRegistrationOptions) SetWorkDoneProgress(value *bool) { x.workDoneProgress = value }
func (x *CompletionRegistrationOptions) GetDocumentSelector() []*DocumentFilter { return x.documentSelector }
func (x *CompletionRegistrationOptions) SetDocumentSelector(value []*DocumentFilter) { x.documentSelector = value }
func (x *CompletionRegistrationOptions) String() string { return dataString(x) }

// InitializeError is dormant generated Boolean metadata only.
// Source SHA-256 ee5497a2c69774b61052bdf8fd86af44b6e5568e92ccbdc6b23f0411c225eabe.
// No initialization, retry, cancel, user prompt, request or error handling.
type InitializeError struct {
	retry bool
}
func NewInitializeError(retry bool) *InitializeError {
	return &InitializeError{retry: retry}
}
func (x *InitializeError) IsRetry() bool { return x.retry }
func (x *InitializeError) SetRetry(value bool) { x.retry = value }
func (x *InitializeError) Equals(other any) bool {
	y, ok := other.(*InitializeError)
	return ok && y != nil && (x == y || x.retry == y.retry)
}
func (x *InitializeError) HashCode() int32 {
	return 31 + nullableProtocolBooleanValueHash(&x.retry)
}
func (x *InitializeError) String() string { return dataString(x) }

// InitializeErrorCode is an original deprecated symbolic constant only.
// Source SHA-256 eb2a2d7d30ec6db11a394619640be2893185c9862ffb7b6bf5ff98f855051a11.
// No version handshake or request behavior.
const InitializeErrorCode_unknownProtocolVersion = 1

// InlineValue is dormant generated descriptor metadata only.
// Source SHA-256 1ba5bf316d021ab447a9859a935a70ee0d740d00113b85646395ce48c954b505.
// Original Either3 source SHA-256
// 6a725386f27b443e858ad9a1b854f5f65316c78e9d73980cd2acacc426e35fb4
// and Either source SHA-256
// 2eecfb3c8e15f1ee819236986b7005c58ae664eac0a7340dea2990be7864f1fc.
// Only the three original nonnull constructor alternatives are qualified.
// No shared Either3/codec changes, arbitrary callbacks or actual evaluation,
// lookup, rendering or request.
type InlineValue struct {
	left *InlineValueText
	right *Either[*InlineValueVariableLookup, *InlineValueEvaluatableExpression]
}
func NewInlineValueTextResult(value *InlineValueText) *InlineValue {
	return &InlineValue{left: required(value, "inlineValueText")}
}
func NewInlineValueVariableLookupResult(value *InlineValueVariableLookup) *InlineValue {
	return &InlineValue{right: EitherForLeft[*InlineValueVariableLookup, *InlineValueEvaluatableExpression](required(value, "inlineValueVariableLookup"))}
}
func NewInlineValueEvaluatableExpressionResult(value *InlineValueEvaluatableExpression) *InlineValue {
	return &InlineValue{right: EitherForRight[*InlineValueVariableLookup, *InlineValueEvaluatableExpression](required(value, "inlineValueEvaluatableExpression"))}
}
func (x *InlineValue) GetLeft() *InlineValueText { return x.left }
func (x *InlineValue) GetRight() *Either[*InlineValueVariableLookup, *InlineValueEvaluatableExpression] { return x.right }
func (x *InlineValue) IsLeft() bool { return x.left != nil }
func (x *InlineValue) IsRight() bool { return x.right != nil }
func (x *InlineValue) GetFirst() *InlineValueText { return x.GetLeft() }
func (x *InlineValue) GetSecond() *InlineValueVariableLookup {
	if x.right == nil {
		return nil
	}
	return x.right.left
}
func (x *InlineValue) GetThird() *InlineValueEvaluatableExpression {
	if x.right == nil {
		return nil
	}
	return x.right.right
}
func (x *InlineValue) IsFirst() bool { return x.IsLeft() }
func (x *InlineValue) IsSecond() bool { return x.IsRight() && x.GetSecond() != nil }
func (x *InlineValue) IsThird() bool { return x.IsRight() && x.GetThird() != nil }
func (x *InlineValue) Get() any {
	if x.IsRight() {
		if x.IsSecond() {
			return x.GetSecond()
		}
		if x.IsThird() {
			return x.GetThird()
		}
		return nil
	}
	if x.IsLeft() {
		return x.GetFirst()
	}
	return nil
}
func (x *InlineValue) GetInlineValueText() *InlineValueText { return x.GetFirst() }
func (x *InlineValue) IsInlineValueText() bool { return x.IsFirst() }
func (x *InlineValue) GetInlineValueVariableLookup() *InlineValueVariableLookup { return x.GetSecond() }
func (x *InlineValue) IsInlineValueVariableLookup() bool { return x.IsSecond() }
func (x *InlineValue) GetInlineValueEvaluatableExpression() *InlineValueEvaluatableExpression { return x.GetThird() }
func (x *InlineValue) IsInlineValueEvaluatableExpression() bool { return x.IsThird() }
func (x *InlineValue) String() string { return dataString(x) }

// FormattingOptions is a dormant source metadata subset of the original
// LinkedHashMap<String, Either3<String, Number, Boolean>> descriptor.
// Source SHA-256 3631ccae4f3b15f1a59b6233ff2059f35afb0a5f450a15c08661c265ad13843a.
// Only local typed convenience operations for represented valid String,
// canonical Java Integer and Boolean are qualified. General Number,
// inherited Map API, deprecated properties conversion, value semantics and
// codec remain unqualified. No actual formatting, edit, request or access.
type FormattingOptions struct {
	entries []formattingOptionEntry
}
type formattingOptionEntry struct {
	key *string
	value *Either[*string, *Either[*int, *bool]]
}
func copyFormattingScalar[T any](value *T) *T {
	if value == nil {
		return nil
	}
	copyValue := *value
	return &copyValue
}
func (x *FormattingOptions) entry(key *string) *Either[*string, *Either[*int, *bool]] {
	for _, e := range x.entries {
		if equalProtocolOptionalString(e.key, key) {
			return e.value
		}
	}
	return nil
}
func (x *FormattingOptions) putEntry(key *string, value *Either[*string, *Either[*int, *bool]]) {
	for i, e := range x.entries {
		if equalProtocolOptionalString(e.key, key) {
			x.entries[i].value = value
			return
		}
	}
	x.entries = append(x.entries, formattingOptionEntry{key: copyFormattingScalar(key), value: value})
}
func NewEmptyFormattingOptions() *FormattingOptions { return &FormattingOptions{} }
func NewFormattingOptions(tabSize int, insertSpaces bool) *FormattingOptions {
	x := NewEmptyFormattingOptions()
	x.SetTabSize(tabSize)
	x.SetInsertSpaces(insertSpaces)
	return x
}
func (x *FormattingOptions) GetString(key *string) *string {
	value := x.entry(key)
	if value == nil {
		return nil
	}
	return copyFormattingScalar(value.left)
}
func (x *FormattingOptions) PutString(key, value *string) {
	x.putEntry(key, EitherForLeft[*string, *Either[*int, *bool]](copyFormattingScalar(value)))
}
func (x *FormattingOptions) GetNumber(key *string) *int {
	value := x.entry(key)
	if value == nil || value.right == nil {
		return nil
	}
	return copyFormattingScalar(value.right.left)
}
func (x *FormattingOptions) PutNumber(key *string, value *int) {
	x.putEntry(key, EitherForRight[*string, *Either[*int, *bool]](EitherForLeft[*int, *bool](copyFormattingScalar(value))))
}
func (x *FormattingOptions) GetBoolean(key *string) *bool {
	value := x.entry(key)
	if value == nil || value.right == nil {
		return nil
	}
	return copyFormattingScalar(value.right.right)
}
func (x *FormattingOptions) PutBoolean(key *string, value *bool) {
	x.putEntry(key, EitherForRight[*string, *Either[*int, *bool]](EitherForRight[*int, *bool](copyFormattingScalar(value))))
}
func (x *FormattingOptions) GetTabSize() int {
	key := "tabSize"
	value := x.GetNumber(&key)
	if value == nil {
		return 0
	}
	return int(int32(*value))
}
func (x *FormattingOptions) SetTabSize(value int) {
	key := "tabSize"
	v := int(int32(value))
	x.PutNumber(&key, &v)
}
func (x *FormattingOptions) booleanOption(key string) bool {
	value := x.GetBoolean(&key)
	return value != nil && *value
}
func (x *FormattingOptions) IsInsertSpaces() bool { return x.booleanOption("insertSpaces") }
func (x *FormattingOptions) SetInsertSpaces(value bool) {
	key := "insertSpaces"
	x.PutBoolean(&key, &value)
}
func (x *FormattingOptions) IsTrimTrailingWhitespace() bool { return x.booleanOption("trimTrailingWhitespace") }
func (x *FormattingOptions) SetTrimTrailingWhitespace(value bool) {
	key := "trimTrailingWhitespace"
	x.PutBoolean(&key, &value)
}
func (x *FormattingOptions) IsInsertFinalNewline() bool { return x.booleanOption("insertFinalNewline") }
func (x *FormattingOptions) SetInsertFinalNewline(value bool) {
	key := "insertFinalNewline"
	x.PutBoolean(&key, &value)
}
func (x *FormattingOptions) IsTrimFinalNewlines() bool { return x.booleanOption("trimFinalNewlines") }
func (x *FormattingOptions) SetTrimFinalNewlines(value bool) {
	key := "trimFinalNewlines"
	x.PutBoolean(&key, &value)
}

// DocumentRangeFormattingParams is dormant generated descriptor metadata.
// Source SHA-256 2bc28f8aecfb6be41e2e85cb6217408abfc3f69fe6886b1d0082d0e00103a7b9.
// Required reference metadata and deprecated range-only constructor;
// nested FormattingOptions is qualified only for its prior narrow typed
// convenience scope. No values/codec, actual formatting or request.
type DocumentRangeFormattingParams struct {
	workDoneToken *Either[string, int]
	textDocument *TextDocumentIdentifier
	options *FormattingOptions
	range_ *Range
}
func NewDocumentRangeFormattingParams(textDocument *TextDocumentIdentifier, options *FormattingOptions, range_ *Range) *DocumentRangeFormattingParams {
	return &DocumentRangeFormattingParams{textDocument: required(textDocument, "textDocument"),
		options: required(options, "options"), range_: required(range_, "range")}
}
func NewDocumentRangeFormattingParamsWithRange(range_ *Range) *DocumentRangeFormattingParams {
	return &DocumentRangeFormattingParams{range_: required(range_, "range")}
}
func (x *DocumentRangeFormattingParams) GetWorkDoneToken() *Either[string, int] { return x.workDoneToken }
func (x *DocumentRangeFormattingParams) SetWorkDoneToken(value *Either[string, int]) { x.workDoneToken = value }
func (x *DocumentRangeFormattingParams) SetWorkDoneTokenString(value *string) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForLeft[string, int](*value)
}
func (x *DocumentRangeFormattingParams) SetWorkDoneTokenInteger(value *int) {
	if value == nil {
		x.workDoneToken = nil
		return
	}
	x.workDoneToken = EitherForRight[string, int](*value)
}
func (x *DocumentRangeFormattingParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DocumentRangeFormattingParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DocumentRangeFormattingParams) GetOptions() *FormattingOptions { return x.options }
func (x *DocumentRangeFormattingParams) SetOptions(value *FormattingOptions) { x.options = required(value, "options") }
func (x *DocumentRangeFormattingParams) GetRange() *Range { return x.range_ }
func (x *DocumentRangeFormattingParams) SetRange(value *Range) { x.range_ = required(value, "range") }
func (x *DocumentRangeFormattingParams) String() string { return dataString(x) }

// DocumentOnTypeFormattingParams is dormant generated descriptor metadata.
// Source SHA-256 3794aeddca141576538a3f0b2bde17edf594bf534cadf1272f1848749179ac49.
// Original base TextDocumentPositionParams source SHA-256
// c06d366233a51f04142d9ff51d36a7315cc58bed846c855e0ca0d554f3e14c47.
// Required metadata references only, original child-first display.
type DocumentOnTypeFormattingParams struct {
	options *FormattingOptions
	ch *string
	textDocument *TextDocumentIdentifier
	position *Position
}
func NewDocumentOnTypeFormattingParams(textDocument *TextDocumentIdentifier, options *FormattingOptions, position *Position, ch *string) *DocumentOnTypeFormattingParams {
	x := &DocumentOnTypeFormattingParams{textDocument: required(textDocument, "textDocument"),
		position: required(position, "position")}
	x.options = required(options, "options")
	x.ch = required(ch, "ch")
	return x
}
func NewDocumentOnTypeFormattingParamsWithPosition(position *Position, ch *string) *DocumentOnTypeFormattingParams {
	return &DocumentOnTypeFormattingParams{position: required(position, "position"), ch: required(ch, "ch")}
}
func (x *DocumentOnTypeFormattingParams) GetOptions() *FormattingOptions { return x.options }
func (x *DocumentOnTypeFormattingParams) SetOptions(value *FormattingOptions) { x.options = required(value, "options") }
func (x *DocumentOnTypeFormattingParams) GetCh() *string { return x.ch }
func (x *DocumentOnTypeFormattingParams) SetCh(value *string) { x.ch = required(value, "ch") }
func (x *DocumentOnTypeFormattingParams) GetTextDocument() *TextDocumentIdentifier { return x.textDocument }
func (x *DocumentOnTypeFormattingParams) SetTextDocument(value *TextDocumentIdentifier) {
	x.textDocument = required(value, "textDocument")
}
func (x *DocumentOnTypeFormattingParams) GetPosition() *Position { return x.position }
func (x *DocumentOnTypeFormattingParams) SetPosition(value *Position) { x.position = required(value, "position") }
func (x *DocumentOnTypeFormattingParams) String() string { return dataString(x) }

// Local FormattingOptions value methods for the existing dormant typed
// convenience subset. Original FormattingOptions inherits map equality/hash
// (source SHA-256 3631ccae4f3b15f1a59b6233ff2059f35afb0a5f450a15c08661c265ad13843a).
// OpenJDK jdk-11+28 AbstractMap.java SHA-256
// c117fda92ac773017fbf5a8230f9e63e58a9642a95a5e6a8c2ed9b4e88219f71.
// JSONRPC Either3 and Either selected nested values from the same pinned
// sources as InlineValue. Only same native metadata type with valid strings,
// canonical Integer/Boolean and original typed nullable alternatives.
// No general Java Map equality/API/Number, shared hash or codec behavior.
func equalFormattingNumber(left, right *int) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
func equalFormattingOptionValue(left, right *Either[*string, *Either[*int, *bool]]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if !equalProtocolOptionalString(left.left, right.left) {
		return false
	}
	if left.right == nil || right.right == nil {
		return left.right == nil && right.right == nil
	}
	// Either3.forSecond(null) and forThird(null) both hold a nonnull
	// nested Either with both reference values null. No tag comparison.
	return equalFormattingNumber(left.right.left, right.right.left) &&
		equalProtocolOptionalBoolean(left.right.right, right.right.right)
}
func formattingOptionValueHash(value *Either[*string, *Either[*int, *bool]]) (int32, bool) {
	if value == nil {
		return 0, true
	}
	if value.left != nil {
		return nullableProtocolStringValueHash(value.left)
	}
	if value.right != nil {
		if value.right.left != nil {
			return nullableProtocolIntValueHash(value.right.left)
		}
		return nullableProtocolBooleanValueHash(value.right.right), true
	}
	return 0, true
}
func (x *FormattingOptions) Equals(other any) bool {
	y, ok := other.(*FormattingOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if len(x.entries) != len(y.entries) {
		return false
	}
	for _, e := range x.entries {
		// All typed puts store a nonnull outer wrapper, including nil
		// selected leaves, so absent key is distinct from every entry.
		if !equalFormattingOptionValue(e.value, y.entry(e.key)) {
			return false
		}
	}
	return true
}
func formattingOptionsDescriptorHash(value *FormattingOptions) (int32, bool) {
	if value == nil {
		return 0, true
	}
	var h int32
	for _, e := range value.entries {
		key, kOK := nullableProtocolStringValueHash(e.key)
		v, vOK := formattingOptionValueHash(e.value)
		if !kOK || !vOK {
			return 0, false
		}
		h += key ^ v
	}
	return h, true
}
func (x *FormattingOptions) HashCode() int32 {
	h, ok := formattingOptionsDescriptorHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}

// Local nominal value methods for dormant generated formatting parameters.
// DocumentRangeFormattingParams source SHA-256
// 2bc28f8aecfb6be41e2e85cb6217408abfc3f69fe6886b1d0082d0e00103a7b9
// DocumentOnTypeFormattingParams source SHA-256
// 3794aeddca141576538a3f0b2bde17edf594bf534cadf1272f1848749179ac49.
// FormattingOptions values only in the existing typed metadata scope;
// no general map, actual formatting, edits, access, requests or codec.
func equalFormattingOptionsDescriptor(left, right *FormattingOptions) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func (x *DocumentRangeFormattingParams) Equals(other any) bool {
	y, ok := other.(*DocumentRangeFormattingParams)
	return ok && y != nil && (x == y ||
		(equalHierarchyColorToken(x.workDoneToken, y.workDoneToken) &&
			equalHierarchyColorDocument(x.textDocument, y.textDocument) &&
			equalFormattingOptionsDescriptor(x.options, y.options) &&
			equalProtocolOptionalRange(x.range_, y.range_)))
}
func (x *DocumentRangeFormattingParams) HashCode() int32 {
	work, wOK := hierarchyColorTokenValueHash(x.workDoneToken)
	document, dOK := protocolDocumentIdentifierValueHash(x.textDocument)
	options, oOK := formattingOptionsDescriptorHash(x.options)
	r, rOK := nullableProtocolRangeValueHash(x.range_)
	if !wOK || !dOK || !oOK || !rOK {
		return dataHash(x)
	}
	return 31*(31*(31*(31+work)+document)+options) + r
}
func (x *DocumentOnTypeFormattingParams) Equals(other any) bool {
	y, ok := other.(*DocumentOnTypeFormattingParams)
	return ok && y != nil && (x == y ||
		(equalHierarchyColorDocument(x.textDocument, y.textDocument) &&
			equalHierarchyPreparePosition(x.position, y.position) &&
			equalFormattingOptionsDescriptor(x.options, y.options) &&
			equalProtocolOptionalString(x.ch, y.ch)))
}
func (x *DocumentOnTypeFormattingParams) HashCode() int32 {
	document, dOK := protocolDocumentIdentifierValueHash(x.textDocument)
	var position int32
	pOK := true
	if x.position != nil {
		h, ok := x.position.ScalaHashCode()
		position, pOK = int32(h), ok
	}
	options, oOK := formattingOptionsDescriptorHash(x.options)
	ch, cOK := nullableProtocolStringValueHash(x.ch)
	if !dOK || !pOK || !oOK || !cOK {
		return dataHash(x)
	}
	return 31*(31*(31*(31+document)+position)+options) + ch
}

// Local nominal InlineValue value methods for dormant legal selected
// constructor alternatives only. Original InlineValue source SHA-256
// 1ba5bf316d021ab447a9859a935a70ee0d740d00113b85646395ce48c954b505;
// Either3/Either inherit the selected nested value's hash without a tag.
// No generic union, callback, evaluation, lookup, rendering or codec.
func (x *InlineValue) Equals(other any) bool {
	y, ok := other.(*InlineValue)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.IsFirst() && y.IsFirst() {
		return x.GetFirst().Equals(y.GetFirst())
	}
	if x.IsSecond() && y.IsSecond() {
		return x.GetSecond().Equals(y.GetSecond())
	}
	if x.IsThird() && y.IsThird() {
		return x.GetThird().Equals(y.GetThird())
	}
	return false
}
func (x *InlineValue) HashCode() int32 {
	if x.IsFirst() && !x.IsRight() {
		value := x.GetFirst()
		r, rOK := nullableProtocolRangeValueHash(value.range_)
		text, tOK := nullableProtocolStringValueHash(value.text)
		if rOK && tOK {
			return 31*(31+r) + text
		}
	} else if !x.IsFirst() && x.IsSecond() && !x.IsThird() {
		value := x.GetSecond()
		r, rOK := nullableProtocolRangeValueHash(value.range_)
		name, nOK := nullableProtocolStringValueHash(value.variableName)
		if rOK && nOK {
			return 31*(31*(31+r)+name) + nullableProtocolBooleanValueHash(&value.caseSensitiveLookup)
		}
	} else if !x.IsFirst() && !x.IsSecond() && x.IsThird() {
		value := x.GetThird()
		r, rOK := nullableProtocolRangeValueHash(value.range_)
		expression, eOK := nullableProtocolStringValueHash(value.expression)
		if rOK && eOK {
			return 31*(31+r) + expression
		}
	}
	// Unqualified native values do not provide an original Java hash claim.
	return dataHash(x)
}

// Local nominal CompletionRegistrationOptions descriptor values.
// Source SHA-256 1fd2a1e68e866e5deb3bf9734d986e59be01d3d4ddc8ab873ee56544da613611.
// Original inherited selector→progress fold followed by trigger characters,
// resolve provider, commit characters and completion item. Only valid
// represented string lists, nullable Booleans and prior qualified filters;
// null list elements are unrepresented in []string. No actual completion,
// registration, commit, editor action, request or codec.
func (x *CompletionRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*CompletionRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) ||
		!equalProtocolOptionalBoolean(x.workDoneProgress, y.workDoneProgress) ||
		!equalProtocolStringList(x.triggerCharacters, y.triggerCharacters) ||
		!equalProtocolOptionalBoolean(x.resolveProvider, y.resolveProvider) ||
		!equalProtocolStringList(x.allCommitCharacters, y.allCommitCharacters) {
		return false
	}
	if x.completionItem == nil || y.completionItem == nil {
		return x.completionItem == nil && y.completionItem == nil
	}
	return x.completionItem.Equals(y.completionItem)
}
func (x *CompletionRegistrationOptions) HashCode() int32 {
	base, bOK := registrationOptionValueHash(x.documentSelector, x.workDoneProgress)
	trigger, tOK := protocolStringListValueHash(x.triggerCharacters)
	commit, cOK := protocolStringListValueHash(x.allCommitCharacters)
	if !bOK || !tOK || !cOK {
		return dataHash(x)
	}
	var item int32
	if x.completionItem != nil {
		item = x.completionItem.HashCode()
	}
	return 31*(31*(31*(31*base+trigger)+nullableProtocolBooleanValueHash(x.resolveProvider))+commit) + item
}

// Local nominal recursive value methods for dormant SelectionRange metadata.
// Source SHA-256 d6f73c5afb633f65087a0ff56dec1678a5e5494f72ba54e0410050dfa6411b71.
// Qualified only for finite acyclic parent chains and canonical represented
// Range values. No containment rule, cyclic value semantics, stack behavior,
// selection, document access, navigation, requests or codec.
func (x *SelectionRange) Equals(other any) bool {
	y, ok := other.(*SelectionRange)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalRange(x.range_, y.range_) {
		return false
	}
	if x.parent == nil || y.parent == nil {
		return x.parent == nil && y.parent == nil
	}
	return x.parent.Equals(y.parent)
}
func selectionRangeDescriptorHash(value *SelectionRange) (int32, bool) {
	if value == nil {
		return 0, true
	}
	r, rOK := nullableProtocolRangeValueHash(value.range_)
	parent, pOK := selectionRangeDescriptorHash(value.parent)
	return 31*(31+r) + parent, rOK && pOK
}
func (x *SelectionRange) HashCode() int32 {
	h, ok := selectionRangeDescriptorHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}

// Local nominal ApplyWorkspaceEditParams values, only for the existing
// represented changes-only WorkspaceEdit with nonnull map, plain TextEdit
// entries and nonnull URI/text strings. No original documentChanges or
// changeAnnotations map represented by WorkspaceEdit in this scope.
// ApplyWorkspaceEditParams SHA-256
// 5a759929babb711d0f17a816d85a8bc79e8c70393ec0945fcc5cb7db26210cb1;
// WorkspaceEdit SHA-256
// 7b67a8ed28bf6842d8623e4c2f39a6a21fdf913772045e5c08cf7571f8af04c4.
// No actual edit, authorization, access, request, transport or shared codec.
func (x *ApplyWorkspaceEditParams) Equals(other any) bool {
	y, ok := other.(*ApplyWorkspaceEditParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.edit == nil || y.edit == nil {
		if x.edit != nil || y.edit != nil {
			return false
		}
	} else if !x.edit.Equals(y.edit) {
		return false
	}
	return equalProtocolOptionalString(x.label, y.label)
}
func workspaceEditDescriptorValueHash(edit *WorkspaceEdit) (int32, bool) {
	if edit == nil {
		return 0, true
	}
	var changes int32
	for _, change := range edit.changes.Entries() {
		key, ok := nullableProtocolStringValueHash(&change.F1)
		if !ok {
			return 0, false
		}
		var edits int32
		if change.F2 != nil {
			edits = 1
			for _, item := range change.F2 {
				h, valid := colorPresentationTextEditHash(item)
				if !valid {
					return 0, false
				}
				edits = 31*edits + h
			}
		}
		changes += key ^ edits
	}
	// Original order: changes, then null documentChanges and
	// null changeAnnotations in the represented changes-only subset.
	return 31*31*(31+changes), true
}
func (x *ApplyWorkspaceEditParams) HashCode() int32 {
	edit, eOK := workspaceEditDescriptorValueHash(x.edit)
	label, lOK := nullableProtocolStringValueHash(x.label)
	if !eOK || !lOK {
		return dataHash(x)
	}
	return 31*(31+edit) + label
}

// Local nominal value methods for dormant NotebookDocumentChangeEventCellTextContent.
// Source SHA-256 016b5eba1fb2b059ca89fa8ba695ca8be3c228bf73307a8f6406eb106c8c889c.
// Only represented nonnull text/URI strings and canonical Java version,
// range and length values are qualified. No actual change, notebook access,
// editing, sync, request, notification or codec.
func (x *NotebookDocumentChangeEventCellTextContent) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentChangeEventCellTextContent)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.document == nil || y.document == nil {
		if x.document != nil || y.document != nil {
			return false
		}
	} else if !x.document.Equals(y.document) {
		return false
	}
	if (x.changes == nil) != (y.changes == nil) || len(x.changes) != len(y.changes) {
		return false
	}
	for i, change := range x.changes {
		otherChange := y.changes[i]
		if change == nil || otherChange == nil {
			if change != otherChange {
				return false
			}
		} else if !change.Equals(otherChange) {
			return false
		}
	}
	return true
}
func (x *NotebookDocumentChangeEventCellTextContent) HashCode() int32 {
	document, dOK := protocolVersionedDocumentValueHash(x.document)
	if !dOK {
		return dataHash(x)
	}
	var list int32
	if x.changes != nil {
		list = 1
		for _, change := range x.changes {
			h, ok := protocolDocumentChangeValueHash(change)
			if !ok {
				return dataHash(x)
			}
			list = 31*list + h
		}
	}
	return 31*(31+document) + list
}

// Local nominal equality for dormant generated enum-list descriptors.
// Qualified only for valid represented nonnull constants of each distinct
// original enum. OpenJDK jdk-11+28 Enum.java SHA-256
// dc5cecd5e576c79e1f201cbd50b53dd590630adce01f350b830c8d56d1e7a442
// AbstractList.java SHA-256
// 2d3eddee6226af5ffac86969827430c11942b0e87d6ba9193ad8fbcb33006f48.
// Java enum identity equality is equivalent to unique represented valid
// constants; identity hashes and nullable elements are not represented.
// No HashCode invention, shared equality, actual registration, or codec.

// CompletionItemKindCapabilities source SHA-256 efcf39f529551304b83b62b0cf102ba2cdddadd867837e9286d92203c163bce2.
func (x *CompletionItemKindCapabilities) Equals(other any) bool {
	y, ok := other.(*CompletionItemKindCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.valueSet == nil) != (y.valueSet == nil) || len(x.valueSet) != len(y.valueSet) {
		return false
	}
	for i, value := range x.valueSet {
		if value != y.valueSet[i] {
			return false
		}
	}
	return true
}

// CompletionItemTagSupportCapabilities source SHA-256 25687ad9fa862a9209917f7f62cd74c74f9391c844a9278f911557afc55b5bf1.
func (x *CompletionItemTagSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*CompletionItemTagSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.valueSet == nil) != (y.valueSet == nil) || len(x.valueSet) != len(y.valueSet) {
		return false
	}
	for i, value := range x.valueSet {
		if value != y.valueSet[i] {
			return false
		}
	}
	return true
}

// CompletionItemInsertTextModeSupportCapabilities source SHA-256 9a146c3c304e06da332dc750f0270045d2bacb16b20b803ba5df0d45e1115dca.
func (x *CompletionItemInsertTextModeSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*CompletionItemInsertTextModeSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.valueSet == nil) != (y.valueSet == nil) || len(x.valueSet) != len(y.valueSet) {
		return false
	}
	for i, value := range x.valueSet {
		if value != y.valueSet[i] {
			return false
		}
	}
	return true
}

// SymbolKindCapabilities source SHA-256 cd871c0297ab7f3ffd5868b035681cb3eb2e3b3ef0eeaa88c70a7b1c2ebd001a.
func (x *SymbolKindCapabilities) Equals(other any) bool {
	y, ok := other.(*SymbolKindCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.valueSet == nil) != (y.valueSet == nil) || len(x.valueSet) != len(y.valueSet) {
		return false
	}
	for i, value := range x.valueSet {
		if value != y.valueSet[i] {
			return false
		}
	}
	return true
}

// SymbolTagSupportCapabilities source SHA-256 3173caf5626bb125e579da55fab2e00b41f16888e9a8e8a5b7f5ba8f60bf3f77.
func (x *SymbolTagSupportCapabilities) Equals(other any) bool {
	y, ok := other.(*SymbolTagSupportCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.valueSet == nil) != (y.valueSet == nil) || len(x.valueSet) != len(y.valueSet) {
		return false
	}
	for i, value := range x.valueSet {
		if value != y.valueSet[i] {
			return false
		}
	}
	return true
}

// DiagnosticsTagSupport source SHA-256 9f5df596276c953e65051156a98255f2505bd9bc60a9883f8a229ee7fe6259bf.
func (x *DiagnosticsTagSupport) Equals(other any) bool {
	y, ok := other.(*DiagnosticsTagSupport)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.valueSet == nil) != (y.valueSet == nil) || len(x.valueSet) != len(y.valueSet) {
		return false
	}
	for i, value := range x.valueSet {
		if value != y.valueSet[i] {
			return false
		}
	}
	return true
}

// Local nominal equality for dormant generated client descriptor metadata.
// Original DynamicRegistrationCapabilities source SHA-256
// f44d115f64515f829f84c84b5d7bd1f04c36f406e83e8a2b5361946a548540dd.
// Enum identity equality only for the existing uniquely represented valid
// constants and the represented nullable scalar sentinel; no enum identity
// hashes, nullable list members, shared equality, actual registration or codec.
func equalSymbolKindDescriptor(left, right *SymbolKindCapabilities) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func equalSymbolTagDescriptor(left, right *SymbolTagSupportCapabilities) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}

// DocumentSymbolCapabilities source SHA-256
// 8252dd60c5aa1a40a64eb99708350fdda3493dffaeeaaad6ad35edf68e31e7a9.
func (x *DocumentSymbolCapabilities) Equals(other any) bool {
	y, ok := other.(*DocumentSymbolCapabilities)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
			equalSymbolKindDescriptor(x.symbolKind, y.symbolKind) &&
			equalProtocolOptionalBoolean(x.hierarchicalDocumentSymbolSupport, y.hierarchicalDocumentSymbolSupport) &&
			equalSymbolTagDescriptor(x.tagSupport, y.tagSupport) &&
			equalProtocolOptionalBoolean(x.labelSupport, y.labelSupport)))
}

// SymbolCapabilities source SHA-256
// e7b73b9f3f5352a49baa6de433cb4e68522fb388f65d3f8891342e4c99cc605d.
func (x *SymbolCapabilities) Equals(other any) bool {
	y, ok := other.(*SymbolCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) ||
		!equalSymbolKindDescriptor(x.symbolKind, y.symbolKind) ||
		!equalSymbolTagDescriptor(x.tagSupport, y.tagSupport) {
		return false
	}
	if x.resolveSupport == nil || y.resolveSupport == nil {
		return x.resolveSupport == nil && y.resolveSupport == nil
	}
	return x.resolveSupport.Equals(y.resolveSupport)
}

// RenameCapabilities source SHA-256
// 14b6e82c823952407d40178b4faaadc1693289c057ef9d7d75b7f75f637e33bf.
func (x *RenameCapabilities) Equals(other any) bool {
	y, ok := other.(*RenameCapabilities)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) &&
			equalProtocolOptionalBoolean(x.prepareSupport, y.prepareSupport) &&
			x.prepareSupportDefaultBehavior == y.prepareSupportDefaultBehavior &&
			equalProtocolOptionalBoolean(x.honorsChangeAnnotations, y.honorsChangeAnnotations)))
}

// Local nominal equality for dormant generated completion descriptors.
// CompletionItemCapabilities SHA-256
// 4cf4fc7b947e6bd37336f7670b0435dd8238a78294cafb7897053512f2e86e22.
// Only represented valid enum constants and string list entries, nullable
// metadata flags and prior qualified child equality. No identity hashes,
// shared equality or actual completion, editing, registration or codec.
func (x *CompletionItemCapabilities) Equals(other any) bool {
	y, ok := other.(*CompletionItemCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.snippetSupport, y.snippetSupport) ||
		!equalProtocolOptionalBoolean(x.commitCharactersSupport, y.commitCharactersSupport) ||
		!equalProtocolStringList(x.documentationFormat, y.documentationFormat) ||
		!equalProtocolOptionalBoolean(x.deprecatedSupport, y.deprecatedSupport) ||
		!equalProtocolOptionalBoolean(x.preselectSupport, y.preselectSupport) {
		return false
	}
	if x.tagSupport == nil || y.tagSupport == nil {
		if x.tagSupport != nil || y.tagSupport != nil {
			return false
		}
	} else if !x.tagSupport.Equals(y.tagSupport) {
		return false
	}
	if !equalProtocolOptionalBoolean(x.insertReplaceSupport, y.insertReplaceSupport) {
		return false
	}
	if x.resolveSupport == nil || y.resolveSupport == nil {
		if x.resolveSupport != nil || y.resolveSupport != nil {
			return false
		}
	} else if !x.resolveSupport.Equals(y.resolveSupport) {
		return false
	}
	if x.insertTextModeSupport == nil || y.insertTextModeSupport == nil {
		if x.insertTextModeSupport != nil || y.insertTextModeSupport != nil {
			return false
		}
	} else if !x.insertTextModeSupport.Equals(y.insertTextModeSupport) {
		return false
	}
	return equalProtocolOptionalBoolean(x.labelDetailsSupport, y.labelDetailsSupport)
}

// CompletionCapabilities SHA-256
// 31267bb99e849cfc0a50a4fe000816929dde6ffb10e9b95b50e417be8d23dcb3.
// Original parent dynamicRegistration first, then child order. Nullable
// insertTextMode zero sentinel or valid uniquely represented constant only.
func (x *CompletionCapabilities) Equals(other any) bool {
	y, ok := other.(*CompletionCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) {
		return false
	}
	if x.completionItem == nil || y.completionItem == nil {
		if x.completionItem != nil || y.completionItem != nil {
			return false
		}
	} else if !x.completionItem.Equals(y.completionItem) {
		return false
	}
	if x.completionItemKind == nil || y.completionItemKind == nil {
		if x.completionItemKind != nil || y.completionItemKind != nil {
			return false
		}
	} else if !x.completionItemKind.Equals(y.completionItemKind) {
		return false
	}
	if !equalProtocolOptionalBoolean(x.contextSupport, y.contextSupport) ||
		x.insertTextMode != y.insertTextMode {
		return false
	}
	if x.completionList == nil || y.completionList == nil {
		return x.completionList == nil && y.completionList == nil
	}
	return x.completionList.Equals(y.completionList)
}

// Local nominal equality for dormant PublishDiagnosticsCapabilities metadata.
// Source SHA-256 b534a70182b7539d8ad7be1b73825bd596b371acc33ac66215be987b91ea521d.
// Only legal represented selected nonnull tag union alternatives and prior
// qualified enum-list equality. No enum identity hash or shared union/codec.
func equalDiagnosticTagDescriptor(left, right *Either[bool, *DiagnosticsTagSupport]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if !left.isRight {
		return left.left == right.left
	}
	if left.right == nil || right.right == nil {
		return left.right == nil && right.right == nil
	}
	return left.right.Equals(right.right)
}
func (x *PublishDiagnosticsCapabilities) Equals(other any) bool {
	y, ok := other.(*PublishDiagnosticsCapabilities)
	return ok && y != nil && (x == y ||
		(equalProtocolOptionalBoolean(x.relatedInformation, y.relatedInformation) &&
			equalDiagnosticTagDescriptor(x.tagSupport, y.tagSupport) &&
			equalProtocolOptionalBoolean(x.versionSupport, y.versionSupport) &&
			equalProtocolOptionalBoolean(x.codeDescriptionSupport, y.codeDescriptionSupport) &&
			equalProtocolOptionalBoolean(x.dataSupport, y.dataSupport)))
}

// MessageParams source SHA-256
// 14bec6d0543b9309f11ea489a219fb552cb0f989867a3de0f641c9e1307613fc.
// Dormant nominal metadata equality for valid unique MessageType constants
// or represented null zero and valid strings only; no actual communication.
func (x *MessageParams) Equals(other any) bool {
	y, ok := other.(*MessageParams)
	return ok && y != nil && (x == y ||
		(x.type_ == y.type_ && equalProtocolOptionalString(x.message, y.message)))
}

// ShowMessageRequestParams source SHA-256
// b3eb73ee0f52d1c1b2c0e830ccf1ed2fe5a80a97760155f148daec599c1175a9.
// Original parent type→message then ordered actions metadata list.
// No actual request, notification, action or communication.
func (x *ShowMessageRequestParams) Equals(other any) bool {
	y, ok := other.(*ShowMessageRequestParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.type_ != y.type_ || !equalProtocolOptionalString(x.message, y.message) ||
		(x.actions == nil) != (y.actions == nil) || len(x.actions) != len(y.actions) {
		return false
	}
	for i, action := range x.actions {
		otherAction := y.actions[i]
		if action == nil || otherAction == nil {
			if action != otherAction {
				return false
			}
		} else if !action.Equals(otherAction) {
			return false
		}
	}
	return true
}

// Local nominal equality for dormant generated document descriptors.
// TextDocumentChangeRegistrationOptions SHA-256
// 73856b338b8a6a2fc36f88453adc9624246287900be256cc262086671fbba7d0.
// Original base selector first, then required enum metadata; pointer
// distinguishes original null state from legal None ordinal zero.
// Valid uniquely represented enum constants only. No identity hash,
// actual sync, registration, access or codec.
func (x *TextDocumentChangeRegistrationOptions) Equals(other any) bool {
	y, ok := other.(*TextDocumentChangeRegistrationOptions)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolDocumentSelector(x.documentSelector, y.documentSelector) {
		return false
	}
	if x.syncKind == nil || y.syncKind == nil {
		return x.syncKind == nil && y.syncKind == nil
	}
	return *x.syncKind == *y.syncKind
}

// WillSaveTextDocumentParams SHA-256
// 0e618e526e3c078bca29a9466dc2f9a80b37f95b626c9922bb459e2af2e17921.
// Original document then required reason metadata, valid uniquely
// represented reason constants only. No identity hash, actual saving,
// notification, request, access or codec.
func (x *WillSaveTextDocumentParams) Equals(other any) bool {
	y, ok := other.(*WillSaveTextDocumentParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalHierarchyColorDocument(x.textDocument, y.textDocument) {
		return false
	}
	if x.reason == nil || y.reason == nil {
		return x.reason == nil && y.reason == nil
	}
	return *x.reason == *y.reason
}

// Dormant local nominal semantic-token metadata values only.
// SemanticTokensClientCapabilitiesRequests SHA-256
// ab7b052fb60074b91e64b28eceb22ac2d57eb912bdb1593fd3d246d0552f2ff8.
// Qualified range selection is null or Boolean only; opaque right Object
// values remain unqualified native fallback. Full selection is legal
// Boolean or nonnull typed Full descriptor only. No shared union, codec,
// actual token generation, request, cancel, registration or access.
func semanticClientRequestsQualified(value *SemanticTokensClientCapabilitiesRequests) bool {
	return value == nil || ((value.range_ == nil || !value.range_.isRight) &&
		(value.full == nil || !value.full.isRight || value.full.right != nil))
}
func (x *SemanticTokensClientCapabilitiesRequests) Equals(other any) bool {
	y, ok := other.(*SemanticTokensClientCapabilitiesRequests)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !semanticClientRequestsQualified(x) || !semanticClientRequestsQualified(y) {
		return dataEquals(x, y)
	}
	if x.range_ == nil || y.range_ == nil {
		if x.range_ != nil || y.range_ != nil {
			return false
		}
	} else if x.range_.left != y.range_.left {
		return false
	}
	if x.full == nil || y.full == nil {
		return x.full == nil && y.full == nil
	}
	if x.full.isRight != y.full.isRight {
		return false
	}
	if x.full.isRight {
		return x.full.right.Equals(y.full.right)
	}
	return x.full.left == y.full.left
}
func semanticClientRequestsValueHash(value *SemanticTokensClientCapabilitiesRequests) (int32, bool) {
	if value == nil {
		return 0, true
	}
	if !semanticClientRequestsQualified(value) {
		return 0, false
	}
	var rangeHash, fullHash int32
	if value.range_ != nil {
		rangeHash = nullableProtocolBooleanValueHash(&value.range_.left)
	}
	if value.full != nil {
		if value.full.isRight {
			fullHash = value.full.right.HashCode()
		} else {
			fullHash = nullableProtocolBooleanValueHash(&value.full.left)
		}
	}
	return 31*(31+rangeHash) + fullHash, true
}
func (x *SemanticTokensClientCapabilitiesRequests) HashCode() int32 {
	h, ok := semanticClientRequestsValueHash(x)
	if !ok {
		return dataHash(x)
	}
	return h
}

// SemanticTokensCapabilities SHA-256
// 5343f5c1e87920ceab4c9fbd139fc47d725ee4e8a1ed094a3d2620980ed072c7.
// Original parent dynamicRegistration then child field order; only
// represented valid nonnull String list entries and qualified request
// variants above. Opaque range Object remains unqualified fallback.
func (x *SemanticTokensCapabilities) Equals(other any) bool {
	y, ok := other.(*SemanticTokensCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !semanticClientRequestsQualified(x.requests) || !semanticClientRequestsQualified(y.requests) {
		return dataEquals(x, y)
	}
	if !equalProtocolOptionalBoolean(x.dynamicRegistration, y.dynamicRegistration) {
		return false
	}
	if x.requests == nil || y.requests == nil {
		if x.requests != nil || y.requests != nil {
			return false
		}
	} else if !x.requests.Equals(y.requests) {
		return false
	}
	return equalProtocolStringList(x.tokenTypes, y.tokenTypes) &&
		equalProtocolStringList(x.tokenModifiers, y.tokenModifiers) &&
		equalProtocolStringList(x.formats, y.formats) &&
		equalProtocolOptionalBoolean(x.overlappingTokenSupport, y.overlappingTokenSupport) &&
		equalProtocolOptionalBoolean(x.multilineTokenSupport, y.multilineTokenSupport) &&
		equalProtocolOptionalBoolean(x.serverCancelSupport, y.serverCancelSupport) &&
		equalProtocolOptionalBoolean(x.augmentsSyntaxTokens, y.augmentsSyntaxTokens)
}
func (x *SemanticTokensCapabilities) HashCode() int32 {
	requests, rOK := semanticClientRequestsValueHash(x.requests)
	types, tOK := protocolStringListValueHash(x.tokenTypes)
	modifiers, mOK := protocolStringListValueHash(x.tokenModifiers)
	formats, fOK := protocolStringListValueHash(x.formats)
	if !rOK || !tOK || !mOK || !fOK {
		return dataHash(x)
	}
	result := 31 + nullableProtocolBooleanValueHash(x.dynamicRegistration)
	result = 31*result + requests
	result = 31*result + types
	result = 31*result + modifiers
	result = 31*result + formats
	result = 31*result + nullableProtocolBooleanValueHash(x.overlappingTokenSupport)
	result = 31*result + nullableProtocolBooleanValueHash(x.multilineTokenSupport)
	result = 31*result + nullableProtocolBooleanValueHash(x.serverCancelSupport)
	return 31*result + nullableProtocolBooleanValueHash(x.augmentsSyntaxTokens)
}

// Local nominal equality for dormant hierarchy item metadata.
// Only canonical represented strings/ranges, valid unique SymbolKind and
// SymbolTag constants (nullable kind zero), nonnull list elements and nil
// data are qualified. Opaque data remains unqualified native equality.
// No enum identity hash, shared equality, lookup, navigation or codec.
func equalHierarchyItemTags(left, right []SymbolTag) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, tag := range left {
		if tag != right[i] {
			return false
		}
	}
	return true
}

// TypeHierarchyItem source SHA-256 abafbc6db6b2c8fd58b072fd260157cf4ee80b2c8b4a6bc7ea753bf64f78fe47.
func (x *TypeHierarchyItem) Equals(other any) bool {
	y, ok := other.(*TypeHierarchyItem)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.data != nil || y.data != nil {
		return dataEquals(x, y)
	}
	return equalProtocolOptionalString(x.name, y.name) &&
		equalProtocolOptionalString(x.detail, y.detail) &&
		x.kind == y.kind &&
		equalHierarchyItemTags(x.tags, y.tags) &&
		equalProtocolOptionalString(x.uri, y.uri) &&
		equalProtocolOptionalRange(x.range_, y.range_) &&
		equalProtocolOptionalRange(x.selectionRange, y.selectionRange)
}

// CallHierarchyItem source SHA-256 78e2ed7f408a3f7925e3b512279363281689e103d28894113efd9610a9eb7fc9.
func (x *CallHierarchyItem) Equals(other any) bool {
	y, ok := other.(*CallHierarchyItem)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.data != nil || y.data != nil {
		return dataEquals(x, y)
	}
	return equalProtocolOptionalString(x.name, y.name) &&
		equalProtocolOptionalString(x.detail, y.detail) &&
		x.kind == y.kind &&
		equalHierarchyItemTags(x.tags, y.tags) &&
		equalProtocolOptionalString(x.uri, y.uri) &&
		equalProtocolOptionalRange(x.range_, y.range_) &&
		equalProtocolOptionalRange(x.selectionRange, y.selectionRange)
}

// Local nominal equality for dormant hierarchy item parameter descriptors.
// Original WorkDoneProgressAndPartialResultParams source SHA-256
// 1124c60ecb3d94c0f960c70b4b11415baaff3bfcfbf33bdee8e8dc272de80852.
// Only the prior qualified legal selected token values and hierarchy item
// values with nil opaque data; opaque child fallback remains unqualified.
// No identity hash, shared union, actual hierarchy lookup or request.

// TypeHierarchySupertypesParams source SHA-256 c97af087064ffa427d8e4937f97dd8dc373032d2ad73456fe872f5abeb55c06d.
func (x *TypeHierarchySupertypesParams) Equals(other any) bool {
	y, ok := other.(*TypeHierarchySupertypesParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalColorSymbolToken(x.workDoneToken, y.workDoneToken) ||
		!equalColorSymbolToken(x.partialResultToken, y.partialResultToken) {
		return false
	}
	if x.item == nil || y.item == nil {
		return x.item == nil && y.item == nil
	}
	return x.item.Equals(y.item)
}

// TypeHierarchySubtypesParams source SHA-256 525880a838bd66db649e7a8d9ba1dd6c87d9ce214aa1218bf64bc79566a2767b.
func (x *TypeHierarchySubtypesParams) Equals(other any) bool {
	y, ok := other.(*TypeHierarchySubtypesParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalColorSymbolToken(x.workDoneToken, y.workDoneToken) ||
		!equalColorSymbolToken(x.partialResultToken, y.partialResultToken) {
		return false
	}
	if x.item == nil || y.item == nil {
		return x.item == nil && y.item == nil
	}
	return x.item.Equals(y.item)
}

// CallHierarchyIncomingCallsParams source SHA-256 c88eea2c1150e1ff32eb9f0c8dc3f9cd372bd84c3c45dd1fe9b27350a09639c9.
func (x *CallHierarchyIncomingCallsParams) Equals(other any) bool {
	y, ok := other.(*CallHierarchyIncomingCallsParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalColorSymbolToken(x.workDoneToken, y.workDoneToken) ||
		!equalColorSymbolToken(x.partialResultToken, y.partialResultToken) {
		return false
	}
	if x.item == nil || y.item == nil {
		return x.item == nil && y.item == nil
	}
	return x.item.Equals(y.item)
}

// CallHierarchyOutgoingCallsParams source SHA-256 e5520f2034a9fa29bb5d3b842e96c5fb79f57b8b572c84a84b48695214c4d458.
func (x *CallHierarchyOutgoingCallsParams) Equals(other any) bool {
	y, ok := other.(*CallHierarchyOutgoingCallsParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalColorSymbolToken(x.workDoneToken, y.workDoneToken) ||
		!equalColorSymbolToken(x.partialResultToken, y.partialResultToken) {
		return false
	}
	if x.item == nil || y.item == nil {
		return x.item == nil && y.item == nil
	}
	return x.item.Equals(y.item)
}

// Local nominal equality for dormant generated hierarchy result metadata.
// CallHierarchyIncomingCall SHA-256
// ad03f2c4fd94358478487dcf3515ab6ddbd7752bdbd75878968477c00010180f.
// CallHierarchyOutgoingCall SHA-256
// 5781ec608430588d35ab5e40f6f55055260c72ae2aba3450c077ee680ed9c7a7.
// Prior qualified child equality (nil opaque data) and canonical represented
// Range list values only; opaque child fallback remains unqualified.
// No identity hash, actual calls, lookup, navigation, access or codec.
func equalHierarchyResultRanges(left, right []*Range) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, item := range left {
		if !equalProtocolOptionalRange(item, right[i]) {
			return false
		}
	}
	return true
}
func equalHierarchyResultItem(left, right *CallHierarchyItem) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equals(right)
}
func (x *CallHierarchyIncomingCall) Equals(other any) bool {
	y, ok := other.(*CallHierarchyIncomingCall)
	return ok && y != nil && (x == y ||
		(equalHierarchyResultItem(x.from, y.from) && equalHierarchyResultRanges(x.fromRanges, y.fromRanges)))
}
func (x *CallHierarchyOutgoingCall) Equals(other any) bool {
	y, ok := other.(*CallHierarchyOutgoingCall)
	return ok && y != nil && (x == y ||
		(equalHierarchyResultItem(x.to, y.to) && equalHierarchyResultRanges(x.fromRanges, y.fromRanges)))
}

// WorkspaceSymbol is dormant generated descriptor metadata.
// Source SHA-256 dc6462815e2e74cf29ce435da5c4a8a522641782047dabedfbdc22f2f3195e5a.
// Only represented valid enum values, legal selected nonnull locations,
// canonical strings/ranges and nil data qualify. Opaque data stays
// unqualified native fallback. No lookup, navigation, URI access or hash.
func equalWorkspaceSymbolDescriptorLocation(left, right *Either[*Location, *WorkspaceSymbolLocation]) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if left == right {
		return true
	}
	if left.isRight != right.isRight {
		return false
	}
	if left.isRight {
		if left.right == nil || right.right == nil {
			return left.right == nil && right.right == nil
		}
		return left.right.Equals(right.right)
	}
	if left.left == nil || right.left == nil {
		return left.left == nil && right.left == nil
	}
	return left.left.Equals(right.left)
}
func (x *WorkspaceSymbol) Equals(other any) bool {
	y, ok := other.(*WorkspaceSymbol)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.data != nil || y.data != nil {
		return dataEquals(x, y)
	}
	return equalProtocolOptionalString(x.name, y.name) &&
		x.kind == y.kind &&
		equalHierarchyItemTags(x.tags, y.tags) &&
		equalWorkspaceSymbolDescriptorLocation(x.location, y.location) &&
		equalProtocolOptionalString(x.containerName, y.containerName)
}

// Local nominal equality for dormant generated notebook descriptors.
// NotebookCell source SHA-256
// e2225ff768f9a8979da42bd9ff57ca374476e760a5fc7415c59af05369fcfb9f.
// Only valid unique represented kind constants/null zero, valid strings,
// canonical execution summary values and nil opaque metadata qualify.
// Nonnull opaque metadata remains unqualified native fallback.
// No enum identity hash, actual notebook/URI access, execution or codec.
func (x *NotebookCell) Equals(other any) bool {
	y, ok := other.(*NotebookCell)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.metadata != nil || y.metadata != nil {
		return dataEquals(x, y)
	}
	if x.kind != y.kind || !equalProtocolOptionalString(x.document, y.document) {
		return false
	}
	if x.executionSummary == nil || y.executionSummary == nil {
		return x.executionSummary == nil && y.executionSummary == nil
	}
	return x.executionSummary.Equals(y.executionSummary)
}

// NotebookDocument source SHA-256
// 663783a7e6c8089970ad7ecc5037109f387c5559f69e5b7681596026da34b9ca.
// Qualified represented canonical URI/type/version and ordered cell metadata
// list with nil opaque metadata, including child qualification above.
// No actual notebook access, sync, creation, execution or codec.
func (x *NotebookDocument) Equals(other any) bool {
	y, ok := other.(*NotebookDocument)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.metadata != nil || y.metadata != nil {
		return dataEquals(x, y)
	}
	if !equalProtocolOptionalString(x.uri, y.uri) ||
		!equalProtocolOptionalString(x.notebookType, y.notebookType) ||
		x.version != y.version ||
		(x.cells == nil) != (y.cells == nil) || len(x.cells) != len(y.cells) {
		return false
	}
	for i, cell := range x.cells {
		otherCell := y.cells[i]
		if cell == nil || otherCell == nil {
			if cell != otherCell {
				return false
			}
		} else if !cell.Equals(otherCell) {
			return false
		}
	}
	return true
}

// Local nominal equality for dormant generated notebook event descriptors.
// Only the prior qualified notebook/cell values (nil opaque metadata),
// represented canonical Java Int/string document values, ordered nullable
// lists, and nullable member references. No identity hash, actual opening,
// mutation, access, notification, sync, or codec.
func equalNotebookEventItems(left, right []*TextDocumentItem) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, value := range left {
		other := right[i]
		if value == nil || other == nil {
			if value != other {
				return false
			}
		} else if !value.Equals(other) {
			return false
		}
	}
	return true
}
func equalNotebookEventIdentifiers(left, right []*TextDocumentIdentifier) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, value := range left {
		if !equalHierarchyColorDocument(value, right[i]) {
			return false
		}
	}
	return true
}
func equalNotebookEventCells(left, right []*NotebookCell) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, value := range left {
		other := right[i]
		if value == nil || other == nil {
			if value != other {
				return false
			}
		} else if !value.Equals(other) {
			return false
		}
	}
	return true
}
// DidOpenNotebookDocumentParams SHA-256
// 2237d2748837e74ea72f0afb5d4885a261e84e195b56c4acc6175df64c946834.
func (x *DidOpenNotebookDocumentParams) Equals(other any) bool {
	y, ok := other.(*DidOpenNotebookDocumentParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.notebookDocument == nil || y.notebookDocument == nil {
		if x.notebookDocument != nil || y.notebookDocument != nil {
			return false
		}
	} else if !x.notebookDocument.Equals(y.notebookDocument) {
		return false
	}
	return equalNotebookEventItems(x.cellTextDocuments, y.cellTextDocuments)
}
// NotebookCellArrayChange SHA-256
// 1fca7434153f980ab58953205733180089d294037e7a2071a7d1d1b223f7befb.
func (x *NotebookCellArrayChange) Equals(other any) bool {
	y, ok := other.(*NotebookCellArrayChange)
	return ok && y != nil && (x == y ||
		(x.start == y.start && x.deleteCount == y.deleteCount &&
			equalNotebookEventCells(x.cells, y.cells)))
}
// NotebookDocumentChangeEventCellStructure SHA-256
// 35fd05028b1ff7dbed48db87c940a148cdc6419150ba5ebc1df10f78714a974f.
func (x *NotebookDocumentChangeEventCellStructure) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentChangeEventCellStructure)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.array == nil || y.array == nil {
		if x.array != nil || y.array != nil {
			return false
		}
	} else if !x.array.Equals(y.array) {
		return false
	}
	return equalNotebookEventItems(x.didOpen, y.didOpen) &&
		equalNotebookEventIdentifiers(x.didClose, y.didClose)
}

// Local nominal equality for dormant NotebookDocumentChangeEventCells.
// Source SHA-256 9a5ffc375106c7b9070688dc4c9da62a2b1d5c0678c27aaf58b9cd966f372605.
// Prior qualified child structure/cell/text descriptors only, nil opaque
// metadata and canonical represented values; unqualified child fallback
// remains unqualified. No identity hash or actual mutation, notification,
// access, sync, transport or codec.
func (x *NotebookDocumentChangeEventCells) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentChangeEventCells)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.structure == nil || y.structure == nil {
		if x.structure != nil || y.structure != nil {
			return false
		}
	} else if !x.structure.Equals(y.structure) {
		return false
	}
	if !equalNotebookEventCells(x.data, y.data) ||
		(x.textContent == nil) != (y.textContent == nil) ||
		len(x.textContent) != len(y.textContent) {
		return false
	}
	for i, item := range x.textContent {
		otherItem := y.textContent[i]
		if item == nil || otherItem == nil {
			if item != otherItem {
				return false
			}
		} else if !item.Equals(otherItem) {
			return false
		}
	}
	return true
}

// NotebookDocumentChangeEvent SHA-256
// a147e134b1b408e26c6280512719e92862b967e84e0b8c9936a8d075edf7bc02.
// Nil opaque metadata only; nonnil native fallback remains unqualified.
func (x *NotebookDocumentChangeEvent) Equals(other any) bool {
	y, ok := other.(*NotebookDocumentChangeEvent)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.metadata != nil || y.metadata != nil {
		return dataEquals(x, y)
	}
	if x.cells == nil || y.cells == nil {
		return x.cells == nil && y.cells == nil
	}
	return x.cells.Equals(y.cells)
}

// DidChangeNotebookDocumentParams SHA-256
// 91a995c63da2ecd6a4995ce60a607bc5359493cfcef1993b2f5ad9c705b1d689.
func (x *DidChangeNotebookDocumentParams) Equals(other any) bool {
	y, ok := other.(*DidChangeNotebookDocumentParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.notebookDocument == nil || y.notebookDocument == nil {
		if x.notebookDocument != nil || y.notebookDocument != nil {
			return false
		}
	} else if !x.notebookDocument.Equals(y.notebookDocument) {
		return false
	}
	if x.change == nil || y.change == nil {
		return x.change == nil && y.change == nil
	}
	return x.change.Equals(y.change)
}

// Local nominal equality for dormant WorkspaceClientCapabilities metadata.
// Source SHA-256 c4888742c942e6f9c01ec7d25f64c1dace30757d5285f40c93cf4d2cda4d1f62.
// Prior qualified child equality only (including represented valid enum
// constants and lists, nullable Boolean metadata); no identity hash or
// generalized child/opaque values, capability negotiation, shared ABI or codec.
func (x *WorkspaceClientCapabilities) Equals(other any) bool {
	y, ok := other.(*WorkspaceClientCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalBoolean(x.applyEdit, y.applyEdit) {
		return false
	}
	if x.workspaceEdit == nil || y.workspaceEdit == nil {
		if x.workspaceEdit != nil || y.workspaceEdit != nil {
			return false
		}
	} else if !x.workspaceEdit.Equals(y.workspaceEdit) {
		return false
	}
	if x.didChangeConfiguration == nil || y.didChangeConfiguration == nil {
		if x.didChangeConfiguration != nil || y.didChangeConfiguration != nil {
			return false
		}
	} else if !x.didChangeConfiguration.Equals(y.didChangeConfiguration) {
		return false
	}
	if x.didChangeWatchedFiles == nil || y.didChangeWatchedFiles == nil {
		if x.didChangeWatchedFiles != nil || y.didChangeWatchedFiles != nil {
			return false
		}
	} else if !x.didChangeWatchedFiles.Equals(y.didChangeWatchedFiles) {
		return false
	}
	if x.symbol == nil || y.symbol == nil {
		if x.symbol != nil || y.symbol != nil {
			return false
		}
	} else if !x.symbol.Equals(y.symbol) {
		return false
	}
	if x.executeCommand == nil || y.executeCommand == nil {
		if x.executeCommand != nil || y.executeCommand != nil {
			return false
		}
	} else if !x.executeCommand.Equals(y.executeCommand) {
		return false
	}
	if !equalProtocolOptionalBoolean(x.workspaceFolders, y.workspaceFolders) {
		return false
	}
	if !equalProtocolOptionalBoolean(x.configuration, y.configuration) {
		return false
	}
	if x.semanticTokens == nil || y.semanticTokens == nil {
		if x.semanticTokens != nil || y.semanticTokens != nil {
			return false
		}
	} else if !x.semanticTokens.Equals(y.semanticTokens) {
		return false
	}
	if x.codeLens == nil || y.codeLens == nil {
		if x.codeLens != nil || y.codeLens != nil {
			return false
		}
	} else if !x.codeLens.Equals(y.codeLens) {
		return false
	}
	if x.fileOperations == nil || y.fileOperations == nil {
		if x.fileOperations != nil || y.fileOperations != nil {
			return false
		}
	} else if !x.fileOperations.Equals(y.fileOperations) {
		return false
	}
	if x.inlayHint == nil || y.inlayHint == nil {
		if x.inlayHint != nil || y.inlayHint != nil {
			return false
		}
	} else if !x.inlayHint.Equals(y.inlayHint) {
		return false
	}
	if x.inlineValue == nil || y.inlineValue == nil {
		if x.inlineValue != nil || y.inlineValue != nil {
			return false
		}
	} else if !x.inlineValue.Equals(y.inlineValue) {
		return false
	}
	if x.diagnostics == nil || y.diagnostics == nil {
		if x.diagnostics != nil || y.diagnostics != nil {
			return false
		}
	} else if !x.diagnostics.Equals(y.diagnostics) {
		return false
	}
	return true
}

// Local nominal equality for dormant TextDocumentClientCapabilities metadata.
// Source SHA-256 d9e50ab502e444c47d59e855585515bff9e70a8079e286993a8b65eccc4c20e3.
// All thirty nullable child descriptors retain original source order and
// prior qualified equality only. Opaque semantic-token child fallback
// remains unqualified; no identity hash, shared ABI, negotiated capability,
// actual operations, access or codec.
func (x *TextDocumentClientCapabilities) Equals(other any) bool {
	y, ok := other.(*TextDocumentClientCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.synchronization == nil || y.synchronization == nil {
		if x.synchronization != nil || y.synchronization != nil {
			return false
		}
	} else if !x.synchronization.Equals(y.synchronization) {
		return false
	}
	if x.completion == nil || y.completion == nil {
		if x.completion != nil || y.completion != nil {
			return false
		}
	} else if !x.completion.Equals(y.completion) {
		return false
	}
	if x.hover == nil || y.hover == nil {
		if x.hover != nil || y.hover != nil {
			return false
		}
	} else if !x.hover.Equals(y.hover) {
		return false
	}
	if x.signatureHelp == nil || y.signatureHelp == nil {
		if x.signatureHelp != nil || y.signatureHelp != nil {
			return false
		}
	} else if !x.signatureHelp.Equals(y.signatureHelp) {
		return false
	}
	if x.references == nil || y.references == nil {
		if x.references != nil || y.references != nil {
			return false
		}
	} else if !x.references.Equals(y.references) {
		return false
	}
	if x.documentHighlight == nil || y.documentHighlight == nil {
		if x.documentHighlight != nil || y.documentHighlight != nil {
			return false
		}
	} else if !x.documentHighlight.Equals(y.documentHighlight) {
		return false
	}
	if x.documentSymbol == nil || y.documentSymbol == nil {
		if x.documentSymbol != nil || y.documentSymbol != nil {
			return false
		}
	} else if !x.documentSymbol.Equals(y.documentSymbol) {
		return false
	}
	if x.formatting == nil || y.formatting == nil {
		if x.formatting != nil || y.formatting != nil {
			return false
		}
	} else if !x.formatting.Equals(y.formatting) {
		return false
	}
	if x.rangeFormatting == nil || y.rangeFormatting == nil {
		if x.rangeFormatting != nil || y.rangeFormatting != nil {
			return false
		}
	} else if !x.rangeFormatting.Equals(y.rangeFormatting) {
		return false
	}
	if x.onTypeFormatting == nil || y.onTypeFormatting == nil {
		if x.onTypeFormatting != nil || y.onTypeFormatting != nil {
			return false
		}
	} else if !x.onTypeFormatting.Equals(y.onTypeFormatting) {
		return false
	}
	if x.declaration == nil || y.declaration == nil {
		if x.declaration != nil || y.declaration != nil {
			return false
		}
	} else if !x.declaration.Equals(y.declaration) {
		return false
	}
	if x.definition == nil || y.definition == nil {
		if x.definition != nil || y.definition != nil {
			return false
		}
	} else if !x.definition.Equals(y.definition) {
		return false
	}
	if x.typeDefinition == nil || y.typeDefinition == nil {
		if x.typeDefinition != nil || y.typeDefinition != nil {
			return false
		}
	} else if !x.typeDefinition.Equals(y.typeDefinition) {
		return false
	}
	if x.implementation == nil || y.implementation == nil {
		if x.implementation != nil || y.implementation != nil {
			return false
		}
	} else if !x.implementation.Equals(y.implementation) {
		return false
	}
	if x.codeAction == nil || y.codeAction == nil {
		if x.codeAction != nil || y.codeAction != nil {
			return false
		}
	} else if !x.codeAction.Equals(y.codeAction) {
		return false
	}
	if x.codeLens == nil || y.codeLens == nil {
		if x.codeLens != nil || y.codeLens != nil {
			return false
		}
	} else if !x.codeLens.Equals(y.codeLens) {
		return false
	}
	if x.documentLink == nil || y.documentLink == nil {
		if x.documentLink != nil || y.documentLink != nil {
			return false
		}
	} else if !x.documentLink.Equals(y.documentLink) {
		return false
	}
	if x.colorProvider == nil || y.colorProvider == nil {
		if x.colorProvider != nil || y.colorProvider != nil {
			return false
		}
	} else if !x.colorProvider.Equals(y.colorProvider) {
		return false
	}
	if x.rename == nil || y.rename == nil {
		if x.rename != nil || y.rename != nil {
			return false
		}
	} else if !x.rename.Equals(y.rename) {
		return false
	}
	if x.publishDiagnostics == nil || y.publishDiagnostics == nil {
		if x.publishDiagnostics != nil || y.publishDiagnostics != nil {
			return false
		}
	} else if !x.publishDiagnostics.Equals(y.publishDiagnostics) {
		return false
	}
	if x.foldingRange == nil || y.foldingRange == nil {
		if x.foldingRange != nil || y.foldingRange != nil {
			return false
		}
	} else if !x.foldingRange.Equals(y.foldingRange) {
		return false
	}
	if x.typeHierarchy == nil || y.typeHierarchy == nil {
		if x.typeHierarchy != nil || y.typeHierarchy != nil {
			return false
		}
	} else if !x.typeHierarchy.Equals(y.typeHierarchy) {
		return false
	}
	if x.callHierarchy == nil || y.callHierarchy == nil {
		if x.callHierarchy != nil || y.callHierarchy != nil {
			return false
		}
	} else if !x.callHierarchy.Equals(y.callHierarchy) {
		return false
	}
	if x.selectionRange == nil || y.selectionRange == nil {
		if x.selectionRange != nil || y.selectionRange != nil {
			return false
		}
	} else if !x.selectionRange.Equals(y.selectionRange) {
		return false
	}
	if x.semanticTokens == nil || y.semanticTokens == nil {
		if x.semanticTokens != nil || y.semanticTokens != nil {
			return false
		}
	} else if !x.semanticTokens.Equals(y.semanticTokens) {
		return false
	}
	if x.moniker == nil || y.moniker == nil {
		if x.moniker != nil || y.moniker != nil {
			return false
		}
	} else if !x.moniker.Equals(y.moniker) {
		return false
	}
	if x.linkedEditingRange == nil || y.linkedEditingRange == nil {
		if x.linkedEditingRange != nil || y.linkedEditingRange != nil {
			return false
		}
	} else if !x.linkedEditingRange.Equals(y.linkedEditingRange) {
		return false
	}
	if x.inlayHint == nil || y.inlayHint == nil {
		if x.inlayHint != nil || y.inlayHint != nil {
			return false
		}
	} else if !x.inlayHint.Equals(y.inlayHint) {
		return false
	}
	if x.inlineValue == nil || y.inlineValue == nil {
		if x.inlineValue != nil || y.inlineValue != nil {
			return false
		}
	} else if !x.inlineValue.Equals(y.inlineValue) {
		return false
	}
	if x.diagnostic == nil || y.diagnostic == nil {
		if x.diagnostic != nil || y.diagnostic != nil {
			return false
		}
	} else if !x.diagnostic.Equals(y.diagnostic) {
		return false
	}
	return true
}

// Equals follows the generated LSP4J 0.20.1 ClientCapabilities.equals for
// previously qualified concrete descriptor values and absent experimental
// metadata. Opaque experimental object equality and Java hashCode (including
// nested enum identity hashes) are not qualified. No codec or negotiation path
// uses this descriptor method.
func (x *ClientCapabilities) Equals(other any) bool {
	y, ok := other.(*ClientCapabilities)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.workspace == nil || y.workspace == nil {
		if x.workspace != nil || y.workspace != nil {
			return false
		}
	} else if !x.workspace.Equals(y.workspace) {
		return false
	}
	if x.textDocument == nil || y.textDocument == nil {
		if x.textDocument != nil || y.textDocument != nil {
			return false
		}
	} else if !x.textDocument.Equals(y.textDocument) {
		return false
	}
	if x.notebookDocument == nil || y.notebookDocument == nil {
		if x.notebookDocument != nil || y.notebookDocument != nil {
			return false
		}
	} else if !x.notebookDocument.Equals(y.notebookDocument) {
		return false
	}
	if x.window == nil || y.window == nil {
		if x.window != nil || y.window != nil {
			return false
		}
	} else if !x.window.Equals(y.window) {
		return false
	}
	if x.general == nil || y.general == nil {
		if x.general != nil || y.general != nil {
			return false
		}
	} else if !x.general.Equals(y.general) {
		return false
	}
	if x.experimental == nil {
		return y.experimental == nil
	}
	// Existing native opaque comparison is outside the Java value scope.
	return dataEquals(x.experimental, y.experimental)
}

// CompletionItemDefaults.equals follows the generated LSP4J 0.20.1 source
// SHA-256 02166e305de4c77ea197bbdd6314f424f616c1ced99b7e0fbfc6373043a4076e.
// Qualified only for represented valid strings, legal selected non-null
// range alternatives, declared enum constants (zero for null), and absent
// opaque data. Native fallback is not Java opaque/invalid-union parity.
// The generated enum identity hash and actual completion/codec are held.
func equalCompletionDefaultEditRange(left, right *Either[*Range, *InsertReplaceRange]) bool {
	if left == nil || right == nil {
		return left == right
	}
	if left == right {
		return true
	}
	if (!left.isRight && left.left == nil) || (left.isRight && left.right == nil) ||
		(!right.isRight && right.left == nil) || (right.isRight && right.right == nil) {
		return dataEquals(left, right)
	}
	if left.isRight != right.isRight {
		return false
	}
	if left.isRight {
		return left.right.Equals(right.right)
	}
	return equalProtocolOptionalRange(left.left, right.left)
}

func (x *CompletionItemDefaults) Equals(other any) bool {
	y, ok := other.(*CompletionItemDefaults)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolStringList(x.commitCharacters, y.commitCharacters) ||
		!equalCompletionDefaultEditRange(x.editRange, y.editRange) ||
		x.insertTextFormat != y.insertTextFormat ||
		x.insertTextMode != y.insertTextMode {
		return false
	}
	if x.data == nil {
		return y.data == nil
	}
	return dataEquals(x.data, y.data)
}

// Dormant LSP4J 0.20.1 Registration and RegistrationParams nominal equality,
// for represented valid strings and absent registerOptions only. Non-null
// opaque options remain unqualified native fallback. All hashing, dispatch,
// registration, codec and shared ABI remain unchanged.
func (x *Registration) Equals(other any) bool {
	y, ok := other.(*Registration)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalProtocolOptionalString(x.id, y.id) || !equalProtocolOptionalString(x.method, y.method) {
		return false
	}
	if x.registerOptions == nil {
		return y.registerOptions == nil
	}
	return dataEquals(x.registerOptions, y.registerOptions)
}

func (x *RegistrationParams) Equals(other any) bool {
	y, ok := other.(*RegistrationParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if (x.registrations == nil) != (y.registrations == nil) || len(x.registrations) != len(y.registrations) {
		return false
	}
	for i, value := range x.registrations {
		right := y.registrations[i]
		if value == nil || right == nil {
			if value != right {
				return false
			}
		} else if !value.Equals(right) {
			return false
		}
	}
	return true
}

// ExecuteCommandParams.equals follows the generated LSP4J 0.20.1 source
// SHA-256 bd702c255107151c1ad203fb03f43befcefbbc3a9b26b6d3ae53a9f5b21d21c4
// for dormant metadata: canonical selected token, represented valid command
// string, absent or empty argument list and null list members. Non-null
// opaque argument values retain unqualified native fallback. No hashing,
// codec, dispatch or actual command/progress operations are changed.
func (x *ExecuteCommandParams) Equals(other any) bool {
	y, ok := other.(*ExecuteCommandParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if !equalColorSymbolToken(x.workDoneToken, y.workDoneToken) ||
		!equalProtocolOptionalString(x.command, y.command) {
		return false
	}
	if (x.arguments == nil) != (y.arguments == nil) || len(x.arguments) != len(y.arguments) {
		return false
	}
	for i, value := range x.arguments {
		right := y.arguments[i]
		if value == nil {
			if right != nil {
				return false
			}
		} else if !dataEquals(value, right) {
			return false
		}
	}
	return true
}

// ProgressParams.equals follows generated LSP4J 0.20.1 source SHA-256
// 96be3d47624418728fa0893bfe7d22b2ca87f721c56c0326001b8940d4ab4f99.
// Dormant local descriptor equality only: canonical selected token, absent
// value or legal non-null selected Begin/Report/End with previously qualified
// concrete values. Opaque right alternatives, other implementations and
// invalid native states retain unqualified native fallback. No hashing,
// shared Either, notification, dispatch, transport or codec is changed.
func equalConcreteProgressDescriptor(left, right *Either[WorkDoneProgressNotification, any]) bool {
	if left == nil || right == nil {
		return left == right
	}
	if left == right {
		return true
	}
	if left.isRight || right.isRight {
		return dataEquals(left, right)
	}
	switch value := left.left.(type) {
	case *WorkDoneProgressBegin:
		if value != nil {
			return value.Equals(right.left)
		}
	case *WorkDoneProgressReport:
		if value != nil {
			return value.Equals(right.left)
		}
	case *WorkDoneProgressEnd:
		if value != nil {
			return value.Equals(right.left)
		}
	}
	return dataEquals(left, right)
}

func (x *ProgressParams) Equals(other any) bool {
	y, ok := other.(*ProgressParams)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return equalColorSymbolToken(x.token, y.token) &&
		equalConcreteProgressDescriptor(x.value, y.value)
}

// WorkspaceFullDocumentDiagnosticReport.equals follows its generated LSP4J
// 0.20.1 superclass FullDocumentDiagnosticReport, then uri and version.
// Qualified dormant descriptor values only: fixed constructor kind, valid
// represented strings and signed Java Int, and ordered nullable diagnostic
// list members in the existing represented domain (declared enum constants,
// canonical positions, legal selected code, non-null represented Location
// URI, and nil opaque Diagnostic.data). The existing Diagnostic.Equals
// structural implementation is equivalent for these concrete fields; all
// opaque and other native states remain unqualified. No changes to that
// implementation, any hashing, diagnostics generation/delivery or codec.
func (x *WorkspaceFullDocumentDiagnosticReport) Equals(other any) bool {
	y, ok := other.(*WorkspaceFullDocumentDiagnosticReport)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.kind != y.kind || !equalProtocolOptionalString(x.resultId, y.resultId) {
		return false
	}
	if (x.items == nil) != (y.items == nil) || len(x.items) != len(y.items) {
		return false
	}
	for i, value := range x.items {
		right := y.items[i]
		if value == nil || right == nil {
			if value != right {
				return false
			}
		} else if !value.Equals(right) {
			return false
		}
	}
	if !equalProtocolOptionalString(x.uri, y.uri) {
		return false
	}
	if x.version == nil || y.version == nil {
		return x.version == nil && y.version == nil
	}
	return *x.version == *y.version
}

// Dormant LSP4J 0.20.1 workspace report nominal equality, for legal
// selected non-null full/unchanged descriptor alternatives in their
// previously qualified represented finite domain. List null/empty and null
// members follow Java List.equals. Invalid native union states or opaque
// child fields are not qualified. No hash, shared Either, diagnostic
// generation/delivery, codec or actual report operation is changed.
func (x *WorkspaceDocumentDiagnosticReport) Equals(other any) bool {
	y, ok := other.(*WorkspaceDocumentDiagnosticReport)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	// The generated nominal class delegates to Either.equals: reference
	// equality of both fields, or the corresponding non-null value.
	return (x.left == y.left && x.right == y.right) ||
		(x.left != nil && y.left != nil && x.left.Equals(y.left)) ||
		(x.right != nil && y.right != nil && x.right.Equals(y.right))
}

func equalWorkspaceReportDescriptorList(left, right []*WorkspaceDocumentDiagnosticReport) bool {
	if (left == nil) != (right == nil) || len(left) != len(right) {
		return false
	}
	for i, value := range left {
		other := right[i]
		if value == nil || other == nil {
			if value != other {
				return false
			}
		} else if !value.Equals(other) {
			return false
		}
	}
	return true
}

func (x *WorkspaceDiagnosticReport) Equals(other any) bool {
	y, ok := other.(*WorkspaceDiagnosticReport)
	return ok && y != nil && (x == y || equalWorkspaceReportDescriptorList(x.items, y.items))
}

func (x *WorkspaceDiagnosticReportPartialResult) Equals(other any) bool {
	y, ok := other.(*WorkspaceDiagnosticReportPartialResult)
	return ok && y != nil && (x == y || equalWorkspaceReportDescriptorList(x.items, y.items))
}

// FullDocumentDiagnosticReport.equals follows the generated LSP4J 0.20.1
// source SHA-256 3cf1daff9cfebc0d71453ac5bb7f9d50cf4cbedf08090ca80729268e981d68f4.
// Dormant standalone base descriptor, not the current RelatedFull producer.
// Qualified only for the fixed constructor kind, represented valid strings
// and the same finite ordered nullable diagnostic child domain established
// for WorkspaceFullDocumentDiagnosticReport (including nil opaque data).
// No changes to existing Diagnostic equality, hashing, map/codec, or
// actual report generation, delivery or access.
func (x *FullDocumentDiagnosticReport) Equals(other any) bool {
	y, ok := other.(*FullDocumentDiagnosticReport)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	if x.kind != y.kind || !equalProtocolOptionalString(x.resultId, y.resultId) {
		return false
	}
	if (x.items == nil) != (y.items == nil) || len(x.items) != len(y.items) {
		return false
	}
	for i, value := range x.items {
		right := y.items[i]
		if value == nil || right == nil {
			if value != right {
				return false
			}
		} else if !value.Equals(right) {
			return false
		}
	}
	return true
}
