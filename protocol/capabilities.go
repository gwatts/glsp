package protocol

import (
	"reflect"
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
	if hasHandler(handlerValue, "TextDocumentDidOpen") || hasHandler(handlerValue, "TextDocumentDidClose") {
		setTextDocumentSyncOption(capValue, "OpenClose", &True)
	}

	if hasHandler(handlerValue, "TextDocumentDidChange") {
		value := TextDocumentSyncKindIncremental
		setTextDocumentSyncOption(capValue, "Change", &value)
	}

	if hasHandler(handlerValue, "TextDocumentWillSave") {
		setTextDocumentSyncOption(capValue, "WillSave", &True)
	}

	if hasHandler(handlerValue, "TextDocumentWillSaveWaitUntil") {
		setTextDocumentSyncOption(capValue, "WillSaveWaitUntil", &True)
	}

	if hasHandler(handlerValue, "TextDocumentDidSave") {
		setTextDocumentSyncOption(capValue, "Save", &True)
	}

	// Other capabilities
	if hasHandler(handlerValue, "TextDocumentCompletion") {
		setCapabilityField(capValue, "CompletionProvider", &CompletionOptions{})
	}

	if hasHandler(handlerValue, "TextDocumentHover") {
		setCapabilityField(capValue, "HoverProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentSignatureHelp") {
		setCapabilityField(capValue, "SignatureHelpProvider", &SignatureHelpOptions{})
	}

	if hasHandler(handlerValue, "TextDocumentDeclaration") {
		setCapabilityField(capValue, "DeclarationProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentDefinition") {
		setCapabilityField(capValue, "DefinitionProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentTypeDefinition") {
		setCapabilityField(capValue, "TypeDefinitionProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentImplementation") {
		setCapabilityField(capValue, "ImplementationProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentReferences") {
		setCapabilityField(capValue, "ReferencesProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentDocumentHighlight") {
		setCapabilityField(capValue, "DocumentHighlightProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentDocumentSymbol") {
		setCapabilityField(capValue, "DocumentSymbolProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentCodeAction") {
		setCapabilityField(capValue, "CodeActionProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentCodeLens") {
		setCapabilityField(capValue, "CodeLensProvider", &CodeLensOptions{})
	}

	if hasHandler(handlerValue, "TextDocumentDocumentLink") {
		setCapabilityField(capValue, "DocumentLinkProvider", &DocumentLinkOptions{})
	}

	if hasHandler(handlerValue, "TextDocumentDocumentColor") {
		setCapabilityField(capValue, "ColorProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentFormatting") {
		setCapabilityField(capValue, "DocumentFormattingProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentRangeFormatting") {
		setCapabilityField(capValue, "DocumentRangeFormattingProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentOnTypeFormatting") {
		setCapabilityField(capValue, "DocumentOnTypeFormattingProvider", &DocumentOnTypeFormattingOptions{})
	}

	if hasHandler(handlerValue, "TextDocumentRename") {
		setCapabilityField(capValue, "RenameProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentFoldingRange") {
		setCapabilityField(capValue, "FoldingRangeProvider", &True)
	}

	if hasHandler(handlerValue, "WorkspaceExecuteCommand") {
		setCapabilityField(capValue, "ExecuteCommandProvider", &ExecuteCommandOptions{})
	}

	if hasHandler(handlerValue, "TextDocumentSelectionRange") {
		setCapabilityField(capValue, "SelectionRangeProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentLinkedEditingRange") {
		setCapabilityField(capValue, "LinkedEditingRangeProvider", &True)
	}

	if hasHandler(handlerValue, "TextDocumentPrepareCallHierarchy") {
		setCapabilityField(capValue, "CallHierarchyProvider", &True)
	}

	// Semantic Tokens
	if hasHandler(handlerValue, "TextDocumentSemanticTokensFull") {
		setSemanticTokensOption(capValue, handlerValue)
	}

	if hasHandler(handlerValue, "TextDocumentSemanticTokensRange") {
		setSemanticTokensRangeOption(capValue)
	}

	if hasHandler(handlerValue, "TextDocumentMoniker") {
		setCapabilityField(capValue, "MonikerProvider", &True)
	}

	if hasHandler(handlerValue, "WorkspaceSymbol") {
		setCapabilityField(capValue, "WorkspaceSymbolProvider", &True)
	}

	// File Operations
	if hasHandler(handlerValue, "WorkspaceDidCreateFiles") {
		setFileOperationCapability(capValue, "DidCreate")
	}

	if hasHandler(handlerValue, "WorkspaceWillCreateFiles") {
		setFileOperationCapability(capValue, "WillCreate")
	}

	if hasHandler(handlerValue, "WorkspaceDidRenameFiles") {
		setCapabilityField(capValue, "RenameProvider", &True)
		setFileOperationCapability(capValue, "DidRename")
	}

	if hasHandler(handlerValue, "WorkspaceWillRenameFiles") {
		setCapabilityField(capValue, "RenameProvider", &True)
		setFileOperationCapability(capValue, "WillRename")
	}

	if hasHandler(handlerValue, "WorkspaceDidDeleteFiles") {
		setFileOperationCapability(capValue, "DidDelete")
	}

	if hasHandler(handlerValue, "WorkspaceWillDeleteFiles") {
		setFileOperationCapability(capValue, "WillDelete")
	}

	// LSP 3.17 specific
	if hasHandler(handlerValue, "TextDocumentDiagnostic") {
		if field := capValue.FieldByName("DiagnosticProvider"); field.IsValid() && field.CanSet() {
			diagnosticOptions := DiagnosticOptions{
				InterFileDependencies: true,
				WorkspaceDiagnostics:  false,
			}
			field.Set(reflect.ValueOf(diagnosticOptions))
		}
	}

	return capabilities
}

func hasHandler(handlerValue reflect.Value, fieldName string) bool {
	field := handlerValue.FieldByName(fieldName)
	return field.IsValid() && !field.IsNil()
}

func setCapabilityField(capValue reflect.Value, fieldName string, value any) {
	field := capValue.FieldByName(fieldName)
	if field.IsValid() && field.CanSet() {
		field.Set(reflect.ValueOf(value))
	}
}

func setTextDocumentSyncOption(capValue reflect.Value, optionName string, value any) {
	syncField := capValue.FieldByName("TextDocumentSync")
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
	providerField := capValue.FieldByName("SemanticTokensProvider")
	if !providerField.IsValid() || !providerField.CanSet() {
		return
	}

	if providerField.Kind() == reflect.Interface {
		if providerField.IsNil() || providerField.Elem().Type().Name() != "SemanticTokensOptions" {
			semanticOptions := &SemanticTokensOptions{}
			providerField.Set(reflect.ValueOf(semanticOptions))
		}

		semanticStruct := providerField.Elem().Elem()
		fullField := semanticStruct.FieldByName("Full")

		if hasHandler(handlerValue, "TextDocumentSemanticTokensFullDelta") {
			delta := &SemanticDelta{Delta: &True}
			fullField.Set(reflect.ValueOf(delta))
		} else {
			fullField.Set(reflect.ValueOf(&True))
		}
	}
}

func setSemanticTokensRangeOption(capValue reflect.Value) {
	providerField := capValue.FieldByName("SemanticTokensProvider")
	if !providerField.IsValid() || !providerField.CanSet() {
		return
	}

	if providerField.Kind() == reflect.Interface {
		if providerField.IsNil() || providerField.Elem().Type().Name() != "SemanticTokensOptions" {
			semanticOptions := &SemanticTokensOptions{}
			providerField.Set(reflect.ValueOf(semanticOptions))
		}

		semanticStruct := providerField.Elem().Elem()
		rangeField := semanticStruct.FieldByName("Range")
		if rangeField.IsValid() && rangeField.CanSet() {
			rangeField.Set(reflect.ValueOf(&True))
		}
	}
}

func setFileOperationCapability(capValue reflect.Value, operationType string) {
	workspaceField := capValue.FieldByName("Workspace")
	if !workspaceField.IsValid() || !workspaceField.CanSet() {
		return
	}

	if workspaceField.IsNil() {
		workspace := &ServerCapabilitiesWorkspace{}
		workspaceField.Set(reflect.ValueOf(workspace))
	}

	fileOpsField := workspaceField.Elem().FieldByName("FileOperations")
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
