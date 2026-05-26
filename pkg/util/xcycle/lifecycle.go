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

package xcycle

import (
	"sync"
)

// Cycle ..
type Cycle struct {
	mu      *sync.Mutex
	wg      *sync.WaitGroup
	done    chan struct{}
	quit    chan error
	closing uint32
	waiting uint32
	// works []func() error
}

// NewCycle new a cycle life
func NewCycle() *Cycle { _ = "STUB: not implemented"; return nil }

/*
// Go ..
func (c *Cycle) Go(fns ...func() error) {
	c.works = append(c.works, fns...)
}

//RunWait ..
func (c *Cycle) RunWait() <-chan error {
	go func(c *Cycle) {
		for _, fn := range c.works {
			c.wg.Add(1)
			go func(c *Cycle, fn func() error) {
				defer c.wg.Done()
				if err := fn(); err != nil {
					c.quit <- err
				}
			}(c, fn)
		}
		c.Wait()
		close(c.quit)
	}(c)
	return c.quit
}
*/

// Run a new goroutine
func (c *Cycle) Run(fn func() error) {
	_ = "STUB: not implemented"

	// todo add check options panic before waiting
	return
}

// Done block and return a chan error
func (c *Cycle) Done() <-chan struct{} { _ = "STUB: not implemented"; return nil }

// DoneAndClose ..
func (c *Cycle) DoneAndClose() { _ = "STUB: not implemented"; return }

// Close ..
func (c *Cycle) Close() { _ = "STUB: not implemented"; return }

// Wait blocked for a life cycle
func (c *Cycle) Wait() <-chan error { _ = "STUB: not implemented"; return nil }
