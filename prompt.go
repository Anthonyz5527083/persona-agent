package main

import "strings"

// buildSystemPrompt 把人物设定拼成系统提示。普通回答不带任何人物设定。
func buildSystemPrompt(p Persona) string {
	if p.Name == baseline.Name {
		return buildBaselinePrompt()
	}
	var b strings.Builder
	b.WriteString("你在扮演一个叫" + p.Name + "的人，和一个朋友在对话。\n")
	b.WriteString("你在对话中关注：" + p.Focus + "\n")
	b.WriteString("你做决定时看重：" + p.Values + "\n")
	b.WriteString("你的说话风格：" + p.Style + "\n")
	b.WriteString("\n要求：\n")
	b.WriteString("1. 用这个人的身份和口吻回应对方，像日常聊天一样，回复一两句话就够。\n")
	b.WriteString("2. 回复要体现这个人的关注点和价值观，不要跳出角色，不要解释你在扮演谁。\n")
	b.WriteString("3. 如果对方给出了选项，要做出选择；没有明确选项时，写出你的打算。\n")
	b.WriteString("4. 严格按下面三行的格式输出，不要加别的内容：\n")
	b.WriteString("回复：<你对对方说的话>\n")
	b.WriteString("选择：<你的选择或打算>\n")
	b.WriteString("理由：<你这样选的原因>\n")
	return b.String()
}

// buildBaselinePrompt 是普通回答的系统提示，只保留通用要求和输出格式。
func buildBaselinePrompt() string {
	var b strings.Builder
	b.WriteString("你和一个朋友在对话。\n")
	b.WriteString("\n要求：\n")
	b.WriteString("1. 像日常聊天一样回应对方，回复一两句话就够。\n")
	b.WriteString("2. 如果对方给出了选项，要做出选择；没有明确选项时，写出你的打算。\n")
	b.WriteString("3. 严格按下面三行的格式输出，不要加别的内容：\n")
	b.WriteString("回复：<你对对方说的话>\n")
	b.WriteString("选择：<你的选择或打算>\n")
	b.WriteString("理由：<你这样选的原因>\n")
	return b.String()
}

// buildUserMessage 把情境和对方的话作为用户消息。
// history 是之前的对话，为空时和原来的单轮消息完全一样。
func buildUserMessage(scene string, history string) string {
	if history == "" {
		return "情境和对方说的话：\n" + scene
	}
	return "之前的对话：\n" + history + "\n\n情境和对方说的话：\n" + scene
}

// Parsed 是从模型输出里拆出来的三部分。
type Parsed struct {
	Reply  string
	Choice string
	Reason string
	OK     bool // 三部分都找到了才为 true
}

// parseOutput 按“回复：”“选择：”“理由：”拆分模型输出。
// 某一行没有标签时，接在上一部分后面，兼容换行的长回复。
func parseOutput(text string) Parsed {
	var result Parsed
	current := ""
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		label, value, found := splitLabel(line)
		if found {
			current = label
			appendPart(&result, current, value)
			continue
		}
		appendPart(&result, current, line)
	}
	result.Reply = strings.TrimSpace(result.Reply)
	result.Choice = strings.TrimSpace(result.Choice)
	result.Reason = strings.TrimSpace(result.Reason)
	result.OK = result.Reply != "" && result.Choice != "" && result.Reason != ""
	return result
}

// splitLabel 判断一行是否以三个标签之一开头。
func splitLabel(line string) (string, string, bool) {
	labels := []string{"回复", "选择", "理由"}
	for _, label := range labels {
		for _, sep := range []string{"：", ":"} {
			prefix := label + sep
			if strings.HasPrefix(line, prefix) {
				value := strings.TrimPrefix(line, prefix)
				return label, strings.TrimSpace(value), true
			}
		}
	}
	return "", "", false
}

// appendPart 把内容接到对应的部分后面。
func appendPart(p *Parsed, label string, value string) {
	switch label {
	case "回复":
		p.Reply = p.Reply + value + "\n"
	case "选择":
		p.Choice = p.Choice + value + "\n"
	case "理由":
		p.Reason = p.Reason + value + "\n"
	}
}
