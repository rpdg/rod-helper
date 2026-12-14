package rpa

import (
	"fmt"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"testing"
)

func getPage() (*rod.Page, error) {
	b, _, e := ConnectChromiumBrowser(true, false)
	if e != nil {
		return nil, e
	}

	p, e := b.Page(proto.TargetCreateTarget{
		URL:       `https://goplay.tools/`,
		NewWindow: false,
	})
	if e != nil {
		return nil, e
	}

	return p, nil
}

func Test_WaitElementHide(t *testing.T) {
	p, e := getPage()
	if e != nil {
		t.Fatal(e)
	}

	e = WaitElementShow(p, ".app-preloader__content", 20)
	if e != nil {
		t.Fatal(e)
	}
	e = WaitElementHide(p, ".app-preloader__content", 20)
	if e != nil {
		t.Fatal(e)
	}
	t.Log("loading hidden")

	e = WaitElementShow(p, ".view-lines", 20)
	if e != nil {
		t.Fatal(e)
	}
	t.Log("editor shown")
}

func Test_QueryElem(t *testing.T) {
	p, err := getPage()
	if err != nil {
		t.Fatal(err)
	}

	err = WaitElementShow(p, ".header__logo", 20)
	if err != nil {
		t.Fatal(err)
	}

	ele, err := QueryElem(p, ".header__logo")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(ele)
}

func Test_RaceShow(t *testing.T) {
	p, err := getPage()
	if err != nil {
		t.Fatal(err)
	}

	idx, ele, err := RaceShow(p, []string{".header__logo", ".app-preloader__content", ".view-lines"}, 20)
	if err != nil {
		t.Fatal(err)
	}

	t.Log(idx, ele)
}

// TestExtractUrlParam 测试 ExtractUrlParam 函数
func Test_ExtractUrlParam(t *testing.T) {
	tests := []struct {
		urlString   string
		paramName   string
		expected    string
		expectError bool
	}{
		// 正面测试用例
		{"http://example.com?foo=bar", "foo", "bar", false},
		{"http://example.com?name=John&age=30", "name", "John", false},
		{"http://example.com?name=John&age=30", "age", "30", false},

		// 负面测试用例
		{"", "foo", "", true},                           // 空 URL
		{"http://example.com", "", "", true},            // 空参数名
		{"http://example.com?foo=bar", "baz", "", true}, // 参数不存在
		{"invalid-url", "foo", "", true},                // 无效的 URL
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("URL: %s, Param: %s", test.urlString, test.paramName), func(t *testing.T) {
			result, err := ExtractUrlParam(test.urlString, test.paramName)
			if test.expectError {
				if err == nil {
					t.Errorf("expected an error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("did not expect an error but got: %v", err)
				}
				if result != test.expected {
					t.Errorf("expected %s but got %s", test.expected, result)
				}
			}
		})
	}
}
