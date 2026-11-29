package chapter5

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateFlags(t *testing.T) {
	tests := []struct {
		name      string
		cutEntity cutEntity
		wantErr   bool
	}{
		{
			name: "valid flags",
			cutEntity: cutEntity{
				args:      []string{"file.txt"},
				delimiter: ",",
				fields:    1,
			},
			wantErr: false,
		},
		{
			name: "missing file path",
			cutEntity: cutEntity{
				args:      []string{},
				delimiter: ",",
				fields:    1,
			},
			wantErr: true,
		},
		{
			name: "invalid fields",
			cutEntity: cutEntity{
				args:      []string{"file.txt"},
				delimiter: ",",
				fields:    -1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				assert.Error(t, ValidateFlags(tt.cutEntity))
			} else {
				assert.NoError(t, ValidateFlags(tt.cutEntity))
			}
		})
	}
}

func TestCut(t *testing.T) {
	// テスト用の入力データを作成
	input := "field1,field2,field3\nvalue1,value2,value3\n"
	expectedOutput := "field2\nvalue2\n"

	// io.Readerとしてstrings.NewReaderを使用
	reader := strings.NewReader(input)

	// io.Writerとしてbytes.Bufferを使用
	var writer strings.Builder

	cutEntity := cutEntity{
		args:      []string{"dummy.txt"},
		delimiter: ",",
		fields:    2,
	}

	err := cut(cutEntity, reader, &writer)
	assert.NoError(t, err)
	assert.Equal(t, expectedOutput, writer.String())
}

func BenchmarkCut(b *testing.B) {
	// ベンチマーク用の入力データを作成
	input := "field1,field2,field3\nvalue1,value2,value3\n"
	reader := strings.NewReader(input)

	cutEntity := cutEntity{
		args:      []string{"dummy.txt"},
		delimiter: ",",
		fields:    2,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var writer strings.Builder
		err := cut(cutEntity, reader, &writer)
		if err != nil {
			b.Fatalf("cut failed: %v", err)
		}
	}
}
