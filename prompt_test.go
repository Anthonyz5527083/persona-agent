package main

import (
	"strings"
	"testing"
)

func TestParseOutput(t *testing.T) {
	text := "回复：我想等，馋他家的烤鱼好久了。\n咱先取个号，去河边逛一圈？\n选择：等\n理由：就是冲着烤鱼来的"
	p := parseOutput(text)
	if !p.OK {
		t.Fatal("应该解析成功")
	}
	if p.Choice != "等" {
		t.Fatalf("选择解析错误：%q", p.Choice)
	}
	if p.Reply != "我想等，馋他家的烤鱼好久了。\n咱先取个号，去河边逛一圈？" {
		t.Fatalf("回复解析错误：%q", p.Reply)
	}

	raw := parseOutput("随便说了一句")
	if raw.OK {
		t.Fatal("格式不对时不应标记为成功")
	}
}

func TestBaselinePrompt(t *testing.T) {
	loaded, err := loadPersonas("")
	if err != nil {
		t.Fatal(err)
	}
	personas = loaded
	prompt := buildSystemPrompt(baseline)
	for _, p := range personas {
		for _, word := range []string{p.Name, p.Focus, p.Values, p.Style} {
			if strings.Contains(prompt, word) {
				t.Fatalf("普通回答的提示词里不应有人物设定：%q", word)
			}
		}
	}
	for _, word := range []string{"回复：", "选择：", "理由："} {
		if !strings.Contains(prompt, word) {
			t.Fatalf("普通回答的提示词应保留输出格式：%q", word)
		}
	}
}

func TestUserMessageWithoutHistory(t *testing.T) {
	msg := buildUserMessage("买吗？", "")
	if msg != "情境和对方说的话：\n买吗？" {
		t.Fatalf("没有前文时用户消息应和原来一样：%q", msg)
	}
	withHistory := buildUserMessage("为什么？", "回复：不买")
	if !strings.HasPrefix(withHistory, "之前的对话：\n回复：不买") {
		t.Fatalf("有前文时应把前文放在前面：%q", withHistory)
	}
}

func TestLoadPersonasMissing(t *testing.T) {
	_, err := loadPersonas("不存在的文件.json")
	if err == nil {
		t.Fatal("人物文件不存在时应报错")
	}
}
