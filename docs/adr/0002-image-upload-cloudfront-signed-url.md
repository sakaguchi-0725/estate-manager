# 0002 物件画像は CloudFront の署名付き URL へ PUT してアップロードする

## 決定

- API が CloudFront の署名付き URL（`/uploads/{id}`）を発行し、ブラウザは画像を本文としてそのまま PUT する
- CloudFront は OAC で署名して S3 に書き込む
- 物件の保存時に、アップロード済みの画像のサイズと形式を API が検査し、縮小・圧縮して物件の画像として保存する
- アップロード先に残った画像は S3 のライフサイクルで1日後に消す

## 理由

- 画面・API・画像を同じドメインで配信しているため、S3 の CORS を設定せずに済む
- multipart/form-data を使わずに送れる

## 影響

- CloudFront の署名付き URL ではサイズと Content-Type を制限できない。10MB の上限と JPEG・PNG の形式は保存時にしか検査できず、上限を超える画像も一度は S3 に置かれる
- URL の署名に使う鍵ペアを CloudFront のキーグループに登録し、秘密鍵を API に渡す
