package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/apbgo/go-study-group/chapter7/kadai/model"
)

func main() {
	if err := client(); err != nil {
		log.Fatal(err)
	}
}

func client() error {
	// クライアントを作成（タイムアウトを指定）
	client := &http.Client{Timeout: time.Duration(10) * time.Second}

	// タイムアウト・キャンセル用のコンテキストを作成
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	// リクエストjsonデータの作成
	request := &model.Request{
		ID:   000001,
		Name: "John",
	}
	var body bytes.Buffer
	enc := json.NewEncoder(&body)
	if err := enc.Encode(request); err != nil {
		return err
	}

	// HTTPリクエストを作成
	values := url.Values{}
	values.Add("ID", "000001")
	req, err := http.NewRequest("POST", "http://localhost:8080/user_fortune", &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	// リクエストにタイムアウトを設定したコンテキストを持たせる
	req = req.WithContext(ctx)

	// リクエスト投げる
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var r model.Response
	dec := json.NewDecoder(res.Body)
	if err = dec.Decode(&r); err != nil {
		return err
	}

	// 返ってきたレスポンスの内容を表示
	fmt.Println(r)

	return nil
}
