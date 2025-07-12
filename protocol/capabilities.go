package protocol

import (
	"reflect"
)

// Handler names
const (
	HandlerTextDocumentDidOpen                 = "TextDocumentDidOpen"
	HandlerTextDocumentDidClose                = "TextDocumentDidClose"
	HandlerTextDocumentDidChange               = "TextDocumentDidChange"
	HandlerTextDocumentWillSave                = "TextDocumentWillSave"
	HandlerTextDocumentWillSaveWaitUntil       = "TextDocumentWillSaveWaitUntil"
	HandlerTextDocumentDidSave                 = "TextDocumentDidSave"
	HandlerTextDocumentCompletion              = "TextDocumentCompletion"
	HandlerTextDocumentHover                   = "TextDocumentHover"
	HandlerTextDocumentSignatureHelp           = "TextDocumentSignatureHelp"
	HandlerTextDocumentDeclaration             = "TextDocumentDeclaration"
	HandlerTextDocumentDefinition              = "TextDocumentDefinition"
	HandlerTextDocumentTypeDefinition          = "TextDocumentTypeDefinition"
	HandlerTextDocumentImplementation          = "TextDocumentImplementation"
	HandlerTextDocumentReferences              = "TextDocumentReferences"
	HandlerTextDocumentDocumentHighlight       = "TextDocumentDocumentHighlight"
	HandlerTextDocumentDocumentSymbol          = "TextDocumentDocumentSymbol"
	HandlerTextDocumentCodeAction              = "TextDocumentCodeAction"
	HandlerTextDocumentCodeLens                = "TextDocumentCodeLens"
	HandlerTextDocumentDocumentLink            = "TextDocumentDocumentLink"
	HandlerTextDocumentDocumentColor           = "TextDocumentDocumentColor"
	HandlerTextDocumentFormatting              = "TextDocumentFormatting"
	HandlerTextDocumentRangeFormatting         = "TextDocumentRangeFormatting"
	HandlerTextDocumentOnTypeFormatting        = "TextDocumentOnTypeFormatting"
	HandlerTextDocumentRename                  = "TextDocumentRename"
	HandlerTextDocumentFoldingRange            = "TextDocumentFoldingRange"
	HandlerWorkspaceExecuteCommand             = "WorkspaceExecuteCommand"
	HandlerTextDocumentSelectionRange          = "TextDocumentSelectionRange"
	HandlerTextDocumentLinkedEditingRange      = "TextDocumentLinkedEditingRange"
	HandlerTextDocumentPrepareCallHierarchy    = "TextDocumentPrepareCallHierarchy"
	HandlerTextDocumentSemanticTokensFull      = "TextDocumentSemanticTokensFull"
	HandlerTextDocumentSemanticTokensRange     = "TextDocumentSemanticTokensRange"
	HandlerTextDocumentSemanticTokensFullDelta = "TextDocumentSemanticTokensFullDelta"
	HandlerTextDocumentMoniker                 = "TextDocumentMoniker"
	HandlerWorkspaceSymbol                     = "WorkspaceSymbol"
	HandlerWorkspaceDidCreateFiles             = "WorkspaceDidCreateFiles"
	HandlerWorkspaceWillCreateFiles            = "WorkspaceWillCreateFiles"
	HandlerWorkspaceDidRenameFiles             = "WorkspaceDidRenameFiles"
	HandlerWorkspaceWillRenameFiles            = "WorkspaceWillRenameFiles"
	HandlerWorkspaceDidDeleteFiles             = "WorkspaceDidDeleteFiles"
	HandlerWorkspaceWillDeleteFiles            = "WorkspaceWillDeleteFiles"
	HandlerTextDocumentDiagnostic              = "TextDocumentDiagnostic"
)

// Capability field names
const (
	CapabilityOpenClose                        = "OpenClose"
	CapabilityChange                           = "Change"
	CapabilityWillSave                         = "WillSave"
	CapabilityWillSaveWaitUntil                = "WillSaveWaitUntil"
	CapabilitySave                             = "Save"
	CapabilityCompletionProvider               = "CompletionProvider"
	CapabilityHoverProvider                    = "HoverProvider"
	CapabilitySignatureHelpProvider            = "SignatureHelpProvider"
	CapabilityDeclarationProvider              = "DeclarationProvider"
	CapabilityDefinitionProvider               = "DefinitionProvider"
	CapabilityTypeDefinitionProvider           = "TypeDefinitionProvider"
	CapabilityImplementationProvider           = "ImplementationProvider"
	CapabilityReferencesProvider               = "ReferencesProvider"
	CapabilityDocumentHighlightProvider        = "DocumentHighlightProvider"
	CapabilityDocumentSymbolProvider           = "DocumentSymbolProvider"
	CapabilityCodeActionProvider               = "CodeActionProvider"
	CapabilityCodeLensProvider                 = "CodeLensProvider"
	CapabilityDocumentLinkProvider             = "DocumentLinkProvider"
	CapabilityColorProvider                    = "ColorProvider"
	CapabilityDocumentFormattingProvider       = "DocumentFormattingProvider"
	CapabilityDocumentRangeFormattingProvider  = "DocumentRangeFormattingProvider"
	CapabilityDocumentOnTypeFormattingProvider = "DocumentOnTypeFormattingProvider"
	CapabilityRenameProvider                   = "RenameProvider"
	CapabilityFoldingRangeProvider             = "FoldingRangeProvider"
	CapabilityExecuteCommandProvider           = "ExecuteCommandProvider"
	CapabilitySelectionRangeProvider           = "SelectionRangeProvider"
	CapabilityLinkedEditingRangeProvider       = "LinkedEditingRangeProvider"
	CapabilityCallHierarchyProvider            = "CallHierarchyProvider"
	CapabilitySemanticTokensProvider           = "SemanticTokensProvider"
	CapabilityMonikerProvider                  = "MonikerProvider"
	CapabilityWorkspaceSymbolProvider          = "WorkspaceSymbolProvider"
	CapabilityDiagnosticProvider               = "DiagnosticProvider"
	CapabilityTextDocumentSync                 = "TextDocumentSync"
	CapabilityFull                             = "Full"
	CapabilityRange                            = "Range"
	CapabilityWorkspace                        = "Workspace"
	CapabilityFileOperations                   = "FileOperations"
)

// File operation types
const (
	FileOpDidCreate  = "DidCreate"
	FileOpWillCreate = "WillCreate"
	FileOpDidRename  = "DidRename"
	FileOpWillRename = "WillRename"
	FileOpDidDelete  = "DidDelete"
	FileOpWillDelete = "WillDelete"
)

type Handlers interface {
	Handler_316 | Handler_317
}

func CreateServerCapabilities[H Handlers](handler *H) ServerCapabilities {
	var capabilities ServerCapabilities
	capValue := reflect.ValueOf(&capabilities).Elem()
	handlerValue := reflect.ValueOf(handler)
	// If someone accidentally passes a pointer, unwrap it.
	if handlerValue.Kind() == reflect.Ptr {
		handlerValue = handlerValue.Elem()
	}

	// Text Document Sync handlers
	if hasHandler(handlerValue, HandlerTextDocumentDidOpen) || hasHandler(handlerValue, HandlerTextDocumentDidClose) {
		setTextDocumentSyncOption(capValue, CapabilityOpenClose, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentDidChange) {
		value := TextDocumentSyncKindIncremental
		setTextDocumentSyncOption(capValue, CapabilityChange, &value)
	}

	if hasHandler(handlerValue, HandlerTextDocumentWillSave) {
		setTextDocumentSyncOption(capValue, CapabilityWillSave, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentWillSaveWaitUntil) {
		setTextDocumentSyncOption(capValue, CapabilityWillSaveWaitUntil, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentDidSave) {
		setTextDocumentSyncOption(capValue, CapabilitySave, &True)
	}

	// Other capabilities
	if hasHandler(handlerValue, HandlerTextDocumentCompletion) {
		setCapabilityField(capValue, CapabilityCompletionProvider, &CompletionOptions{})
	}

	if hasHandler(handlerValue, HandlerTextDocumentHover) {
		setCapabilityField(capValue, CapabilityHoverProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentSignatureHelp) {
		setCapabilityField(capValue, CapabilitySignatureHelpProvider, &SignatureHelpOptions{})
	}

	if hasHandler(handlerValue, HandlerTextDocumentDeclaration) {
		setCapabilityField(capValue, CapabilityDeclarationProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentDefinition) {
		setCapabilityField(capValue, CapabilityDefinitionProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentTypeDefinition) {
		setCapabilityField(capValue, CapabilityTypeDefinitionProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentImplementation) {
		setCapabilityField(capValue, CapabilityImplementationProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentReferences) {
		setCapabilityField(capValue, CapabilityReferencesProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentDocumentHighlight) {
		setCapabilityField(capValue, CapabilityDocumentHighlightProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentDocumentSymbol) {
		setCapabilityField(capValue, CapabilityDocumentSymbolProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentCodeAction) {
		setCapabilityField(capValue, CapabilityCodeActionProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentCodeLens) {
		setCapabilityField(capValue, CapabilityCodeLensProvider, &CodeLensOptions{})
	}

	if hasHandler(handlerValue, HandlerTextDocumentDocumentLink) {
		setCapabilityField(capValue, CapabilityDocumentLinkProvider, &DocumentLinkOptions{})
	}

	if hasHandler(handlerValue, HandlerTextDocumentDocumentColor) {
		setCapabilityField(capValue, CapabilityColorProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentFormatting) {
		setCapabilityField(capValue, CapabilityDocumentFormattingProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentRangeFormatting) {
		setCapabilityField(capValue, CapabilityDocumentRangeFormattingProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentOnTypeFormatting) {
		setCapabilityField(capValue, CapabilityDocumentOnTypeFormattingProvider, &DocumentOnTypeFormattingOptions{})
	}

	if hasHandler(handlerValue, HandlerTextDocumentRename) {
		setCapabilityField(capValue, CapabilityRenameProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentFoldingRange) {
		setCapabilityField(capValue, CapabilityFoldingRangeProvider, &True)
	}

	if hasHandler(handlerValue, HandlerWorkspaceExecuteCommand) {
		setCapabilityField(capValue, CapabilityExecuteCommandProvider, &ExecuteCommandOptions{})
	}

	if hasHandler(handlerValue, HandlerTextDocumentSelectionRange) {
		setCapabilityField(capValue, CapabilitySelectionRangeProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentLinkedEditingRange) {
		setCapabilityField(capValue, CapabilityLinkedEditingRangeProvider, &True)
	}

	if hasHandler(handlerValue, HandlerTextDocumentPrepareCallHierarchy) {
		setCapabilityField(capValue, CapabilityCallHierarchyProvider, &True)
	}

	// Semantic Tokens
	if hasHandler(handlerValue, HandlerTextDocumentSemanticTokensFull) {
		setSemanticTokensOption(capValue, handlerValue)
	}

	if hasHandler(handlerValue, HandlerTextDocumentSemanticTokensRange) {
		setSemanticTokensRangeOption(capValue)
	}

	if hasHandler(handlerValue, HandlerTextDocumentMoniker) {
		setCapabilityField(capValue, CapabilityMonikerProvider, &True)
	}

	if hasHandler(handlerValue, HandlerWorkspaceSymbol) {
		setCapabilityField(capValue, CapabilityWorkspaceSymbolProvider, &True)
	}

	// File Operations
	if hasHandler(handlerValue, HandlerWorkspaceDidCreateFiles) {
		setFileOperationCapability(capValue, FileOpDidCreate)
	}

	if hasHandler(handlerValue, HandlerWorkspaceWillCreateFiles) {
		setFileOperationCapability(capValue, FileOpWillCreate)
	}

	if hasHandler(handlerValue, HandlerWorkspaceDidRenameFiles) {
		setCapabilityField(capValue, CapabilityRenameProvider, &True)
		setFileOperationCapability(capValue, FileOpDidRename)
	}

	if hasHandler(handlerValue, HandlerWorkspaceWillRenameFiles) {
		setCapabilityField(capValue, CapabilityRenameProvider, &True)
		setFileOperationCapability(capValue, FileOpWillRename)
	}

	if hasHandler(handlerValue, HandlerWorkspaceDidDeleteFiles) {
		setFileOperationCapability(capValue, FileOpDidDelete)
	}

	if hasHandler(handlerValue, HandlerWorkspaceWillDeleteFiles) {
		setFileOperationCapability(capValue, FileOpWillDelete)
	}

	// LSP 3.17 specific
	if hasHandler(handlerValue, HandlerTextDocumentDiagnostic) {
		if field := capValue.FieldByName(CapabilityDiagnosticProvider); field.IsValid() && field.CanSet() {
			diagnosticOptions := DiagnosticOptions{
				InterFileDependencies: true,
				WorkspaceDiagnostics:  false,
			}
			field.Set(reflect.ValueOf(diagnosticOptions))
		}
	}

	return capabilities
}

func hasHandler(handlerValue reflect.Value, fieldName string) bool { // fieldName should be a Handler* const
	field := handlerValue.FieldByName(fieldName)
	return field.IsValid() && !field.IsNil()
}

func setCapabilityField(capValue reflect.Value, fieldName string, value any) { // fieldName should be a Capability* const
	field := capValue.FieldByName(fieldName)
	if field.IsValid() && field.CanSet() {
		field.Set(reflect.ValueOf(value))
	}
}

func setTextDocumentSyncOption(capValue reflect.Value, optionName string, value any) { // optionName should be a Capability* const
	syncField := capValue.FieldByName(CapabilityTextDocumentSync)
	if !syncField.IsValid() || !syncField.CanSet() {
		return
	}

	// Check if it's already a pointer to TextDocumentSyncOptions
	if syncField.Kind() == reflect.Interface {
		if syncField.IsNil() || syncField.Elem().Type().Name() != "TextDocumentSyncOptions" {
			syncOptions := &TextDocumentSyncOptions{}
			syncField.Set(reflect.ValueOf(syncOptions))
		}

		// Get the actual struct
		syncStruct := syncField.Elem().Elem()
		optionField := syncStruct.FieldByName(optionName)
		if optionField.IsValid() && optionField.CanSet() {
			optionField.Set(reflect.ValueOf(value))
		}
	}
}

func setSemanticTokensOption(capValue reflect.Value, handlerValue reflect.Value) {
	providerField := capValue.FieldByName(CapabilitySemanticTokensProvider)
	if !providerField.IsValid() || !providerField.CanSet() {
		return
	}

	if providerField.Kind() == reflect.Interface {
		if providerField.IsNil() || providerField.Elem().Type().Name() != "SemanticTokensOptions" {
			semanticOptions := &SemanticTokensOptions{}
			providerField.Set(reflect.ValueOf(semanticOptions))
		}

		semanticStruct := providerField.Elem().Elem()
		fullField := semanticStruct.FieldByName(CapabilityFull)

		if hasHandler(handlerValue, HandlerTextDocumentSemanticTokensFullDelta) {
			delta := &SemanticDelta{Delta: &True}
			fullField.Set(reflect.ValueOf(delta))
		} else {
			fullField.Set(reflect.ValueOf(&True))
		}
	}
}

func setSemanticTokensRangeOption(capValue reflect.Value) {
	providerField := capValue.FieldByName(CapabilitySemanticTokensProvider)
	if !providerField.IsValid() || !providerField.CanSet() {
		return
	}

	if providerField.Kind() == reflect.Interface {
		if providerField.IsNil() || providerField.Elem().Type().Name() != "SemanticTokensOptions" {
			semanticOptions := &SemanticTokensOptions{}
			providerField.Set(reflect.ValueOf(semanticOptions))
		}

		semanticStruct := providerField.Elem().Elem()
		rangeField := semanticStruct.FieldByName(CapabilityRange)
		if rangeField.IsValid() && rangeField.CanSet() {
			rangeField.Set(reflect.ValueOf(&True))
		}
	}
}

func setFileOperationCapability(capValue reflect.Value, operationType string) { // operationType should be a FileOp* const
	workspaceField := capValue.FieldByName(CapabilityWorkspace)
	if !workspaceField.IsValid() || !workspaceField.CanSet() {
		return
	}

	if workspaceField.IsNil() {
		workspace := &ServerCapabilitiesWorkspace{}
		workspaceField.Set(reflect.ValueOf(workspace))
	}

	fileOpsField := workspaceField.Elem().FieldByName(CapabilityFileOperations)
	if fileOpsField.IsNil() {
		fileOps := &ServerCapabilitiesWorkspaceFileOperations{}
		fileOpsField.Set(reflect.ValueOf(fileOps))
	}

	operationField := fileOpsField.Elem().FieldByName(operationType)
	if operationField.IsValid() && operationField.CanSet() {
		registrationOptions := &FileOperationRegistrationOptions{
			Filters: []FileOperationFilter{},
		}
		operationField.Set(reflect.ValueOf(registrationOptions))
	}
}
