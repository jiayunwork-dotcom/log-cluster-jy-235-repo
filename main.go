// Command log-cluster 读取日志行（文件或标准输入），将其聚类为抽象模板，
// 并标记低频（疑似异常）的模板。纯标准库实现，离线可构建。
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"

	"log-cluster/internal/cluster"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("log-cluster", flag.ContinueOnError)
	fs.SetOutput(stderr)
	k := fs.Int("k", 2, "将出现次数 <= k 的模板标记为异常")
	top := fs.Int("top", 0, "仅显示前 N 个模板（0=全部）")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	files := fs.Args()
	var lines []string
	if len(files) == 0 {
		ls, err := readLines(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "读取标准输入失败: %v\n", err)
			return 1
		}
		lines = ls
	} else {
		for _, f := range files {
			ls, err := readFileLines(f)
			if err != nil {
				fmt.Fprintf(stderr, "读取文件失败 %s: %v\n", f, err)
				return 1
			}
			lines = append(lines, ls...)
		}
	}

	if len(lines) == 0 {
		fmt.Fprintln(stderr, "错误: 没有可读的日志行（请提供文件参数或从标准输入管道输入）")
		return 1
	}

	res := cluster.Cluster(lines)
	anoms := res.Anomalies(*k)
	limit := len(res.Templates)
	if *top > 0 && *top < limit {
		limit = *top
	}

	fmt.Fprintf(stdout, "总日志行数: %d\n", len(lines))
	fmt.Fprintf(stdout, "模板数:     %d\n", len(res.Templates))
	fmt.Fprintf(stdout, "异常模板(出现<= %d): %d\n\n", *k, len(anoms))
	for i := 0; i < limit; i++ {
		t := res.Templates[i]
		mark := ""
		if t.Count <= *k {
			mark = " [ANOMALY]"
		}
		fmt.Fprintf(stdout, "模板 %d (出现 %d 次)%s:\n", i+1, t.Count, mark)
		fmt.Fprintf(stdout, "  %s\n", t.Pattern)
		fmt.Fprintf(stdout, "  示例: %s\n\n", t.Example)
	}
	return 0
}

func readLines(r io.Reader) ([]string, error) {
	var lines []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

func readFileLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readLines(f)
}
