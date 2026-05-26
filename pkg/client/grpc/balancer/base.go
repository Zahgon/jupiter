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

package balancer

import (
	"google.golang.org/grpc/attributes"
	"google.golang.org/grpc/balancer"
	"google.golang.org/grpc/balancer/base"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/resolver"
)

// NewBalancerBuilderV2 returns a base balancer builder configured by the provided config.
func NewBalancerBuilderV2(name string, pb PickerBuilder, config base.Config) balancer.Builder {
	_ = "STUB: not implemented"
	return *new(balancer.Builder)
}

type baseBuilder struct {
	name            string
	v2PickerBuilder PickerBuilder
	config          base.Config
}

// Build ...
func (bb *baseBuilder) Build(cc balancer.ClientConn, opt balancer.BuildOptions) balancer.Balancer {
	_ = "STUB: not implemented"
	return *new(balancer.Balancer)
}

// Initialize picker to a picker that always returns
// ErrNoSubConnAvailable, because when state of a SubConn changes, we
// may call UpdateState with this picker.

// Name ...
func (bb *baseBuilder) Name() string { _ = "STUB: not implemented"; return "" }

var _ balancer.Balancer = (*baseBalancer)(nil) // Assert that we implement V2Balancer

type baseBalancer struct {
	cc              balancer.ClientConn
	v2PickerBuilder PickerBuilder

	csEvltr *balancer.ConnectivityStateEvaluator
	state   connectivity.State

	subConns   map[resolver.Address]balancer.SubConn
	scStates   map[balancer.SubConn]connectivity.State
	v2Picker   balancer.Picker
	config     base.Config
	attributes *attributes.Attributes
}

// HandleResolvedAddrs ...
func (b *baseBalancer) HandleResolvedAddrs(addrs []resolver.Address, err error) {
	_ = "STUB: not implemented"
	return
}

// ResolverError ...
func (b *baseBalancer) ResolverError(err error) { _ = "STUB: not implemented"; return }

// UpdateClientConnState ...
func (b *baseBalancer) UpdateClientConnState(s balancer.ClientConnState) error {
	_ = "STUB: not implemented"
	// TODO: handle s.ResolverState.Err (log if not nil) once implemented.
	// TODO: handle s.ResolverState.ServiceConfig?
	return nil
}

// addrsSet is the set converted from addrs, it's used for quick lookup of an address.

// a is a new address (not existing in b.subConns).

// a was removed by resolver.

// Keep the state of this sc in b.scStates until sc's state becomes Shutdown.
// The entry will be deleted in HandleSubConnStateChange.

// regeneratePicker takes a snapshot of the balancer, and generates a picker
// from it. The picker is
//   - errPicker with ErrTransientFailure if the balancer is in TransientFailure,
//   - built by the pickerBuilder with all READY SubConns otherwise.
func (b *baseBalancer) regeneratePicker(err error) { _ = "STUB: not implemented"; return }

// This means the last subchannel transition was not to
// TransientFailure (otherwise err must be set), but the
// aggregate state of the balancer is TransientFailure, meaning
// there are no other addresses.

// Filter out all ready SCs from full subConn map.

// HandleSubConnStateChange ...
func (b *baseBalancer) HandleSubConnStateChange(sc balancer.SubConn, s connectivity.State) {
	_ = "STUB: not implemented"
	return
}

// UpdateSubConnState ...
func (b *baseBalancer) UpdateSubConnState(sc balancer.SubConn, state balancer.SubConnState) {
	_ = "STUB: not implemented"
	return
}

// When an address was removed by resolver, b called RemoveSubConn but
// kept the sc's state in scStates. Remove state for this sc here.

// Regenerate picker when one of the following happens:
//  - this sc became ready from not-ready
//  - this sc became not-ready from ready
//  - the aggregated state of balancer became TransientFailure from non-TransientFailure
//  - the aggregated state of balancer became non-TransientFailure from TransientFailure

// Close is a nop because base balancer doesn't have internal state to clean up,
// and it doesn't need to call RemoveSubConn for the SubConns.
func (b *baseBalancer) Close() {
	_ = "STUB: not implemented"

	// NewErrPickerV2 returns a V2Picker that always returns err on Pick().
	return
}

func NewErrPickerV2(err error) balancer.Picker {
	_ = "STUB: not implemented"
	return *new(balancer.Picker)
}

type errPickerV2 struct {
	err error // Pick() always returns this err.
}

// Pick ...
func (p *errPickerV2) Pick(info balancer.PickInfo) (balancer.PickResult, error) {
	_ = "STUB: not implemented"
	return *new(balancer.PickResult), nil
}
