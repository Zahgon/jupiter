// Copyright 2020 Douyu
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

package xcron

import (
	"time"

	"github.com/robfig/cron/v3"
)

var (
	// Every ...
	Every = cron.Every
	// NewParser ...
	NewParser = cron.NewParser
	// NewChain ...
	NewChain = cron.NewChain
	// WithSeconds ...
	WithSeconds = cron.WithSeconds
	// WithParser ...
	WithParser = cron.WithParser
	// WithLocation ...
	WithLocation = cron.WithLocation
)

type (
	// JobWrapper ...
	JobWrapper = cron.JobWrapper
	// EntryID ...
	EntryID = cron.EntryID
	// Entry ...
	Entry = cron.Entry
	// Schedule ...
	Schedule = cron.Schedule
	// Parser ...
	Parser = cron.Parser
	// Option ...
	Option = cron.Option
	// Job ...
	Job = cron.Job
	//NamedJob ..
	NamedJob interface {
		Run() error
		Name() string
	}
)

// FuncJob ...
type FuncJob func() error

// Run ...
func (f FuncJob) Run() error {
	_ = "STUB: not implemented"

	// Name ...
	return nil
}

func (f FuncJob) Name() string { _ = "STUB: not implemented"; return "" }

// Cron ...
type Cron struct {
	*Config
	*cron.Cron
	entries map[string]EntryID
}

func newCron(config *Config) *Cron { _ = "STUB: not implemented"; return nil }

// Schedule ...
func (c *Cron) Schedule(schedule Schedule, job NamedJob) EntryID {
	_ = "STUB: not implemented"
	return *new(EntryID)
}

// xdebug.PrintKVWithPrefix("worker", "add job", job.Name())

// GetEntryByName ...
func (c *Cron) GetEntryByName(name string) cron.Entry {
	_ = "STUB: not implemented"
	// todo(gorexlv): data race
	return *new(cron.Entry)
}

// AddJob ...
func (c *Cron) AddJob(spec string, cmd NamedJob) (EntryID, error) {
	_ = "STUB: not implemented"
	return *new(EntryID), nil
}

// AddFunc ...
func (c *Cron) AddFunc(spec string, cmd func() error) (EntryID, error) {
	_ = "STUB: not implemented"
	return *new(EntryID), nil
}

// Run ...
func (c *Cron) Run() error {
	_ = "STUB: not implemented"
	// xdebug.PrintKVWithPrefix("worker", "run worker", fmt.Sprintf("%d job scheduled", len(c.Cron.Entries())))
	return nil
}

// Stop ...
func (c *Cron) Stop() error { _ = "STUB: not implemented"; return nil }

type immediatelyScheduler struct {
	Schedule
	initOnce uint32
}

// Next ...
func (is *immediatelyScheduler) Next(curr time.Time) (next time.Time) {
	_ = "STUB: not implemented"
	return *new(time.Time)
}
