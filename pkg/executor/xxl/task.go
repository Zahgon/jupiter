package xxl

import (
	"context"
	"sync"
	"time"

	"github.com/douyu/jupiter/pkg/executor"
)

// 任务执行函数
type TaskFunc func(ctx context.Context, param *executor.RunReq) (msg string, err error)

// 任务执行完后通知回调函数
type CallbackFunc func(ctx context.Context, status int, msg string) error

type TaskResult struct {
	taskResultType int
	msg            string
	err            error
}

const (
	TaskResultTypeDone = iota
	TaskResultTypeFailed
	TaskResultTypeCancel
	TaskResultTypeTimeout
	TaskResultTypePanic
)

// 任务定义
type Task struct {
	Id        int64            // 任务id
	Name      string           // 任务名
	Param     *executor.RunReq // 参数
	StartTime int64            // 开始时间
	EndTime   int64            // 结束时间

	running int32 // 是否在运行状态
	timeout time.Duration
	lock    sync.RWMutex       // 任务锁
	cancel  context.CancelFunc // 任务结束句柄
	fn      TaskFunc           // 任务执行函数

	ctx context.Context // 异步任务缓存调用时的context
}

// 任务执行序
func (t *Task) Run(ctx context.Context, cb CallbackFunc) { _ = "STUB: not implemented"; return }

// 创建任务取消句柄

// recover panic

// 堆栈跟踪

// 取消任务
func (t *Task) Cancel() { _ = "STUB: not implemented"; return }

// 更新任务timeout
func (t *Task) SetTimeout(timeout time.Duration) { _ = "STUB: not implemented"; return }

// 判断任务是否在运行中
func (t *Task) IsRunning() bool { _ = "STUB: not implemented"; return false }

// 获取参数
func (t *Task) GetParam() *executor.RunReq { _ = "STUB: not implemented"; return nil }

// 获取ID
func (t *Task) GetId() int64 { _ = "STUB: not implemented"; return 0 }

// 获取Name
func (t *Task) GetName() string { _ = "STUB: not implemented"; return "" }

// 获取context
func (t *Task) GetContext() context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// 任务信息
func (t *Task) Info() string { _ = "STUB: not implemented"; return "" }

// 任务跟踪
func (t *Task) Trace(step string) { _ = "STUB: not implemented"; return }
