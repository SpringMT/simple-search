package simplesearch

import (
	"log"
	"math"
	"sort"
)

type Doc struct {
	Text   string
	Tokens []string
	Vec    []float64
}

type Scored struct {
	Idx int
	Sim float64
}

type SearchResult struct {
	Text  string
	Score float64
}

var defaultTopK = 10

func Search(query string, corpus []string, topK int) []SearchResult {
	if topK == 0 || topK > len(corpus) {
		topK = defaultTopK
	}

	tokenizer, err := NewJapaneseTokenizer()
	if err != nil {
		log.Fatal(err)
	}

	tokenizedCorpusDocs := make([]Doc, len(corpus))
	terms := map[string]struct{}{}
	for i, c := range corpus {
		tokens, err := tokenizer.Tokenize(c)
		if err != nil {
			log.Fatal(err)
		}
		for _, t := range tokens {
			if _, ok := terms[t]; !ok {
				terms[t] = struct{}{}
			}
		}
		tokenizedCorpusDocs[i] = Doc{
			Text:   c,
			Tokens: tokens,
		}
	}
	termsSlice := make([]string, 0, len(terms))
	for t := range terms {
		termsSlice = append(termsSlice, t)
	}
	termIndex := map[string]int{}
	for i, t := range termsSlice {
		termIndex[t] = i
	}
	// nは総ドキュメント数
	n := float64(len(tokenizedCorpusDocs))
	// document frequency termが出現したドキュメント数
	// df[i] = termが出現したドキュメント数
	// iはtermIndex[t] つまりtermSliceのindex
	df := make([]int, len(termsSlice))
	for _, d := range tokenizedCorpusDocs {
		seen := map[int]struct{}{}
		for _, w := range d.Tokens {
			if j, ok := termIndex[w]; ok {
				seen[j] = struct{}{}
			}
		}
		for j := range seen {
			df[j]++
		}
	}
	idf := make([]float64, len(termsSlice))
	for i, count := range df {
		idf[i] = math.Log((n+1.0)/(float64(count)+1.0)) + 1.0
	}

	for i := range tokenizedCorpusDocs {
		tokenizedCorpusDocs[i].Vec = tfidfVec(tokenizedCorpusDocs[i].Tokens, termsSlice, idf)
	}

	queryTokens, err := tokenizer.Tokenize(query)
	if err != nil {
		log.Fatal(err)
	}
	queryVec := tfidfVec(queryTokens, termsSlice, idf)

	scores := make([]Scored, len(tokenizedCorpusDocs))
	for i := range tokenizedCorpusDocs {
		scores[i] = Scored{Idx: i, Sim: cosine(tokenizedCorpusDocs[i].Vec, queryVec)}
	}
	sort.Slice(scores, func(i, j int) bool { return scores[i].Sim > scores[j].Sim })

	results := make([]SearchResult, topK)
	for i := range topK {
		results[i] = SearchResult{Text: tokenizedCorpusDocs[scores[i].Idx].Text, Score: scores[i].Sim}
	}
	return results
}

func tfidfVec(tokens []string, terms []string, idf []float64) []float64 {
	if len(terms) != len(idf) {
		panic("vocab and idf size mismatch")
	}
	idx := make(map[string]int, len(terms))
	for i, w := range terms {
		idx[w] = i
	}
	tf := make([]float64, len(terms))
	if len(tokens) == 0 {
		return tf
	}
	counts := map[string]int{}
	for _, w := range tokens {
		counts[w]++
	}
	L := float64(len(tokens))
	for w, c := range counts {
		if j, ok := idx[w]; ok {
			tf[j] = (float64(c) / L) * idf[j]
		}
	}
	// L2正規化（コサイン用）
	norm := 0.0
	for _, x := range tf {
		norm += x * x
	}
	norm = math.Sqrt(norm)
	if norm == 0 {
		return tf
	}
	for i := range tf {
		tf[i] /= norm
	}
	return tf
}

func cosine(a, b []float64) float64 {
	if len(a) != len(b) {
		panic("vector size mismatch")
	}
	dot := 0.0
	for i := range a {
		dot += a[i] * b[i]
	}
	// どちらもL2正規化済みなので、そのまま内積がコサイン値
	return dot
}
