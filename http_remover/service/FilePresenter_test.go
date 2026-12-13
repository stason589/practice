package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFilePresenter(t *testing.T) {
	cases := []struct {
		path string
		want *FilePresenter
	}{
		{path: "", want: &FilePresenter{path: "default.txt"}},
		{path: "test.txt", want: &FilePresenter{path: "test.txt"}},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			got := NewFilePresenter(tc.path)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestFilePresenter_present(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "output.txt")

	pres := NewFilePresenter(filePath)
	err := pres.present([]string{"hello", "http://***"})
	require.NoError(t, err)

	// Читаем файл и проверяем, что туда действительно записались строки
	content, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, "hello\nhttp://***\n", string(content))
}
