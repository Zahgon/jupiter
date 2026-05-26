// Copyright 2022 Douyu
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

package cmd

import (
	"github.com/urfave/cli"
)

const (
	// 存放于git上的模板module
	gitOriginModuleName = "douyu/jupiter-layout"

	oneDayUnix = 24 * 60 * 60
)

func getRemote(remote string) string { _ = "STUB: not implemented"; return "" }

func getGlobalLayoutPath(path string) string { _ = "STUB: not implemented"; return "" }

func getGlobalLayoutLockPath(path string) string { _ = "STUB: not implemented"; return "" }

// New 生成项目
func New(c *cli.Context) error {
	_ = "STUB: not implemented"
	// 生成app
	return nil
}

// 生成项目

// generate 生成项目
func generate(c *cli.Context, remote string) error { _ = "STUB: not implemented"; return nil }

// "run to compile......",

type file struct {
	Path string
	Tmpl []byte
}

// test-go => test
func generateName(pname string) string { _ = "STUB: not implemented"; return "" }

type config struct {
	// foo
	Alias string
	// remote template
	Remote string
	// test-go
	Dir string
	// $GOPATH/src/test-go
	GoDir string
	// $GOPATH
	GoPath string
	// test
	Name string
	// TemplatePath
	TemplatePath string
	// Files
	Files []*file

	IsFront bool
	// Comments
	Comments []string
}

// create 根据配置来生成模板对应的新项目
func create(c config) error {
	_ = "STUB: not implemented"
	// check if dir exists
	//
	//	if _, err := os.Stat(c.GoDir); !os.IsNotExist(err) {
	//		return fmt.Errorf("%s already exists", c.GoDir)
	//	}
	return nil
}

// 按ASCII字符排序，忽略大小写

// write the files

// 不打印vendor下目录

// vendor依赖目录不打印文件

// 计算相对于$GOPATH/src的路径之后
// 替换为真实的c.Dir

// +"/"+c.Type,

// print tree

func write(file, tmpl string) error { _ = "STUB: not implemented"; return nil }

// getFileInfosByGit 从git拉取最新的模板代码 并抽象成map[相对路径]文件流
func getFileInfosByGit(c *cli.Context, gitPath string) (fileInfos map[string]*file) {
	_ = "STUB: not implemented"
	// 查看临时文件之中是否已经存在该文件夹
	// os.Stat 获取文件信息
	return nil
}

// 不存在，拉取对应的仓库

// 这里的错误，是说明出现了未知的错误，应该抛出

// 判断是否需要刷新模板信息
// 存在文件才检查更新

// 获取模板的文件流
// io/fs为1.16新增标准库 低版本不支持
// os.FileInfo实现了和io/fs.FileInfo相同的接口 确保go低版本可以成功编译通过

// 过滤git目录中文件

// 拉取 jupiter-layout 仓库
func cloneGitRepo(path string, branch string) {
	_ = "STUB: not implemented"
	// 存放于git的模板地址
	return
}

// clone最新仓库的master分支
// 不存在则拉取模板

// 更新 jupiter-layout 仓库
func pullGitRepo(path string) { _ = "STUB: not implemented"; return }

// pull 最新仓库的master分支
// 不存在则拉取模板

// checkUpgrade 通过 https://api.github.com/repos/xxx/commits/branch 获取最后一次提交sha,判断本地提交是否一致，不一致则需要更新
func checkUpgrade(c *cli.Context, path string) bool { _ = "STUB: not implemented"; return false }

// 检查今天是否已经检查过更新

// 获取远端最后一次提交的 SHA

// 和本地对比，如果一致，那么不需要更新

// 由用户选择是否更新

// 检查模板的正确性
func checkGitCorrectness(path, branch string) { _ = "STUB: not implemented"; return }

// checkDays
//
//		存在文件，首先判断时间是否需要进行更新
//		不存在文件肯定是需要创建文件，并确定需要更新
//	 存在文件但是时间不是同一天，那么也需要进行更新
//	 需要更新的同时，更新文件的修改时间
func checkDays(path string) bool { _ = "STUB: not implemented"; return false }

// 这里的错误，是说明出现了未知的错误，应该抛出

func createTempLock(path string) { _ = "STUB: not implemented"; return }

func getRemoteLastCommitSha() (string, error) { _ = "STUB: not implemented"; return "", nil }

// getLocalLastSha 获取本地最后一次的提交sha
func getLocalLastSha(path, branch string) string { _ = "STUB: not implemented"; return "" }

func userSelectUpgrade() bool { _ = "STUB: not implemented"; return false }

func newApp(c *cli.Context) error { _ = "STUB: not implemented"; return nil }

// "run to compile......",

// getFileInfosByGit 从git拉取最新的模板代码 并抽象成map[相对路径]文件流
func getAppFileInfosByGit(c *cli.Context, gitPath string) (fileInfos map[string]*file) {
	_ = "STUB: not implemented"
	// 查看临时文件之中是否已经存在该文件夹
	// os.Stat 获取文件信息
	return nil
}

// 不存在，拉取对应的仓库

// 这里的错误，是说明出现了未知的错误，应该抛出

// 判断是否需要刷新模板信息
// 存在文件才检查更新

// 如果存在cmd/exampleserver，则直接取当前项目的exampleserve为模版

// 获取模板的文件流
// io/fs为1.16新增标准库 低版本不支持
// os.FileInfo实现了和io/fs.FileInfo相同的接口 确保go低版本可以成功编译通过

// 如果app存在，则说明是基于exampleserver创建一个app
