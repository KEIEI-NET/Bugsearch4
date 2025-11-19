
## Phase 1: 正規表現ルールの精度向上 ✅ 完了

### 実施内容
1. ✅ BugSearch3から全ルールをインポート
2. ✅ AST-basedルールの自動スキップ機能実装
3. ✅ カテゴリ自動推定機能実装
4. ✅ 多言語対応（10言語）
5. ✅ テスト実行で7件の問題検出を確認

### 次のステップ
- より多くのテストケースでの検証
- ルールの精度調整
- False Positive削減

## Phase 2: 優先度の高いAST-basedルールの実装

### 優先度A（重要度：高）
以下のルールをGo言語で実装予定：

#### 1. Dead Code Detection (CFG001)
- **重要度**: 高
- **実装方法**: Go標準`go/ast`パッケージを使用
- **対象言語**: Go, Python, JavaScript
- **検出内容**: 
  - return後の到達不可能コード
  - 使用されない関数/変数
  - 条件が常にfalseのブロック

#### 2. Null Pointer Dereference (DFA015)
- **重要度**: 高（クラッシュの原因）
- **実装方法**: シンプルなデータフロー追跡
- **対象言語**: Go, Java, C/C++
- **検出内容**:
  - nil/nullチェック前の参照
  - 初期化されていないポインタの使用

#### 3. Uninitialized Variable (DFA001)
- **重要度**: 高
- **実装方法**: 変数宣言と使用の追跡
- **対象言語**: 全言語
- **検出内容**:
  - 宣言のみで初期化されていない変数の使用

### 優先度B（重要度：中）

#### 4. Unused Import (SEM001)
- **重要度**: 中（コード品質）
- **実装方法**: import文と使用箇所の照合
- **対象言語**: 全言語

#### 5. Type Mismatch (SEM010)
- **重要度**: 中
- **実装方法**: 型情報の追跡
- **対象言語**: TypeScript, Go, Java

### 優先度C（重要度：低）
- その他のセマンティック分析ルール
- 複雑なデータフロー分析

## 実装スケジュール

### Week 1-2: Go言語AST基盤の構築 ✅ 完了
- ✅ `internal/analyzer/ast` パッケージ作成
- ✅ Go標準`go/ast`パッケージの統合
- ✅ 基本的なAST走査機能の実装
- ✅ 単体テスト作成・実行成功

### Week 3-4: 優先度Aルールの実装 🚀 進行中
- ✅ CFG001: Dead Code Detection（完了・統合済み）
- 🔄 DFA015: Null Pointer Dereference（実装済み・未統合）
- ⏳ DFA001: Uninitialized Variable（次のステップ）

### Week 5-6: テストと検証
- 各ルールの単体テスト作成
- 実際のプロジェクトでの検証
- False Positive/Negative の調整

### Week 7-8: 優先度Bルールの実装
- SEM001: Unused Import
- SEM010: Type Mismatch

## 技術スタック

### Go言語用
- `go/ast`: Go標準ASTパーサー
- `go/parser`: ソースコード解析
- `go/types`: 型情報取得

### 多言語対応（将来）
- `tree-sitter-go`: Tree-sitterのGoバインディング
- 各言語のTree-sitterグラマー

## 成功指標

### Phase 1（現在）
- ✅ 82個の正規表現ルールが動作
- ✅ テストで問題検出を確認
- ✅ False Positiveが許容範囲内

### Phase 2（目標）
- 優先度Aルール3個が動作
- 実プロジェクトで有用な問題を検出
- False Positive率 < 10%

### Phase 3（長期目標）
- 全84個のAST-basedルールを実装
- BugSearch3と同等の検出精度
- 複数言語でのAST解析サポート
