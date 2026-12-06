package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/apbgo/go-study-group/chapter7/kadai/model"
)

const (
	url = "http://localhost:8080/user_fortune"

	// クライアント全体のタイムアウト（接続、リクエスト送信、レスポンスBodyの読み込みまで含む）
	clientTimeout = 10 * time.Second

	// レスポンスBodyの読み込みサイズの上限
	maxResponseBytes = 1 << 20
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	client := &http.Client{Timeout: clientTimeout}

	// リクエストごとのタイムアウト・キャンセル用のコンテキスト
	ctx, cancel := context.WithTimeout(context.Background(), clientTimeout)
	defer cancel()

	// リクエストBodyにUserIDとNameをJSONで設定する
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(&model.Request{
		UserID: 100,
		Name:   "Gopherくん",
	}); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	// 成功(200)以外は、サーバーが返したエラー内容を添えて、エラーにする
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return fmt.Errorf("unexpected status: %s: %s", res.Status, bytes.TrimSpace(msg))
	}

	var r model.Response
	if err := json.NewDecoder(io.LimitReader(res.Body, maxResponseBytes)).Decode(&r); err != nil {
		return err
	}

	// 結果を標準出力に表示
	fmt.Println(r.Data)
	return nil
}
