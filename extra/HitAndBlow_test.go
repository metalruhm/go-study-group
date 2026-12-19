package main

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidation(t *testing.T) {
	t.Run("数字以外（文字）", func(t *testing.T) {
		err := Validation("aaaa")
		assert.Equal(t, "入力が数字ではありません。", err.Error())
	})
	t.Run("数字以外（記号）", func(t *testing.T) {
		err := Validation("?`*+")
		assert.Equal(t, "入力が数字ではありません。", err.Error())
	})

	t.Run("4桁以外（3桁）", func(t *testing.T) {
		err := Validation("123")
		assert.Equal(t, "入力が4桁ではありません。", err.Error())
	})
	t.Run("4桁以外（5桁）", func(t *testing.T) {
		err := Validation("12345")
		assert.Equal(t, "入力が4桁ではありません。", err.Error())
	})

	t.Run("重複チェック", func(t *testing.T) {
		err := Validation("1111")
		assert.Equal(t, "同じ数字は使えません。", err.Error())
	})
	t.Run("重複チェック", func(t *testing.T) {
		err := Validation("1231")
		assert.Equal(t, "同じ数字は使えません。", err.Error())
	})
}

func TestCreateAnswer(t *testing.T) {
	t.Run("数字チェック", func(t *testing.T) {
		for i := 0; i < 1000; i++ {
			result := CreateAnswer()
			_, err1 := strconv.Atoi(result[0])
			_, err2 := strconv.Atoi(result[1])
			_, err3 := strconv.Atoi(result[2])
			_, err4 := strconv.Atoi(result[3])
			assert.Equal(t, nil, err1)
			assert.Equal(t, nil, err2)
			assert.Equal(t, nil, err3)
			assert.Equal(t, nil, err4)
		}
	})

	t.Run("重複チェック", func(t *testing.T) {
		for i := 0; i < 1000; i++ {
			result := CreateAnswer()
			assert.NotEqual(t, result[0], result[1])
			assert.NotEqual(t, result[1], result[2])
			assert.NotEqual(t, result[2], result[3])
			assert.NotEqual(t, result[3], result[0])
		}
	})
}

func TestAnswerCheck(t *testing.T) {
	t.Run("Hit:0,Blow:0チェック", func(t *testing.T) {
		scan := "1234"
		answer := [4]string{"5", "6", "7", "8"}
		result := AnswerCheck(scan, answer)
		assert.Equal(t, 0, result.hit)
		assert.Equal(t, 0, result.blow)
	})

	t.Run("Hit:1,Blow:1チェック", func(t *testing.T) {
		scan := "1562"
		answer := [4]string{"1", "2", "3", "4"}
		result := AnswerCheck(scan, answer)
		assert.Equal(t, 1, result.hit)
		assert.Equal(t, 1, result.blow)
	})

	t.Run("Hit:2,Blow:2チェック", func(t *testing.T) {
		scan := "1243"
		answer := [4]string{"1", "2", "3", "4"}
		result := AnswerCheck(scan, answer)
		assert.Equal(t, 2, result.hit)
		assert.Equal(t, 2, result.blow)
	})

	t.Run("Hit:1,Blow:3チェック", func(t *testing.T) {
		scan := "1342"
		answer := [4]string{"1", "2", "3", "4"}
		result := AnswerCheck(scan, answer)
		assert.Equal(t, 1, result.hit)
		assert.Equal(t, 3, result.blow)
	})

	t.Run("Hit:1,Blow:0チェック", func(t *testing.T) {
		scan := "5674"
		answer := [4]string{"1", "2", "3", "4"}
		result := AnswerCheck(scan, answer)
		assert.Equal(t, 1, result.hit)
		assert.Equal(t, 0, result.blow)
	})
	t.Run("Hit:2,Blow:0チェック", func(t *testing.T) {
		scan := "5634"
		answer := [4]string{"1", "2", "3", "4"}
		result := AnswerCheck(scan, answer)
		assert.Equal(t, 2, result.hit)
		assert.Equal(t, 0, result.blow)
	})
	t.Run("Hit:3,Blow:0チェック", func(t *testing.T) {
		scan := "5234"
		answer := [4]string{"1", "2", "3", "4"}
		result := AnswerCheck(scan, answer)
		assert.Equal(t, 3, result.hit)
		assert.Equal(t, 0, result.blow)
	})

	t.Run("Hit:4,Blow:0チェック", func(t *testing.T) {
		scan := "1234"
		answer := [4]string{"1", "2", "3", "4"}
		result := AnswerCheck(scan, answer)
		assert.Equal(t, 4, result.hit)
		assert.Equal(t, 0, result.blow)
	})

}
