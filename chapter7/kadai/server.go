package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/apbgo/go-study-group/chapter7/kadai/model"
)

const (
	addr = "localhost:8080"

	// リクエストBodyの最大サイズ（これ以上は読み込まない）
	maxBodyBytes = 1 << 20

	// Graceful shutdownで、処理中のリクエストの完了を待つ最大時間
	shutdownTimeout = 5 * time.Second
)

var fortunes = []string{"大吉", "中吉", "吉", "凶"}

// fortuneTeller 運勢をランダムに選ぶ
// math/randのRandはgoroutine間で安全ではないため、Mutexで保護する
// （ハンドラは、リクエストごとに別のgoroutineで実行される）
type fortuneTeller struct {
	mu  sync.Mutex
	rnd *rand.Rand
}

func newFortuneTeller() *fortuneTeller {
	return &fortuneTeller{
		rnd: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (f *fortuneTeller) draw() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return fortunes[f.rnd.Intn(len(fortunes))]
}

type handler struct {
	teller *fortuneTeller
}

// indexHandler GET / → 「Hello, Service」
func (h *handler) indexHandler(w http.ResponseWriter, r *http.Request) {
	// "/" は、他のパターンに一致しないパスもすべて受けるため、ここで弾く
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	fmt.Fprint(w, "Hello, Service")
}

// fortuneHandler GET /fortune → ランダムな運勢
// GET /fortune?p=cheat → 必ず「大吉」
func (h *handler) fortuneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	if r.URL.Query().Get("p") == "cheat" {
		fmt.Fprint(w, fortunes[0])
		return
	}
	fmt.Fprint(w, h.teller.draw())
}

// userFortuneHandler POST /user_fortune
// BodyのUserIDとNameから、「ID:<UserID>の<Name>さんの運勢は<運勢>です！」を返す
func (h *handler) userFortuneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	defer r.Body.Close()

	// 大きすぎるBodyを読み込まないよう、サイズを制限する
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var req model.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.UserID <= 0 || req.Name == "" {
		http.Error(w, "user_id (>0) and name are required", http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, model.Response{
		Status: http.StatusOK,
		Data:   fmt.Sprintf("ID:%dの%sさんの運勢は%sです！", req.UserID, req.Name, h.teller.draw()),
	})
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
}

// writeJSON JSONをレスポンスとして書き出す
// 先にバッファへ書くことで、エンコードに失敗した場合に500を返せる
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		log.Println(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	h := &handler{teller: newFortuneTeller()}

	mux := http.NewServeMux()
	mux.HandleFunc("/", h.indexHandler)
	mux.HandleFunc("/fortune", h.fortuneHandler)
	mux.HandleFunc("/user_fortune", h.userFortuneHandler)

	srv := &http.Server{
		Addr:    addr,
		Handler: mux,

		// 遅いクライアントでgoroutineやコネクションが占有され続けないよう、タイムアウトを設定する
		ReadHeaderTimeout: 5 * time.Second,  // リクエストヘッダの読み込み
		ReadTimeout:       10 * time.Second, // リクエスト全体（Body含む）の読み込み
		WriteTimeout:      10 * time.Second, // レスポンスの書き込み
		IdleTimeout:       60 * time.Second, // Keep-Aliveで次のリクエストを待つ時間
	}

	// サーバーは別goroutineで起動し、mainはシグナルの待受に使う
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("server start. http://%s", addr)
		// Shutdown()を呼ぶと、ListenAndServe()はすぐにErrServerClosedを返す（異常ではない）
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	// SIGINT: Ctrl+c、SIGTERM: コンテナが終了する時などに送信される
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		// ポートが使用中など、起動に失敗した場合
		return err
	case sig := <-sigCh:
		log.Printf("received %v. start graceful shutdown.", sig)
	}

	// 新規の接続を止め、処理中のリクエストが終わるのを待つ（最大shutdownTimeout）
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		// 時間内に終わらなかった場合は、接続を強制的に切る
		srv.Close()
		return fmt.Errorf("graceful shutdown failed: %v", err)
	}
	log.Println("server shutdown.")
	return nil
}
