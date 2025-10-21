package simplesearch

import (
	"testing"
)

func TestSearch_Basic(t *testing.T) {
	// テストデータ
	corpus := []string{
		"東京は日本の首都です",
		"大阪は日本の第二の都市です",
		"京都は古都として有名です",
		"北海道は寒い地域です",
		"沖縄は暖かい地域です",
	}

	// クエリ: "日本の首都"
	query := "日本の首都"
	topK := 3

	// 検索実行
	results := Search(query, corpus, topK)

	// 結果の検証
	if len(results) != topK {
		t.Errorf("期待される結果数は %d ですが、実際は %d です", topK, len(results))
	}

	// 最上位の結果が "東京は日本の首都です" であることを確認
	if results[0].Text != "東京は日本の首都です" {
		t.Errorf("最上位の結果は「東京は日本の首都です」であるべきですが、実際は「%s」です", results[0].Text)
	}

	// スコアが降順であることを確認
	for i := 0; i < len(results)-1; i++ {
		if results[i].Score < results[i+1].Score {
			t.Errorf("スコアが降順ではありません: results[%d].Score=%f < results[%d].Score=%f",
				i, results[i].Score, i+1, results[i+1].Score)
		}
	}

	// スコアが0以上1以下であることを確認（コサイン類似度の範囲）
	for i, result := range results {
		if result.Score < 0 || result.Score > 1 {
			t.Errorf("results[%d].Score=%f が範囲外です（期待: 0 <= score <= 1）", i, result.Score)
		}
	}
}
