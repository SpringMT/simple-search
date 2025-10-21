package simplesearch

import (
	"fmt"
	"testing"
)

// 小規模コーパスのテストデータ
var smallCorpus = []string{
	"東京は日本の首都です",
	"大阪は日本の第二の都市です",
	"京都は古都として有名です",
	"北海道は寒い地域です",
	"沖縄は暖かい地域です",
	"富士山は日本一高い山です",
	"琵琶湖は日本一大きい湖です",
	"新幹線は速い電車です",
	"ラーメンは美味しい食べ物です",
	"寿司は日本の代表的な料理です",
}

// 中規模コーパスのテストデータ生成
func generateMediumCorpus() []string {
	base := []string{
		"プログラミング言語にはPythonやGoなどがあります",
		"機械学習は人工知能の重要な分野です",
		"データベースは情報を管理するシステムです",
		"クラウドコンピューティングは現代のインフラです",
		"セキュリティは情報システムにおいて重要です",
		"アルゴリズムは問題解決の手順です",
		"フレームワークは開発を効率化します",
		"テストはソフトウェア品質を保証します",
		"デプロイは本番環境への展開です",
		"モニタリングはシステムの監視です",
		"コンテナは環境を仮想化する技術です",
		"マイクロサービスは分散アーキテクチャです",
		"APIはシステム間の連携を可能にします",
		"レスポンスタイムは性能の重要な指標です",
		"スケーラビリティは拡張性を表します",
		"キャッシュは処理を高速化します",
		"インデックスは検索を高速化します",
		"暗号化はデータを保護します",
		"認証はユーザーを識別します",
		"権限管理はアクセスを制御します",
	}
	corpus := make([]string, 0, 100)
	for i := 0; i < 5; i++ {
		for _, text := range base {
			corpus = append(corpus, fmt.Sprintf("%s - バリエーション%d", text, i+1))
		}
	}
	return corpus
}

// 大規模コーパスのテストデータ生成
func generateLargeCorpus() []string {
	base := generateMediumCorpus()
	corpus := make([]string, 0, 1000)
	for i := 0; i < 10; i++ {
		for _, text := range base {
			corpus = append(corpus, fmt.Sprintf("%s (コピー%d)", text, i+1))
		}
	}
	return corpus
}

// ベンチマーク: 小規模コーパス (10件)
func BenchmarkSearch_SmallCorpus(b *testing.B) {
	corpus := smallCorpus
	query := "日本の首都"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(query, corpus, 5)
	}
}

// ベンチマーク: 中規模コーパス (100件)
func BenchmarkSearch_MediumCorpus(b *testing.B) {
	corpus := generateMediumCorpus()
	query := "プログラミング言語"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(query, corpus, 10)
	}
}

// ベンチマーク: 大規模コーパス (1000件)
func BenchmarkSearch_LargeCorpus(b *testing.B) {
	corpus := generateLargeCorpus()
	query := "機械学習とデータベース"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(query, corpus, 10)
	}
}

// ベンチマーク: 長いクエリ
func BenchmarkSearch_LongQuery(b *testing.B) {
	corpus := generateMediumCorpus()
	query := "プログラミング言語にはPythonやGoやJavaやJavaScriptやRustなどの様々な種類があり、それぞれの言語には特徴があります"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(query, corpus, 10)
	}
}

// ベンチマーク: 長い文書を含むコーパス
func BenchmarkSearch_LongDocuments(b *testing.B) {
	corpus := []string{
		"人工知能は、コンピュータサイエンスの一分野であり、機械が人間のような知能を示すことを研究する分野です。機械学習、深層学習、自然言語処理など、様々なサブフィールドがあります。近年の技術革新により、画像認識、音声認識、自動翻訳などの分野で大きな進歩がありました。",
		"クラウドコンピューティングは、インターネットを介してコンピューティングリソースを提供する技術です。オンデマンドでリソースを利用でき、スケーラビリティやコスト効率に優れています。AWS、Azure、GCPなどの主要なクラウドプロバイダーが存在します。",
		"データベース管理システムは、データの保存、検索、更新を効率的に行うためのソフトウェアです。リレーショナルデータベース、NoSQLデータベース、グラフデータベースなど、様々な種類があります。それぞれの特性に応じて適切なデータベースを選択する必要があります。",
		"ソフトウェア開発において、テスト駆動開発（TDD）は重要な手法の一つです。最初にテストを書き、次に実装を行い、最後にリファクタリングを行うというサイクルを繰り返します。これにより、コードの品質が向上し、バグの早期発見が可能になります。",
		"セキュリティは、情報システムにおいて最も重要な要素の一つです。暗号化、認証、アクセス制御など、様々なセキュリティ対策が必要です。また、定期的なセキュリティ監査や脆弱性診断も重要です。サイバー攻撃の手法は日々進化しているため、常に最新の対策が求められます。",
	}
	corpus = append(corpus, generateMediumCorpus()...)
	query := "機械学習と人工知能"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(query, corpus, 10)
	}
}

// メモリ割り当てのベンチマーク: 小規模
func BenchmarkSearch_Memory_Small(b *testing.B) {
	corpus := smallCorpus
	query := "日本の首都"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(query, corpus, 5)
	}
}

// メモリ割り当てのベンチマーク: 大規模
func BenchmarkSearch_Memory_Large(b *testing.B) {
	corpus := generateLargeCorpus()
	query := "機械学習とデータベース"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(query, corpus, 10)
	}
}
