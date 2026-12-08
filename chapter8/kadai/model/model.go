package model

import "time"

const (
	// MaxPerson 競争に参加できる最大人数 (ゴルーチン名がA〜Zのため)
	MaxPerson = 26

	// BreadsPerPerson 1人が食べるパンの数
	BreadsPerPerson = 5
)

// Bread パンDBの1レコード
type Bread struct {
	Name    string
	EatTime time.Duration // 食べるのにかかる時間
}

// BreadDB パンDB (今回はメモリ上のスライスで代用する)
var BreadDB = []Bread{
	{Name: "コッペパン", EatTime: 100 * time.Millisecond},    // 短い
	{Name: "ナイススティック", EatTime: 300 * time.Millisecond}, // 普通
	{Name: "フランスパン", EatTime: 600 * time.Millisecond},   // 長い
}

// Result 1人分の競争結果
type Result struct {
	Name    string        // ゴルーチン名 (A〜Z)
	Breads  []Bread       // 食べたパン (食べた順)
	Elapsed time.Duration // スタートから、全部食べ終わるまでの時間
}
