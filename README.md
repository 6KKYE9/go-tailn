# go-tailn

看日志最后几行，`tail -n` 也行，但这个是纯 Go 单文件，没环境依赖，而且内存恒定——再大的文件也只留最后 n 行在内存里，不会一口气全读进来。

```bash
cat app.log | go-tailn -n 50        # 最后 50 行
cat app.log | go-tailn -n 0         # 全部输出
```

## 用法

```bash
go-tailn [选项] < 文本
  -n 10   取最后几行，0 表示全部
```

从标准输入读，结果打到标准输出。

## 为什么自己写一个

`tail` 在 Windows 上要么没有、要么是三方包。这个编译出来一个 exe 扔哪都能跑。流式处理那部分是关键：边读边丢，buffer 永远只有 n 行大小，几 GB 的日志也不怕。

## 当库用

`Tail(lines, n)` 切出尾部，`TailReader(r, w, n)` 流式处理。
