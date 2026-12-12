package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

var d = flag.String("d", ",", "区切り文字を指定することが出来ます")
var f = flag.Int("f", 2, "フィールドの何番目を指定するかを決めることが出来ます")

// go-cutコマンドを実装しよう
func main() {

	flag.Parse()

	file, err := os.Open(os.Args[len(os.Args)-1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ファイルを読み込めませんでした:", err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(file)
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "ファイルの読み込み中にエラーが発生しました:", err)
		os.Exit(1)
	}

	for sc.Scan() {
		result := strings.Split(sc.Text(), *d)
		fmt.Println(result[*f-1])
	}

}
