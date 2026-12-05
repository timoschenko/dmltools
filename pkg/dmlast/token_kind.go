// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import "github.com/timoschenko/dmltools/pkg/dmlex"

//go:generate stringer -type=TokenKind -linecomment

// TokenKind classifies DML lexical tokens independently of ANTLR token IDs.
type TokenKind int

const (
	TokenUnknown    TokenKind = iota // unknown
	TokenEOF                         // eof
	TokenUnderscore                  // _

	// Keywords (keep contiguous from TokenAfter through TokenWith).
	TokenAfter       // after
	TokenAs          // as
	TokenAssert      // assert
	TokenAsync       // async
	TokenAttribute   // attribute
	TokenAuto        // auto
	TokenAwait       // await
	TokenBank        // bank
	TokenBitfields   // bitfields
	TokenBitorder    // bitorder
	TokenBreak       // break
	TokenCall        // call
	TokenCase        // case
	TokenCast        // cast
	TokenCatch       // catch
	TokenChar        // char
	TokenClass       // class
	TokenConnect     // connect
	TokenConst       // const
	TokenConstant    // constant
	TokenContinue    // continue
	TokenCritical    // critical
	TokenData        // data
	TokenDefault     // default
	TokenDefaultNew  // :default
	TokenDefined     // defined
	TokenDelete      // delete
	TokenDevice      // device
	TokenDml         // dml
	TokenDo          // do
	TokenDouble      // double
	TokenEach        // each
	TokenElse        // else
	TokenEndian      // endian
	TokenEnum        // enum
	TokenError       // error
	TokenEvent       // event
	TokenExport      // export
	TokenExtern      // extern
	TokenField       // field
	TokenFloat       // float
	TokenFooter      // footer
	TokenFor         // for
	TokenForeach     // foreach
	TokenGoto        // goto
	TokenGroup       // group
	TokenHashElse    // #else
	TokenHashForeach // #foreach
	TokenHashIf      // #if
	TokenHashSelect  // #select
	TokenHeader      // header
	TokenHeader2     // _header
	TokenHook        // hook
	TokenIf          // if
	TokenImplement   // implement
	TokenImport      // import
	TokenIn          // in
	TokenIndependent // independent
	TokenInfo        // info
	TokenInline      // inline
	TokenInt         // int
	TokenInterface   // interface
	TokenIs          // is
	TokenLayout      // layout
	TokenLocal       // local
	TokenLog         // log
	TokenLoggroup    // loggroup
	TokenLong        // long
	TokenMemoized    // memoized
	TokenMethod      // method
	TokenNamespace   // namespace
	TokenNew         // new
	TokenNothrow     // nothrow
	TokenParam       // param
	TokenPort        // port
	TokenPrivate     // private
	TokenProtected   // protected
	TokenProvisional // provisional
	TokenPublic      // public
	TokenRegister    // register
	TokenRestrict    // restrict
	TokenReturn      // return
	TokenSaved       // saved
	TokenSelect      // select
	TokenSequence    // sequence
	TokenSession     // session
	TokenShared      // shared
	TokenShort       // short
	TokenSigned      // signed
	TokenSize        // size
	TokenSizeof      // sizeof
	TokenSizeoftype  // sizeoftype
	TokenSpecViol    // spec_viol
	TokenStartup     // startup
	TokenStatic      // static
	TokenStringify   // stringify
	TokenStruct      // struct
	TokenSubdevice   // subdevice
	TokenSwitch      // switch
	TokenTemplate    // template
	TokenThen        // then
	TokenThis        // this
	TokenThrow       // throw
	TokenThrows      // throws
	TokenTry         // try
	TokenTypedef     // typedef
	TokenTypeof      // typeof
	TokenUndefined   // undefined
	TokenUnimpl      // unimpl
	TokenUnion       // union
	TokenUnsigned    // unsigned
	TokenUsing       // using
	TokenVect        // vect
	TokenVirtual     // virtual
	TokenVoid        // void
	TokenVolatile    // volatile
	TokenWarning     // warning
	TokenWhere       // where
	TokenWhile       // while
	TokenWith        // with

	// Literals & embedded blocks.
	TokenIntegerLiteral // integer
	TokenHexLiteral     // hex
	TokenBinaryLiteral  // binary
	TokenFloatLiteral   // float_literal
	TokenCharLiteral    // char_literal
	TokenStringLiteral  // string_literal
	TokenCCodeBlock     // c_code_block

	// Identifiers.
	TokenIdentifier // identifier

	// Delimiters.
	TokenLparen    // (
	TokenRparen    // )
	TokenLbrace    // {
	TokenLbraceNew // :{
	TokenRbrace    // }
	TokenLbrack    // [
	TokenRbrack    // ]
	TokenSemi      // ;
	TokenComma     // ,
	TokenDot       // .

	// Operators (keep contiguous from TokenEllipsis through TokenAltColon).
	TokenEllipsis     // ...
	TokenAssign       // =
	TokenNewAssign    // :=
	TokenGt           // >
	TokenLt           // <
	TokenBang         // !
	TokenTilde        // ~
	TokenQuestion     // ?
	TokenColon        // :
	TokenEqual        // ==
	TokenLe           // <=
	TokenGe           // >=
	TokenNotequal     // !=
	TokenAnd          // &&
	TokenOr           // ||
	TokenInc          // ++
	TokenDec          // --
	TokenAdd          // +
	TokenSub          // -
	TokenMul          // *
	TokenDiv          // /
	TokenBitand       // &
	TokenBitor        // |
	TokenCaret        // ^
	TokenMod          // %
	TokenAddAssign    // +=
	TokenSubAssign    // -=
	TokenMulAssign    // *=
	TokenDivAssign    // /=
	TokenModAssign    // %=
	TokenAndAssign    // &=
	TokenOrAssign     // |=
	TokenXorAssign    // ^=
	TokenLshiftAssign // <<=
	TokenRshiftAssign // >>=
	TokenLshift       // <<
	TokenRshift       // >>
	TokenArrow        // ->
	TokenAt           // @
	TokenAltQuestion  // #?
	TokenAltColon     // #:

	// Whitespace & comments.
	TokenWhitespace   // whitespace
	TokenCommentLine  // comment_line
	TokenCommentBlock // comment_block
)

// IsKeyword reports whether k represents a DML keyword token.
func (k TokenKind) IsKeyword() bool {
	return k >= TokenAfter && k <= TokenWith
}

// IsModifier reports whether k represents a DML method, storage, or type
// modifier keyword.
func (k TokenKind) IsModifier() bool {
	switch k {
	case TokenInline,
		TokenShared,
		TokenIndependent,
		TokenStartup,
		TokenMemoized,
		TokenThrows,
		TokenNothrow,
		TokenConst,
		TokenStatic,
		TokenVect,
		TokenSigned,
		TokenUnsigned,
		TokenVolatile,
		TokenRestrict,
		TokenPublic,
		TokenPrivate,
		TokenProtected,
		TokenVirtual,
		TokenAsync,
		TokenAwait:
		return true
	default:
		return false
	}
}

// IsBuiltinType reports whether k represents a C/DML primitive type keyword.
func (k TokenKind) IsBuiltinType() bool {
	switch k {
	case TokenInt,
		TokenChar,
		TokenFloat,
		TokenDouble,
		TokenShort,
		TokenLong,
		TokenVoid:
		return true
	default:
		return false
	}
}

// IsOperator reports whether k represents a DML operator token.
func (k TokenKind) IsOperator() bool {
	return k >= TokenEllipsis && k <= TokenAltColon
}

// IsLiteral reports whether k represents a numeric, char, or string literal.
func (k TokenKind) IsLiteral() bool {
	return k >= TokenIntegerLiteral && k <= TokenStringLiteral
}

// IsNumber reports whether k represents a numeric or character literal.
func (k TokenKind) IsNumber() bool {
	return k >= TokenIntegerLiteral && k <= TokenFloatLiteral
}

// IsComment reports whether k represents a line or block comment token.
func (k TokenKind) IsComment() bool {
	return k == TokenCommentLine || k == TokenCommentBlock
}

var dmlexToTokenKind = map[dmlex.TokenType]TokenKind{
	dmlex.TokenEOF:              TokenEOF,
	dmlex.TokenT__0:             TokenUnderscore,
	dmlex.TokenAfter:            TokenAfter,
	dmlex.TokenAs:               TokenAs,
	dmlex.TokenAssert:           TokenAssert,
	dmlex.TokenAsync:            TokenAsync,
	dmlex.TokenAttribute:        TokenAttribute,
	dmlex.TokenAuto:             TokenAuto,
	dmlex.TokenAwait:            TokenAwait,
	dmlex.TokenBank:             TokenBank,
	dmlex.TokenBitfields:        TokenBitfields,
	dmlex.TokenBitorder:         TokenBitorder,
	dmlex.TokenBreak:            TokenBreak,
	dmlex.TokenCall:             TokenCall,
	dmlex.TokenCase:             TokenCase,
	dmlex.TokenCast:             TokenCast,
	dmlex.TokenCatch:            TokenCatch,
	dmlex.TokenChar:             TokenChar,
	dmlex.TokenClass:            TokenClass,
	dmlex.TokenConnect:          TokenConnect,
	dmlex.TokenConst:            TokenConst,
	dmlex.TokenConstant:         TokenConstant,
	dmlex.TokenContinue:         TokenContinue,
	dmlex.TokenCritical:         TokenCritical,
	dmlex.TokenData:             TokenData,
	dmlex.TokenDefault:          TokenDefault,
	dmlex.TokenDefaultNew:       TokenDefaultNew,
	dmlex.TokenDefined:          TokenDefined,
	dmlex.TokenDelete:           TokenDelete,
	dmlex.TokenDevice:           TokenDevice,
	dmlex.TokenDml:              TokenDml,
	dmlex.TokenDo:               TokenDo,
	dmlex.TokenDouble:           TokenDouble,
	dmlex.TokenEach:             TokenEach,
	dmlex.TokenElse:             TokenElse,
	dmlex.TokenEndian:           TokenEndian,
	dmlex.TokenEnum:             TokenEnum,
	dmlex.TokenError:            TokenError,
	dmlex.TokenEvent:            TokenEvent,
	dmlex.TokenExport:           TokenExport,
	dmlex.TokenExtern:           TokenExtern,
	dmlex.TokenField:            TokenField,
	dmlex.TokenFloat:            TokenFloat,
	dmlex.TokenFooter:           TokenFooter,
	dmlex.TokenFor:              TokenFor,
	dmlex.TokenForeach:          TokenForeach,
	dmlex.TokenGoto:             TokenGoto,
	dmlex.TokenGroup:            TokenGroup,
	dmlex.TokenHashElse:         TokenHashElse,
	dmlex.TokenHashForeach:      TokenHashForeach,
	dmlex.TokenHashIf:           TokenHashIf,
	dmlex.TokenHashSelect:       TokenHashSelect,
	dmlex.TokenHeader:           TokenHeader,
	dmlex.TokenHeader2:          TokenHeader2,
	dmlex.TokenHook:             TokenHook,
	dmlex.TokenIf:               TokenIf,
	dmlex.TokenImplement:        TokenImplement,
	dmlex.TokenImport:           TokenImport,
	dmlex.TokenIn:               TokenIn,
	dmlex.TokenIndependent:      TokenIndependent,
	dmlex.TokenInfo:             TokenInfo,
	dmlex.TokenInline:           TokenInline,
	dmlex.TokenInt:              TokenInt,
	dmlex.TokenInterface:        TokenInterface,
	dmlex.TokenIs:               TokenIs,
	dmlex.TokenLayout:           TokenLayout,
	dmlex.TokenLocal:            TokenLocal,
	dmlex.TokenLog:              TokenLog,
	dmlex.TokenLoggroup:         TokenLoggroup,
	dmlex.TokenLong:             TokenLong,
	dmlex.TokenMemoized:         TokenMemoized,
	dmlex.TokenMethod:           TokenMethod,
	dmlex.TokenNamespace:        TokenNamespace,
	dmlex.TokenNew:              TokenNew,
	dmlex.TokenNothrow:          TokenNothrow,
	dmlex.TokenParam:            TokenParam,
	dmlex.TokenPort:             TokenPort,
	dmlex.TokenPrivate:          TokenPrivate,
	dmlex.TokenProtected:        TokenProtected,
	dmlex.TokenProvisional:      TokenProvisional,
	dmlex.TokenPublic:           TokenPublic,
	dmlex.TokenRegister:         TokenRegister,
	dmlex.TokenRestrict:         TokenRestrict,
	dmlex.TokenReturn:           TokenReturn,
	dmlex.TokenSaved:            TokenSaved,
	dmlex.TokenSelect:           TokenSelect,
	dmlex.TokenSequence:         TokenSequence,
	dmlex.TokenSession:          TokenSession,
	dmlex.TokenShared:           TokenShared,
	dmlex.TokenShort:            TokenShort,
	dmlex.TokenSigned:           TokenSigned,
	dmlex.TokenSize:             TokenSize,
	dmlex.TokenSizeof:           TokenSizeof,
	dmlex.TokenSizeoftype:       TokenSizeoftype,
	dmlex.TokenSpecViol:         TokenSpecViol,
	dmlex.TokenStartup:          TokenStartup,
	dmlex.TokenStatic:           TokenStatic,
	dmlex.TokenStringify:        TokenStringify,
	dmlex.TokenStruct:           TokenStruct,
	dmlex.TokenSubdevice:        TokenSubdevice,
	dmlex.TokenSwitch:           TokenSwitch,
	dmlex.TokenTemplate:         TokenTemplate,
	dmlex.TokenThen:             TokenThen,
	dmlex.TokenThis:             TokenThis,
	dmlex.TokenThrow:            TokenThrow,
	dmlex.TokenThrows:           TokenThrows,
	dmlex.TokenTry:              TokenTry,
	dmlex.TokenTypedef:          TokenTypedef,
	dmlex.TokenTypeof:           TokenTypeof,
	dmlex.TokenUndefined:        TokenUndefined,
	dmlex.TokenUnimpl:           TokenUnimpl,
	dmlex.TokenUnion:            TokenUnion,
	dmlex.TokenUnsigned:         TokenUnsigned,
	dmlex.TokenUsing:            TokenUsing,
	dmlex.TokenVect:             TokenVect,
	dmlex.TokenVirtual:          TokenVirtual,
	dmlex.TokenVoid:             TokenVoid,
	dmlex.TokenVolatile:         TokenVolatile,
	dmlex.TokenWarning:          TokenWarning,
	dmlex.TokenWhere:            TokenWhere,
	dmlex.TokenWhile:            TokenWhile,
	dmlex.TokenWith:             TokenWith,
	dmlex.TokenIntegerLiteral:   TokenIntegerLiteral,
	dmlex.TokenHexLiteral:       TokenHexLiteral,
	dmlex.TokenBinaryLiteral:    TokenBinaryLiteral,
	dmlex.TokenFloatLiteral:     TokenFloatLiteral,
	dmlex.TokenCharLiteral:      TokenCharLiteral,
	dmlex.TokenStringLiteral:    TokenStringLiteral,
	dmlex.TokenCCodeBlock:       TokenCCodeBlock,
	dmlex.TokenIdentifier:       TokenIdentifier,
	dmlex.TokenLparen:           TokenLparen,
	dmlex.TokenRparen:           TokenRparen,
	dmlex.TokenLbrace:           TokenLbrace,
	dmlex.TokenLbraceNew:        TokenLbraceNew,
	dmlex.TokenRbrace:           TokenRbrace,
	dmlex.TokenLbrack:           TokenLbrack,
	dmlex.TokenRbrack:           TokenRbrack,
	dmlex.TokenSemi:             TokenSemi,
	dmlex.TokenComma:            TokenComma,
	dmlex.TokenDot:              TokenDot,
	dmlex.TokenEllipsis:         TokenEllipsis,
	dmlex.TokenAssign:           TokenAssign,
	dmlex.TokenNewAssign:        TokenNewAssign,
	dmlex.TokenGt:               TokenGt,
	dmlex.TokenLt:               TokenLt,
	dmlex.TokenBang:             TokenBang,
	dmlex.TokenTilde:            TokenTilde,
	dmlex.TokenQuestion:         TokenQuestion,
	dmlex.TokenColon:            TokenColon,
	dmlex.TokenEqual:            TokenEqual,
	dmlex.TokenLe:               TokenLe,
	dmlex.TokenGe:               TokenGe,
	dmlex.TokenNotequal:         TokenNotequal,
	dmlex.TokenAnd:              TokenAnd,
	dmlex.TokenOr:               TokenOr,
	dmlex.TokenInc:              TokenInc,
	dmlex.TokenDec:              TokenDec,
	dmlex.TokenAdd:              TokenAdd,
	dmlex.TokenSub:              TokenSub,
	dmlex.TokenMul:              TokenMul,
	dmlex.TokenDiv:              TokenDiv,
	dmlex.TokenBitand:           TokenBitand,
	dmlex.TokenBitor:            TokenBitor,
	dmlex.TokenCaret:            TokenCaret,
	dmlex.TokenMod:              TokenMod,
	dmlex.TokenAddAssign:        TokenAddAssign,
	dmlex.TokenSubAssign:        TokenSubAssign,
	dmlex.TokenMulAssign:        TokenMulAssign,
	dmlex.TokenDivAssign:        TokenDivAssign,
	dmlex.TokenModAssign:        TokenModAssign,
	dmlex.TokenAndAssign:        TokenAndAssign,
	dmlex.TokenOrAssign:         TokenOrAssign,
	dmlex.TokenXorAssign:        TokenXorAssign,
	dmlex.TokenLshiftAssign:     TokenLshiftAssign,
	dmlex.TokenRshiftAssign:     TokenRshiftAssign,
	dmlex.TokenLshift:           TokenLshift,
	dmlex.TokenRshift:           TokenRshift,
	dmlex.TokenArrow:            TokenArrow,
	dmlex.TokenAt:               TokenAt,
	dmlex.TokenAltQuestion:      TokenAltQuestion,
	dmlex.TokenAltColon:         TokenAltColon,
	dmlex.TokenWs:               TokenWhitespace,
	dmlex.TokenComment:          TokenCommentLine,
	dmlex.TokenCommentBlockEol:  TokenCommentBlock,
	dmlex.TokenCommentBlock:     TokenCommentBlock,
	dmlex.TokenCommentInlineEol: TokenCommentBlock,
	dmlex.TokenCommentInline:    TokenCommentBlock,
}

func mapTokenKind(tt dmlex.TokenType) TokenKind {
	if k, ok := dmlexToTokenKind[tt]; ok {
		return k
	}
	return TokenUnknown
}
