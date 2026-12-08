package main

import (
	"context"
	"errors"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/apbgo/go-study-group/chapter8/kadai/model"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	// テスト中はログを出さない
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

func TestParsePerson(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "正常: 3", input: "3", want: 3},
		{name: "境界: 最小値1", input: "1", want: 1},
		{name: "境界: 最大値26", input: "26", want: 26},
		{name: "異常: 空", input: "", wantErr: true},
		{name: "異常: 0", input: "0", wantErr: true},
		{name: "異常: 最大値超過27", input: "27", wantErr: true},
		{name: "異常: 負数", input: "-1", wantErr: true},
		{name: "異常: 数字以外", input: "abc", wantErr: true},
		{name: "異常: 小数", input: "3.5", wantErr: true},
		{name: "異常: 前後の空白", input: " 3", wantErr: true},
		{name: "異常: int溢れ", input: "99999999999999999999", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePerson(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRunnerName(t *testing.T) {
	assert.Equal(t, "A", runnerName(0))
	assert.Equal(t, "B", runnerName(1))
	assert.Equal(t, "Z", runnerName(model.MaxPerson-1))
}

func TestPickBreads(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))

	t.Run("1人あたり5個のパンが、パンDBの中から選ばれる", func(t *testing.T) {
		picks := pickBreads(rnd, model.MaxPerson)
		assert.Len(t, picks, model.MaxPerson)
		for _, breads := range picks {
			assert.Len(t, breads, model.BreadsPerPerson)
			for _, b := range breads {
				assert.Contains(t, model.BreadDB, b)
			}
		}
	})

	t.Run("境界: 0人", func(t *testing.T) {
		assert.Empty(t, pickBreads(rnd, 0))
	})
}

func TestRunRace(t *testing.T) {
	ctx := context.Background()

	t.Run("全部食べ終えた順に並ぶ", func(t *testing.T) {
		picks := [][]model.Bread{
			{{Name: "遅い", EatTime: 60 * time.Millisecond}},                                               // A: 60ms
			{{Name: "早い", EatTime: 10 * time.Millisecond}},                                               // B: 10ms
			{{Name: "普通", EatTime: 20 * time.Millisecond}, {Name: "普通", EatTime: 15 * time.Millisecond}}, // C: 35ms
		}
		results, err := runRace(ctx, picks)
		assert.NoError(t, err)
		if assert.Len(t, results, 3) {
			assert.Equal(t, "B", results[0].Name)
			assert.Equal(t, "C", results[1].Name)
			assert.Equal(t, "A", results[2].Name)
			assert.Len(t, results[1].Breads, 2)
		}
	})

	t.Run("1個ずつは短くても、合計が長い人は遅くなる", func(t *testing.T) {
		picks := [][]model.Bread{
			{{Name: "長い", EatTime: 40 * time.Millisecond}}, // A: 40ms
			{ // B: 90ms
				{Name: "短い", EatTime: 30 * time.Millisecond},
				{Name: "短い", EatTime: 30 * time.Millisecond},
				{Name: "短い", EatTime: 30 * time.Millisecond},
			},
		}
		results, err := runRace(ctx, picks)
		assert.NoError(t, err)
		if assert.Len(t, results, 2) {
			assert.Equal(t, "A", results[0].Name)
			assert.Equal(t, "B", results[1].Name)
			// 全部のパンを食べる時間の合計以上の時間が、経過している
			assert.GreaterOrEqual(t, int64(results[1].Elapsed), int64(90*time.Millisecond))
		}
	})

	t.Run("境界: 最大人数でも全員が完走する", func(t *testing.T) {
		picks := make([][]model.Bread, model.MaxPerson)
		for i := range picks {
			for j := 0; j < model.BreadsPerPerson; j++ {
				picks[i] = append(picks[i], model.Bread{Name: "テスト", EatTime: time.Millisecond})
			}
		}
		results, err := runRace(ctx, picks)
		assert.NoError(t, err)
		assert.Len(t, results, model.MaxPerson)
	})

	t.Run("空値: 0人でもエラーにならない", func(t *testing.T) {
		results, err := runRace(ctx, nil)
		assert.NoError(t, err)
		assert.Empty(t, results)
	})

	t.Run("異常: キャンセルされたら中断する", func(t *testing.T) {
		ctx, cancel := context.WithCancel(ctx)
		cancel()
		results, err := runRace(ctx, [][]model.Bread{{{Name: "遅い", EatTime: time.Hour}}})
		assert.Nil(t, results)
		assert.True(t, errors.Is(err, context.Canceled))
	})
}

func TestFormatRanking(t *testing.T) {
	results := []model.Result{
		{Name: "B", Elapsed: 101 * time.Millisecond},
		{Name: "A", Elapsed: 1500 * time.Millisecond},
	}
	assert.Equal(t, "1位：ゴルーチンB　0.101秒\n2位：ゴルーチンA　1.500秒\n", formatRanking(results))
	assert.Equal(t, "", formatRanking(nil))
}

func TestRaceHandler(t *testing.T) {
	// 実際のパンDBだと、1リクエストに数秒かかるため、テスト中は短い時間に差し替える
	orig := model.BreadDB
	defer func() { model.BreadDB = orig }()
	model.BreadDB = []model.Bread{
		{Name: "コッペパン", EatTime: time.Millisecond},
		{Name: "ナイススティック", EatTime: 2 * time.Millisecond},
		{Name: "フランスパン", EatTime: 3 * time.Millisecond},
	}

	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantLines  int // 正常時の順位の行数
	}{
		{name: "正常: 3人", method: http.MethodGet, target: "/?person=3", wantStatus: http.StatusOK, wantLines: 3},
		{name: "境界: 1人", method: http.MethodGet, target: "/?person=1", wantStatus: http.StatusOK, wantLines: 1},
		{name: "境界: 最大26人", method: http.MethodGet, target: "/?person=26", wantStatus: http.StatusOK, wantLines: 26},
		{name: "異常: personなし", method: http.MethodGet, target: "/", wantStatus: http.StatusBadRequest},
		{name: "異常: 最大値超過", method: http.MethodGet, target: "/?person=27", wantStatus: http.StatusBadRequest},
		{name: "異常: 数字以外", method: http.MethodGet, target: "/?person=abc", wantStatus: http.StatusBadRequest},
		{name: "異常: GET以外", method: http.MethodPost, target: "/?person=3", wantStatus: http.StatusMethodNotAllowed},
		{name: "異常: 存在しないパス", method: http.MethodGet, target: "/nope?person=3", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			raceHandler(rec, httptest.NewRequest(tt.method, tt.target, nil))

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantStatus != http.StatusOK {
				return
			}
			body := rec.Body.String()
			assert.Equal(t, tt.wantLines, strings.Count(body, "\n"))
			assert.True(t, strings.HasPrefix(body, "1位：ゴルーチン"))
		})
	}
}
