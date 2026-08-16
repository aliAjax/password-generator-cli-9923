# 随机密码生成器

这是一个从 0 实现的 Go 命令行随机密码生成工具。它使用 `crypto/rand` 生成密码，只把结果写到标准输出，不会写入文件或其他持久化存储。

## 功能

- 指定密码长度和生成数量。
- 独立启用大写字母、小写字母、数字和符号。
- 未指定字符类型时，默认启用全部四类字符。
- 每个已启用的字符类型在每个密码中至少出现一次。
- 支持排除易混淆字符：`I`、`l`、`1`、`O`、`0`、`o`。
- 多个密码按行输出，便于脚本消费。

## 目录结构

```text
.
├── cmd
│   └── password-generator
│       └── main.go
├── internal
│   ├── app
│   │   └── run.go
│   ├── charset
│   │   ├── charset.go
│   │   └── charset_test.go
│   ├── config
│   │   ├── options.go
│   │   └── parse.go
│   ├── generator
│   │   ├── generator.go
│   │   └── generator_test.go
│   ├── output
│   │   ├── output.go
│   │   └── output_test.go
│   └── validate
│       ├── options.go
│       └── options_test.go
├── Dockerfile
├── go.mod
└── README.md
```

## 构建

本机没有 Go 时可以直接用 Docker 构建：

```bash
docker build -t password-generator-cli .
```

如果本机已安装 Go，也可以：

```bash
go build -o bin/password-generator ./cmd/password-generator
```

## 运行

使用 Docker：

```bash
docker run --rm password-generator-cli -l 20 -n 3
```

使用本机二进制：

```bash
./bin/password-generator -l 20 -n 3
```

## 命令帮助

```text
Usage:
  password-generator [options]

Generate cryptographically secure random passwords to stdout.

Options:
  -l, --length int          password length (default 16)
  -n, --count int           number of passwords to generate (default 1)
      --upper               include uppercase letters
      --lower               include lowercase letters
      --digits              include digits
      --symbols             include symbols
      --exclude-ambiguous   exclude ambiguous characters: I l 1 O 0 o
  -h, --help                show this help
```

## 示例

默认生成一个包含全部字符类型的 16 位密码：

```bash
docker run --rm password-generator-cli
```

生成 3 个 20 位密码：

```bash
docker run --rm password-generator-cli --length 20 --count 3
```

只生成 12 位数字密码：

```bash
docker run --rm password-generator-cli -l 12 --digits
```

生成包含大小写字母和数字，并排除易混淆字符的密码：

```bash
docker run --rm password-generator-cli -l 16 --upper --lower --digits --exclude-ambiguous
```

生成包含大小写字母、数字和符号的密码：

```bash
docker run --rm password-generator-cli -l 16 --upper --lower --digits --symbols
```

输出始终是每行一个原始密码，不会添加标签，也不会落盘。
