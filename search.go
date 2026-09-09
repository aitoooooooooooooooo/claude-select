package main

import (
	"errors"
	"strings"
	"unicode"
)

type searchTerm struct {
	text    string
	negated bool
}

// searchExpression 的组内条件用 AND 连接，组间用 OR 连接。
type searchExpression [][]searchTerm

// parseSearchExpression 解析关键词、排除条件、引号短语和反斜杠转义。
func parseSearchExpression(query string) (searchExpression, error) {
	runes := []rune(query)
	var expression searchExpression
	var group []searchTerm
	for i := 0; i < len(runes); {
		if unicode.IsSpace(runes[i]) {
			i++
			continue
		}
		if runes[i] == '|' {
			if len(group) == 0 {
				return nil, errors.New("| 两侧都需要搜索条件")
			}
			expression = append(expression, group)
			group = nil
			i++
			continue
		}

		negated := runes[i] == '!'
		if negated {
			i++
			if i == len(runes) || unicode.IsSpace(runes[i]) || runes[i] == '|' {
				return nil, errors.New("! 后需要紧接关键词，例如 !test")
			}
			if runes[i] == '!' {
				return nil, errors.New("! 不能重复；字面的 ! 请使用双引号或反斜杠转义")
			}
		}

		var word strings.Builder
		quoted := false
		for i < len(runes) {
			r := runes[i]
			if !quoted && (unicode.IsSpace(r) || r == '|') {
				break
			}
			switch r {
			case '\\':
				i++
				if i == len(runes) {
					return nil, errors.New("请补全反斜杠后的字符")
				}
				word.WriteRune(runes[i])
			case '"':
				quoted = !quoted
			default:
				word.WriteRune(r)
			}
			i++
		}
		if quoted {
			return nil, errors.New("请补全双引号")
		}
		if word.Len() == 0 {
			return nil, errors.New("关键词不能为空")
		}
		group = append(group, searchTerm{
			text:    strings.ToLower(word.String()),
			negated: negated,
		})
	}

	if len(group) > 0 {
		expression = append(expression, group)
	} else if len(expression) > 0 {
		return nil, errors.New("| 两侧都需要搜索条件")
	}
	return expression, nil
}

// matches 不区分大小写，每个关键词按连续子串匹配。
func (e searchExpression) matches(name string) bool {
	if len(e) == 0 {
		return true
	}
	name = strings.ToLower(name)
	for _, group := range e {
		groupMatches := true
		for _, term := range group {
			found := strings.Contains(name, term.text)
			if term.negated {
				found = !found
			}
			if !found {
				groupMatches = false
				break
			}
		}
		if groupMatches {
			return true
		}
	}
	return false
}
