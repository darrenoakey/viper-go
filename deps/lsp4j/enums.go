// SPDX-License-Identifier: EPL-2.0 OR BSD-3-Clause
// Copyright (c) 2016-2018 TypeFox and others.
// Copyright (c) 2020 TypeFox and others.
// Copyright (c) 2019 Microsoft.
// Copyright (c) 2019 Microsoft Corporation and others.
// Copyright (c) 2022 KamasamaK and others.
// Go port or binding of the parts Viper uses, changed from the original: org.eclipse.lsp4j:org.eclipse.lsp4j:0.20.1.
// See THIRD_PARTY.md and licenses/.

// Protocol enumerations of org.eclipse.lsp4j as used by ViperServer. The API is documented in API.md.
//
// Source: deps lsp4j (library stand-in, not a Viper source file)

package lsp4j

import (
	"fmt"

	"github.com/darrenoakey/viper-go/rt"
)

// An enumeration value is its protocol number. All enumerations with the method protocolNames start at 1,
// so the zero value is Java null; protocolNames lists the Java constants from 1 on.
type protocolEnum interface{ protocolNames() []string }

// checkedValue is the check of the Java forValue methods.
func checkedValue(names []string, value int) int {
	if value < 1 || value > len(names) {
		panic(rt.NewIllegalArgumentException(fmt.Sprintf("Illegal enum value: %d", value)))
	}
	return value
}

func enumName(names []string, value int) string {
	if value < 1 || value > len(names) {
		return "null"
	}
	return names[value-1]
}

// Generated numeric enum source SHA-256 2f5b89e139184fb2d767295615b90ccfc33147e07aa3bf0ed8964dd5bb3ab9c1.
type DiagnosticSeverity int

const (
	DiagnosticSeverity_Error   DiagnosticSeverity = 1
	DiagnosticSeverity_Warning DiagnosticSeverity = 2
	DiagnosticSeverity_Information DiagnosticSeverity = 3
	DiagnosticSeverity_Hint DiagnosticSeverity = 4
)

var diagnosticSeverityNames = []string{"Error", "Warning", "Information", "Hint"}

func DiagnosticSeverity_ForValue(value int) DiagnosticSeverity { return DiagnosticSeverity(checkedValue(diagnosticSeverityNames, value)) }
// GetValue is the protocol number of a valid non-null enum constant.
func (v DiagnosticSeverity) GetValue() int { return int(v) }
func (DiagnosticSeverity) protocolNames() []string { return diagnosticSeverityNames }
func (v DiagnosticSeverity) String() string        { return enumName(diagnosticSeverityNames, int(v)) }

// Generated numeric enum source SHA-256 d4e0146064922ff9f8804556ae97f50ac0e3e8ad3dabce54d7be6d9c35163086.
type DiagnosticTag int

const (
	DiagnosticTag_Unnecessary DiagnosticTag = 1
	DiagnosticTag_Deprecated DiagnosticTag = 2
)

var diagnosticTagNames = []string{"Unnecessary", "Deprecated"}

func DiagnosticTag_ForValue(value int) DiagnosticTag { return DiagnosticTag(checkedValue(diagnosticTagNames, value)) }
// GetValue is the protocol number of a valid non-null enum constant.
func (v DiagnosticTag) GetValue() int { return int(v) }
func (DiagnosticTag) protocolNames() []string { return diagnosticTagNames }
func (v DiagnosticTag) String() string        { return enumName(diagnosticTagNames, int(v)) }

// Generated numeric enum source SHA-256 a9937f96cbcc5a27ca0e66dd504c9aeed7806c4138a3c372af3345422cb68465.
type SymbolKind int

const (
	SymbolKind_File SymbolKind = 1
	SymbolKind_Module SymbolKind = 2
	SymbolKind_Namespace SymbolKind = 3
	SymbolKind_Package SymbolKind = 4
	SymbolKind_Class SymbolKind = 5
	SymbolKind_Method SymbolKind = 6
	SymbolKind_Property SymbolKind = 7
	SymbolKind_Field SymbolKind = 8
	SymbolKind_Constructor SymbolKind = 9
	SymbolKind_Enum SymbolKind = 10
	SymbolKind_Interface SymbolKind = 11
	SymbolKind_Function SymbolKind = 12
	SymbolKind_Variable SymbolKind = 13
	SymbolKind_Constant SymbolKind = 14
	SymbolKind_String SymbolKind = 15
	SymbolKind_Number SymbolKind = 16
	SymbolKind_Boolean SymbolKind = 17
	SymbolKind_Array SymbolKind = 18
	SymbolKind_Object SymbolKind = 19
	SymbolKind_Key SymbolKind = 20
	SymbolKind_Null SymbolKind = 21
	SymbolKind_EnumMember SymbolKind = 22
	SymbolKind_Struct SymbolKind = 23
	SymbolKind_Event SymbolKind = 24
	SymbolKind_Operator SymbolKind = 25
	SymbolKind_TypeParameter SymbolKind = 26
)

var symbolKindNames = []string{"File", "Module", "Namespace", "Package", "Class", "Method", "Property", "Field",
	"Constructor", "Enum", "Interface", "Function", "Variable", "Constant", "String", "Number", "Boolean", "Array",
	"Object", "Key", "Null", "EnumMember", "Struct", "Event", "Operator", "TypeParameter"}

func SymbolKind_ForValue(value int) SymbolKind {
	return SymbolKind(checkedValue(symbolKindNames, value))
}

// GetValue is the protocol number of a valid non-null enum constant.
func (v SymbolKind) GetValue() int { return int(v) }
func (SymbolKind) protocolNames() []string { return symbolKindNames }
func (v SymbolKind) String() string        { return enumName(symbolKindNames, int(v)) }

// Generated numeric enum source SHA-256 5e771a023bd472f4f5f58948218b8909828bf9b3452afad175e0d32ec1810369.
type SymbolTag int

const (
	SymbolTag_Deprecated SymbolTag = 1
)

var symbolTagNames = []string{"Deprecated"}

func SymbolTag_ForValue(value int) SymbolTag { return SymbolTag(checkedValue(symbolTagNames, value)) }
// GetValue is the protocol number of a valid non-null enum constant.
func (v SymbolTag) GetValue() int { return int(v) }
func (SymbolTag) protocolNames() []string { return symbolTagNames }
func (v SymbolTag) String() string        { return enumName(symbolTagNames, int(v)) }

// Generated numeric enum source SHA-256 44a0c559fe4c27bda11fadd8cc8e2e8661573861605455c9dd1972a8fce02b28.
type InlayHintKind int

const (
	InlayHintKind_Type InlayHintKind = 1
	InlayHintKind_Parameter InlayHintKind = 2
)

var inlayHintKindNames = []string{"Type", "Parameter"}

func InlayHintKind_ForValue(value int) InlayHintKind {
	return InlayHintKind(checkedValue(inlayHintKindNames, value))
}

// GetValue is the protocol number of a valid non-null enum constant.
func (v InlayHintKind) GetValue() int { return int(v) }
func (InlayHintKind) protocolNames() []string { return inlayHintKindNames }
func (v InlayHintKind) String() string        { return enumName(inlayHintKindNames, int(v)) }

// Generated numeric enum source SHA-256 45ba6f8db25767d88eb42a2fcf1806c34fa3244b96fc714cc9b387fd187201da.
type CompletionItemKind int

const (
	CompletionItemKind_Text CompletionItemKind = 1
	CompletionItemKind_Method CompletionItemKind = 2
	CompletionItemKind_Function CompletionItemKind = 3
	CompletionItemKind_Constructor CompletionItemKind = 4
	CompletionItemKind_Field CompletionItemKind = 5
	CompletionItemKind_Variable CompletionItemKind = 6
	CompletionItemKind_Class CompletionItemKind = 7
	CompletionItemKind_Interface CompletionItemKind = 8
	CompletionItemKind_Module CompletionItemKind = 9
	CompletionItemKind_Property CompletionItemKind = 10
	CompletionItemKind_Unit CompletionItemKind = 11
	CompletionItemKind_Value CompletionItemKind = 12
	CompletionItemKind_Enum CompletionItemKind = 13
	CompletionItemKind_Keyword CompletionItemKind = 14
	CompletionItemKind_Snippet CompletionItemKind = 15
	CompletionItemKind_Color CompletionItemKind = 16
	CompletionItemKind_File CompletionItemKind = 17
	CompletionItemKind_Reference CompletionItemKind = 18
	CompletionItemKind_Folder CompletionItemKind = 19
	CompletionItemKind_EnumMember CompletionItemKind = 20
	CompletionItemKind_Constant CompletionItemKind = 21
	CompletionItemKind_Struct CompletionItemKind = 22
	CompletionItemKind_Event CompletionItemKind = 23
	CompletionItemKind_Operator CompletionItemKind = 24
	CompletionItemKind_TypeParameter CompletionItemKind = 25
)

var completionItemKindNames = []string{"Text", "Method", "Function", "Constructor", "Field", "Variable", "Class",
	"Interface", "Module", "Property", "Unit", "Value", "Enum", "Keyword", "Snippet", "Color", "File", "Reference",
	"Folder", "EnumMember", "Constant", "Struct", "Event", "Operator", "TypeParameter"}

func CompletionItemKind_ForValue(value int) CompletionItemKind {
	return CompletionItemKind(checkedValue(completionItemKindNames, value))
}

// GetValue is the protocol number of a valid non-null enum constant.
func (v CompletionItemKind) GetValue() int { return int(v) }
func (CompletionItemKind) protocolNames() []string { return completionItemKindNames }
func (v CompletionItemKind) String() string        { return enumName(completionItemKindNames, int(v)) }

// Generated numeric enum source SHA-256 04aa153a0a87e6e0d7af594d0a8cb9c30754da1d80836d1670dacd1c7fe79a4c.
type CompletionItemTag int

const (
	CompletionItemTag_Deprecated CompletionItemTag = 1
)

var completionItemTagNames = []string{"Deprecated"}

func CompletionItemTag_ForValue(value int) CompletionItemTag {
	return CompletionItemTag(checkedValue(completionItemTagNames, value))
}

// GetValue is the protocol number of a valid non-null enum constant.
func (v CompletionItemTag) GetValue() int { return int(v) }
func (CompletionItemTag) protocolNames() []string { return completionItemTagNames }
func (v CompletionItemTag) String() string        { return enumName(completionItemTagNames, int(v)) }

// Generated numeric enum source SHA-256 6e2b324a32dbda54b87c78cfa08028689ad9bea019b81e4e8f656f3c0193be21.
type InsertTextFormat int

const (
	InsertTextFormat_PlainText InsertTextFormat = 1
	InsertTextFormat_Snippet InsertTextFormat = 2
)

var insertTextFormatNames = []string{"PlainText", "Snippet"}

func InsertTextFormat_ForValue(value int) InsertTextFormat {
	return InsertTextFormat(checkedValue(insertTextFormatNames, value))
}

// GetValue is the protocol number of a valid non-null enum constant.
func (v InsertTextFormat) GetValue() int { return int(v) }
func (InsertTextFormat) protocolNames() []string { return insertTextFormatNames }
func (v InsertTextFormat) String() string        { return enumName(insertTextFormatNames, int(v)) }

// InsertTextMode is the generated LSP completion insertion mode.
// Source SHA-256 49f0c9b02c399ff973910502666e17e9882c8361c55ab2e9a01dd94342a760f5.
type InsertTextMode int

const (
	InsertTextMode_AsIs InsertTextMode = 1
	InsertTextMode_AdjustIndentation InsertTextMode = 2
)

var insertTextModeNames = []string{"AsIs", "AdjustIndentation"}

func InsertTextMode_ForValue(value int) InsertTextMode {
	return InsertTextMode(checkedValue(insertTextModeNames, value))
}
func (InsertTextMode) protocolNames() []string { return insertTextModeNames }
func (v InsertTextMode) String() string { return enumName(insertTextModeNames, int(v)) }
func (v InsertTextMode) GetValue() int { return int(v) }

// Generated numeric enum source SHA-256 565b018d554ea159748958e54fe67e59863124014597cad17c857270d59fc801.
type FileChangeType int

const (
	FileChangeType_Created FileChangeType = 1
	FileChangeType_Changed FileChangeType = 2
	FileChangeType_Deleted FileChangeType = 3
)

var fileChangeTypeNames = []string{"Created", "Changed", "Deleted"}

func FileChangeType_ForValue(value int) FileChangeType { return FileChangeType(checkedValue(fileChangeTypeNames, value)) }
// GetValue is the protocol number of a valid non-null enum constant.
func (v FileChangeType) GetValue() int { return int(v) }
func (FileChangeType) protocolNames() []string { return fileChangeTypeNames }
func (v FileChangeType) String() string        { return enumName(fileChangeTypeNames, int(v)) }

// Generated numeric enum source SHA-256 b9623f6adac44b31ac73b45a57356196d548c471191c2b897ce8e9ee6f220d3b.
type SignatureHelpTriggerKind int

const (
	SignatureHelpTriggerKind_Invoked SignatureHelpTriggerKind = 1
	SignatureHelpTriggerKind_TriggerCharacter SignatureHelpTriggerKind = 2
	SignatureHelpTriggerKind_ContentChange SignatureHelpTriggerKind = 3
)

var signatureHelpTriggerKindNames = []string{"Invoked", "TriggerCharacter", "ContentChange"}

func SignatureHelpTriggerKind_ForValue(value int) SignatureHelpTriggerKind { return SignatureHelpTriggerKind(checkedValue(signatureHelpTriggerKindNames, value)) }
// GetValue is the protocol number of a valid non-null enum constant.
func (v SignatureHelpTriggerKind) GetValue() int { return int(v) }
func (SignatureHelpTriggerKind) protocolNames() []string { return signatureHelpTriggerKindNames }
func (v SignatureHelpTriggerKind) String() string {
	return enumName(signatureHelpTriggerKindNames, int(v))
}

// Generated numeric enum source SHA-256 2a75165482dd27410adfb1426d82ca144ff98a9658a87b7848d43ee13b551d4f.
type CompletionTriggerKind int

const (
	CompletionTriggerKind_Invoked CompletionTriggerKind = 1
	CompletionTriggerKind_TriggerCharacter CompletionTriggerKind = 2
	CompletionTriggerKind_TriggerForIncompleteCompletions CompletionTriggerKind = 3
)

var completionTriggerKindNames = []string{"Invoked", "TriggerCharacter", "TriggerForIncompleteCompletions"}

func CompletionTriggerKind_ForValue(value int) CompletionTriggerKind { return CompletionTriggerKind(checkedValue(completionTriggerKindNames, value)) }
// GetValue is the protocol number of a valid non-null enum constant.
func (v CompletionTriggerKind) GetValue() int { return int(v) }
func (CompletionTriggerKind) protocolNames() []string { return completionTriggerKindNames }
func (v CompletionTriggerKind) String() string        { return enumName(completionTriggerKindNames, int(v)) }

// Generated numeric enum source SHA-256 da3792aa0b16daa8faf9bc238a81231e14db3b2358ce92bb6b48809ef3045d0c.
type CodeActionTriggerKind int

const (
	CodeActionTriggerKind_Invoked CodeActionTriggerKind = 1
	CodeActionTriggerKind_Automatic CodeActionTriggerKind = 2
)

var codeActionTriggerKindNames = []string{"Invoked", "Automatic"}

func CodeActionTriggerKind_ForValue(value int) CodeActionTriggerKind { return CodeActionTriggerKind(checkedValue(codeActionTriggerKindNames, value)) }
// GetValue is the protocol number of a valid non-null enum constant.
func (v CodeActionTriggerKind) GetValue() int { return int(v) }
func (CodeActionTriggerKind) protocolNames() []string { return codeActionTriggerKindNames }
func (v CodeActionTriggerKind) String() string        { return enumName(codeActionTriggerKindNames, int(v)) }

// DocumentHighlightKindValue is the type of the constants in DocumentHighlightKind.
// Generated numeric enum source SHA-256 f441d40b5d35c34547c12620665f8904b69c2df5e8b14ee4f3708b589e149e01.
type DocumentHighlightKindValue int

var documentHighlightKindNames = []string{"Text", "Read", "Write"}

func DocumentHighlightKind_ForValue(value int) DocumentHighlightKindValue { return DocumentHighlightKindValue(checkedValue(documentHighlightKindNames, value)) }
// GetValue is the protocol number of a valid non-null enum constant.
func (v DocumentHighlightKindValue) GetValue() int { return int(v) }
func (DocumentHighlightKindValue) protocolNames() []string { return documentHighlightKindNames }
func (v DocumentHighlightKindValue) String() string {
	return enumName(documentHighlightKindNames, int(v))
}

var DocumentHighlightKind = struct {
	Text, Read, Write DocumentHighlightKindValue
}{Text: 1, Read: 2, Write: 3}

// TextDocumentSyncKindValue is the type of the constants in TextDocumentSyncKind. It starts at 0, so a nullable
// value is a pointer.
type TextDocumentSyncKindValue int

// Generated ordinal enum source SHA-256 c7962adca76551a574c49809b21eb143898229191815caffecb9075d365d3cd0.
// Unlike the one-based numeric enums, this source uses ordinal 0 through 2.
func TextDocumentSyncKind_ForValue(value int) TextDocumentSyncKindValue {
	if value < 0 || value >= 3 {
		panic(rt.NewIllegalArgumentException(fmt.Sprintf("Illegal enum value: %d", value)))
	}
	return TextDocumentSyncKindValue(value)
}

func (v TextDocumentSyncKindValue) String() string {
	return [...]string{"None", "Full", "Incremental"}[v]
}

var TextDocumentSyncKind = struct {
	None, Full, Incremental TextDocumentSyncKindValue
}{None: 0, Full: 1, Incremental: 2}

// SemanticTokenTypes holds the predefined token types.
var SemanticTokenTypes = struct {
	Namespace, Type, Class, Enum, Interface, Struct, TypeParameter, Parameter, Variable, Property, EnumMember, Event,
	Function, Method, Macro, Keyword, Modifier, Comment, String, Number, Regexp, Operator, Decorator string
}{
	Namespace:     "namespace",
	Type:          "type",
	Class:         "class",
	Enum:          "enum",
	Interface:     "interface",
	Struct:        "struct",
	TypeParameter: "typeParameter",
	Parameter:     "parameter",
	Variable:      "variable",
	Property:      "property",
	EnumMember:    "enumMember",
	Event:         "event",
	Function:      "function",
	Method:        "method",
	Macro:         "macro",
	Keyword:       "keyword",
	Modifier:      "modifier",
	Comment:       "comment",
	String:        "string",
	Number:        "number",
	Regexp:        "regexp",
	Operator:      "operator",
	Decorator:     "decorator",
}

// SemanticTokenModifiers holds the predefined token modifiers.
var SemanticTokenModifiers = struct {
	Declaration, Definition, Readonly, Static, Deprecated, Abstract, Async, Modification, Documentation,
	DefaultLibrary string
}{
	Declaration:    "declaration",
	Definition:     "definition",
	Readonly:       "readonly",
	Static:         "static",
	Deprecated:     "deprecated",
	Abstract:       "abstract",
	Async:          "async",
	Modification:   "modification",
	Documentation:  "documentation",
	DefaultLibrary: "defaultLibrary",
}


// ResponseErrorCode is the original JSON-RPC 0.20.1 symbolic error metadata.
// Source SHA-256 25683f2769df0977cd97d78961ea853de2df4b6983e056821215bdea9a6a0076.
// The source has distinct enum constants with equal numeric protocol codes;
// preserve their identity separately from GetValue. This is not a codec enum
// or a change to endpoint error handling.
type ResponseErrorCode int

const (
	ResponseErrorCode_ParseError ResponseErrorCode = 1
	ResponseErrorCode_InvalidRequest ResponseErrorCode = 2
	ResponseErrorCode_MethodNotFound ResponseErrorCode = 3
	ResponseErrorCode_InvalidParams ResponseErrorCode = 4
	ResponseErrorCode_InternalError ResponseErrorCode = 5
	ResponseErrorCode_jsonrpcReservedErrorRangeStart ResponseErrorCode = 6
	ResponseErrorCode_serverNotInitialized ResponseErrorCode = 7
	ResponseErrorCode_ServerNotInitialized ResponseErrorCode = 8
	ResponseErrorCode_UnknownErrorCode ResponseErrorCode = 9
	ResponseErrorCode_jsonrpcReservedErrorRangeEnd ResponseErrorCode = 10
	ResponseErrorCode_lspReservedErrorRangeStart ResponseErrorCode = 11
	ResponseErrorCode_RequestFailed ResponseErrorCode = 12
	ResponseErrorCode_ServerCancelled ResponseErrorCode = 13
	ResponseErrorCode_ContentModified ResponseErrorCode = 14
	ResponseErrorCode_RequestCancelled ResponseErrorCode = 15
	ResponseErrorCode_lspReservedErrorRangeEnd ResponseErrorCode = 16
)

// GetValue exposes the numeric value of a valid non-null source constant.
// Native invalid values do not represent Java enum instances.
func (v ResponseErrorCode) GetValue() int {
	return [...]int{
		-32700, // ParseError
		-32600, // InvalidRequest
		-32601, // MethodNotFound
		-32602, // InvalidParams
		-32603, // InternalError
		-32099, // jsonrpcReservedErrorRangeStart
		-32002, // serverNotInitialized
		-32002, // ServerNotInitialized
		-32001, // UnknownErrorCode
		-32000, // jsonrpcReservedErrorRangeEnd
		-32899, // lspReservedErrorRangeStart
		-32803, // RequestFailed
		-32802, // ServerCancelled
		-32801, // ContentModified
		-32800, // RequestCancelled
		-32800, // lspReservedErrorRangeEnd
	}[v-1]
}

// Original MarkupKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 7db0a03d8beac7bace2997c30da1cc10ec83382af712c8cbdd7458b95b245bd4.
const (
	MarkupKind_PLAINTEXT = "plaintext"
	MarkupKind_MARKDOWN = "markdown"
)

// Original TraceValue string metadata constants (LSP4J 0.20.1).
// Source SHA-256 074fc7e9b5cafb6a86a03d3543a9806542e77480d3cb649d40793075069dabe0.
const (
	TraceValue_Off = "off"
	TraceValue_Messages = "messages"
	TraceValue_Verbose = "verbose"
)

// Original DocumentDiagnosticReportKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 279ff56a826ac647e8e7f860657d830165d609d00d9619e02c2607b774592771.
const (
	DocumentDiagnosticReportKind_Full = "full"
	DocumentDiagnosticReportKind_Unchanged = "unchanged"
)

// Original FoldingRangeKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 dd2d1d83599cf98941dcabb51c92f25f651c454b25c1df5d883372581ae402d0.
const (
	FoldingRangeKind_Comment = "comment"
	FoldingRangeKind_Imports = "imports"
	FoldingRangeKind_Region = "region"
)

// Original CodeActionKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 faec7cd5156d7542e9d50606ed6f77933f2cd8b96f1d4c35c447c16bc4e15911.
const (
	CodeActionKind_Empty = ""
	CodeActionKind_QuickFix = "quickfix"
	CodeActionKind_Refactor = "refactor"
	CodeActionKind_RefactorExtract = "refactor.extract"
	CodeActionKind_RefactorInline = "refactor.inline"
	CodeActionKind_RefactorRewrite = "refactor.rewrite"
	CodeActionKind_Source = "source"
	CodeActionKind_SourceOrganizeImports = "source.organizeImports"
	CodeActionKind_SourceFixAll = "source.fixAll"
)

// Original TokenFormat string metadata constants (LSP4J 0.20.1).
// Source SHA-256 1ab9e30a5b99f3e28760c71e9abcce0a7907cc929c3bf6a6387d4cffec247a80.
const (
	TokenFormat_Relative = "relative"
)

// Original PositionEncodingKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 2b2afea27b96bcc2c28aa58e954002e3d5251430449a4c963120be9afd23e179.
const (
	PositionEncodingKind_UTF8 = "utf-8"
	PositionEncodingKind_UTF16 = "utf-16"
	PositionEncodingKind_UTF32 = "utf-32"
)

// Original UniquenessLevel string metadata constants (LSP4J 0.20.1).
// Source SHA-256 63098fc9e063697dca5be9e1d534ef75e1017e7b89cf98ae4b512224b60785f3.
const (
	UniquenessLevel_Document = "document"
	UniquenessLevel_Project = "project"
	UniquenessLevel_Group = "group"
	UniquenessLevel_Scheme = "scheme"
	UniquenessLevel_Global = "global"
)

// Original MonikerKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 030f0c794cd0a0a5a25b9a95dfe8ffaa493cc8cdb24de0e10b081d53a8faff5b.
const (
	MonikerKind_Import = "import"
	MonikerKind_Export = "export"
	MonikerKind_Local = "local"
)

// Original ResourceOperationKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 2ee8a9e9e8fa6e5a44ac1b4e296c382d5721e6f35654f540853385fc5f117c1f.
// Inert descriptors only; no operation is implemented or enabled here.
const (
	ResourceOperationKind_Create = "create"
	ResourceOperationKind_Rename = "rename"
	ResourceOperationKind_Delete = "delete"
)

// Original FailureHandlingKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 87367e3becfff8d634c13be4b98b7aa8f32e7c22c19937bb487274c13ec6d79f.
// Inert descriptors only; no operation is implemented or enabled here.
const (
	FailureHandlingKind_Abort = "abort"
	FailureHandlingKind_Transactional = "transactional"
	FailureHandlingKind_TextOnlyTransactional = "textOnlyTransactional"
	FailureHandlingKind_Undo = "undo"
)

// Original FileOperationPatternKind string metadata constants (LSP4J 0.20.1).
// Source SHA-256 1e046c535bba3a9d65fb67a6242f59934ea2884678d12164764834b0274d7277.
// Inert descriptors only; no operation is implemented or enabled here.
const (
	FileOperationPatternKind_File = "file"
	FileOperationPatternKind_Folder = "folder"
)


// PrepareSupportDefaultBehavior is the dormant original numeric enum.
// Source SHA-256 832065a94912815cddd0862d091b26a75ddd18b9c0405d339b7629fc60010b3f.
// Valid constant semantics only; no codec or Java identity hash claim.
type PrepareSupportDefaultBehavior int

const PrepareSupportDefaultBehavior_Identifier PrepareSupportDefaultBehavior = 1

var prepareSupportDefaultBehaviorNames = []string{"Identifier"}

func PrepareSupportDefaultBehavior_ForValue(value int) PrepareSupportDefaultBehavior {
	return PrepareSupportDefaultBehavior(checkedValue(prepareSupportDefaultBehaviorNames, value))
}
func (v PrepareSupportDefaultBehavior) GetValue() int { return int(v) }
func (v PrepareSupportDefaultBehavior) String() string { return enumName(prepareSupportDefaultBehaviorNames, int(v)) }
