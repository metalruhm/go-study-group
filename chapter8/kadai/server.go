package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/apbgo/go-study-group/chapter8/kadai/model"
	"golang.org/x/sync/errgroup"
)

// parsePerson クエリパラメータpersonを、競争人数(1〜MaxPerson)に変換する
func parsePerson(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("person is required")
	}
	person, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("person must be an integer: %w", err)
	}
	if person < 1 || person > model.MaxPerson {
		return 0, fmt.Errorf("person must be between 1 and %d: %d", model.MaxPerson, person)
	}
	return person, nil
}

// raceHandler GET /?person=N でN人のパン食い競争をする
func raceHandler(w http.ResponseWriter, r *http.Request) {
	// "/" は他のパターンに一致しないパスもすべて受けるため、ここで弾く
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	person, err := parsePerson(r.URL.Query().Get("person"))
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// リクエストのコンテキストを渡すことで、クライアントが切断したら競争も中止される
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	results, err := runRace(r.Context(), pickBreads(rnd, person))
	if err != nil {
		log.Println(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	ranking := formatRanking(results)
	log.Printf("結果\n%s", ranking)
	fmt.Fprint(w, ranking)
}

// runnerName 0→"A", 1→"B", ... 25→"Z"
func runnerName(i int) string {
	return string(rune('A' + i))
}

// pickBreads パンDBから、1人あたりBreadsPerPerson個のパンをランダムに選ぶ (同じパンが重複してもよい)
// 戻り値の[i]が、i番目の人が食べるパン
func pickBreads(rnd *rand.Rand, person int) [][]model.Bread {
	picks := make([][]model.Bread, person)
	for i := range picks {
		picks[i] = make([]model.Bread, model.BreadsPerPerson)
		for j := range picks[i] {
			picks[i][j] = model.BreadDB[rnd.Intn(len(model.BreadDB))]
		}
	}
	return picks
}

// runRace picksの人数分のゴルーチンを起動してパン食い競争をし、全部食べ終わった順の結果を返す
// ctxがキャンセルされた場合は、全員の競争を中止してエラーを返す
func runRace(ctx context.Context, picks [][]model.Bread) ([]model.Result, error) {
	results := make([]model.Result, len(picks))
	start := time.Now()

	eg, ctx := errgroup.WithContext(ctx)
	for i, breads := range picks {
		i, breads := i, breads
		eg.Go(func() error {
			name := runnerName(i)
			for n, b := range breads {
				if err := eat(ctx, b); err != nil {
					return fmt.Errorf("ゴルーチン%sが%d個目の%sを食べている途中で中断: %w", name, n+1, b.Name, err)
				}
				log.Printf("ゴルーチン%sは%sを食べた（sleep:%dナノ秒）", name, b.Name, int64(b.EatTime))
			}
			// 各ゴルーチンは自分のインデックスにだけ書き込むため、排他制御は不要
			results[i] = model.Result{Name: name, Breads: breads, Elapsed: time.Since(start)}
			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}

	// 食べ終えた時間の早い順に並べる (同じ時間なら、名前の順を維持する)
	sort.SliceStable(results, func(i, j int) bool {
		return results[i].Elapsed < results[j].Elapsed
	})
	return results, nil
}

// eat パンを食べる (食べ終わるまで待つ。ctxがキャンセルされたら中断する)
func eat(ctx context.Context, b model.Bread) error {
	timer := time.NewTimer(b.EatTime)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// formatRanking 順位の文字列を作る
// 例: "1位：ゴルーチンA　0.101秒\n"
func formatRanking(results []model.Result) string {
	var sb strings.Builder
	for i, r := range results {
		fmt.Fprintf(&sb, "%d位：ゴルーチン%s　%.3f秒\n", i+1, r.Name, r.Elapsed.Seconds())
	}
	return sb.String()
}
