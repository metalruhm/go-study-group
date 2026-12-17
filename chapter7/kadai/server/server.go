package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/apbgo/go-study-group/chapter7/kadai/model"
)

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)
	mux.HandleFunc("/fortune", omikujiHandler)
	mux.HandleFunc("/user_fortune", userFortuneHandler)

	srv := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// OSからのシグナルを待つ
	go func() {
		// SIGTERM: コンテナが終了する時に送信されるシグナル
		// SIGINT: Ctrl+c
		sigCh := make(chan os.Signal, 1)
		// 受け取るシグナルを指定
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		// チャネルでの待受、シグナルを受け取るまで以降は処理されない
		<-sigCh

		log.Println("start graceful shutdown server.")
		// タイムアウトのコンテキストを設定（後述）
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
		defer cancel()

		// Graceful shutdown
		if err := srv.Shutdown(ctx); err != nil {
			log.Println(err)
			// 接続されたままのコネクションも明示的に切る
			srv.Close()
		}
		log.Println("HTTPServer shutdown.")
	}()

	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, Service")
}
func omikujiHandler(w http.ResponseWriter, r *http.Request) {
	p := r.FormValue("p")
	m := map[int]string{
		0: "大吉",
		1: "中吉",
		2: "吉",
		3: "凶",
	}
	if p == "cheat" {
		fmt.Fprint(w, m[0])
	} else {
		n := rand.Intn(4)
		fmt.Fprint(w, m[n])
	}
}

func userFortuneHandler(w http.ResponseWriter, r *http.Request) {
	m := map[int]string{
		0: "大吉",
		1: "中吉",
		2: "吉",
		3: "凶",
	}
	n := rand.Intn(4)

	defer r.Body.Close()

	// リクエストBodyの内容を取得
	var req model.Request
	// []byteに変換
	data, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Println(err.Error())
		return
	}
	err = json.Unmarshal(data, &req)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Println(req)

	// レスポンスの作成
	response := model.Response{
		Status: http.StatusOK,
		Data:   fmt.Sprintf("ID:%vの%sさんの運勢は%vです！", req.ID, req.Name, m[n]),
	}
	var res bytes.Buffer
	enc := json.NewEncoder(&res)
	if err = enc.Encode(response); err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")

	w.Write(res.Bytes())
}
