# tinylib/msgp 後方互換性テストプロジェクト

このプロジェクトは、GoのMessagePackライブラリ `tinylib/msgp` を使用した後方互換性のテストを提供します。

## 概要

データ構造が進化する際の後方互換性を確認するため、以下のシナリオをテストします：

- **UserV1 → UserV2**: 基本構造から Email フィールドの追加
- **UserV1 → UserV3**: 複数の新しいフィールドの追加
- **UserV2 → UserV3**: 段階的なフィールドの追加
- **ProductV1 → ProductV2**: 在庫管理フィールドの追加

## セットアップ

1. 依存関係のインストール:
```bash
go mod download
```

2. msgp コードジェネレータのインストール:
```bash
go install github.com/tinylib/msgp@latest
```

3. コード生成:
```bash
go generate ./...
```

## テストの実行

すべてのテストを実行:
```bash
go test -v
```

特定のテストを実行:
```bash
go test -v -run TestUserV1ToV2Compatibility
```

## テストケース

### 1. 後方互換性テスト
- `TestUserV1ToV2Compatibility`: V1データがV2で読めることを確認
- `TestUserV1ToV3Compatibility`: V1データがV3で読めることを確認
- `TestUserV2ToV3Compatibility`: V2データがV3で読めることを確認
- `TestProductV1ToV2Compatibility`: 製品データの互換性確認

### 2. 前方互換性テスト
- `TestForwardCompatibilityV2ToV1`: 新しいバージョンのデータを古いバージョンで読む

### 3. 整合性テスト
- `TestRoundTripConsistency`: エンコード/デコードサイクルでのデータ整合性
- `TestEmptyOptionalFields`: オプションフィールドが空の場合の処理

## ベストプラクティス

1. **omitemptyタグの使用**: 新しいフィールドには `omitempty` タグを付けることで、古いバージョンとの互換性を保ちます
2. **フィールドの追加のみ**: 既存フィールドの削除や型変更は避けます
3. **デフォルト値**: 新しいフィールドのゼロ値が意味を持つようにします
4. **段階的な移行**: 大きな変更は複数のバージョンに分けて実施します

## 構造体のバージョン管理

```go
// V1: 初期バージョン
type UserV1 struct {
    ID   int64
    Name string
}

// V2: Email追加（後方互換性あり）
type UserV2 struct {
    ID    int64
    Name  string
    Email string `msg:"email,omitempty"`
}

// V3: 複数フィールド追加（後方互換性あり）
type UserV3 struct {
    ID        int64
    Name      string
    Email     string `msg:"email,omitempty"`
    Age       int    `msg:"age,omitempty"`
    IsActive  bool   `msg:"is_active,omitempty"`
    CreatedAt int64  `msg:"created_at,omitempty"`
}
```

## トラブルシューティング

### msgp コマンドが見つからない場合
```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

### テストが失敗する場合
1. `go generate ./...` を実行してコードを再生成
2. `go mod tidy` で依存関係を整理
3. `go clean -testcache` でテストキャッシュをクリア
