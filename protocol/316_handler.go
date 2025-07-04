package protocol

import (
	"sync"

	"github.com/tliron/glsp"
)

type Handler_316 struct {
	// Base Protocol
	CancelRequest CancelRequestFunc
	Progress      ProgressFunc

	// General Messages
	Initialize  InitializeFunc[InitializeParams_316, InitializeResult_316]
	Initialized InitializedFunc
	Shutdown    ShutdownFunc
	Exit        ExitFunc
	LogTrace    LogTraceFunc
	SetTrace    SetTraceFunc

	// Window
	WindowWorkDoneProgressCancel WindowWorkDoneProgressCancelFunc

	// Workspace
	WorkspaceDidChangeWorkspaceFolders WorkspaceDidChangeWorkspaceFoldersFunc
	WorkspaceDidChangeConfiguration    WorkspaceDidChangeConfigurationFunc
	WorkspaceDidChangeWatchedFiles     WorkspaceDidChangeWatchedFilesFunc
	WorkspaceSymbol                    WorkspaceSymbolFunc
	WorkspaceExecuteCommand            WorkspaceExecuteCommandFunc
	WorkspaceWillCreateFiles           WorkspaceWillCreateFilesFunc
	WorkspaceDidCreateFiles            WorkspaceDidCreateFilesFunc
	WorkspaceWillRenameFiles           WorkspaceWillRenameFilesFunc
	WorkspaceDidRenameFiles            WorkspaceDidRenameFilesFunc
	WorkspaceWillDeleteFiles           WorkspaceWillDeleteFilesFunc
	WorkspaceDidDeleteFiles            WorkspaceDidDeleteFilesFunc
	WorkspaceSemanticTokensRefresh     WorkspaceSemanticTokensRefreshFunc

	// Text Document Synchronization
	TextDocumentDidOpen           TextDocumentDidOpenFunc
	TextDocumentDidChange         TextDocumentDidChangeFunc
	TextDocumentWillSave          TextDocumentWillSaveFunc
	TextDocumentWillSaveWaitUntil TextDocumentWillSaveWaitUntilFunc
	TextDocumentDidSave           TextDocumentDidSaveFunc
	TextDocumentDidClose          TextDocumentDidCloseFunc

	// Language Features
	TextDocumentCompletion              TextDocumentCompletionFunc
	CompletionItemResolve               CompletionItemResolveFunc
	TextDocumentHover                   TextDocumentHoverFunc
	TextDocumentSignatureHelp           TextDocumentSignatureHelpFunc
	TextDocumentDeclaration             TextDocumentDeclarationFunc
	TextDocumentDefinition              TextDocumentDefinitionFunc
	TextDocumentTypeDefinition          TextDocumentTypeDefinitionFunc
	TextDocumentImplementation          TextDocumentImplementationFunc
	TextDocumentReferences              TextDocumentReferencesFunc
	TextDocumentDocumentHighlight       TextDocumentDocumentHighlightFunc
	TextDocumentDocumentSymbol          TextDocumentDocumentSymbolFunc
	TextDocumentCodeAction              TextDocumentCodeActionFunc
	CodeActionResolve                   CodeActionResolveFunc
	TextDocumentCodeLens                TextDocumentCodeLensFunc
	CodeLensResolve                     CodeLensResolveFunc
	TextDocumentDocumentLink            TextDocumentDocumentLinkFunc
	DocumentLinkResolve                 DocumentLinkResolveFunc
	TextDocumentColor                   TextDocumentColorFunc
	TextDocumentColorPresentation       TextDocumentColorPresentationFunc
	TextDocumentFormatting              TextDocumentFormattingFunc
	TextDocumentRangeFormatting         TextDocumentRangeFormattingFunc
	TextDocumentOnTypeFormatting        TextDocumentOnTypeFormattingFunc
	TextDocumentRename                  TextDocumentRenameFunc
	TextDocumentPrepareRename           TextDocumentPrepareRenameFunc
	TextDocumentFoldingRange            TextDocumentFoldingRangeFunc
	TextDocumentSelectionRange          TextDocumentSelectionRangeFunc
	TextDocumentPrepareCallHierarchy    TextDocumentPrepareCallHierarchyFunc
	CallHierarchyIncomingCalls          CallHierarchyIncomingCallsFunc
	CallHierarchyOutgoingCalls          CallHierarchyOutgoingCallsFunc
	TextDocumentSemanticTokensFull      TextDocumentSemanticTokensFullFunc
	TextDocumentSemanticTokensFullDelta TextDocumentSemanticTokensFullDeltaFunc
	TextDocumentSemanticTokensRange     TextDocumentSemanticTokensRangeFunc
	TextDocumentLinkedEditingRange      TextDocumentLinkedEditingRangeFunc
	TextDocumentMoniker                 TextDocumentMonikerFunc

	// Custom Request/Notification
	CustomMethod map[string]CustomMethodHandler

	initialized bool
	lock        sync.Mutex
}

func (h *Handler_316) GetMethodMap() map[Method]glsp.HandlerInterface {

	return map[Method]glsp.HandlerInterface{
		// Base Protocol
		MethodCancelRequest: glsp.NewNotificationHandler(h.CancelRequest),
		MethodProgress:      glsp.NewNotificationHandler(h.Progress),
		MethodInitialize:    glsp.NewTypedHandler(h.Initialize),
		MethodInitialized:   glsp.NewNotificationHandler(h.Initialized),
		MethodShutdown:      glsp.NewContextOnlyHandler(h.Shutdown),
		MethodExit:          glsp.NewContextOnlyHandler(h.Exit),
		MethodLogTrace:      glsp.NewNotificationHandler(h.LogTrace),
		MethodSetTrace:      glsp.NewNotificationHandler(h.SetTrace),

		// Window
		MethodWindowWorkDoneProgressCancel: glsp.NewNotificationHandler(h.WindowWorkDoneProgressCancel),

		// Workspace
		MethodWorkspaceDidChangeWorkspaceFolders: glsp.NewNotificationHandler(h.WorkspaceDidChangeWorkspaceFolders),
		MethodWorkspaceDidChangeConfiguration:    glsp.NewNotificationHandler(h.WorkspaceDidChangeConfiguration),
		MethodWorkspaceDidChangeWatchedFiles:     glsp.NewNotificationHandler(h.WorkspaceDidChangeWatchedFiles),
		MethodWorkspaceSymbol:                    glsp.NewTypedHandler(h.WorkspaceSymbol),
		MethodWorkspaceExecuteCommand:            glsp.NewTypedHandler(h.WorkspaceExecuteCommand),
		MethodWorkspaceWillCreateFiles:           glsp.NewTypedHandler(h.WorkspaceWillCreateFiles),
		MethodWorkspaceDidCreateFiles:            glsp.NewNotificationHandler(h.WorkspaceDidCreateFiles),
		MethodWorkspaceWillRenameFiles:           glsp.NewTypedHandler(h.WorkspaceWillRenameFiles),
		MethodWorkspaceDidRenameFiles:            glsp.NewNotificationHandler(h.WorkspaceDidRenameFiles),
		MethodWorkspaceWillDeleteFiles:           glsp.NewTypedHandler(h.WorkspaceWillDeleteFiles),
		MethodWorkspaceDidDeleteFiles:            glsp.NewNotificationHandler(h.WorkspaceDidDeleteFiles),
		MethodWorkspaceSemanticTokensRefresh:     glsp.NewContextOnlyHandler(h.WorkspaceSemanticTokensRefresh),

		// Text Document Synchronization
		MethodTextDocumentDidOpen:           glsp.NewNotificationHandler(h.TextDocumentDidOpen),
		MethodTextDocumentDidChange:         glsp.NewNotificationHandler(h.TextDocumentDidChange),
		MethodTextDocumentWillSave:          glsp.NewNotificationHandler(h.TextDocumentWillSave),
		MethodTextDocumentWillSaveWaitUntil: glsp.NewTypedHandler(h.TextDocumentWillSaveWaitUntil),
		MethodTextDocumentDidSave:           glsp.NewNotificationHandler(h.TextDocumentDidSave),
		MethodTextDocumentDidClose:          glsp.NewNotificationHandler(h.TextDocumentDidClose),

		// Language Features
		MethodTextDocumentCompletion:              glsp.NewTypedHandler(h.TextDocumentCompletion),
		MethodCompletionItemResolve:               glsp.NewTypedHandler(h.CompletionItemResolve),
		MethodTextDocumentHover:                   glsp.NewTypedHandler(h.TextDocumentHover),
		MethodTextDocumentSignatureHelp:           glsp.NewTypedHandler(h.TextDocumentSignatureHelp),
		MethodTextDocumentDeclaration:             glsp.NewTypedHandler(h.TextDocumentDeclaration),
		MethodTextDocumentDefinition:              glsp.NewTypedHandler(h.TextDocumentDefinition),
		MethodTextDocumentTypeDefinition:          glsp.NewTypedHandler(h.TextDocumentTypeDefinition),
		MethodTextDocumentImplementation:          glsp.NewTypedHandler(h.TextDocumentImplementation),
		MethodTextDocumentReferences:              glsp.NewTypedHandler(h.TextDocumentReferences),
		MethodTextDocumentDocumentHighlight:       glsp.NewTypedHandler(h.TextDocumentDocumentHighlight),
		MethodTextDocumentDocumentSymbol:          glsp.NewTypedHandler(h.TextDocumentDocumentSymbol),
		MethodTextDocumentCodeAction:              glsp.NewTypedHandler(h.TextDocumentCodeAction),
		MethodCodeActionResolve:                   glsp.NewTypedHandler(h.CodeActionResolve),
		MethodTextDocumentCodeLens:                glsp.NewTypedHandler(h.TextDocumentCodeLens),
		MethodCodeLensResolve:                     glsp.NewTypedHandler(h.CodeLensResolve),
		MethodTextDocumentDocumentLink:            glsp.NewTypedHandler(h.TextDocumentDocumentLink),
		MethodDocumentLinkResolve:                 glsp.NewTypedHandler(h.DocumentLinkResolve),
		MethodTextDocumentColor:                   glsp.NewTypedHandler(h.TextDocumentColor),
		MethodTextDocumentColorPresentation:       glsp.NewTypedHandler(h.TextDocumentColorPresentation),
		MethodTextDocumentFormatting:              glsp.NewTypedHandler(h.TextDocumentFormatting),
		MethodTextDocumentRangeFormatting:         glsp.NewTypedHandler(h.TextDocumentRangeFormatting),
		MethodTextDocumentOnTypeFormatting:        glsp.NewTypedHandler(h.TextDocumentOnTypeFormatting),
		MethodTextDocumentRename:                  glsp.NewTypedHandler(h.TextDocumentRename),
		MethodTextDocumentPrepareRename:           glsp.NewTypedHandler(h.TextDocumentPrepareRename),
		MethodTextDocumentFoldingRange:            glsp.NewTypedHandler(h.TextDocumentFoldingRange),
		MethodTextDocumentSelectionRange:          glsp.NewTypedHandler(h.TextDocumentSelectionRange),
		MethodTextDocumentPrepareCallHierarchy:    glsp.NewTypedHandler(h.TextDocumentPrepareCallHierarchy),
		MethodCallHierarchyIncomingCalls:          glsp.NewTypedHandler(h.CallHierarchyIncomingCalls),
		MethodCallHierarchyOutgoingCalls:          glsp.NewTypedHandler(h.CallHierarchyOutgoingCalls),
		MethodTextDocumentSemanticTokensFull:      glsp.NewTypedHandler(h.TextDocumentSemanticTokensFull),
		MethodTextDocumentSemanticTokensFullDelta: glsp.NewTypedHandler(h.TextDocumentSemanticTokensFullDelta),
		MethodTextDocumentSemanticTokensRange:     glsp.NewTypedHandler(h.TextDocumentSemanticTokensRange),
		MethodTextDocumentLinkedEditingRange:      glsp.NewTypedHandler(h.TextDocumentLinkedEditingRange),
		MethodTextDocumentMoniker:                 glsp.NewTypedHandler(h.TextDocumentMoniker),
	}
}

func (h *Handler_316) GetCustomMethods() map[string]glsp.HandlerInterface {
	var customMethods = make(map[string]glsp.HandlerInterface)
	for method, handler := range h.CustomMethod {
		customMethods[method] = glsp.NewCustomHandler(handler.Func)
	}
	return customMethods
}

func (h *Handler_316) IsInitialized() bool {
	h.lock.Lock()
	defer h.lock.Unlock()
	return h.initialized
}

func (h *Handler_316) SetInitialized(initialized bool) {
	h.lock.Lock()
	defer h.lock.Unlock()
	h.initialized = initialized
}

func (h *Handler_316) CreateServerCapabilities() ServerCapabilities_316 {
	var capabilities ServerCapabilities_316

	if (h.TextDocumentDidOpen != nil) || (h.TextDocumentDidClose != nil) {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).OpenClose = &True
	}

	if h.TextDocumentDidChange != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		// This can be overriden to TextDocumentSyncKindFull
		value := TextDocumentSyncKindIncremental
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).Change = &value
	}

	if h.TextDocumentWillSave != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).WillSave = &True
	}

	if h.TextDocumentWillSaveWaitUntil != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).WillSaveWaitUntil = &True
	}

	if h.TextDocumentDidSave != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).Save = &True
	}

	if h.TextDocumentCompletion != nil {
		capabilities.CompletionProvider = &CompletionOptions{}
	}

	if h.TextDocumentHover != nil {
		capabilities.HoverProvider = true
	}

	if h.TextDocumentSignatureHelp != nil {
		capabilities.SignatureHelpProvider = &SignatureHelpOptions{}
	}
	if h.TextDocumentDeclaration != nil {
		capabilities.DeclarationProvider = true
	}

	if h.TextDocumentDefinition != nil {
		capabilities.DefinitionProvider = true
	}

	if h.TextDocumentTypeDefinition != nil {
		capabilities.TypeDefinitionProvider = true
	}

	if h.TextDocumentImplementation != nil {
		capabilities.ImplementationProvider = true
	}

	if h.TextDocumentReferences != nil {
		capabilities.ReferencesProvider = true
	}

	if h.TextDocumentDocumentHighlight != nil {
		capabilities.DocumentHighlightProvider = true
	}

	if h.TextDocumentDocumentSymbol != nil {
		capabilities.DocumentSymbolProvider = true
	}

	if h.TextDocumentCodeAction != nil {
		capabilities.CodeActionProvider = true
	}

	if h.TextDocumentCodeLens != nil {
		capabilities.CodeLensProvider = &CodeLensOptions{}
	}

	if h.TextDocumentDocumentLink != nil {
		capabilities.DocumentLinkProvider = &DocumentLinkOptions{}
	}

	if h.TextDocumentColor != nil {
		capabilities.ColorProvider = true
	}

	if h.TextDocumentFormatting != nil {
		capabilities.DocumentFormattingProvider = true
	}

	if h.TextDocumentRangeFormatting != nil {
		capabilities.DocumentRangeFormattingProvider = true
	}

	if h.TextDocumentOnTypeFormatting != nil {
		capabilities.DocumentOnTypeFormattingProvider = &DocumentOnTypeFormattingOptions{}
	}

	if h.TextDocumentRename != nil {
		capabilities.RenameProvider = true
	}

	if h.TextDocumentFoldingRange != nil {
		capabilities.FoldingRangeProvider = true
	}

	if h.WorkspaceExecuteCommand != nil {
		capabilities.ExecuteCommandProvider = &ExecuteCommandOptions{}
	}

	if h.TextDocumentSelectionRange != nil {
		capabilities.SelectionRangeProvider = true
	}

	if h.TextDocumentLinkedEditingRange != nil {
		capabilities.LinkedEditingRangeProvider = true
	}

	if h.TextDocumentPrepareCallHierarchy != nil {
		capabilities.CallHierarchyProvider = true
	}

	if h.TextDocumentSemanticTokensFull != nil {
		if _, ok := capabilities.SemanticTokensProvider.(*SemanticTokensOptions); !ok {
			capabilities.SemanticTokensProvider = &SemanticTokensOptions{}
		}
		if h.TextDocumentSemanticTokensFullDelta != nil {
			capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full = &SemanticDelta{}
			capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full.(*SemanticDelta).Delta = &True
		} else {
			capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full = true
		}
	}

	if h.TextDocumentSemanticTokensRange != nil {
		if _, ok := capabilities.SemanticTokensProvider.(*SemanticTokensOptions); !ok {
			capabilities.SemanticTokensProvider = &SemanticTokensOptions{}
		}
		capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Range = true
	}

	// TODO: self.TextDocumentSemanticTokensRefresh?

	if h.TextDocumentMoniker != nil {
		capabilities.MonikerProvider = true
	}

	if h.WorkspaceSymbol != nil {
		capabilities.WorkspaceSymbolProvider = true
	}

	if h.WorkspaceDidCreateFiles != nil {
		if capabilities.Workspace == nil {
			capabilities.Workspace = &ServerCapabilitiesWorkspace{}
		}
		if capabilities.Workspace.FileOperations == nil {
			capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
		}
		capabilities.Workspace.FileOperations.DidCreate = &FileOperationRegistrationOptions{
			Filters: []FileOperationFilter{},
		}
	}

	if h.WorkspaceWillCreateFiles != nil {
		if capabilities.Workspace == nil {
			capabilities.Workspace = &ServerCapabilitiesWorkspace{}
		}
		if capabilities.Workspace.FileOperations == nil {
			capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
		}
		capabilities.Workspace.FileOperations.WillCreate = &FileOperationRegistrationOptions{
			Filters: []FileOperationFilter{},
		}
	}

	if h.WorkspaceDidRenameFiles != nil {
		capabilities.RenameProvider = true
		if capabilities.Workspace == nil {
			capabilities.Workspace = &ServerCapabilitiesWorkspace{}
		}
		if capabilities.Workspace.FileOperations == nil {
			capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
		}
		capabilities.Workspace.FileOperations.DidRename = &FileOperationRegistrationOptions{
			Filters: []FileOperationFilter{},
		}
	}

	if h.WorkspaceWillRenameFiles != nil {
		capabilities.RenameProvider = true
		if capabilities.Workspace == nil {
			capabilities.Workspace = &ServerCapabilitiesWorkspace{}
		}
		if capabilities.Workspace.FileOperations == nil {
			capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
		}
		capabilities.Workspace.FileOperations.WillRename = &FileOperationRegistrationOptions{
			Filters: []FileOperationFilter{},
		}
	}

	if h.WorkspaceDidDeleteFiles != nil {
		if capabilities.Workspace == nil {
			capabilities.Workspace = &ServerCapabilitiesWorkspace{}
		}
		if capabilities.Workspace.FileOperations == nil {
			capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
		}
		capabilities.Workspace.FileOperations.DidDelete = &FileOperationRegistrationOptions{
			Filters: []FileOperationFilter{},
		}
	}

	if h.WorkspaceWillDeleteFiles != nil {
		if capabilities.Workspace == nil {
			capabilities.Workspace = &ServerCapabilitiesWorkspace{}
		}
		if capabilities.Workspace.FileOperations == nil {
			capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
		}
		capabilities.Workspace.FileOperations.WillDelete = &FileOperationRegistrationOptions{
			Filters: []FileOperationFilter{},
		}
	}

	return capabilities
}

func (h *Handler_316) GetVersion() glsp.LspProtocolVersion {
	return glsp.Protocol_3_16
}
