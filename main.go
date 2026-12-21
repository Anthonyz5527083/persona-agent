package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func main() {
	personaName := flag.String("persona", "", "要模拟的人物名字")
	scene := flag.String("scene", "", "情境和对方说的话，不填则从标准输入读取")
	all := flag.Bool("all", false, "让所有人物和普通回答回答同一个情境")
	withBaseline := flag.Bool("baseline", false, "运行不加人物设定的普通回答")
	list := flag.Bool("list", false, "列出所有人物")
	dry := flag.Bool("dry", false, "只打印将要发送的提示词，不调用接口")
	out := flag.String("out", "", "把人物、输入和输出追加写入这个文件")
	personasFile := flag.String("personas", "", "人物设定文件，默认用程序目录下的 personas.json")
	historyFile := flag.String("history", "", "之前的对话记录文件，用来接着追问；不填就是单独一轮")
	flag.Parse()

	// 人物设定从文件读取。
	loaded, err := loadPersonas(*personasFile)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	personas = loaded

	if *list {
		printPersonas()
		return
	}

	// 确定要运行哪些人物。
	var selected []Persona
	if *all {
		selected = append(selected, personas...)
		selected = append(selected, baseline)
	} else if *personaName != "" {
		p, found := findPersona(*personaName)
		if !found {
			fmt.Println("没有叫“" + *personaName + "”的人物。用 -list 查看可选人物。")
			os.Exit(1)
		}
		selected = append(selected, p)
		if *withBaseline {
			selected = append(selected, baseline)
		}
	} else if *withBaseline {
		selected = append(selected, baseline)
	} else {
		fmt.Println("请用 -persona 指定人物，或用 -all 让所有人物和普通回答都回答。用 -baseline 只看普通回答，用 -list 查看人物。")
		os.Exit(1)
	}

	// 情境：优先用 -scene，没有就从标准输入读。
	sceneText := strings.TrimSpace(*scene)
	if sceneText == "" {
		sceneText = readSceneFromStdin()
	}
	if sceneText == "" {
		fmt.Println("没有输入情境。请用 -scene 传入，或从标准输入输入。")
		os.Exit(1)
	}

	// 之前的对话：只有指定 -history 时才读取。
	history := ""
	if *historyFile != "" {
		data, err := os.ReadFile(*historyFile)
		if err != nil {
			fmt.Println("读取对话记录文件失败：" + err.Error())
			os.Exit(1)
		}
		history = strings.TrimSpace(string(data))
	}

	// 只看提示词时不需要密钥。
	if *dry {
		for _, p := range selected {
			printDry(p, sceneText, history)
		}
		return
	}

	apiKey := getAPIKey()
	if apiKey == "" {
		fmt.Println("没有找到 API 密钥。请先设置环境变量 DEEPSEEK_API_KEY（或 OPENAI_API_KEY），再重新运行。")
		fmt.Println("如果只想查看提示词，可以加 -dry。")
		os.Exit(1)
	}

	failed := false
	for _, p := range selected {
		systemPrompt := buildSystemPrompt(p)
		userMessage := buildUserMessage(sceneText, history)
		answer, err := callDeepSeek(apiKey, systemPrompt, userMessage)
		if err != nil {
			fmt.Println("【" + p.Name + "】出错：" + err.Error())
			failed = true
			continue
		}
		output := formatOutput(p, answer)
		fmt.Print(output)
		if *out != "" {
			err = appendRecord(*out, p, sceneText, history, answer)
			if err != nil {
				fmt.Println("写入记录文件失败：" + err.Error())
			}
		}
	}
	if failed {
		os.Exit(1)
	}
}

// printPersonas 列出所有人物和设定。
func printPersonas() {
	for _, p := range personas {
		fmt.Println(p.Name)
		fmt.Println("  关注：" + p.Focus)
		fmt.Println("  看重：" + p.Values)
		fmt.Println("  风格：" + p.Style)
	}
	fmt.Println(baseline.Name)
	fmt.Println("  不加人物设定，用来对比。")
}

// readSceneFromStdin 从标准输入读取情境。终端里直接运行时先提示一句。
func readSceneFromStdin() string {
	info, err := os.Stdin.Stat()
	if err == nil {
		isTerminal := info.Mode()&os.ModeCharDevice != 0
		if isTerminal {
			fmt.Println("请输入情境和对方说的话，输入完按 Ctrl+D（Windows 按 Ctrl+Z 再回车）结束：")
		}
	}
	reader := bufio.NewReader(os.Stdin)
	data, err := io.ReadAll(reader)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// printDry 打印某个人物将要发送的提示词。
func printDry(p Persona, scene string, history string) {
	fmt.Println("======== " + p.Name + " ========")
	fmt.Println("[system]")
	fmt.Print(buildSystemPrompt(p))
	fmt.Println("[user]")
	fmt.Println(buildUserMessage(scene, history))
	fmt.Println()
}

// formatOutput 整理成“回复 / 选择 / 理由”三段，方便对比。格式对不上时打印原文。
func formatOutput(p Persona, answer string) string {
	var b strings.Builder
	b.WriteString("【" + p.Name + "】\n")
	parsed := parseOutput(answer)
	if !parsed.OK {
		b.WriteString(strings.TrimSpace(answer) + "\n\n")
		return b.String()
	}
	b.WriteString("回复：" + parsed.Reply + "\n")
	b.WriteString("选择：" + parsed.Choice + "\n")
	b.WriteString("理由：" + parsed.Reason + "\n\n")
	return b.String()
}

// appendRecord 把一次运行追加写到记录文件，作为验证材料。
func appendRecord(path string, p Persona, scene string, history string, answer string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	now := time.Now().Format("2006-01-02 15:04:05")
	record := "---- " + now + " ----\n"
	record += "人物：" + p.Name + "\n"
	record += "模型：" + getModel() + "\n"
	if history != "" {
		record += "之前的对话：" + history + "\n"
	}
	record += "输入：" + scene + "\n"
	record += "输出：\n" + strings.TrimSpace(answer) + "\n\n"
	_, err = f.WriteString(record)
	return err
}
