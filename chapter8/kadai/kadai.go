package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Task interface {
	Exec() error
}
type Executer interface {
	TotalCount() int             // 実行した回数を返却する
	ErrorCount() int             // エラーの回数を返却する
	TaskEmitter() chan<- Task    // タスクの送信チャネル
	ErrorListenner() <-chan Task // タスク（Task.Exec()）を実行したerrorの受信チャネル
	Close()                      //  Taskの実行を終了させる
}

func main() {
	ce := NewConcurrentExecuter(8, 100*time.Millisecond)

	// エラーになったTaskを受信する
	var errTasks sync.WaitGroup
	errTasks.Add(1)
	go func() {
		defer errTasks.Done()
		for t := range ce.ErrorListenner() {
			fmt.Printf("error task: %v\n", t)
		}
	}()

	for i := 0; i < 10; i++ {
		ce.TaskEmitter() <- Worker{name: i}
	}

	// 全タスクの完了を待ってからチャネルを閉じる
	ce.Close()
	errTasks.Wait()
	fmt.Println("All Worker finish.")

	fmt.Println(ce.TotalCount())
	fmt.Println(ce.ErrorCount())
}

// ConcurrentExecuter 指定した同時実行数でTaskを実行する
type ConcurrentExecuter struct {
	mu         sync.RWMutex
	total      int
	errorCount int
	timeout    time.Duration
	taskChan   chan Task
	errChan    chan Task
	wg         sync.WaitGroup
	once       sync.Once
}

var _ Executer = (*ConcurrentExecuter)(nil)

type Worker struct {
	name int
}

func (w Worker) Exec() error {
	fmt.Printf("working...%v\n", w.name)
	if w.name%3 == 0 {
		return errors.New("worker error")
	}
	return nil
}

func NewConcurrentExecuter(workerCount int, timeout time.Duration) *ConcurrentExecuter {
	e := &ConcurrentExecuter{
		timeout:  timeout,
		taskChan: make(chan Task, workerCount),
		errChan:  make(chan Task, workerCount),
	}
	for i := 0; i < workerCount; i++ {
		e.wg.Add(1)
		go func() {
			defer e.wg.Done()
			for t := range e.taskChan {
				err := t.Exec()

				e.mu.Lock()
				e.total++
				if err != nil {
					e.errorCount++
				}
				e.mu.Unlock()

				if err != nil {
					select {
					case e.errChan <- t:
					case <-time.After(e.timeout):
					}
				}
			}
		}()
	}
	return e
}

// Executerを満たすように関数を全て実装してください
func (e *ConcurrentExecuter) TotalCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.total
}

func (e *ConcurrentExecuter) ErrorCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.errorCount
}

func (e *ConcurrentExecuter) TaskEmitter() chan<- Task {
	return e.taskChan
}

func (e *ConcurrentExecuter) ErrorListenner() <-chan Task {
	return e.errChan
}

func (e *ConcurrentExecuter) Close() {
	e.once.Do(func() {
		close(e.taskChan)
		e.wg.Wait()
		close(e.errChan)
	})
}
