package main

import (
	"flag"
	"fmt"
	"goorm/pkg/generator"
	"os"
)

func main() {
	input := flag.String("input", "", "输入Go源文件路径")
	output := flag.String("output", "", "输出生成文件路径")
	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "必须提供 -input 参数")
		os.Exit(1)
	}
	if *output == "" {
		fmt.Fprintln(os.Stderr, "必须提供 -output 参数")
		os.Exit(1)
	}

	structs, err := generator.ParseFile(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "解析文件失败: %v\n", err)
		os.Exit(1)
	}

	if len(structs) == 0 {
		fmt.Fprintln(os.Stderr, "未找到结构体定义")
		os.Exit(1)
	}

	code, err := generator.GenerateCode(structs[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "生成代码失败: %v\n", err)
		os.Exit(1)
	}

	outFile, err := os.Create(*output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建输出文件失败: %v\n", err)
		os.Exit(1)
	}
	defer outFile.Close()

	_, err = outFile.WriteString(code)
	if err != nil {
		fmt.Fprintf(os.Stderr, "写入文件失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("代码生成成功:", *output)
}
