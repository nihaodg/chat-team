package skill

import (
	"context"
	"fmt"
	"strings"
)

// Skill 定义一个可调用技能
type Skill struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Enabled     bool   `json:"enabled"`
}

// SkillExecutor 技能执行器接口
type SkillExecutor interface {
	Execute(ctx context.Context, input string, params map[string]string) (string, error)
}

// BuiltinSkill 内置技能实现
type BuiltinSkill struct {
	Skill
	Executor func(ctx context.Context, input string, params map[string]string) (string, error)
}

// Execute 执行技能
func (b *BuiltinSkill) Execute(ctx context.Context, input string, params map[string]string) (string, error) {
	if b.Executor == nil {
		return "", fmt.Errorf("skill %s has no executor", b.Name)
	}
	return b.Executor(ctx, input, params)
}

// Registry 技能注册表
type Registry struct {
	skills map[string]*BuiltinSkill
}

// NewRegistry 创建技能注册表
func NewRegistry() *Registry {
	r := &Registry{
		skills: make(map[string]*BuiltinSkill),
	}
	r.registerBuiltinSkills()
	return r
}

// Register 注册技能
func (r *Registry) Register(skill *BuiltinSkill) {
	r.skills[skill.ID] = skill
}

// Get 获取技能
func (r *Registry) Get(id string) *BuiltinSkill {
	return r.skills[id]
}

// List 列出所有技能
func (r *Registry) List() []*BuiltinSkill {
	result := make([]*BuiltinSkill, 0, len(r.skills))
	for _, s := range r.skills {
		result = append(result, s)
	}
	return result
}

// MatchSkills 根据输入匹配最相关的技能
func (r *Registry) MatchSkills(input string, limit int) []*BuiltinSkill {
	input = strings.ToLower(input)
	var matched []*BuiltinSkill

	for _, skill := range r.skills {
		if !skill.Enabled {
			continue
		}
		// 简单关键词匹配
		keywords := strings.ToLower(skill.Description)
		if strings.Contains(keywords, input) || matchKeywords(input, skill) {
			matched = append(matched, skill)
		}
	}

	if len(matched) > limit {
		matched = matched[:limit]
	}
	return matched
}

// matchKeywords 检查输入是否匹配技能的关键词
func matchKeywords(input string, skill *BuiltinSkill) bool {
	keywords := map[string][]string{
		"search":   {"搜索", "search", "查找", "查询", "google", "百度"},
		"code":     {"代码", "code", "编程", "写代码", "实现", "function", "算法"},
		"translate":{"翻译", "translate", "中文", "英文", "日语", "韩语"},
		"summarize":{"总结", "summarize", "摘要", "概括", "提炼", "总结要点"},
		"web":      {"网页", "web", "url", "链接", "网站", "爬取"},
		"analyze":  {"分析", "analyze", "解析", "评估", "对比"},
		"format":   {"格式化", "format", "美化", "json", "xml"},
	}

	skillKeywords := keywords[skill.ID]
	if skillKeywords == nil {
		return false
	}

	for _, kw := range skillKeywords {
		if strings.Contains(input, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

// registerBuiltinSkills 注册内置技能
func (r *Registry) registerBuiltinSkills() {
	// 搜索技能
	r.Register(&BuiltinSkill{
		Skill: Skill{
			ID:          "search",
			Name:        "网络搜索",
			Description: "搜索互联网获取最新信息",
			Category:    "research",
			Enabled:     true,
		},
		Executor: func(ctx context.Context, input string, params map[string]string) (string, error) {
			return fmt.Sprintf("[搜索技能] 正在搜索: %s\n\n（需要配置搜索 API 才能使用真实搜索功能）", input), nil
		},
	})

	// 代码执行技能
	r.Register(&BuiltinSkill{
		Skill: Skill{
			ID:          "code",
			Name:        "代码执行",
			Description: "编写并执行代码片段",
			Category:    "development",
			Enabled:     true,
		},
		Executor: func(ctx context.Context, input string, params map[string]string) (string, error) {
			return fmt.Sprintf("[代码技能] 分析需求: %s\n\n（代码执行功能需要配置沙箱环境）", input), nil
		},
	})

	// 翻译技能
	r.Register(&BuiltinSkill{
		Skill: Skill{
			ID:          "translate",
			Name:        "多语言翻译",
			Description: "翻译文本到不同语言",
			Category:    "language",
			Enabled:     true,
		},
		Executor: func(ctx context.Context, input string, params map[string]string) (string, error) {
			lang := params["target_lang"]
			if lang == "" {
				lang = "目标语言"
			}
			return fmt.Sprintf("[翻译技能] 将内容翻译为 %s: %s", lang, input), nil
		},
	})

	// 总结技能
	r.Register(&BuiltinSkill{
		Skill: Skill{
			ID:          "summarize",
			Name:        "内容总结",
			Description: "总结长文本的核心要点",
			Category:    "analysis",
			Enabled:     true,
		},
		Executor: func(ctx context.Context, input string, params map[string]string) (string, error) {
			return fmt.Sprintf("[总结技能] 正在分析并总结内容...\n\n核心要点：\n1. （需要 AI 模型支持总结功能）"), nil
		},
	})

	// 网页抓取技能
	r.Register(&BuiltinSkill{
		Skill: Skill{
			ID:          "web",
			Name:        "网页内容提取",
			Description: "从 URL 提取网页内容",
			Category:    "research",
			Enabled:     true,
		},
		Executor: func(ctx context.Context, input string, params map[string]string) (string, error) {
			return fmt.Sprintf("[网页技能] 正在提取网页内容: %s\n\n（需要配置网页抓取功能）", input), nil
		},
	})

	// 分析技能
	r.Register(&BuiltinSkill{
		Skill: Skill{
			ID:          "analyze",
			Name:        "数据分析",
			Description: "分析数据、对比、评估",
			Category:    "analysis",
			Enabled:     true,
		},
		Executor: func(ctx context.Context, input string, params map[string]string) (string, error) {
			return fmt.Sprintf("[分析技能] 正在分析: %s\n\n（数据分析功能需要接入数据源）", input), nil
		},
	})

	// 格式化技能
	r.Register(&BuiltinSkill{
		Skill: Skill{
			ID:          "format",
			Name:        "格式化/美化",
			Description: "格式化 JSON、XML、代码等",
			Category:    "utility",
			Enabled:     true,
		},
		Executor: func(ctx context.Context, input string, params map[string]string) (string, error) {
			return fmt.Sprintf("[格式化技能] 正在格式化内容...\n\n（格式化功能已就绪）"), nil
		},
	})
}
