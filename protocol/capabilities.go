package protocol

func (h *Handler_316) CreateServerCapabilities() ServerCapabilities {
	var capabilities ServerCapabilities

	if (h.TextDocumentDidOpen != nil) || (h.TextDocumentDidClose != nil) {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).OpenClose = true
	}

	if h.TextDocumentDidChange != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		// This can be overriden to TextDocumentSyncKindFull
		value := Incremental
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).Change = value
	}

	if h.TextDocumentWillSave != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).WillSave = true
	}

	if h.TextDocumentWillSaveWaitUntil != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).WillSaveWaitUntil = true
	}

	if h.TextDocumentDidSave != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).Save = &SaveOptions{IncludeText: true}
	}

	if h.TextDocumentCompletion != nil {
		capabilities.CompletionProvider = &CompletionOptions{}
	}

	if h.TextDocumentHover != nil {
		capabilities.HoverProvider = &Or_ServerCapabilities_hoverProvider{Value: true}
	}

	if h.TextDocumentSignatureHelp != nil {
		capabilities.SignatureHelpProvider = &SignatureHelpOptions{}
	}

	if h.TextDocumentDeclaration != nil {
		capabilities.DeclarationProvider = &Or_ServerCapabilities_declarationProvider{Value: true}
	}

	if h.TextDocumentDefinition != nil {
		capabilities.DefinitionProvider = &Or_ServerCapabilities_definitionProvider{Value: true}
	}

	if h.TextDocumentTypeDefinition != nil {
		capabilities.TypeDefinitionProvider = &Or_ServerCapabilities_typeDefinitionProvider{Value: true}
	}

	if h.TextDocumentImplementation != nil {
		capabilities.ImplementationProvider = &Or_ServerCapabilities_implementationProvider{Value: true}
	}

	if h.TextDocumentReferences != nil {
		capabilities.ReferencesProvider = &Or_ServerCapabilities_referencesProvider{Value: true}
	}

	if h.TextDocumentDocumentHighlight != nil {
		capabilities.DocumentHighlightProvider = &Or_ServerCapabilities_documentHighlightProvider{Value: true}
	}

	if h.TextDocumentDocumentSymbol != nil {
		capabilities.DocumentSymbolProvider = &Or_ServerCapabilities_documentSymbolProvider{Value: true}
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

	if h.TextDocumentDocumentColor != nil {
		capabilities.ColorProvider = &Or_ServerCapabilities_colorProvider{Value: true}
	}

	if h.TextDocumentFormatting != nil {
		capabilities.DocumentFormattingProvider = &Or_ServerCapabilities_documentFormattingProvider{Value: true}
	}

	if h.TextDocumentRangeFormatting != nil {
		capabilities.DocumentRangeFormattingProvider = &Or_ServerCapabilities_documentRangeFormattingProvider{Value: true}
	}

	if h.TextDocumentOnTypeFormatting != nil {
		capabilities.DocumentOnTypeFormattingProvider = &DocumentOnTypeFormattingOptions{}
	}

	if h.TextDocumentRename != nil {
		capabilities.RenameProvider = true
	}

	if h.TextDocumentFoldingRange != nil {
		capabilities.FoldingRangeProvider = &Or_ServerCapabilities_foldingRangeProvider{Value: true}
	}

	if h.WorkspaceExecuteCommand != nil {
		capabilities.ExecuteCommandProvider = &ExecuteCommandOptions{}
	}

	if h.TextDocumentSelectionRange != nil {
		capabilities.SelectionRangeProvider = &Or_ServerCapabilities_selectionRangeProvider{Value: true}
	}

	if h.TextDocumentLinkedEditingRange != nil {
		capabilities.LinkedEditingRangeProvider = &Or_ServerCapabilities_linkedEditingRangeProvider{Value: true}
	}

	if h.TextDocumentPrepareCallHierarchy != nil {
		capabilities.CallHierarchyProvider = &Or_ServerCapabilities_callHierarchyProvider{Value: true}
	}

	if h.TextDocumentSemanticTokensFull != nil {
		if _, ok := capabilities.SemanticTokensProvider.(*SemanticTokensOptions); !ok {
			capabilities.SemanticTokensProvider = &SemanticTokensOptions{}
		}
		// if self.TextDocumentSemanticTokensFullDelta != nil {
		// 	capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full = &SemanticDelta{}
		// 	capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full.(*SemanticDelta).Delta = &True
		// } else {
		// 	capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full = &Or_SemanticTokensOptions_full{Value: true}
		// }
	}

	if h.TextDocumentSemanticTokensRange != nil {
		if _, ok := capabilities.SemanticTokensProvider.(*SemanticTokensOptions); !ok {
			capabilities.SemanticTokensProvider = &SemanticTokensOptions{}
		}
		capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Range = &Or_SemanticTokensOptions_range{Value: true}
	}

	// TODO: self.TextDocumentSemanticTokensRefresh?

	if h.TextDocumentMoniker != nil {
		capabilities.MonikerProvider = &Or_ServerCapabilities_monikerProvider{Value: true}
	}

	if h.WorkspaceSymbol != nil {
		capabilities.WorkspaceSymbolProvider = &Or_ServerCapabilities_workspaceSymbolProvider{Value: true}
	}
	//
	// if self.WorkspaceDidCreateFiles != nil {
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.DidCreate = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }
	//
	// if self.WorkspaceWillCreateFiles != nil {
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.WillCreate = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }
	//
	// if self.WorkspaceDidRenameFiles != nil {
	// 	capabilities.RenameProvider = true
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.DidRename = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }
	//
	// if self.WorkspaceWillRenameFiles != nil {
	// 	capabilities.RenameProvider = true
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.WillRename = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }

	// if self.WorkspaceDidDeleteFiles != nil {
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.DidDelete = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }

	// if self.WorkspaceWillDeleteFiles != nil {
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.WillDelete = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }

	return capabilities
}


func (h *Handler_317) CreateServerCapabilities() ServerCapabilities {
	var capabilities ServerCapabilities

	if (h.TextDocumentDidOpen != nil) || (h.TextDocumentDidClose != nil) {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).OpenClose = true
	}

	if h.TextDocumentDidChange != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		// This can be overriden to TextDocumentSyncKindFull
		value := Incremental
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).Change = value
	}

	if h.TextDocumentWillSave != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).WillSave = true
	}

	if h.TextDocumentWillSaveWaitUntil != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).WillSaveWaitUntil = true
	}

	if h.TextDocumentDidSave != nil {
		if _, ok := capabilities.TextDocumentSync.(*TextDocumentSyncOptions); !ok {
			capabilities.TextDocumentSync = &TextDocumentSyncOptions{}
		}
		capabilities.TextDocumentSync.(*TextDocumentSyncOptions).Save = &SaveOptions{IncludeText: true}
	}

	if h.TextDocumentCompletion != nil {
		capabilities.CompletionProvider = &CompletionOptions{}
	}

	if h.TextDocumentHover != nil {
		capabilities.HoverProvider = &Or_ServerCapabilities_hoverProvider{Value: true}
	}

	if h.TextDocumentSignatureHelp != nil {
		capabilities.SignatureHelpProvider = &SignatureHelpOptions{}
	}

	if h.TextDocumentDeclaration != nil {
		capabilities.DeclarationProvider = &Or_ServerCapabilities_declarationProvider{Value: true}
	}

	if h.TextDocumentDefinition != nil {
		capabilities.DefinitionProvider = &Or_ServerCapabilities_definitionProvider{Value: true}
	}

	if h.TextDocumentTypeDefinition != nil {
		capabilities.TypeDefinitionProvider = &Or_ServerCapabilities_typeDefinitionProvider{Value: true}
	}

	if h.TextDocumentImplementation != nil {
		capabilities.ImplementationProvider = &Or_ServerCapabilities_implementationProvider{Value: true}
	}

	if h.TextDocumentReferences != nil {
		capabilities.ReferencesProvider = &Or_ServerCapabilities_referencesProvider{Value: true}
	}

	if h.TextDocumentDocumentHighlight != nil {
		capabilities.DocumentHighlightProvider = &Or_ServerCapabilities_documentHighlightProvider{Value: true}
	}

	if h.TextDocumentDocumentSymbol != nil {
		capabilities.DocumentSymbolProvider = &Or_ServerCapabilities_documentSymbolProvider{Value: true}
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

	if h.TextDocumentDocumentColor != nil {
		capabilities.ColorProvider = &Or_ServerCapabilities_colorProvider{Value: true}
	}

	if h.TextDocumentFormatting != nil {
		capabilities.DocumentFormattingProvider = &Or_ServerCapabilities_documentFormattingProvider{Value: true}
	}

	if h.TextDocumentRangeFormatting != nil {
		capabilities.DocumentRangeFormattingProvider = &Or_ServerCapabilities_documentRangeFormattingProvider{Value: true}
	}

	if h.TextDocumentOnTypeFormatting != nil {
		capabilities.DocumentOnTypeFormattingProvider = &DocumentOnTypeFormattingOptions{}
	}

	if h.TextDocumentRename != nil {
		capabilities.RenameProvider = true
	}

	if h.TextDocumentFoldingRange != nil {
		capabilities.FoldingRangeProvider = &Or_ServerCapabilities_foldingRangeProvider{Value: true}
	}

	if h.WorkspaceExecuteCommand != nil {
		capabilities.ExecuteCommandProvider = &ExecuteCommandOptions{}
	}

	if h.TextDocumentSelectionRange != nil {
		capabilities.SelectionRangeProvider = &Or_ServerCapabilities_selectionRangeProvider{Value: true}
	}

	if h.TextDocumentLinkedEditingRange != nil {
		capabilities.LinkedEditingRangeProvider = &Or_ServerCapabilities_linkedEditingRangeProvider{Value: true}
	}

	if h.TextDocumentPrepareCallHierarchy != nil {
		capabilities.CallHierarchyProvider = &Or_ServerCapabilities_callHierarchyProvider{Value: true}
	}

	if h.TextDocumentSemanticTokensFull != nil {
		if _, ok := capabilities.SemanticTokensProvider.(*SemanticTokensOptions); !ok {
			capabilities.SemanticTokensProvider = &SemanticTokensOptions{}
		}
		// if self.TextDocumentSemanticTokensFullDelta != nil {
		// 	capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full = &SemanticDelta{}
		// 	capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full.(*SemanticDelta).Delta = &True
		// } else {
		// 	capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Full = &Or_SemanticTokensOptions_full{Value: true}
		// }
	}

	if h.TextDocumentSemanticTokensRange != nil {
		if _, ok := capabilities.SemanticTokensProvider.(*SemanticTokensOptions); !ok {
			capabilities.SemanticTokensProvider = &SemanticTokensOptions{}
		}
		capabilities.SemanticTokensProvider.(*SemanticTokensOptions).Range = &Or_SemanticTokensOptions_range{Value: true}
	}

	// TODO: self.TextDocumentSemanticTokensRefresh?

	if h.TextDocumentMoniker != nil {
		capabilities.MonikerProvider = &Or_ServerCapabilities_monikerProvider{Value: true}
	}

	if h.WorkspaceSymbol != nil {
		capabilities.WorkspaceSymbolProvider = &Or_ServerCapabilities_workspaceSymbolProvider{Value: true}
	}
	//
	// if self.WorkspaceDidCreateFiles != nil {
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.DidCreate = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }
	//
	// if self.WorkspaceWillCreateFiles != nil {
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.WillCreate = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }
	//
	// if self.WorkspaceDidRenameFiles != nil {
	// 	capabilities.RenameProvider = true
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.DidRename = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }
	//
	// if self.WorkspaceWillRenameFiles != nil {
	// 	capabilities.RenameProvider = true
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.WillRename = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }

	// if self.WorkspaceDidDeleteFiles != nil {
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.DidDelete = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }

	// if self.WorkspaceWillDeleteFiles != nil {
	// 	if capabilities.Workspace == nil {
	// 		capabilities.Workspace = &ServerCapabilitiesWorkspace{}
	// 	}
	// 	if capabilities.Workspace.FileOperations == nil {
	// 		capabilities.Workspace.FileOperations = &ServerCapabilitiesWorkspaceFileOperations{}
	// 	}
	// 	capabilities.Workspace.FileOperations.WillDelete = &FileOperationRegistrationOptions{
	// 		Filters: []FileOperationFilter{},
	// 	}
	// }

	return capabilities
}
