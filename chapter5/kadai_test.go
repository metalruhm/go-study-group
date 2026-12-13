package chapter5

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
)

func TestValidation(t *testing.T) {
	tests := []struct {
		name      string
		input     flags
		wantError bool
	}{
		{
			name: "成功",
			input: flags{
				flag:      []string{"sample.csv"},
				delimiter: ",",
				fields:    2,
			},
			wantError: false,
		},
		{name: "ファイルパスエラー",
			input: flags{
				flag:      nil,
				delimiter: ",",
				fields:    2,
			},
			wantError: true,
		},
		{name: "fieldsエラー",
			input: flags{
				flag:      []string{"sample.csv"},
				delimiter: ",",
				fields:    -1,
			},
			wantError: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.wantError {
				assert.Error(t, Validation(test.input))
			} else {
				assert.NoError(t, Validation(test.input))
			}
		})
	}
}

func TestCut(t *testing.T) {
	tests := []struct {
		name      string
		flags     flags
		reader    io.Reader
		want      string
		wantError bool
	}{
		{
			name:      "成功",
			flags:     flags{flag: []string{"sample.csv"}, delimiter: ",", fields: 2},
			reader:    strings.NewReader("1,GoodAfternoon ,Illustrator,FALSE\n2,Hi,Gopher,TRUE\n"),
			want:      "GoodAfternoon \nHi\n",
			wantError: false,
		},
		{
			name:      "fields指定エラー",
			flags:     flags{flag: []string{"sample.csv"}, delimiter: ",", fields: 5},
			reader:    strings.NewReader("1,GoodAfternoon ,Illustrator,FALSE\n2,Hi,Gopher,TRUE\n"),
			wantError: true,
		},
		{
			name:      "読み書きエラー",
			flags:     flags{flag: []string{"sample.csv"}, delimiter: ",", fields: 2},
			reader:    iotest.ErrReader(errors.New("read error")),
			wantError: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := cut(test.flags, test.reader, &buf)
			if test.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, test.want, buf.String())
		})
	}
}
