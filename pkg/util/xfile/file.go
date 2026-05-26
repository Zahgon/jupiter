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

package xfile

import (
	"os"
)

// fileInfo describes a configuration file and is returned by fileStat.
type FileInfo struct {
	Uid  uint32
	Gid  uint32
	Mode os.FileMode
	Md5  string
}

// Exists return weather file existed
func Exists(fpath string) bool { _ = "STUB: not implemented"; return false }

// ListFiles returns all file names in `dir`
func ListFiles(dir string, ext string) []string { _ = "STUB: not implemented"; return nil }

// IsFileChanged reports whether src and dest config files are equal.
// Two config files are equal when they have the same file contents and
// Unix permissions. The owner, group, and mode must match.
// Returns false in other cases.
func IsFileChanged(src, dest string) (bool, error) { _ = "STUB: not implemented"; return false, nil }

// IsDirectory ...
func IsDirectory(path string) (bool, error) { _ = "STUB: not implemented"; return false, nil }

// RecursiveFilesLookup ...
func RecursiveFilesLookup(root string, pattern string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// RecursiveDirsLookup ...
func RecursiveDirsLookup(root string, pattern string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func recursiveLookup(root string, pattern string, dirsLookup bool) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func substr(s string, pos, length int) string { _ = "STUB: not implemented"; return "" }

func getParentDirectory(dirctory string) string { _ = "STUB: not implemented"; return "" }

// CheckAndGetParentDir ...
func CheckAndGetParentDir(path string) string {
	_ = "STUB: not implemented"
	// check path is the directory
	return ""
}

// MkdirIfNecessary ...
func MkdirIfNecessary(createDir string) error { _ = "STUB: not implemented"; return nil }

//前边的判断是否是系统的分隔符

//当前的目录

//在当前目录下生成md目录
