package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"goorm/pkg/detector"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "init":
		initCommand(args)
	case "gen":
		genCommand(args)
	case "watch":
		watchCommand(args)
	case "build":
		buildCommand(args)
	case "test":
		testCommand(args)
	case "fixture":
		fixtureCommand(args)
	case "version":
		versionCommand(args)
	case "help":
		printUsage()
	case "setup":
		setupCommand(args)
	default:
		// 如果不是goorm命令，尝试传递给go命令
		passThroughToGo(command, args)
	}
}

func initCommand(args []string) {
	fmt.Println("正在初始化GoORM项目...")
	
	// 创建配置文件
	config := `# GoORM配置文件
# 开发模式设置
dev_mode: true
auto_generate: true

# 代码生成设置
generator:
  input_dir: "./model"
  output_suffix: "_gen.go"
  exclude_patterns:
    - "*_test.go"
    - "*_gen.go"

# 数据库连接（可选）
database:
  driver: "mysql"
  dsn: "user:password@tcp(localhost:3306)/dbname"

# 构建设置
build:
  tags: []
  race: false
  vet: true
`
	
	configFile := "goorm.yaml"
	if len(args) > 0 {
		configFile = args[0]
	}
	
	err := os.WriteFile(configFile, []byte(config), 0644)
	if err != nil {
		fmt.Printf("创建配置文件失败: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("✅ 已创建配置文件: %s\n", configFile)
	fmt.Println("")
	fmt.Println("下一步:")
	fmt.Println("  1. 编辑配置文件中的数据库连接")
	fmt.Println("  2. 运行 'goorm gen' 生成模型代码")
	fmt.Println("  3. 开发时使用 'goorm watch' 自动生成代码")
	fmt.Println("  4. 生产环境使用 'goorm gen --build' 生成并构建")
}

func genCommand(args []string) {
	fmt.Println("扫描项目并生成模型代码...")
	
	// 解析参数
	flags := flag.NewFlagSet("gen", flag.ExitOnError)
	all := flags.Bool("all", false, "生成所有模型代码，即使已有生成文件")
	force := flags.Bool("force", false, "强制重新生成所有文件")
	build := flags.Bool("build", false, "生成后执行构建")
	output := flags.String("output", "", "指定输出目录")
	
	if err := flags.Parse(args); err != nil {
		fmt.Printf("参数解析失败: %v\n", err)
		os.Exit(1)
	}
	
	// 扫描当前目录
	dir := "."
	if *output != "" {
		dir = *output
	}
	
	files, err := detector.ScanPackage(dir)
	if err != nil {
		fmt.Printf("扫描包失败: %v\n", err)
		os.Exit(1)
	}
	
	// 确定需要生成的文件
	var needGen []detector.FileInfo
	if *all || *force {
		needGen = files // 所有文件
	} else {
		needGen = detector.NeedGeneration(files)
	}
	
	if len(needGen) == 0 {
		fmt.Println("✅ 所有模型都已生成代码，无需操作")
		if *build {
			runGoBuild()
		}
		return
	}
	
	fmt.Printf("发现 %d 个模型需要生成代码:\n", len(needGen))
	for _, file := range needGen {
		fmt.Printf("  - %s (%d 个结构体)\n", filepath.Base(file.Path), len(file.Structs))
		
		// 调用现有的generator
		if err := generateFile(file.Path, *force); err != nil {
			fmt.Printf("生成 %s 失败: %v\n", file.Path, err)
			if !*force {
				os.Exit(1)
			}
		}
	}
	
	fmt.Println("✅ 代码生成完成")
	
	if *build {
		runGoBuild()
	}
}

func generateFile(filePath string, force bool) error {
	// 调用现有的generator
	genPath := strings.TrimSuffix(filePath, ".go") + "_gen.go"
	
	cmd := exec.Command("go", "run", "./cmd/generator/main.go",
		"-input", filePath,
		"-output", genPath)
	
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	return cmd.Run()
}

func watchCommand(args []string) {
	fmt.Println("启动文件监控...")
	fmt.Println("按 Ctrl+C 停止")
	
	// 简单的轮询实现（生产环境应使用fsnotify）
	interval := 2 * time.Second
	if len(args) > 0 {
		if dur, err := time.ParseDuration(args[0]); err == nil {
			interval = dur
		}
	}
	
	lastGen := time.Now()
	for {
		// 扫描文件
		files, err := detector.ScanPackage(".")
		if err != nil {
			fmt.Printf("扫描失败: %v\n", err)
			time.Sleep(interval)
			continue
		}
		
		needGen := detector.NeedGeneration(files)
		if len(needGen) > 0 && time.Since(lastGen) > 5*time.Second {
			fmt.Printf("检测到 %d 个模型需要生成代码\n", len(needGen))
			for _, file := range needGen {
				if err := generateFile(file.Path, false); err != nil {
					fmt.Printf("生成失败: %v\n", err)
				} else {
					fmt.Printf("已生成: %s\n", filepath.Base(file.Path))
				}
			}
			lastGen = time.Now()
		}
		
		time.Sleep(interval)
	}
}

func buildCommand(args []string) {
	fmt.Println("构建项目（自动生成代码）...")
	
	// 先执行代码生成
	genCommand([]string{"--build"})
	
	// 然后执行标准的 go build
	goArgs := append([]string{"build"}, args...)
	cmd := exec.Command("go", goArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		fmt.Printf("构建失败: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("✅ 构建完成")
}

func testCommand(args []string) {
	fmt.Println("运行测试（自动生成代码）...")
	
	// 先执行代码生成
	genCommand([]string{})
	
	// 然后执行标准的 go test
	goArgs := append([]string{"test"}, args...)
	cmd := exec.Command("go", goArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		fmt.Printf("测试失败: %v\n", err)
		os.Exit(1)
	}
}

func versionCommand(args []string) {
	fmt.Println("GoORM v0.1.0")
	fmt.Println("高性能、零反射的Go SQL操作库")
	fmt.Println("开发模式: 自动反射 + 智能代码生成")
	fmt.Println("生产模式: 一键切换至生成代码")
}

func setupCommand(args []string) {
	fmt.Println("🚀 GoORM 自动化开发环境设置")
	fmt.Println("")
	
	// 1. 检查并创建配置
	configFile := "goorm.yaml"
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		fmt.Println("📄 创建配置文件...")
		initCommand(args)
	} else {
		fmt.Printf("✅ 配置文件已存在: %s\n", configFile)
	}
	
	// 2. 启用预生成模式
	fmt.Println("")
	fmt.Println("⚙️  启用预生成模式...")
	fmt.Println("  预生成模式已默认启用，系统会在反射时自动检测新结构体。")
	fmt.Println("  如需禁用，请设置环境变量: GOORM_NO_AUTO_GEN=true")
	fmt.Println("")
	
	// 3. 生成现有模型代码
	fmt.Println("🔄 生成现有模型代码...")
	genCommand([]string{})
	fmt.Println("")
	
	// 4. 启动文件监控（可选）
	fmt.Println("👀 启动文件监控（可选）:")
	fmt.Println("  运行 'goorm watch' 在开发时自动监控文件变化")
	fmt.Println("  或使用 'goorm watch 5s' 设置自定义检测间隔")
	fmt.Println("")
	
	// 5. 工作流指南
	fmt.Println("🎯 推荐的自动化开发工作流:")
	fmt.Println("  1. 定义模型结构体 (例如: user.go)")
	fmt.Println("  2. 正常开发业务逻辑")
	fmt.Println("  3. 首次使用模型时，系统自动检测并生成 user_gen.go")
	fmt.Println("  4. 下次构建时将自动使用生成的优化代码")
	fmt.Println("  5. 结构体变更时，系统自动重新生成，下次构建生效")
	fmt.Println("")
	
	// 6. 生产环境准备
	fmt.Println("🏭 生产环境准备:")
	fmt.Println("  运行 'goorm gen --build' 生成所有模型代码并构建")
	fmt.Println("  或设置环境变量 GOORM_MODE=generated 强制使用生成代码")
	fmt.Println("")
	
	fmt.Println("✅ 设置完成！现在您可以:")
	fmt.Println("  1. 开始定义模型结构体")
	fmt.Println("  2. 开发业务逻辑，系统会自动处理代码生成")
	fmt.Println("  3. 提交代码前，建议运行 'goorm gen' 确保所有模型已生成")
	fmt.Println("")
	fmt.Println("💡 提示: 开发时使用反射模式 (默认)，生产环境使用生成代码模式。")
	fmt.Println("      两者API完全兼容，无需修改业务代码。")
}

func passThroughToGo(command string, args []string) {
	// 如果不是goorm命令，直接传递给go命令
	goArgs := append([]string{command}, args...)
	cmd := exec.Command("go", goArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}

func runGoBuild() {
	cmd := exec.Command("go", "build", "./...")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		fmt.Printf("构建失败: %v\n", err)
		os.Exit(1)
	}
}

func fixtureCommand(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: goorm fixture <子命令> [参数]")
		fmt.Println("")
		fmt.Println("子命令:")
		fmt.Println("  load [dir]     从目录加载测试数据")
		fmt.Println("  clear [dir]    清空测试数据")
		fmt.Println("  help           显示帮助信息")
		return
	}
	
	subCommand := args[0]
	subArgs := args[1:]
	
	switch subCommand {
	case "load":
		fixtureLoadCommand(subArgs)
	case "clear":
		fixtureClearCommand(subArgs)
	case "help":
		fmt.Println("fixture 命令帮助:")
		fmt.Println("  从 fixtures/ 目录加载或清空测试数据")
		fmt.Println("")
		fmt.Println("示例:")
		fmt.Println("  goorm fixture load fixtures/")
		fmt.Println("  goorm fixture clear fixtures/")
	default:
		fmt.Printf("未知的子命令: %s\n", subCommand)
		fmt.Println("使用 'goorm fixture help' 查看帮助")
	}
}

func fixtureLoadCommand(args []string) {
	dir := "fixtures"
	if len(args) > 0 {
		dir = args[0]
	}
	
	fmt.Printf("从目录 %s 加载测试数据...\n", dir)
	fmt.Println("注意: fixture功能还在开发中")
	fmt.Println("TODO: 实现具体的数据加载逻辑")
}

func fixtureClearCommand(args []string) {
	dir := "fixtures"
	if len(args) > 0 {
		dir = args[0]
	}
	
	fmt.Printf("清空目录 %s 对应的测试数据...\n", dir)
	fmt.Println("注意: fixture功能还在开发中")
	fmt.Println("TODO: 实现具体的数据清空逻辑")
}

func printUsage() {
	fmt.Println("GoORM 智能工具链")
	fmt.Println("")
	fmt.Println("用法: goorm <命令> [参数]")
	fmt.Println("")
	fmt.Println("命令:")
	fmt.Println("  init [config]     初始化配置文件（默认: goorm.yaml）")
	fmt.Println("  setup             一键设置开发环境（推荐新用户）")
	fmt.Println("  gen [选项]        扫描并生成模型代码")
	fmt.Println("    --all           生成所有模型（即使已有生成文件）")
	fmt.Println("    --force         强制重新生成")
	fmt.Println("    --build         生成后执行构建")
	fmt.Println("    --output dir    指定输出目录")
	fmt.Println("  watch [interval]  监控文件变化并自动生成")
	fmt.Println("  build [go参数]    构建项目（自动生成代码）")
	fmt.Println("  test [go参数]     运行测试（自动生成代码）")
	fmt.Println("  fixture [子命令]  管理测试数据（加载/清空）")
	fmt.Println("    load [dir]      从目录加载测试数据")
	fmt.Println("    clear [dir]     清空测试数据")
	fmt.Println("  version           显示版本信息")
	fmt.Println("  help              显示帮助信息")
	fmt.Println("")
	fmt.Println("开发工作流:")
	fmt.Println("  1. goorm setup    一键设置开发环境（推荐）")
	fmt.Println("  2. 定义模型结构体")
	fmt.Println("  3. goorm watch    自动生成代码（开发时）")
	fmt.Println("  4. go build       正常构建（反射模式）")
	fmt.Println("  5. goorm gen --build  生产环境构建（生成代码模式）")
	fmt.Println("")
	fmt.Println("注意: 开发时使用反射模式，生产时使用生成代码模式")
	fmt.Println("      两者API完全兼容，无需修改业务代码")
}