package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileProducer_produce(t *testing.T) {
	// 1. Создаём временный файл с тестовыми данными
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "input.txt")
	err := os.WriteFile(filePath, []byte("line 1\nhttp://example.com"), 0644)
	require.NoError(t, err)

	// 2. Вызываем реальный метод produce()
	prod := NewFileProducer(filePath)
	got, err := prod.produce()

	// 3. Проверяем результат
	require.NoError(t, err)
	assert.Equal(t, []string{"line 1", "http://example.com"}, got)
}
func TestFileProducer_produce_FileNotFound(t *testing.T) {
	prod := NewFileProducer("non_existent_file.txt")
	_, err := prod.produce()
	require.Error(t, err)
}
