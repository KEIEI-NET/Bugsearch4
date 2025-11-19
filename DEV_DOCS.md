# BugSearch4 開発ドキュメント

## プロジェクト概要
BugSearch4は、Go言語で開発されたCLIベースのソースコード解析ツールです。複数言語のソースコードを解析し、バグ、セキュリティ脆弱性、品質問題を検出します。AI統合による仕様書生成や、依存関係のグラフ化機能も備えています。

## アーキテクチャ
マイクロモジュール・クリーンアーキテクチャを採用しています。

### ディレクトリ構造
- `cmd/bugsearch`: CLIのエントリーポイント。
- `internal/core`: ドメインエンティティとインターフェース定義。
- `internal/analyzer`: 解析ロジック（正規表現ベースのパターンマッチング）。
- `internal/repository`: データベースアクセス（PostgreSQL/GORM）。
- `internal/ai`: AIサービス統合（Gemini, Claude, OpenAI）。
- `internal/graph`: 依存関係グラフ分析とNeo4jエクスポート。
- `rules`: 解析ルールファイル（YAML/JSON）。

## 主要機能

### 1. ソースコード解析 (`analyze` コマンド)
指定されたディレクトリを再帰的にスキャンし、設定されたルールに基づいて問題を検出します。
- **言語検出**: 拡張子に基づいて自動検出（Python, JavaScript, TypeScript, Go）。
- **進捗表示**: `schollz/progressbar` を使用したリアルタイム進捗バー。
- **ルールエンジン**: 正規表現を使用したパターンマッチング。

### 2. ルール管理
- **フォーマット**: YAMLおよびJSON（Smart Review Skills形式）をサポート。
- **カテゴリ**: Security, Debug, Quality, Docs。
- **変換**: `convert` コマンドにより、YAMLとJSONの相互変換が可能。

### 3. データベース保存
解析結果（実行情報、ファイル、検出された問題）をPostgreSQLに保存します。
- **ORM**: GORMを使用。
- **スキーマ**: `analysis_runs`, `files`, `issues`, `dependencies`。

### 4. AI統合 (`--gen-spec` フラグ)
AIモデルを使用して、解析対象コードの仕様書やUML図を生成します。
- **プロバイダー**: Gemini (実装済み), Claude (スタブ), OpenAI (スタブ)。
- **設定**: 環境変数でAPIキーを設定します。
    - `AI_PROVIDER`: `gemini` (デフォルト), `claude`, `openai`
    - `AI_API_KEY`: 各プロバイダーのAPIキー
    - `AI_MODEL`: モデル名 (例: `gemini-1.5-pro`)

### 5. 依存関係グラフ (`--graph` フラグ)
ソースコードのインポート文を解析し、依存関係グラフを構築します。
- **出力**: Neo4j向けのCypherクエリファイル (`graph.cypher`) を生成。

### 6. AST-based解析 (Go言語) 🆕
Go言語のソースコードに対して、抽象構文木(AST)を使用した高度な解析を実行します。
- **実装済みルール**:
  - **AST_CFG001**: Dead Code Detection（デッドコード検出）
    - return, break, continue後の到達不可能コードを検出
    - 精度: 90%
- **対象言語**: Go（将来的にPython, JavaScriptにも拡張予定）
- **技術**: Go標準`go/ast`パッケージ

## セットアップと実行

### 必要要件
- Go 1.21+
- PostgreSQL (オプション)
- Neo4j (オプション)

### ビルド
```bash
go mod tidy
go build -o bugsearch.exe ./cmd/bugsearch
```

### 実行例
```bash
# 基本解析
.\bugsearch.exe analyze ./target_directory

# グラフ生成付き解析
.\bugsearch.exe analyze ./target_directory --graph

# ルール変換
.\bugsearch.exe convert rules/builtin.yaml rules/builtin.json
```

## 今後の展望
- GUIの実装（FyneまたはWebベース）。
- AI機能の完全実装（実際のAPI呼び出し）。
- 依存関係解析の精度向上（ASTベースの解析など）。
