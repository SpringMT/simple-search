package simplesearch

import (
	"strings"

	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"
)

var stopwords = map[string]struct{}{
	// よく出る助詞・助動詞・記号など
	"する": {}, "いる": {}, "ある": {}, "なる": {},
	"の": {}, "こと": {}, "これ": {}, "それ": {}, "あれ": {},
	"よう": {}, "ため": {}, "さん": {}, "すること": {},
	"です": {}, "ます": {}, "でした": {}, "では": {},
	"に": {}, "へ": {}, "で": {}, "から": {}, "まで": {},
	"と": {}, "が": {}, "は": {}, "も": {}, "や": {},
	"。": {}, "、": {}, "・": {}, "！": {}, "？": {},
}

type JapaneseTokenizer struct {
	*tokenizer.Tokenizer
}

func NewJapaneseTokenizer() (*JapaneseTokenizer, error) {
	t, err := tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
	if err != nil {
		return nil, err
	}
	return &JapaneseTokenizer{Tokenizer: t}, nil
}

func (t *JapaneseTokenizer) Tokenize(text string) ([]string, error) {
	tokens := t.Tokenizer.Tokenize(text)
	words := make([]string, 0, len(tokens))
	for _, tk := range tokens {
		pos := tk.POS()
		if len(pos) == 0 {
			continue
		}
		// 品詞情報
		mainPOS := pos[0]
		switch mainPOS {
		case "名詞", "動詞", "形容詞", "形容動詞":
			base, _ := tk.BaseForm()
			if base == "" || base == "*" {
				base = tk.Surface
			}
			base = strings.ToLower(strings.TrimSpace(base))
			if base == "" {
				continue
			}
			if _, ng := stopwords[base]; ng {
				continue
			}
			words = append(words, base)
		default:
			// 無視（助詞・助動詞・記号など）
		}
	}
	return words, nil
}
