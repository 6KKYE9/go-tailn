package main

import (
	"bufio"
	"io"
)

// Tail 取最后 n 行。n<=0 时返回全部。
func Tail(lines []string, n int) []string {
	if n <= 0 || n >= len(lines) {
		return lines
	}
	return lines[len(lines)-n:]
}

// TailReader 流式读，只保留最后 n 行，内存恒定。
// 用切片当环形缓冲，读到哪丢到哪，最后剩下就是要的尾部。
func TailReader(r io.Reader, w io.Writer, n int) error {
	if n <= 0 {
		// 全部输出
		_, err := io.Copy(w, r)
		return err
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	buf := make([]string, 0, n)
	for sc.Scan() {
		buf = append(buf, sc.Text())
		if len(buf) > n {
			buf = buf[1:]
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	for _, l := range buf {
		if _, err := bw.WriteString(l + "\n"); err != nil {
			return err
		}
	}
	return nil
}
