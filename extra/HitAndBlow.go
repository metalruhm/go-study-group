package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"strconv"
)

type Status struct {
	hit  int
	blow int
}

func main() {
	if err := HitAndBlow(); err != nil {
		log.Fatal()
	}
}

func HitAndBlow() error {
	var scan string
	answer := CreateAnswer()
	//fmt.Printf("answer:%v\n", answer)

	for {
		fmt.Print("4桁の数字を入力:")
		fmt.Scan(&scan)
		if err := Validation(scan); err != nil {
			fmt.Printf("%v4桁の異なる数字を入力してください。\n", err)
			continue
		}

		status := AnswerCheck(scan, answer)
		fmt.Printf("Hit:%v,Blow:%v\n", status.hit, status.blow)
		if status.hit == 4 {
			fmt.Println("Clear")
			break
		}
	}

	return nil
}

func Validation(scan string) error {
	if _, err := strconv.Atoi(scan); err != nil {
		return errors.New("入力が数字ではありません。")
	}
	if len(scan) != 4 {
		return errors.New("入力が4桁ではありません。")
	}
	unique := make(map[rune]struct{})
	for _, v := range scan {
		if _, ok := unique[v]; ok {
			return errors.New("同じ数字は使えません。")
		} else {
			unique[v] = struct{}{}
		}
	}

	return nil
}

func CreateAnswer() [4]string {
	answer := [4]string{}
	numberMap := make(map[int]struct{})
	for i := range answer {
		r := rand.IntN(10)
		for {
			if _, ok := numberMap[r]; ok {
				r = rand.IntN(10)
				continue
			}
			break
		}
		numberMap[r] = struct{}{}
		s := r
		answer[i] = strconv.Itoa(s)
	}
	return answer
}

func AnswerCheck(input string, answer [4]string) Status {
	status := Status{
		hit:  0,
		blow: 0,
	}
	for i, in := range input {
		for j, a := range answer {
			if string(in) == a {
				if i == j {
					status.hit++
				} else {
					status.blow++
				}
			}
		}
	}

	return status
}
