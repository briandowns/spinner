// Copyright (c) 2026 Brian J. Downs
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package spinner

import (
	"bytes"
	"os"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func TestEraseUsesWriterFileWidth(t *testing.T) {
	f, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skip("needs a terminal")
	}
	defer func() {
		_ = f.Close()
	}()
	size := [4]uint16{24, 10}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size))); errno != 0 {
		t.Fatal(errno)
	}

	var out bytes.Buffer
	s := New(CharSets[9], 0)
	s.Writer = &out
	s.WriterFile = f
	s.lastOutputPlain = strings.Repeat("a", 25)
	s.erase()

	want := "\r\033[K\033[F\033[K\033[F\033[K"
	if out.String() != want {
		t.Errorf("erase wrote %q, want %q", out.String(), want)
	}
}
