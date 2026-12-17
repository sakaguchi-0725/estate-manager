# 0001 物件画像は CloudFront の署名付き URL へ PUT してアップロードする

- ステータス: Accepted
- 日付: 2026-12-14

## 背景

店舗スタッフが登録する物件画像を、ブラウザからどこへどう送るかを決める。

- 画像は1物件10枚まで、1枚10MB まで、形式は JPEG・PNG
- 画面・API・画像を同じドメインで配信している
- 画像は S3 に保存し、CloudFront から配信する

## 決定

- API が CloudFront の署名付き URL（`/uploads/{id}`）を発行し、ブラウザは画像を本文としてそのまま PUT する
- CloudFront は OAC で署名して S3 に書き込む
- 物件の保存時に、アップロード済みの画像のサイズと形式を API が検査し、縮小・圧縮して物件の画像として保存する
- アップロード先に残った画像は S3 のライフサイクルで1日後に消す

## 検討した案

- **CloudFront の署名付き URL へ PUT（採用）**
  - 同じドメインのため、S3 の CORS を設定せずに済む
  - multipart/form-data を使わずに送れる
  - サイズと Content-Type をアップロード時に制限できない
- **S3 の署名付き POST**
  - ポリシーでサイズ（`content-length-range`）と Content-Type をアップロード時に制限できる
  - S3 のドメインへ直接送るため、S3 の CORS の設定が要る
  - multipart/form-data で送る必要がある
- **API が画像を受け取って S3 に保存する**
  - multipart/form-data の受け取りと、画像の本文の中継を API が担う

## 影響

- 10MB の上限と JPEG・PNG の形式は保存時にしか検査できず、上限を超える画像も一度は S3 に置かれる
- URL の署名に使う鍵ペアを CloudFront のキーグループに登録し、秘密鍵を API に渡す
