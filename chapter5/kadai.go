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

type cutEntity struct {
	args      []string
	delimiter string
	fields    int
}

var delimiter = flag.String("d", ",", "区切り文字を指定してください")
var fields = flag.Int("f", 1, "フィールドの何番目を取り出すか指定してください")

// go-cutコマンドを実装しよう
func main() {
	flag.Parse()

	// このValidationを関数1つ目に切り出す ---------
	// ヒント：flagの内容を渡してやって、バリデーションし、エラーがあれば返すような関数にできる
	cutEntity := cutEntity{
		args:      flag.Args(),
		delimiter: *delimiter,
		fields:    *fields,
	}
	if err := ValidateFlags(cutEntity); err != nil {
		log.Fatal(err)
	}
	// ---------------------------------------

	file, err := os.Open(cutEntity.args[0])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// この部分をCutコマンドとして関数2つ目に切り出す------
	// ヒント：NewScannerにfileを渡しているが、NewScannerはio.Readerであれば何でも良い
	// また、出力も現在fmt.Println(s)にしているが、io.Writerを使って書き出す先を指定できるようにしてやる
	// 関数の引数で読み出すio.Readerと、
	// 書き出すio.Writer (本関数からはos.Stdout, テストからはbyte.Bufferなどへ)を指定できるようにすると良い
	if err := cut(cutEntity, file, os.Stdout); err != nil {
		log.Fatal(err)
	}
	// ------------------------------------------------
}

func ValidateFlags(cutEntity cutEntity) error {
	if len(cutEntity.args) == 0 {
		fmt.Fprintln(os.Stderr, "ファイルパスを指定してください。")
		return fmt.Errorf("ファイルパスを指定してください。")
	}
	if cutEntity.fields < 0 {
		fmt.Fprintln(os.Stderr, "-f は1以上である必要があります")
		return fmt.Errorf("-f は1以上である必要があります")
	}
	return nil
}

func cut(entity cutEntity, r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, entity.delimiter)
		if entity.fields > len(fields) {
			fmt.Fprintln(os.Stderr, "指定されたフィールド番号が行のフィールド数を超えています。")
			os.Exit(1)
		}
		fmt.Fprintln(w, fields[entity.fields-1])
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return nil
}
