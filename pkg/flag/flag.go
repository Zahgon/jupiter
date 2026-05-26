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

package flag

import (
	"flag"
)

var (
	flagset *FlagSet
)

func init() {
	// procName := filepath.Base(os.Args[0])
	// nfs := flag.NewFlagSet(procName, flag.ExitOnError)
	flagset = &FlagSet{
		FlagSet:  flag.CommandLine,
		flags:    defaultFlags,
		actions:  make(map[string]func(string, *FlagSet)),
		environs: make(map[string]string),
	}
}

// Flag ...
type (
	// Flag defines application flag.
	Flag interface {
		Apply(*FlagSet)
	}

	// FlagSet wraps a set of Flags.
	FlagSet struct {
		*flag.FlagSet
		flags    []Flag
		actions  map[string]func(string, *FlagSet)
		environs map[string]string
	}
)

// Register ...
func Register(fs ...Flag) { _ = "STUB: not implemented"; return }

// Register ...
func (fs *FlagSet) Register(flags ...Flag) { _ = "STUB: not implemented"; return }

// With adds flags to the flagset.
func With(fs ...Flag) {
	_ = "STUB: not implemented"

	// With adds flags to provided flagset.
	return
}

func (fs *FlagSet) With(flags ...Flag) { _ = "STUB: not implemented"; return }

// Parse parses the flagset.
func Parse() error { _ = "STUB: not implemented"; return nil }

// Lookup lookup flag value by name
// priority: flag > default > env
func (fs *FlagSet) Lookup(name string) *flag.Flag { _ = "STUB: not implemented"; return nil }

// Parse parses provided flagset.
func (fs *FlagSet) Parse() error { _ = "STUB: not implemented"; return nil }

// do action hook after parse flagset

// BoolE parses bool flag of the flagset with error returned.
func BoolE(name string) (bool, error) {
	_ = "STUB: not implemented"
	return false,

		// BoolE parses bool flag of provided flagset with error returned.
		nil
}

func (fs *FlagSet) BoolE(name string) (bool, error) { _ = "STUB: not implemented"; return false, nil }

// Bool parses bool flag of the flagset.
func Bool(name string) bool { _ = "STUB: not implemented"; return false }

// Bool parses bool flag of provided flagset.
func (fs *FlagSet) Bool(name string) bool { _ = "STUB: not implemented"; return false }

// StringE parses string flag of the flagset with error returned.
func StringE(name string) (string, error) {
	_ = "STUB: not implemented"
	return "",

		// StringE parses string flag of provided flagset with error returned.
		nil
}

func (fs *FlagSet) StringE(name string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// String parses string flag of the flagset.
func String(name string) string { _ = "STUB: not implemented"; return "" }

// String parses string flag of provided flagset.
func (fs *FlagSet) String(name string) string { _ = "STUB: not implemented"; return "" }

// IntE parses int flag of the flagset with error returned.
func IntE(name string) (int64, error) {
	_ = "STUB: not implemented"
	return 0,

		// IntE parses int flag of provided flagset with error returned.
		nil
}

func (fs *FlagSet) IntE(name string) (int64, error) { _ = "STUB: not implemented"; return 0, nil }

// Int parses int flag of the flagset.
func Int(name string) int64 { _ = "STUB: not implemented"; return 0 }

// Int parses int flag of provided flagset.
func (fs *FlagSet) Int(name string) int64 { _ = "STUB: not implemented"; return 0 }

// UintE parses int flag of the flagset with error returned.
func UintE(name string) (uint64, error) {
	_ = "STUB: not implemented"
	return 0,

		// UintE parses int flag of provided flagset with error returned.
		nil
}

func (fs *FlagSet) UintE(name string) (uint64, error) { _ = "STUB: not implemented"; return 0, nil }

// Uint parses int flag of the flagset.
func Uint(name string) uint64 { _ = "STUB: not implemented"; return 0 }

// Uint parses int flag of provided flagset.
func (fs *FlagSet) Uint(name string) uint64 { _ = "STUB: not implemented"; return 0 }

// Float64E parses int flag of the flagset with error returned.
func Float64E(name string) (float64, error) { _ = "STUB: not implemented"; return 0, nil }

// Float64E parses int flag of provided flagset with error returned.
func (fs *FlagSet) Float64E(name string) (float64, error) { _ = "STUB: not implemented"; return 0, nil }

// Float64 parses int flag of the flagset.
func Float64(name string) float64 { _ = "STUB: not implemented"; return 0 }

// Float64 parses int flag of provided flagset.
func (fs *FlagSet) Float64(name string) float64 { _ = "STUB: not implemented"; return 0 }

// BoolFlag is a bool flag implements of Flag interface.
type BoolFlag struct {
	Name     string
	Usage    string
	EnvVar   string
	Default  bool
	Variable *bool
	Action   func(string, *FlagSet)
}

// Apply implements of Flag Apply function.
func (f *BoolFlag) Apply(set *FlagSet) { _ = "STUB: not implemented"; return }

// StringFlag is a string flag implements of Flag interface.
type StringFlag struct {
	Name     string
	Usage    string
	EnvVar   string
	Default  string
	Variable *string
	// Action hooked after call fs.Parse()
	Action func(string, *FlagSet)
}

// Apply implements of Flag Apply function.
func (f *StringFlag) Apply(set *FlagSet) { _ = "STUB: not implemented"; return }

// IntFlag is an int flag implements of Flag interface.
type IntFlag struct {
	Name     string
	Usage    string
	Default  int
	Variable *int
	Action   func(string, *FlagSet)
}

// Apply implements of Flag Apply function.
func (f *IntFlag) Apply(set *FlagSet) { _ = "STUB: not implemented"; return }

// UintFlag is an uint flag implements of Flag interface.
type UintFlag struct {
	Name     string
	Usage    string
	Default  uint
	Variable *uint
	Action   func(string, *FlagSet)
}

// Apply implements of Flag Apply function.
func (f *UintFlag) Apply(set *FlagSet) { _ = "STUB: not implemented"; return }

// Float64Flag is a float flag implements of Flag interface.
type Float64Flag struct {
	Name     string
	Usage    string
	Default  float64
	Variable *float64
	Action   func(string, *FlagSet)
}

// Apply implements of Flag Apply function.
func (f *Float64Flag) Apply(set *FlagSet) { _ = "STUB: not implemented"; return }
