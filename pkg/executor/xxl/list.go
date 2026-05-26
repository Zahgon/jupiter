package xxl

import (
	"sync"
)

var (
	OverLimit = "over limit"
)

type TaskWithPending struct {
	*Task
	pending chan *Task // 任务队列
}

// 任务列表 [JobID]执行函数,并行执行时[+LogID]
type taskList struct {
	mu   sync.RWMutex
	data map[string]*TaskWithPending
}

// 设置数据
func (t *taskList) Set(key string, val *Task) { _ = "STUB: not implemented"; return }

// 获取任务
func (t *taskList) Get(key string) *Task { _ = "STUB: not implemented"; return nil }

// 任务排入队列
func (t *taskList) EnqueuePending(key string) error { _ = "STUB: not implemented"; return nil }

// 获取队列
func (t *taskList) GetPending(key string) (*Task, chan *Task) {
	_ = "STUB: not implemented"
	return nil, nil
}

// 获取全部队列
func (t *taskList) GetAllPending() []*TaskWithPending { _ = "STUB: not implemented"; return nil }

// 杀死没有工作的任务
func (t *taskList) KillIdleTasks() { _ = "STUB: not implemented"; return }

func (t *taskList) Len() int { _ = "STUB: not implemented"; return 0 }

// 设置数据
func (t *taskList) Del(key string) { _ = "STUB: not implemented"; return }

// Key是否存在
func (t *taskList) Exists(key string) bool { _ = "STUB: not implemented"; return false }
