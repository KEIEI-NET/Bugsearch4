# BugSearch4

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**BugSearch4**は、Go言語で開発された次世代CLIベースのソースコード解析ツールです。複数言語のソースコードを解析し、セキュリティ脆弱性、品質問題、パフォーマンス問題を検出します。

## ✨ 主な機能

### 🔍 高度な解析エンジン
- **パターンベース解析**: 82個の正規表現ルールで即座に問題を検出
- **AST-based解析**: Go言語の抽象構文木を使用した高精度な解析
  - デッドコード検出
  - Null参照検出（実装済み）
  - 未初期化変数検出（計画中）

### 🌐 多言語対応
Python, JavaScript, TypeScript, Go, Java, C, C++, C#, PHP, Swift

### 🎯 検出カテゴリ
- **Security** (21ルール): SQL Injection, XSS, ハードコードされた認証情報など
- **Quality** (12ルール): コード重複、命名規則違反、グローバル変数の使用など
- **Performance** (12ルール): N+1クエリ、非効率なループ、メモリリークなど
- **Database** (11ルール): SELECT *アンチパターン、トランザクション管理など
- **Debug** (3ルール): console.log, print文の残存など

### 🤖 AI統合
- **Gemini**: プログラム仕様書とUML図の自動生成（完全実装）
- **Claude / OpenAI**: 対応予定

### 📊 データベース統合
- PostgreSQL対応（GORM使用）
- 解析結果の永続化
- 履歴管理と傾向分析

### 🕸️ 依存関係グラフ
- Neo4j Cypherクエリ生成
- インポート関係の可視化

## 🚀 クイックスタート

### インストール

```bash
# リポジトリのクローン
git clone https://github.com/yourusername/BugSearch4.git
cd BugSearch4

# 依存関係のインストール
go mod download

# ビルド
go build -o bugsearch.exe ./cmd/bugsearch
```

### 基本的な使い方

```bash
# ディレクトリを解析
./bugsearch analyze ./your-project

# 特定のファイルを解析
./bugsearch analyze ./your-file.py

# 依存関係グラフを生成
./bugsearch analyze ./your-project --graph

# AI仕様書生成（要APIキー設定）
./bugsearch analyze ./your-project --gen-spec
```

### ルール変換

```bash
# YAMLからJSONへ変換
./bugsearch convert rules/builtin.yaml rules/builtin.json

# JSONからYAMLへ変換
./bugsearch convert rules/builtin.json rules/builtin.yaml
```

## ⚙️ 設定

### 環境変数

```bash
# AI設定
export AI_PROVIDER=gemini        # gemini, claude, openai
export AI_API_KEY=your-api-key
export AI_MODEL=gemini-1.5-pro

# データベース設定（オプション）
export DATABASE_DSN="host=localhost user=postgres password=yourpassword dbname=bugsearch port=5432"
```

### 設定ファイル

`$HOME/.bugsearch.yaml`に設定を保存できます：

```yaml
database:
  dsn: "host=localhost user=postgres password=yourpassword dbname=bugsearch port=5432"

ai:
  enabled: true
  provider: gemini
  api_key: your-api-key
  model: gemini-1.5-pro
```

## 📈 解析結果の例

```
Starting analysis for: ./test_data
Loaded 82 rules
Analyzing... 100% [===============]

Analysis completed in 35.6ms
Total Files: 2
Total Issues: 9

[medium] AST_CFG001: Unreachable code detected after terminating statement (deadcode.go:5)
[medium] AST_CFG001: Unreachable code detected after terminating statement (deadcode.go:12)
[high] PY001: Bare except clause catches all exceptions (vulnerable.py:8)
[critical] SEC001: SQL query construction using string concatenation (vulnerable.py:11)
```

## 🏗️ アーキテクチャ

BugSearch4は、マイクロモジュール・クリーンアーキテクチャを採用しています：

```
cmd/bugsearch/          # CLIエントリーポイント
internal/
  ├── core/             # ドメインエンティティ
  ├── analyzer/         # 解析エンジン
  │   └── ast/          # AST解析（Go言語）
  ├── repository/       # データベースアクセス
  ├── ai/               # AI統合
  └── graph/            # 依存関係グラフ
rules/                  # 解析ルール（YAML/JSON）
```

## 📚 ドキュメント

- [開発ドキュメント](DEV_DOCS.md) - 技術詳細とAPI
- [AST実装計画](AST_IMPLEMENTATION_PLAN.md) - AST解析のロードマップ
- [実装レポート](IMPLEMENTATION_REPORT.md) - 現在の実装状況

## 🧪 テスト

```bash
# 全テストを実行
go test ./...

# 特定のパッケージをテスト
go test ./internal/analyzer
go test ./internal/analyzer/ast

# カバレッジ付きでテスト
go test -cover ./...
```

## 🔧 開発

### 新しいルールの追加

1. `rules/`ディレクトリに適切なカテゴリフォルダを選択
2. YAMLまたはJSON形式でルールを作成：

```yaml
id: CUSTOM001
name: Custom Rule Name
description: Rule description
severity: high
category: security
language:
  - python
  - javascript
pattern: 'regex_pattern_here'
message: 'Issue description'
suggestion: 'How to fix'
enabled: true
```

### AST-basedルールの追加

1. `internal/analyzer/ast/`に新しいアナライザーを実装
2. `internal/analyzer/service.go`の`performASTAnalysis`に統合
3. テストを`internal/analyzer/ast/ast_test.go`に追加

## 📊 統計

- **総ルール数**: 147個（83個稼働中、64個AST未実装）
- **対応言語**: 10言語
- **検出カテゴリ**: 8カテゴリ
- **コード行数**: ~2,500行
- **テストカバレッジ**: ~60%

## 🗺️ ロードマップ

### Phase 1: 基盤構築 ✅
- ✅ プロジェクト初期化
- ✅ CLIフレームワーク
- ✅ パターンベース解析エンジン

### Phase 2: BugSearch3統合 ✅
- ✅ 82ルールの移植
- ✅ YAML/JSON対応
- ✅ 進捗表示

### Phase 3: 拡張機能 ✅
- ✅ データベース統合
- ✅ AI統合（Gemini）
- ✅ 依存関係グラフ

### Phase 4: AST実装（進行中） 🚀
- ✅ Go AST基盤
- ✅ Dead Code Detection
- ⏳ Null Pointer Dereference
- ⏳ Uninitialized Variable
- ⏳ Python/JavaScript AST

### Phase 5: GUI開発（計画中） 📋
- ⏳ Fyneベースのデスクトップアプリ
- ⏳ Webダッシュボード
- ⏳ リアルタイム解析

## 🤝 貢献

貢献を歓迎します！以下の手順でお願いします：

1. このリポジトリをフォーク
2. 機能ブランチを作成 (`git checkout -b feature/amazing-feature`)
3. 変更をコミット (`git commit -m 'Add amazing feature'`)
4. ブランチにプッシュ (`git push origin feature/amazing-feature`)
5. プルリクエストを作成

## 📝 ライセンス

このプロジェクトはMITライセンスの下で公開されています。詳細は[LICENSE](LICENSE)ファイルを参照してください。

## 🙏 謝辞

- [BugSearch3](https://github.com/KEIEI-NET/BugSearch3) - オリジナルのPython実装
- [Cobra](https://github.com/spf13/cobra) - CLIフレームワーク
- [GORM](https://gorm.io/) - ORMライブラリ
- [Google Generative AI](https://ai.google.dev/) - AI統合

## 📧 連絡先

プロジェクトに関する質問や提案は、[Issues](https://github.com/yourusername/BugSearch4/issues)でお願いします。

---

**BugSearch4** - 次世代のコード品質を、今すぐに。
