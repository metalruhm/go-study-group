package chapter5

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// go-cutコマンドを実装しよう
func main() {
	flag.Parse()
	f := flags{
		flag:      flag.Args(),
		delimiter: ",",
		fields:    2,
	}
	err := Validation(f)
	if err != nil {
		fmt.Println("バリデーションエラー")
	}
	file, err := os.Open(flag.Args()[0])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	err = cut(f, file, file)
	if err != nil {
		fmt.Println("cutエラー")
	}
}

type flags struct {
	flag      []string
	delimiter string
	fields    int
}

func Validation(f flags) error {
	if len(f.flag) == 0 {
		return fmt.Errorf("ファイルパスを指定してください。")
	}
	if f.fields <= 0 {
		return fmt.Errorf("-f は1以上である必要があります:%v", f.fields)
	}
	return nil
}

func cut(f flags, reader io.Reader, writer io.Writer) error {

	// このValidationを関数1つ目に切り出す ---------
	// ヒント：flagの内容を渡してやって、バリデーションし、エラーがあれば返すような関数にできる
	// ---------------------------------------

	// この部分をCutコマンドとして関数2つ目に切り出す------
	// ヒント：NewScannerにfileを渡しているが、NewScannerはio.Readerであれば何でも良い
	// また、出力も現在fmt.Println(s)にしているが、io.Writerを使って書き出す先を指定できるようにしてやる
	// 関数の引数で読み出すio.Readerと、
	// 書き出すio.Writer (本関数からはos.Stdout, テストからはbyte.Bufferなどへ)を指定できるようにすると良い
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		text := scanner.Text()
		sb := strings.Split(text, f.delimiter)
		if len(sb) < f.fields {
			return fmt.Errorf("fields指定エラー")
		}
		s := sb[f.fields-1]
		fmt.Fprintln(writer, s)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("読み書きエラー")
	}
	return nil
	// ------------------------------------------------
}
