package repository

import "testing"

func TestKeywordSearchTermsPreservesAPIIdentifiersAndChinesePhrases(t *testing.T) {
	terms := keywordSearchTerms("如何用 CreateEndpoint API 导入文档并查看切片？")
	want := []string{"createendpoint", "api", "导入文档", "切片"}
	for _, expected := range want {
		if !containsTerm(terms, expected) {
			t.Fatalf("expected term %q in %#v", expected, terms)
		}
	}
}

func TestKeywordSearchTermsIsBoundedAndDeduplicated(t *testing.T) {
	terms := keywordSearchTerms("火山方舟火山方舟火山方舟怎么创建和管理推理接入点以及查看限流错误码")
	if len(terms) > maxKeywordSearchTerms {
		t.Fatalf("expected at most %d terms, got %d", maxKeywordSearchTerms, len(terms))
	}
	seen := map[string]struct{}{}
	for _, term := range terms {
		if _, exists := seen[term]; exists {
			t.Fatalf("duplicate term %q", term)
		}
		seen[term] = struct{}{}
	}
}

func containsTerm(terms []string, expected string) bool {
	for _, term := range terms {
		if term == expected {
			return true
		}
	}
	return false
}
