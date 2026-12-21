package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Persona 是一个人物的设定。人物只是数据，程序逻辑对每个人物都一样。
type Persona struct {
	Name   string `json:"name"`   // 名字
	Focus  string `json:"focus"`  // 对话时关注什么
	Values string `json:"values"` // 做决定时看重什么
	Style  string `json:"style"`  // 说话风格
}

// defaultPersonasFile 是默认的人物设定文件。加人物、改性格或换成别的人群资料，只改这个文件。
const defaultPersonasFile = "personas.json"

// personas 是从人物文件读进来的所有人物。
var personas []Persona

// baseline 是不加人物设定的普通回答，用来和人物对比。
var baseline = Persona{Name: "普通回答"}

// findPersonasFile 找到人物文件。指定了路径就只用这个路径；
// 没指定时先找当前目录下的 personas.json，再找程序所在目录下的 personas.json。
func findPersonasFile(path string) (string, error) {
	if path != "" {
		_, err := os.Stat(path)
		if err != nil {
			return "", errors.New("找不到人物文件 " + path + "。")
		}
		return path, nil
	}
	_, err := os.Stat(defaultPersonasFile)
	if err == nil {
		return defaultPersonasFile, nil
	}
	exe, err := os.Executable()
	if err == nil {
		next := filepath.Join(filepath.Dir(exe), defaultPersonasFile)
		_, err = os.Stat(next)
		if err == nil {
			return next, nil
		}
	}
	return "", errors.New("找不到人物文件 personas.json。请把它放在程序所在的文件夹，或用 -personas 指定路径。")
}

// loadPersonas 从人物文件读取人物设定。
func loadPersonas(path string) ([]Persona, error) {
	file, err := findPersonasFile(path)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, errors.New("读取人物文件失败：" + err.Error())
	}
	var list []Persona
	err = json.Unmarshal(data, &list)
	if err != nil {
		return nil, errors.New("人物文件 " + file + " 不是正确的 JSON：" + err.Error())
	}
	if len(list) == 0 {
		return nil, errors.New("人物文件 " + file + " 里没有人物。")
	}
	for _, p := range list {
		if p.Name == "" {
			return nil, errors.New("人物文件 " + file + " 里有人物没有写 name。")
		}
		if p.Name == baseline.Name {
			return nil, errors.New("人物名字不能叫“" + baseline.Name + "”，这个名字留给对比用的普通回答。")
		}
	}
	return list, nil
}

// findPersona 按名字找人物。
func findPersona(name string) (Persona, bool) {
	for _, p := range personas {
		if p.Name == name {
			return p, true
		}
	}
	return Persona{}, false
}
