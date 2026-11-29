package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// go-cutコマンドを実装しよう
func main() {
	delimiter := flag.String("d", "\t", "区切り文字を指定する")
	fields := flag.Int("f", 0, "何番目のフィールドを出力するか指定する")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Println("ファイルを指定してください。")
		os.Exit(1)
	}

	file, err := os.Open(flag.Args()[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "ファイルが開けません %s: %v\n", flag.Args()[0], err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fieldsInLine := strings.Split(line, *delimiter)
		if *fields > 0 && *fields <= len(fieldsInLine) {
			fmt.Println(fieldsInLine[*fields-1])
		} else {
			fmt.Println("指定されたフィールド番号が範囲外です。")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "読み込みエラー: %v\n", err)
		os.Exit(1)
	}
}
