package protocol

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDocumentURI(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		parseError   bool
		scheme       string
		isFile       bool
		filePathErr  bool
		filePath     string
	}{
		{"empty", "", false, "file", true, false, ""},
		{"file URI", "file:///path/to/file", false, "file", true, false, "/path/to/file"},
		{"https URI", "https://example.com/path", false, "https", false, true, ""},
		{"vscode-vfs URI", "vscode-vfs://github/user/repo/file.go", false, "vscode-vfs", false, true, ""},
		{"absolute path", "/absolute/path", false, "file", true, false, "/absolute/path"},
		{"invalid URI", "invalid://[::1", true, "", false, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uri, err := ParseDocumentURI(tt.input)
			
			if tt.parseError {
				assert.Error(t, err)
				return
			}
			
			assert.NoError(t, err)
			assert.Equal(t, tt.scheme, uri.Scheme())
			assert.Equal(t, tt.isFile, uri.IsFile())
			
			path, err := uri.FilePath()
			if tt.filePathErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.filePath, path)
			}
		})
	}
}