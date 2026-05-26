// Copyright 2021 rex lv
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package application

import (
	"context"
	"sync"

	//go-lint
	_ "github.com/douyu/jupiter/pkg/conf/datasource/etcdv3"
	_ "github.com/douyu/jupiter/pkg/conf/datasource/file"
	_ "github.com/douyu/jupiter/pkg/conf/datasource/http"
	_ "github.com/douyu/jupiter/pkg/core/autoproc"
	_ "github.com/douyu/jupiter/pkg/core/rocketmq"
	_ "github.com/douyu/jupiter/pkg/core/xgrpclog"
	_ "github.com/douyu/jupiter/pkg/registry/etcdv3"

	"github.com/douyu/jupiter/pkg/conf"
	"github.com/douyu/jupiter/pkg/core/component"
	"github.com/douyu/jupiter/pkg/core/hooks"
	"github.com/douyu/jupiter/pkg/executor"
	"github.com/douyu/jupiter/pkg/registry"
	"github.com/douyu/jupiter/pkg/server"
	"github.com/douyu/jupiter/pkg/util/xcycle"
	"github.com/douyu/jupiter/pkg/worker"
	job "github.com/douyu/jupiter/pkg/worker/xjob"
	"github.com/douyu/jupiter/pkg/xlog"
)

// Application is the framework's instance, it contains the servers, workers, client and configuration settings.
// Create an instance of Application, by using &Application{}
type Application struct {
	cycle    *xcycle.Cycle
	smu      *sync.RWMutex
	initOnce sync.Once
	// startupOnce  sync.Once
	stopOnce sync.Once
	servers  []server.Server
	workers  []worker.Worker
	jobs     map[string]job.Runner
	logger   *xlog.Logger
	// hooks        map[uint32]*xdefer.DeferStack
	configParser conf.Unmarshaller
	disableMap   map[Disable]bool
	HideBanner   bool
	stopped      chan struct{}
	components   []component.Component
}

// New create a new Application instance
func New(fns ...func() error) (*Application, error) { _ = "STUB: not implemented"; return nil, nil }

func DefaultApp() *Application { _ = "STUB: not implemented"; return nil }

// run hooks
func (app *Application) runHooks(stage hooks.Stage) {
	_ = "STUB: not implemented"

	// RegisterHooks register a stage Hook
	return
}

func (app *Application) RegisterHooks(stage hooks.Stage, fns ...func()) {
	_ = "STUB: not implemented"
	return
}

// initialize application
func (app *Application) initialize() { _ = "STUB: not implemented"; return }

//assign

//private method

// app.initLogger()

// func (app *Application) initLogger() {
// 	xgrpclog.SetLogger(xlog.Jupiter())
// 	rocketmq.SetLogger(xlog.Jupiter())
// }

// // start up application
// // By default the startup composition is:
// // - parse config, watch, version flags
// // - load config
// // - init default biz logger, jupiter frame logger
// // - init procs
// func (app *Application) startup() (err error) {
// 	app.startupOnce.Do(func() {
// 		err = xgo.SerialUntilError(
// 			app.parseFlags,
// 			// app.printBanner,
// 			// app.loadConfig,
// 			// app.initLogger,
// 			// app.initMaxProcs,
// 			// app.initTracer,
// 			// app.initSentinel,
// 			// app.initGovernor,
// 		)()
// 	})
// 	return
// }

// Startup ..
func (app *Application) Startup(fns ...func() error) error {
	_ = "STUB: not implemented"

	//	if err := app.startup(); err != nil {
	//		return err
	//	}
	return nil
}

// Defer ..
// Deprecated: use AfterStop instead
// func (app *Application) Defer(fns ...func() error) {
// 	app.AfterStop(fns...)
// }

// BeforeStop hook
// Deprecated: use RegisterHooks instead
// func (app *Application) BeforeStop(fns ...func() error) {
// 	app.RegisterHooks(StageBeforeStop, fns...)
// }

// AfterStop hook
// Deprecated: use RegisterHooks instead
// func (app *Application) AfterStop(fns ...func() error) {
// 	app.RegisterHooks(StageAfterStop, fns...)
// }

// Serve start server
func (app *Application) Serve(s ...server.Server) error { _ = "STUB: not implemented"; return nil }

// Schedule ..
func (app *Application) Schedule(w worker.Worker) error { _ = "STUB: not implemented"; return nil }

// Job ..
func (app *Application) Job(runner job.Runner) error { _ = "STUB: not implemented"; return nil }

// job runner must implement GetJobName

// start job by name

// Executor ...
func (app *Application) Executor(e executor.Executor) { _ = "STUB: not implemented"; return }

// SetRegistry set customize registry
func (app *Application) SetRegistry(reg registry.Registry) { _ = "STUB: not implemented"; return }

// SetGovernor set governor addr (default 127.0.0.1:0)
// Deprecated
//func (app *Application) SetGovernor(addr string) {
//	app.governorAddr = addr
//}

// Run run application
func (app *Application) Run(servers ...server.Server) error { _ = "STUB: not implemented"; return nil }

//start signal listen task in goroutine

// todo jobs not graceful

// start servers and govern server

// start workers

// start executors

//blocking and wait quit

// clean after app quit
func (app *Application) clean() { _ = "STUB: not implemented"; return }

// Stop application immediately after necessary cleanup
func (app *Application) Stop() (err error) { _ = "STUB: not implemented"; return nil }

//stop servers

// unregister before stop

//stop workers

// run hook

// GracefulStop application after necessary cleanup
func (app *Application) GracefulStop(ctx context.Context) (err error) {
	_ = "STUB: not implemented"
	return nil
}

//stop servers

// unregister before graceful stop

//stop workers

// stop executor

// run hooks

// waitSignals wait signal
func (app *Application) waitSignals() { _ = "STUB: not implemented"; return }

//when get shutdown signal

func (app *Application) startServers() error { _ = "STUB: not implemented"; return nil }

// start multi servers

func (app *Application) startWorkers() error { _ = "STUB: not implemented"; return nil }

// start multi workers

// todo handle error
func (app *Application) startJobs() error { _ = "STUB: not implemented"; return nil }

//warp jobs

// runner.Run panic 错误在更上层抛出

// start executor
func (app *Application) startExecutors() error { _ = "STUB: not implemented"; return nil }

// parseFlags init
func (app *Application) parseFlags() error { _ = "STUB: not implemented"; return nil }

func (app *Application) isDisable(d Disable) bool { _ = "STUB: not implemented"; return false }

// printBanner init
func (app *Application) printBanner() error { _ = "STUB: not implemented"; return nil }
