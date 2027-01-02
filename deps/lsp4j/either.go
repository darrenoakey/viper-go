// SPDX-License-Identifier: EPL-2.0 OR BSD-3-Clause
// Copyright (c) 2016-2018 TypeFox and others.
// Go port or binding of the parts Viper uses, changed from the original: org.eclipse.lsp4j:org.eclipse.lsp4j:0.20.1.
// See THIRD_PARTY.md and licenses/.

// Alternatives of org.eclipse.lsp4j.jsonrpc.messages and their JSON form. The API is documented in API.md.
//
// Source: deps lsp4j (library stand-in, not a Viper source file)

package lsp4j

import (
	"reflect"

	"github.com/darrenoakey/viper-go/rt"
)

// jsonDelegate is implemented by the types whose JSON form is that of another value.
type jsonDelegate interface{ jsonDelegate() any }

// jsonDecoder is implemented by the types that choose their alternative while decoding.
type jsonDecoder interface{ decodeJSON(in *jsonReader) }

// Either holds one of two alternatives. Its JSON form is that of the alternative.
type Either[L, R any] struct {
	left    L
	right   R
	isRight bool
}

func EitherForLeft[L, R any](left L) *Either[L, R] { return &Either[L, R]{left: left} }
func EitherForRight[L, R any](right R) *Either[L, R] {
	return &Either[L, R]{right: right, isRight: true}
}

// eitherOf converts the alternative that the translated code builds with rt.Left and rt.Right.
func eitherOf[L, R any](e rt.Either[L, R]) *Either[L, R] {
	if e.IsRight() {
		return EitherForRight[L](e.RightGet())
	}
	return EitherForLeft[L, R](e.LeftGet())
}

func (e *Either[L, R]) jsonDelegate() any {
	if e.isRight {
		return e.right
	}
	return e.left
}

// decodeJSON is EitherTypeAdapter.create without checkers: the kind of the next token selects the alternative.
func (e *Either[L, R]) decodeJSON(in *jsonReader) {
	token, left, right := in.peek(), expectedToken(reflect.TypeFor[L]()), expectedToken(reflect.TypeFor[R]())
	switch {
	case token == left && token == right:
		throw(jsonParse, "Ambiguous Either type: token "+string(token)+" matches both alternatives.")
	case token == left:
		decodeValue(in, reflect.ValueOf(&e.left).Elem())
	case token == right:
		e.isRight = true
		decodeValue(in, reflect.ValueOf(&e.right).Elem())
	default:
		throw(jsonParse, "Unexpected token "+string(token)+": expected "+string(left)+" | "+string(right)+" tokens.")
	}
}

// expectedToken is EitherTypeArgument.getExpectedToken.
func expectedToken(t reflect.Type) jsonToken {
	if t == lazyNumberType {
		return tokenNumber
	}
	if t == offsetsType {
		return tokenBeginArray
	}
	switch t.Kind() {
	case reflect.Slice:
		return tokenBeginArray
	case reflect.Bool:
		return tokenBoolean
	case reflect.Int:
		return tokenNumber
	case reflect.String:
		return tokenString
	}
	return tokenBeginObject
}

func (e *Either[L, R]) Equals(other any) bool { return dataEquals(e, other) }
func (e *Either[L, R]) HashCode() int32       { return dataHash(e) }
func (e *Either[L, R]) String() string {
	if e == nil {
		return "null"
	}
	left, right := "null", "null"
	if e.isRight {
		right = plainString(e.right)
	} else {
		left = plainString(e.left)
	}
	return "Either [\n  left = " + left + "\n  right = " + right + "\n]"
}

// Either3 holds one of three alternatives.
type Either3[A, B, C any] struct {
	first  A
	second B
	third  C
	index  int
}

func Either3ForFirst[A, B, C any](first A) *Either3[A, B, C] {
	return &Either3[A, B, C]{first: first, index: 1}
}

func (e *Either3[A, B, C]) jsonDelegate() any {
	switch e.index {
	case 1:
		return e.first
	case 2:
		return e.second
	}
	return e.third
}

func (e *Either3[A, B, C]) Equals(other any) bool { return dataEquals(e, other) }
func (e *Either3[A, B, C]) HashCode() int32       { return dataHash(e) }
func (e *Either3[A, B, C]) String() string {
	if e == nil {
		return "null"
	}
	parts := [3]string{"null", "null", "null"}
	parts[e.index-1] = plainString(e.jsonDelegate())
	return "Either3 [\n  first = " + parts[0] + "\n  second = " + parts[1] + "\n  third = " + parts[2] + "\n]"
}

// FullDocumentDiagnosticReport is the generated base full report record.
// LSP4J 0.20.1 source SHA-256 3cf1daff9cfebc0d71453ac5bb7f9d50cf4cbedf08090ca80729268e981d68f4.
type FullDocumentDiagnosticReport struct {
	kind     string
	resultId *string
	items    []*Diagnostic
}

func NewFullDocumentDiagnosticReport(items []*Diagnostic) *FullDocumentDiagnosticReport {
	x := &FullDocumentDiagnosticReport{kind: "full"}
	x.SetItems(items)
	return x
}
func NewEmptyFullDocumentDiagnosticReport() *FullDocumentDiagnosticReport {
	return NewFullDocumentDiagnosticReport([]*Diagnostic{})
}
func (x *FullDocumentDiagnosticReport) GetKind() string { return x.kind }
func (x *FullDocumentDiagnosticReport) GetResultId() *string { return x.resultId }
func (x *FullDocumentDiagnosticReport) SetResultId(value *string) { x.resultId = value }
func (x *FullDocumentDiagnosticReport) GetItems() []*Diagnostic { return x.items }
func (x *FullDocumentDiagnosticReport) SetItems(items []*Diagnostic) {
	if items == nil {
		throw(nullPointer, "Property must not be null: items")
	}
	x.items = items
}
func (x *FullDocumentDiagnosticReport) String() string { return dataString(x) }

// UnchangedDocumentDiagnosticReport is the generated base unchanged report.
// Source SHA-256 7eff032391d5dbc20612c1f42c7c6f6ed184aa3d67cd11fcaabe67601daa3db2.
type UnchangedDocumentDiagnosticReport struct {
	kind     string
	resultId *string
}

func NewUnchangedDocumentDiagnosticReport(resultId *string) *UnchangedDocumentDiagnosticReport {
	return &UnchangedDocumentDiagnosticReport{kind: "unchanged", resultId: required(resultId, "resultId")}
}
func NewEmptyUnchangedDocumentDiagnosticReport() *UnchangedDocumentDiagnosticReport {
	return &UnchangedDocumentDiagnosticReport{kind: "unchanged"}
}
func (x *UnchangedDocumentDiagnosticReport) GetKind() string { return x.kind }
func (x *UnchangedDocumentDiagnosticReport) GetResultId() *string { return x.resultId }
func (x *UnchangedDocumentDiagnosticReport) SetResultId(value *string) {
	x.resultId = required(value, "resultId")
}
func (x *UnchangedDocumentDiagnosticReport) Equals(other any) bool {
	y, ok := other.(*UnchangedDocumentDiagnosticReport)
	if !ok || y == nil {
		return false
	}
	if x == y {
		return true
	}
	return x.kind == y.kind && equalProtocolOptionalString(x.resultId, y.resultId)
}
func (x *UnchangedDocumentDiagnosticReport) HashCode() int32 {
	kind, kindOK := nullableProtocolStringValueHash(&x.kind)
	id, idOK := nullableProtocolStringValueHash(x.resultId)
	if !kindOK || !idOK {
		return dataHash(x)
	}
	return 31*(31+kind) + id
}
func (x *UnchangedDocumentDiagnosticReport) String() string { return dataString(x) }

// The actual generated related-report map is nullable. The pointer
// distinguishes its absence from an empty map in the represented fields.
// Populated map decoding, arbitrary map implementations, and the full
// generated value APIs are not qualified by this field-level translation.
type relatedDiagnosticDocuments = rt.Map[string, *Either[*FullDocumentDiagnosticReport, *UnchangedDocumentDiagnosticReport]]

// RelatedFullDocumentDiagnosticReport is a complete list of diagnostics.
// Generated source SHA-256 bbe35aa0059f0357e4a0bb9b352cbd11406c0c514ce1dfb3a966b40f57d2538c.
type RelatedFullDocumentDiagnosticReport struct {
	relatedDocuments *relatedDiagnosticDocuments
	kind             string
	resultId         *string
	items            []*Diagnostic
}

func NewRelatedFullDocumentDiagnosticReport(items []*Diagnostic) *RelatedFullDocumentDiagnosticReport {
	// Existing Viper Scala collection boundary always supplies a non-null list.
	return NewRelatedFullDocumentDiagnosticReportRequired(nonNull(items))
}
func NewRelatedFullDocumentDiagnosticReportRequired(items []*Diagnostic) *RelatedFullDocumentDiagnosticReport {
	x := &RelatedFullDocumentDiagnosticReport{kind: "full"}
	x.SetItems(items)
	return x
}
func NewEmptyRelatedFullDocumentDiagnosticReport() *RelatedFullDocumentDiagnosticReport {
	return NewRelatedFullDocumentDiagnosticReportRequired(make([]*Diagnostic, 0))
}
func (x *RelatedFullDocumentDiagnosticReport) GetRelatedDocuments() *relatedDiagnosticDocuments {
	return x.relatedDocuments
}
func (x *RelatedFullDocumentDiagnosticReport) SetRelatedDocuments(value *relatedDiagnosticDocuments) {
	x.relatedDocuments = value
}
func (x *RelatedFullDocumentDiagnosticReport) GetKind() string { return x.kind }
func (x *RelatedFullDocumentDiagnosticReport) GetResultId() *string { return x.resultId }
func (x *RelatedFullDocumentDiagnosticReport) SetResultId(value *string) { x.resultId = value }
func (x *RelatedFullDocumentDiagnosticReport) GetItems() []*Diagnostic { return x.items }
func (x *RelatedFullDocumentDiagnosticReport) SetItems(items []*Diagnostic) {
	if items == nil {
		throw(nullPointer, "Property must not be null: items")
	}
	x.items = items
}
func (x *RelatedFullDocumentDiagnosticReport) Equals(other any) bool { return dataEquals(x, other) }
func (x *RelatedFullDocumentDiagnosticReport) HashCode() int32       { return dataHash(x) }
func (x *RelatedFullDocumentDiagnosticReport) String() string        { return dataString(x) }

// RelatedUnchangedDocumentDiagnosticReport is the generated right alternative.
// Source SHA-256 5046a2f703c23ddf7d0dd5e04f9da54f50a4cbd874202e81c8a63226b2ec774c.
type RelatedUnchangedDocumentDiagnosticReport struct {
	relatedDocuments *relatedDiagnosticDocuments
	kind             string
	resultId         *string
}

func NewRelatedUnchangedDocumentDiagnosticReport(resultId *string) *RelatedUnchangedDocumentDiagnosticReport {
	return &RelatedUnchangedDocumentDiagnosticReport{kind: "unchanged", resultId: required(resultId, "resultId")}
}
func NewEmptyRelatedUnchangedDocumentDiagnosticReport() *RelatedUnchangedDocumentDiagnosticReport {
	return &RelatedUnchangedDocumentDiagnosticReport{kind: "unchanged"}
}
func (x *RelatedUnchangedDocumentDiagnosticReport) GetRelatedDocuments() *relatedDiagnosticDocuments {
	return x.relatedDocuments
}
func (x *RelatedUnchangedDocumentDiagnosticReport) SetRelatedDocuments(value *relatedDiagnosticDocuments) {
	x.relatedDocuments = value
}
func (x *RelatedUnchangedDocumentDiagnosticReport) GetKind() string { return x.kind }
func (x *RelatedUnchangedDocumentDiagnosticReport) GetResultId() *string { return x.resultId }
func (x *RelatedUnchangedDocumentDiagnosticReport) SetResultId(value *string) {
	x.resultId = required(value, "resultId")
}
func (x *RelatedUnchangedDocumentDiagnosticReport) String() string { return dataString(x) }

// DocumentDiagnosticReport is the result of textDocument/diagnostic.
// Generated source SHA-256 985cf371a26f5be1a50ef833bc530e1cd6eb65d8a1b8d4c670627638e0630339.
// The original extends Either of related full and unchanged reports;
// current ViperServer creates only the full alternative.
type DocumentDiagnosticReport struct {
	full      *RelatedFullDocumentDiagnosticReport
	unchanged *RelatedUnchangedDocumentDiagnosticReport
}

func NewDocumentDiagnosticReport(full *RelatedFullDocumentDiagnosticReport) *DocumentDiagnosticReport {
	return &DocumentDiagnosticReport{full: required(full, "relatedFullDocumentDiagnosticReport")}
}
func NewUnchangedDocumentDiagnosticReportResult(unchanged *RelatedUnchangedDocumentDiagnosticReport) *DocumentDiagnosticReport {
	return &DocumentDiagnosticReport{unchanged: required(unchanged, "relatedUnchangedDocumentDiagnosticReport")}
}
func (x *DocumentDiagnosticReport) GetLeft() *RelatedFullDocumentDiagnosticReport { return x.full }
func (x *DocumentDiagnosticReport) GetRight() *RelatedUnchangedDocumentDiagnosticReport { return x.unchanged }
// Original named alternatives delegate to the pinned JSON-RPC Either
// getters/predicates (source SHA-256
// 2eecfb3c8e15f1ee819236986b7005c58ae664eac0a7340dea2990be7864f1fc).
func (x *DocumentDiagnosticReport) GetRelatedFullDocumentDiagnosticReport() *RelatedFullDocumentDiagnosticReport {
	return x.GetLeft()
}
func (x *DocumentDiagnosticReport) IsRelatedFullDocumentDiagnosticReport() bool {
	return x.full != nil
}
func (x *DocumentDiagnosticReport) GetRelatedUnchangedDocumentDiagnosticReport() *RelatedUnchangedDocumentDiagnosticReport {
	return x.GetRight()
}
func (x *DocumentDiagnosticReport) IsRelatedUnchangedDocumentDiagnosticReport() bool {
	return x.unchanged != nil
}
func (x *DocumentDiagnosticReport) jsonDelegate() any {
	if x.full != nil {
		return x.full
	}
	return x.unchanged
}
func (x *DocumentDiagnosticReport) Equals(other any) bool { return dataEquals(x, other) }
func (x *DocumentDiagnosticReport) HashCode() int32       { return dataHash(x) }
func (x *DocumentDiagnosticReport) String() string {
	if x == nil {
		return "null"
	}
	return "DocumentDiagnosticReport [\n  left = " + indented(fieldString(reflect.ValueOf(x.full))) +
		"\n  right = " + indented(fieldString(reflect.ValueOf(x.unchanged))) + "\n]"
}
