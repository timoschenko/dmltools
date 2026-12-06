// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"fmt"
	"reflect"
	"sync"
)

// NodeKind identifies the concrete AST node kind returned by [Node.Kind].
type NodeKind uint8

const (
	KindInvalid NodeKind = iota
	KindFile
	KindCommentGroup
	KindComment
	KindIdent
	KindVersionDecl
	KindProvisionalDecl
	KindDeviceDecl
	KindBitorderDecl
	KindArrayDim
	KindBitrange
	KindObjectDecl
	KindTemplateDecl
	KindInEachDecl
	KindIsTemplateDecl
	KindIfDecl
	KindParamVar
	KindMethodDecl
	KindParamDecl
	KindFieldVar
	KindVarDecl
	KindHookDecl
	KindTypedefDecl
	KindExternDecl
	KindConstantDecl
	KindLogGroupDecl
	KindImportDecl
	KindExportDecl
	KindCCodeDecl
	KindErrorDecl
	KindBadDecl
	KindBlockStmt
	KindDeclStmt
	KindIfStmt
	KindCaseClause
	KindSwitchStmt
	KindForStmt
	KindForeachStmt
	KindSelectStmt
	KindWhileStmt
	KindDoWhileStmt
	KindTryStmt
	KindAfterStmt
	KindAssignStmt
	KindAssignOpStmt
	KindExprStmt
	KindReturnStmt
	KindGotoStmt
	KindLogStmt
	KindAssertStmt
	KindDeleteStmt
	KindErrorStmt
	KindWarningStmt
	KindBreakStmt
	KindContinueStmt
	KindThrowStmt
	KindEmptyStmt
	KindBadStmt
	KindBasicLit
	KindKeywordExpr
	KindParenExpr
	KindBinaryExpr
	KindUnaryExpr
	KindTernaryExpr
	KindMemberExpr
	KindIndexExpr
	KindBitSliceExpr
	KindCallExpr
	KindNewExpr
	KindCastExpr
	KindStringifyExpr
	KindSizeofTypeExpr
	KindEachExpr
	KindArrayLit
	KindTupleLit
	KindCompoundLit
	KindDesignatedInit
	KindBadExpr
	KindNamedType
	KindQualifiedType
	KindPointerType
	KindVectType
	KindArrayType
	KindFuncType
	KindStructType
	KindUnionType
	KindLayoutType
	KindBitfieldsType
	KindSequenceType
	KindHookType
	KindTypeofType
	KindBadType

	numNodeKinds
)

var nodeKindNames = [numNodeKinds]string{
	KindInvalid:         "Invalid",
	KindFile:            "File",
	KindCommentGroup:    "CommentGroup",
	KindComment:         "Comment",
	KindIdent:           "Ident",
	KindVersionDecl:     "VersionDecl",
	KindProvisionalDecl: "ProvisionalDecl",
	KindDeviceDecl:      "DeviceDecl",
	KindBitorderDecl:    "BitorderDecl",
	KindArrayDim:        "ArrayDim",
	KindBitrange:        "Bitrange",
	KindObjectDecl:      "ObjectDecl",
	KindTemplateDecl:    "TemplateDecl",
	KindInEachDecl:      "InEachDecl",
	KindIsTemplateDecl:  "IsTemplateDecl",
	KindIfDecl:          "IfDecl",
	KindParamVar:        "ParamVar",
	KindMethodDecl:      "MethodDecl",
	KindParamDecl:       "ParamDecl",
	KindFieldVar:        "FieldVar",
	KindVarDecl:         "VarDecl",
	KindHookDecl:        "HookDecl",
	KindTypedefDecl:     "TypedefDecl",
	KindExternDecl:      "ExternDecl",
	KindConstantDecl:    "ConstantDecl",
	KindLogGroupDecl:    "LogGroupDecl",
	KindImportDecl:      "ImportDecl",
	KindExportDecl:      "ExportDecl",
	KindCCodeDecl:       "CCodeDecl",
	KindErrorDecl:       "ErrorDecl",
	KindBadDecl:         "BadDecl",
	KindBlockStmt:       "BlockStmt",
	KindDeclStmt:        "DeclStmt",
	KindIfStmt:          "IfStmt",
	KindCaseClause:      "CaseClause",
	KindSwitchStmt:      "SwitchStmt",
	KindForStmt:         "ForStmt",
	KindForeachStmt:     "ForeachStmt",
	KindSelectStmt:      "SelectStmt",
	KindWhileStmt:       "WhileStmt",
	KindDoWhileStmt:     "DoWhileStmt",
	KindTryStmt:         "TryStmt",
	KindAfterStmt:       "AfterStmt",
	KindAssignStmt:      "AssignStmt",
	KindAssignOpStmt:    "AssignOpStmt",
	KindExprStmt:        "ExprStmt",
	KindReturnStmt:      "ReturnStmt",
	KindGotoStmt:        "GotoStmt",
	KindLogStmt:         "LogStmt",
	KindAssertStmt:      "AssertStmt",
	KindDeleteStmt:      "DeleteStmt",
	KindErrorStmt:       "ErrorStmt",
	KindWarningStmt:     "WarningStmt",
	KindBreakStmt:       "BreakStmt",
	KindContinueStmt:    "ContinueStmt",
	KindThrowStmt:       "ThrowStmt",
	KindEmptyStmt:       "EmptyStmt",
	KindBadStmt:         "BadStmt",
	KindBasicLit:        "BasicLit",
	KindKeywordExpr:     "KeywordExpr",
	KindParenExpr:       "ParenExpr",
	KindBinaryExpr:      "BinaryExpr",
	KindUnaryExpr:       "UnaryExpr",
	KindTernaryExpr:     "TernaryExpr",
	KindMemberExpr:      "MemberExpr",
	KindIndexExpr:       "IndexExpr",
	KindBitSliceExpr:    "BitSliceExpr",
	KindCallExpr:        "CallExpr",
	KindNewExpr:         "NewExpr",
	KindCastExpr:        "CastExpr",
	KindStringifyExpr:   "StringifyExpr",
	KindSizeofTypeExpr:  "SizeofTypeExpr",
	KindEachExpr:        "EachExpr",
	KindArrayLit:        "ArrayLit",
	KindTupleLit:        "TupleLit",
	KindCompoundLit:     "CompoundLit",
	KindDesignatedInit:  "DesignatedInit",
	KindBadExpr:         "BadExpr",
	KindNamedType:       "NamedType",
	KindQualifiedType:   "QualifiedType",
	KindPointerType:     "PointerType",
	KindVectType:        "VectType",
	KindArrayType:       "ArrayType",
	KindFuncType:        "FuncType",
	KindStructType:      "StructType",
	KindUnionType:       "UnionType",
	KindLayoutType:      "LayoutType",
	KindBitfieldsType:   "BitfieldsType",
	KindSequenceType:    "SequenceType",
	KindHookType:        "HookType",
	KindTypeofType:      "TypeofType",
	KindBadType:         "BadType",
}

// String returns the human-readable name of the node kind.
func (k NodeKind) String() string {
	if int(k) < len(nodeKindNames) && nodeKindNames[k] != "" {
		return nodeKindNames[k]
	}
	return fmt.Sprintf("NodeKind(%d)", k)
}

var _ [128 - int(numNodeKinds)]struct{}

var nodeKindTypes = [numNodeKinds]reflect.Type{
	KindFile:            reflect.TypeFor[*fileNode](),
	KindCommentGroup:    reflect.TypeFor[*commentGroup](),
	KindComment:         reflect.TypeFor[*commentNode](),
	KindIdent:           reflect.TypeFor[*identNode](),
	KindVersionDecl:     reflect.TypeFor[*versionDecl](),
	KindProvisionalDecl: reflect.TypeFor[*provisionalDecl](),
	KindDeviceDecl:      reflect.TypeFor[*deviceDecl](),
	KindBitorderDecl:    reflect.TypeFor[*bitorderDecl](),
	KindArrayDim:        reflect.TypeFor[*arrayDim](),
	KindBitrange:        reflect.TypeFor[*bitrangeNode](),
	KindObjectDecl:      reflect.TypeFor[*objectDecl](),
	KindTemplateDecl:    reflect.TypeFor[*templateDecl](),
	KindInEachDecl:      reflect.TypeFor[*inEachDecl](),
	KindIsTemplateDecl:  reflect.TypeFor[*isTemplateDecl](),
	KindIfDecl:          reflect.TypeFor[*ifDecl](),
	KindParamVar:        reflect.TypeFor[*paramVar](),
	KindMethodDecl:      reflect.TypeFor[*methodDecl](),
	KindParamDecl:       reflect.TypeFor[*paramDecl](),
	KindFieldVar:        reflect.TypeFor[*fieldVar](),
	KindVarDecl:         reflect.TypeFor[*varDecl](),
	KindHookDecl:        reflect.TypeFor[*hookDecl](),
	KindTypedefDecl:     reflect.TypeFor[*typedefDecl](),
	KindExternDecl:      reflect.TypeFor[*externDecl](),
	KindConstantDecl:    reflect.TypeFor[*constantDecl](),
	KindLogGroupDecl:    reflect.TypeFor[*logGroupDecl](),
	KindImportDecl:      reflect.TypeFor[*importDecl](),
	KindExportDecl:      reflect.TypeFor[*exportDecl](),
	KindCCodeDecl:       reflect.TypeFor[*cCodeDecl](),
	KindErrorDecl:       reflect.TypeFor[*errorDecl](),
	KindBadDecl:         reflect.TypeFor[*badDecl](),
	KindBlockStmt:       reflect.TypeFor[*blockStmt](),
	KindDeclStmt:        reflect.TypeFor[*declStmt](),
	KindIfStmt:          reflect.TypeFor[*ifStmt](),
	KindCaseClause:      reflect.TypeFor[*caseClause](),
	KindSwitchStmt:      reflect.TypeFor[*switchStmt](),
	KindForStmt:         reflect.TypeFor[*forStmt](),
	KindForeachStmt:     reflect.TypeFor[*foreachStmt](),
	KindSelectStmt:      reflect.TypeFor[*selectStmt](),
	KindWhileStmt:       reflect.TypeFor[*whileStmt](),
	KindDoWhileStmt:     reflect.TypeFor[*doWhileStmt](),
	KindTryStmt:         reflect.TypeFor[*tryStmt](),
	KindAfterStmt:       reflect.TypeFor[*afterStmt](),
	KindAssignStmt:      reflect.TypeFor[*assignStmt](),
	KindAssignOpStmt:    reflect.TypeFor[*assignOpStmt](),
	KindExprStmt:        reflect.TypeFor[*exprStmt](),
	KindReturnStmt:      reflect.TypeFor[*returnStmt](),
	KindGotoStmt:        reflect.TypeFor[*gotoStmt](),
	KindLogStmt:         reflect.TypeFor[*logStmt](),
	KindAssertStmt:      reflect.TypeFor[*assertStmt](),
	KindDeleteStmt:      reflect.TypeFor[*deleteStmt](),
	KindErrorStmt:       reflect.TypeFor[*errorStmt](),
	KindWarningStmt:     reflect.TypeFor[*warningStmt](),
	KindBreakStmt:       reflect.TypeFor[*breakStmt](),
	KindContinueStmt:    reflect.TypeFor[*continueStmt](),
	KindThrowStmt:       reflect.TypeFor[*throwStmt](),
	KindEmptyStmt:       reflect.TypeFor[*emptyStmt](),
	KindBadStmt:         reflect.TypeFor[*badStmt](),
	KindBasicLit:        reflect.TypeFor[*basicLit](),
	KindKeywordExpr:     reflect.TypeFor[*keywordExpr](),
	KindParenExpr:       reflect.TypeFor[*parenExpr](),
	KindBinaryExpr:      reflect.TypeFor[*binaryExpr](),
	KindUnaryExpr:       reflect.TypeFor[*unaryExpr](),
	KindTernaryExpr:     reflect.TypeFor[*ternaryExpr](),
	KindMemberExpr:      reflect.TypeFor[*memberExpr](),
	KindIndexExpr:       reflect.TypeFor[*indexExpr](),
	KindBitSliceExpr:    reflect.TypeFor[*bitSliceExpr](),
	KindCallExpr:        reflect.TypeFor[*callExpr](),
	KindNewExpr:         reflect.TypeFor[*newExpr](),
	KindCastExpr:        reflect.TypeFor[*castExpr](),
	KindStringifyExpr:   reflect.TypeFor[*stringifyExpr](),
	KindSizeofTypeExpr:  reflect.TypeFor[*sizeofTypeExpr](),
	KindEachExpr:        reflect.TypeFor[*eachExpr](),
	KindArrayLit:        reflect.TypeFor[*arrayLit](),
	KindTupleLit:        reflect.TypeFor[*tupleLit](),
	KindCompoundLit:     reflect.TypeFor[*compoundLit](),
	KindDesignatedInit:  reflect.TypeFor[*designatedInit](),
	KindBadExpr:         reflect.TypeFor[*badExpr](),
	KindNamedType:       reflect.TypeFor[*namedType](),
	KindQualifiedType:   reflect.TypeFor[*qualifiedType](),
	KindPointerType:     reflect.TypeFor[*pointerType](),
	KindVectType:        reflect.TypeFor[*vectType](),
	KindArrayType:       reflect.TypeFor[*arrayType](),
	KindFuncType:        reflect.TypeFor[*funcType](),
	KindStructType:      reflect.TypeFor[*structType](),
	KindUnionType:       reflect.TypeFor[*unionType](),
	KindLayoutType:      reflect.TypeFor[*layoutType](),
	KindBitfieldsType:   reflect.TypeFor[*bitfieldsType](),
	KindSequenceType:    reflect.TypeFor[*sequenceType](),
	KindHookType:        reflect.TypeFor[*hookType](),
	KindTypeofType:      reflect.TypeFor[*typeofType](),
	KindBadType:         reflect.TypeFor[*badType](),
}

var typeMaskCache sync.Map

func maskForType[T Node]() nodeMask {
	target := reflect.TypeFor[T]()
	if target == reflect.TypeFor[Node]() {
		return allNodeMask
	}
	if target.Kind() != reflect.Interface {
		return nodeMask{}
	}
	if cached, ok := typeMaskCache.Load(target); ok {
		return cached.(nodeMask)
	}
	var m nodeMask
	for k := KindFile; k < numNodeKinds; k++ {
		rt := nodeKindTypes[k]
		if rt != nil && rt.Implements(target) {
			m = m.with(uint8(k))
		}
	}
	typeMaskCache.Store(target, m)
	return m
}
