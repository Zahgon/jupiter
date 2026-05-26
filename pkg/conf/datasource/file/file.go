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

package file

// fileDataSource file provider.
type fileDataSource struct {
	path        string
	dir         string
	enableWatch bool
	changed     chan struct{}
}

// NewDataSource returns new fileDataSource.
func NewDataSource(path string, watch bool) *fileDataSource { _ = "STUB: not implemented"; return nil }

// ReadConfig ...
func (fp *fileDataSource) ReadConfig() (content []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Close ...
func (fp *fileDataSource) Close() error { _ = "STUB: not implemented"; return nil }

// IsConfigChanged ...
func (fp *fileDataSource) IsConfigChanged() <-chan struct{} {
	_ = "STUB: not implemented"

	// Watch file and automate update.
	return nil
}

func (fp *fileDataSource) watch() { _ = "STUB: not implemented"; return }

// we only care about the config file with the following cases:
// 1 - if the config file was modified or created
// 2 - if the real path to the config file changed

// log.Println("error: ", err)
