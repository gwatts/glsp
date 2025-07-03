package protocol

import (
	"encoding/json"
	"errors"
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
	CustomRequest map[string]CustomRequestHandler

	initialized bool
	lock        sync.Mutex
}

type handlerInterface interface {
	handle(*glsp.Context, []byte) (any, error)
}

type HandlerFunc[P, R any] func(*glsp.Context, *P) (R, error)

// Implement the handlerInterface
func (h HandlerFunc[P, R]) handle(ctx *glsp.Context, params []byte) (any, error) {
	var p P
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	result, err := h(ctx, &p)
	if err != nil {
		return nil, err
	}

	// Handle the case where R is struct{} (void return)
	var zero R
	if any(zero) == any(struct{}{}) {
		return nil, nil
	}

	return result, nil
}

// Factory function for notification handlers (return only error)
func NewNotificationHandler[P any](fn func(*glsp.Context, *P) error) handlerInterface {
	return HandlerFunc[P, struct{}](func(ctx *glsp.Context, p *P) (struct{}, error) {
		return struct{}{}, fn(ctx, p)
	})
}

// Factory function for context-only handlers (no parameters)
func NewContextOnlyHandler(fn func(*glsp.Context) error) handlerInterface {
	return HandlerFunc[struct{}, struct{}](func(ctx *glsp.Context, _ *struct{}) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
}

// Factory function for handlers with specific return types - converts to any
func NewTypedHandler[P, R any](fn func(*glsp.Context, *P) (R, error)) handlerInterface {
	return HandlerFunc[P, any](func(ctx *glsp.Context, p *P) (any, error) {
		result, err := fn(ctx, p)
		if err != nil {
			return nil, err
		}
		return result, nil
	})
}

// ([glsp.Handler] interface)
func (h *Handler_316) Handle(context *glsp.Context) (r any, validMethod bool, validParams bool, err error) {
	if !h.IsInitialized() && (context.Method != MethodInitialize) {
		return nil, true, true, errors.New("server not initialized")
	}

	var handlers = map[Method]handlerInterface{
		// Base Protocol
		MethodCancelRequest: NewNotificationHandler(h.CancelRequest),
		MethodProgress:      NewNotificationHandler(h.Progress),
		MethodInitialize:    NewTypedHandler(h.Initialize),
		MethodInitialized:   NewNotificationHandler(h.Initialized),
		MethodShutdown:      NewContextOnlyHandler(h.Shutdown),
		MethodExit:          NewContextOnlyHandler(h.Exit),
		MethodLogTrace:      NewNotificationHandler(h.LogTrace),
		MethodSetTrace:      NewNotificationHandler(h.SetTrace),

		// Window
		MethodWindowWorkDoneProgressCancel: NewNotificationHandler(h.WindowWorkDoneProgressCancel),

		// Workspace
		MethodWorkspaceDidChangeWorkspaceFolders: NewNotificationHandler(h.WorkspaceDidChangeWorkspaceFolders),
		MethodWorkspaceDidChangeConfiguration:    NewNotificationHandler(h.WorkspaceDidChangeConfiguration),
		MethodWorkspaceDidChangeWatchedFiles:     NewNotificationHandler(h.WorkspaceDidChangeWatchedFiles),
		MethodWorkspaceSymbol:                    NewTypedHandler(h.WorkspaceSymbol),
		MethodWorkspaceExecuteCommand:            NewTypedHandler(h.WorkspaceExecuteCommand),
		MethodWorkspaceWillCreateFiles:           NewTypedHandler(h.WorkspaceWillCreateFiles),
		MethodWorkspaceDidCreateFiles:            NewNotificationHandler(h.WorkspaceDidCreateFiles),
		MethodWorkspaceWillRenameFiles:           NewTypedHandler(h.WorkspaceWillRenameFiles),
		MethodWorkspaceDidRenameFiles:            NewNotificationHandler(h.WorkspaceDidRenameFiles),
		MethodWorkspaceWillDeleteFiles:           NewTypedHandler(h.WorkspaceWillDeleteFiles),
		MethodWorkspaceDidDeleteFiles:            NewNotificationHandler(h.WorkspaceDidDeleteFiles),
		MethodWorkspaceSemanticTokensRefresh:     NewContextOnlyHandler(h.WorkspaceSemanticTokensRefresh),

		// Text Document Synchronization
		MethodTextDocumentDidOpen:           NewNotificationHandler(h.TextDocumentDidOpen),
		MethodTextDocumentDidChange:         NewNotificationHandler(h.TextDocumentDidChange),
		MethodTextDocumentWillSave:          NewNotificationHandler(h.TextDocumentWillSave),
		MethodTextDocumentWillSaveWaitUntil: NewTypedHandler(h.TextDocumentWillSaveWaitUntil),
		MethodTextDocumentDidSave:           NewNotificationHandler(h.TextDocumentDidSave),
		MethodTextDocumentDidClose:          NewNotificationHandler(h.TextDocumentDidClose),

		// Language Features
		MethodTextDocumentCompletion:              NewTypedHandler(h.TextDocumentCompletion),
		MethodCompletionItemResolve:               NewTypedHandler(h.CompletionItemResolve),
		MethodTextDocumentHover:                   NewTypedHandler(h.TextDocumentHover),
		MethodTextDocumentSignatureHelp:           NewTypedHandler(h.TextDocumentSignatureHelp),
		MethodTextDocumentDeclaration:             NewTypedHandler(h.TextDocumentDeclaration),
		MethodTextDocumentDefinition:              NewTypedHandler(h.TextDocumentDefinition),
		MethodTextDocumentTypeDefinition:          NewTypedHandler(h.TextDocumentTypeDefinition),
		MethodTextDocumentImplementation:          NewTypedHandler(h.TextDocumentImplementation),
		MethodTextDocumentReferences:              NewTypedHandler(h.TextDocumentReferences),
		MethodTextDocumentDocumentHighlight:       NewTypedHandler(h.TextDocumentDocumentHighlight),
		MethodTextDocumentDocumentSymbol:          NewTypedHandler(h.TextDocumentDocumentSymbol),
		MethodTextDocumentCodeAction:              NewTypedHandler(h.TextDocumentCodeAction),
		MethodCodeActionResolve:                   NewTypedHandler(h.CodeActionResolve),
		MethodTextDocumentCodeLens:                NewTypedHandler(h.TextDocumentCodeLens),
		MethodCodeLensResolve:                     NewTypedHandler(h.CodeLensResolve),
		MethodTextDocumentDocumentLink:            NewTypedHandler(h.TextDocumentDocumentLink),
		MethodDocumentLinkResolve:                 NewTypedHandler(h.DocumentLinkResolve),
		MethodTextDocumentColor:                   NewTypedHandler(h.TextDocumentColor),
		MethodTextDocumentColorPresentation:       NewTypedHandler(h.TextDocumentColorPresentation),
		MethodTextDocumentFormatting:              NewTypedHandler(h.TextDocumentFormatting),
		MethodTextDocumentRangeFormatting:         NewTypedHandler(h.TextDocumentRangeFormatting),
		MethodTextDocumentOnTypeFormatting:        NewTypedHandler(h.TextDocumentOnTypeFormatting),
		MethodTextDocumentRename:                  NewTypedHandler(h.TextDocumentRename),
		MethodTextDocumentPrepareRename:           NewTypedHandler(h.TextDocumentPrepareRename),
		MethodTextDocumentFoldingRange:            NewTypedHandler(h.TextDocumentFoldingRange),
		MethodTextDocumentSelectionRange:          NewTypedHandler(h.TextDocumentSelectionRange),
		MethodTextDocumentPrepareCallHierarchy:    NewTypedHandler(h.TextDocumentPrepareCallHierarchy),
		MethodCallHierarchyIncomingCalls:          NewTypedHandler(h.CallHierarchyIncomingCalls),
		MethodCallHierarchyOutgoingCalls:          NewTypedHandler(h.CallHierarchyOutgoingCalls),
		MethodTextDocumentSemanticTokensFull:      NewTypedHandler(h.TextDocumentSemanticTokensFull),
		MethodTextDocumentSemanticTokensFullDelta: NewTypedHandler(h.TextDocumentSemanticTokensFullDelta),
		MethodTextDocumentSemanticTokensRange:     NewTypedHandler(h.TextDocumentSemanticTokensRange),
		MethodTextDocumentLinkedEditingRange:      NewTypedHandler(h.TextDocumentLinkedEditingRange),
		MethodTextDocumentMoniker:                 NewTypedHandler(h.TextDocumentMoniker),
	}

	handler, exists := handlers[context.Method]
	if !exists {
		// Check custom handlers
		if h.CustomRequest != nil {
			if customHandler, ok := h.CustomRequest[context.Method]; ok && customHandler.Func != nil {
				validMethod = true
				if err = json.Unmarshal(context.Params, &customHandler.Params); err != nil {
					return nil, true, false, nil
				}
				validParams = true
				r, err = customHandler.Func(context, customHandler.Params)
				return r, validMethod, validParams, err
			}
		}
		return nil, false, false, nil
	}

	validMethod = true
	r, err = handler.handle(context, context.Params)
	if err != nil {
		// Check if it's an unmarshal error (invalid params) vs handler error
		var unmarshalErr *json.UnmarshalTypeError
		if errors.As(err, &unmarshalErr) {
			return nil, true, false, nil
		}
	}
	validParams = true

	// Special handling for Initialize method
	if context.Method == MethodInitialize && err == nil {
		h.SetInitialized(true)
	}

	return r, validMethod, validParams, err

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
