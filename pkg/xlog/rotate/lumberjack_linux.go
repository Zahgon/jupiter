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

// Package rotate provides a rolling logger.
//
// Note that this is v2.0 of rotate, and should be imported using gopkg.in
// thusly:
//
//   import "gopkg.in/natefinch/rotate.v2"
//
// The package name remains simply rotate, and the code resides at
// https://github.com/natefinch/rotate under the v2.0 branch.
//
// rotate is intended to be one part of a logging infrastructure.
// It is not an all-in-one solution, but instead is a pluggable
// component at the bottom of the logging stack that simply controls the files
// to which logs are written.
//
// rotate plays well with any logging package that can write to an
// io.Writer, including the standard library's log package.
//
// rotate assumes that only one process is writing to the output files.
// Using the same rotate configuration from multiple processes on the same
// machine will result in improper behavior.

//go:build linux
// +build linux

package rotate

import (
	"io"
	"os"
	"sync"
	"time"
)

const (
	backupTimeFormat = "2006-01-02T15-04-05.000"
	compressSuffix   = ".gz"
	defaultMaxSize   = 100
)

// ensure we always implement io.WriteCloser
var _ io.WriteCloser = (*Logger)(nil)

// Logger is an io.WriteCloser that writes to the specified filename.
//
// Logger opens or creates the logfile on first Write.  If the file exists and
// is less than MaxSize megabytes, rotate will open and append to that file.
// If the file exists and its size is >= MaxSize megabytes, the file is renamed
// by putting the current time in a timestamp in the name immediately before the
// file's extension (or the end of the filename if there's no extension). A new
// log file is then created using original filename.
//
// Whenever a write would cause the current log file exceed MaxSize megabytes,
// the current file is closed, renamed, and a new log file created with the
// original name. Thus, the filename you give Logger is always the "current" log
// file.
//
// Backups use the log file name given to Logger, in the form
// `name-timestamp.ext` where name is the filename without the extension,
// timestamp is the time at which the log was rotated formatted with the
// time.Time format of `2006-01-02T15-04-05.000` and the extension is the
// original extension.  For example, if your Logger.Filename is
// `/var/log/foo/server.log`, a backup created at 6:30pm on Nov 11 2016 would
// use the filename `/var/log/foo/server-2016-11-04T18-30-00.000.log`
//
// # Cleaning Up Old Log Files
//
// Whenever a new logfile gets created, old log files may be deleted.  The most
// recent files according to the encoded timestamp will be retained, up to a
// number equal to MaxBackups (or all of them if MaxBackups is 0).  Any files
// with an encoded timestamp older than MaxAge days are deleted, regardless of
// MaxBackups.  Note that the time encoded in the timestamp is the rotation
// time, which may differ from the last time that file was written to.
//
// If MaxBackups and MaxAge are both 0, no old log files will be deleted.
type Logger struct {
	// Filename is the file to write logs to.  Backup log files will be retained
	// in the same directory.  It uses <processname>-rotate.log in
	// os.TempDir() if empty.
	Filename string `json:"filename" yaml:"filename"`

	// MaxSize is the maximum size in megabytes of the log file before it gets
	// rotated. It defaults to 100 megabytes.
	MaxSize int `json:"maxsize" yaml:"maxsize"`

	// MaxAge is the maximum number of days to retain old log files based on the
	// timestamp encoded in their filename.  Note that a day is defined as 24
	// hours and may not exactly correspond to calendar days due to daylight
	// savings, leap seconds, etc. The default is not to remove old log files
	// based on age.
	MaxAge int `json:"maxage" yaml:"maxage"`

	// MaxBackups is the maximum number of old log files to retain.  The default
	// is to retain all old log files (though MaxAge may still cause them to get
	// deleted.)
	MaxBackups int `json:"maxbackups" yaml:"maxbackups"`

	// LocalTime determines if the time used for formatting the timestamps in
	// backup files is the computer's local time.  The default is to use UTC
	// time.
	LocalTime bool `json:"localtime" yaml:"localtime"`

	// Compress determines if the rotated log files should be compressed
	// using gzip. The default is not to perform compression.
	Compress bool `json:"compress" yaml:"compress"`

	// Interval determines the duration to rotate log files.
	// The default is not to rotate log files based on time.
	Interval time.Duration `json:"interval" yaml:"interval"`

	size  int64
	ctime time.Time
	file  *os.File
	mu    sync.Mutex

	millCh    chan bool
	startMill sync.Once
	queue     chan []byte
	reopen    chan struct{}
}

// NewLogger ...
func NewLogger() *Logger { _ = "STUB: not implemented"; return nil }

var (
	// currentTime exists so it can be mocked out by tests.
	currentTime = time.Now

	// osStat exists so it can be mocked out by tests.
	osStat = os.Stat

	// megabyte is the conversion factor between MaxSize and bytes.  It is a
	// variable so tests can mock it out and not need to write megabytes of data
	// to disk.
	megabyte = 1024 * 1024
)

// func (l *Logger) write(p []byte) (n int, err error) {
// 	l.mu.Lock()
// 	defer l.mu.Unlock()
// 	select {
// 	case <-l.reopen:
// 		if err := l.rotate(); err != nil {
// 			panic(err)
// 		}
// 		// n, err = l.file.Write(p)
// 		// l.size += int64(n)
// 		n = len(p)
// 		for len(p) > 0 {
// 			buf := _asyncBufferPool.Get().([]byte)
// 			num := copy(buf, p)
// 			l.queue <- buf[:num]
// 			p = p[num:]
// 		}

// 	default:
// 		l.queue <- append(_asyncBufferPool.Get().([]byte)[0:], p...)[:len(p)]

// 	}
// 	return n, err
// }

// buffer pool for asynchronous writer
var _asyncBufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 1024)
	},
}

// writer do the asynchronous write independently
// Take care of reopen, I am not sure if there need no lock
func (l *Logger) run() {
	_ = "STUB: not implemented"

	// nolint: gosimple
	return
}

// Write implements io.Writer.  If a write would cause the log file to be larger
// than MaxSize, the file is closed, renamed to include a timestamp of the
// current time, and a new log file is created using the original log file name.
// If the length of the write is greater than MaxSize, an error is returned.
func (l *Logger) Write(p []byte) (n int, err error) {
	_ = "STUB: not implemented"
	// return l.write(p)
	return 0, nil
}

// Close implements io.Closer, and closes the current logfile.
func (l *Logger) Close() error { _ = "STUB: not implemented"; return nil }

// close closes the file if it is open.
func (l *Logger) close() error { _ = "STUB: not implemented"; return nil }

// Rotate causes Logger to close the existing log file and immediately create a
// new one.  This is a helper function for applications that want to initiate
// rotations outside of the normal rotation rules, such as in response to
// SIGHUP.  After rotating, this initiates compression and removal of old log
// files according to the configuration.
func (l *Logger) Rotate() error { _ = "STUB: not implemented"; return nil }

// rotate closes the current file, moves it aside with a timestamp in the name,
// (if it exists), opens a new file with the original filename, and then runs
// post-rotation processing and removal.
func (l *Logger) rotate() error { _ = "STUB: not implemented"; return nil }

// openNew opens a new log file for writing, moving any old log file out of the
// way.  This methods assumes the file has already been closed.
func (l *Logger) openNew() error { _ = "STUB: not implemented"; return nil }

// Copy the mode off the old logfile.

// move the existing file

// this is a no-op anywhere but linux

// we use truncate here because this should only get called when we've moved
// the file ourselves. if someone else creates the file in the meantime,
// just wipe out the contents.

// backupName creates a new filename from the given name, inserting a timestamp
// between the filename and the extension, using the local time if requested
// (otherwise UTC).
func backupName(name string, local bool) string { _ = "STUB: not implemented"; return "" }

// openExistingOrNew opens the logfile if it exists and if the current write
// would not put it over MaxSize.  If there is no such file or the write would
// put it over the MaxSize, a new file is created.
func (l *Logger) openExistingOrNew(writeLen int) error { _ = "STUB: not implemented"; return nil }

// if we fail to open the old log file for some reason, just ignore
// it and open a new log file.

func ctime(file *os.File) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

// genFilename generates the name of the logfile from the current time.
func (l *Logger) filename() string { _ = "STUB: not implemented"; return "" }

// millRunOnce performs compression and removal of stale log files.
// Log files are compressed if enabled via configuration and old log
// files are removed, keeping at most l.MaxBackups files, as long as
// none of them are older than MaxAge.
func (l *Logger) millRunOnce() error { _ = "STUB: not implemented"; return nil }

// Only count the uncompressed log file or the
// compressed log file, not both.

// millRun runs in a goroutine to manage post-rotation compression and removal
// of old log files.
func (l *Logger) millRun() { _ = "STUB: not implemented"; return }

// what am I going to do, log this?

// mill performs post-rotation compression and removal of stale log files,
// starting the mill goroutine if necessary.
func (l *Logger) mill() { _ = "STUB: not implemented"; return }

// oldLogFiles returns the list of backup log files stored in the same
// directory as the current log file, sorted by ModTime
func (l *Logger) oldLogFiles() ([]logInfo, error) { _ = "STUB: not implemented"; return nil, nil }

// error parsing means that the suffix at the end was not generated
// by rotate, and therefore it's not a backup file.

// timeFromName extracts the formatted time from the filename by stripping off
// the filename's prefix and extension. This prevents someone's filename from
// confusing time.parse.
func (l *Logger) timeFromName(filename, prefix, ext string) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

// max returns the maximum size in bytes of log files before rolling.
func (l *Logger) max() int64 { _ = "STUB: not implemented"; return 0 }

// dir returns the directory for the current filename.
func (l *Logger) dir() string { _ = "STUB: not implemented"; return "" }

// prefixAndExt returns the filename part and extension part from the Logger's
// filename.
func (l *Logger) prefixAndExt() (prefix, ext string) { _ = "STUB: not implemented"; return "", "" }

// compressLogFile compresses the given log file, removing the
// uncompressed log file if successful.
func compressLogFile(src, dst string) (err error) { _ = "STUB: not implemented"; return nil }

// If this file already exists, we presume it was created by
// a previous attempt to compress the log file.

// logInfo is a convenience struct to return the filename and its embedded
// timestamp.
type logInfo struct {
	timestamp time.Time
	os.FileInfo
}

// byFormatTime sorts by newest time formatted in the name.
type byFormatTime []logInfo

// Less ...
func (b byFormatTime) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

// Swap ...
func (b byFormatTime) Swap(i, j int) { _ = "STUB: not implemented"; return }

// Len ...
func (b byFormatTime) Len() int { _ = "STUB: not implemented"; return 0 }
