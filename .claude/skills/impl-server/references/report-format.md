# 計画と報告の書式

## 実装計画

```
## 実装計画: <ユースケース名>

### エンドポイント
- PATCH /me（UpdateUser）

### 作成・変更ファイル
internal/
  model/user.go                変更: <内容>
  user/
    update_user.go             新規: ユースケース
    usecase.go                 変更: Store に UpdateUser を追加
  postgres/user.go             変更: UpdateUser を実装
  http/user.go                 変更: interface・ハンドラーを追加
cmd/api/main.go                変更: DI
migrations/<timestamp>-<name>.sql  新規（必要な場合のみ）
test/user/update_user_test.go  新規

### シナリオ（docs/features/<usecase>.feature）
- 正常系: <シナリオ名>
- 異常系: <シナリオ名>

### 確認事項
- <ドキュメントから決められない点。なければ書かない>
```

## 完了報告

```
## 実装完了: <ユースケース名>

### テスト
- 正常系: <シナリオ名> — pass
- 異常系: <シナリオ名> — pass

### lint
- エラーなし

### 計画からの変更
- <変更点と理由。なければ書かない>
```
