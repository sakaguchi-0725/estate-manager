# テーブル定義

## 型の方針

- 主キーは `uuid DEFAULT uuidv7()`。連番だと ID を推測して他人のデータや非公開の物件にアクセスを試みられるため。UUIDv7 は時刻順に並び、連番に近いインデックス性能が出る
- 推測されても困らない初期データ（lines・stations）だけ `bigint GENERATED ALWAYS AS IDENTITY`
- 全テーブルに created_at・updated_at を持つ。障害調査やデータ修正で行の作成・更新日時が要るため
- 業務上の日時が行の作成日時と一致するもの（申請日時・登録日時・送信日時）は created_at を使い、別の列を作らない
- 区分値は `text` と CHECK 制約で持つ。PostgreSQL の enum 型は値の削除や並べ替えができず、マイグレーションが重くなるため

## lines（路線）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | bigint | | PK | 初期データで登録する。選択肢は id 順に並べる |
| name | 路線名 | text | | UNIQUE | |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

## stations（駅）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | bigint | | PK | 初期データで登録する |
| name | 駅名 | text | | UNIQUE | 複数の路線に停車する駅（大阪梅田・十三など）も1行にする |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

## line_stations（停車駅）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| line_id | 路線ID | bigint | | PK, FK → lines | |
| station_id | 駅ID | bigint | | PK, FK → stations | |
| display_order | 路線内の表示順 | integer | | UNIQUE (line_id, display_order) | |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

## properties（物件）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | uuid | | PK | |
| store_id | 店舗ID | uuid | | FK → stores | 取り扱い店舗 |
| name | 物件名 | text | | | |
| address | 住所 | text | | | |
| rent | 賃料 | integer | | CHECK (>= 0) | |
| management_fee | 管理費 | integer | | CHECK (>= 0) | |
| deposit | 敷金 | integer | | CHECK (>= 0) | |
| key_money | 礼金 | integer | | CHECK (>= 0) | |
| layout | 間取り | text | | CHECK (IN ('1R', '1K', '1DK', '1LDK', '2K', '2DK', '2LDK', '3LDK+')) | `3LDK+` は3LDK以上 |
| published | 公開状態 | boolean | | | 掲載をやめるときは false にし、物件は削除しない（お気に入り・問い合わせが参照し続けるため） |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

| インデックス | 用途 |
|---|---|
| (store_id) | 自店舗の物件一覧（SC-09） |

賃料・間取りなどの検索条件にはインデックスを作らない。物件は数百件なので、全件走査でも検索 1 秒以内の性能要件を満たすため。

## property_stations（最寄り駅）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| property_id | 物件ID | uuid | | PK, FK → properties | 1物件あたり1〜3件。上限はテーブルの制約で表せないため、アプリで検証する |
| station_id | 駅ID | bigint | | PK, FK → stations | |
| walk_minutes | 徒歩分数 | integer | | CHECK (> 0) | |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

| インデックス | 用途 |
|---|---|
| (station_id) | 駅による物件検索（SC-01） |

## property_images（物件画像）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | uuid | | PK | |
| property_id | 物件ID | uuid | | FK → properties | |
| storage_key | ストレージキー | text | | UNIQUE | S3 のキー。`properties/{物件ID}/{ランダム}.jpg`。画像を消したら行と S3 のオブジェクトを両方消す |
| display_order | 表示順 | integer | | UNIQUE (property_id, display_order) | 1が検索結果の画像になる |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

## stores（店舗）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | uuid | | PK | |
| name | 店舗名 | text | | | |
| address | 住所 | text | | | |
| license_authority | 免許権者 | smallint | | CHECK (BETWEEN 0 AND 47) | 0 が国土交通大臣、1〜47 が都道府県知事（JIS X 0401 の都道府県コード） |
| license_renewal_count | 免許の更新回数 | smallint | | CHECK (>= 1) | |
| license_number | 免許番号 | integer | | | 同じ会社の複数店舗が同じ番号を持つため一意にしない |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

## staffs（店舗スタッフ）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | uuid | | PK | 削除は物理削除し、Cognito のアカウントも消す（参照するテーブルがなく、履歴を残す要件もないため） |
| store_id | 店舗ID | uuid | | FK → stores | |
| cognito_sub | Cognito ユーザーID | uuid | | UNIQUE | |
| last_name | 姓 | text | | | |
| first_name | 名 | text | | | |
| email | メールアドレス | text | | UNIQUE | 問い合わせ通知（F-09）の宛先。ログインの正は Cognito |
| role | 区分 | text | | CHECK (IN ('manager', 'general')) | manager が管理責任者 |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

| インデックス | 用途 |
|---|---|
| UNIQUE (store_id) WHERE role = 'manager' | 管理責任者を1店舗1人に限る |

## applications（利用申請）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | uuid | | PK | |
| store_name | 店舗名 | text | | | |
| address | 住所 | text | | | |
| license_authority | 免許権者 | smallint | | CHECK (BETWEEN 0 AND 47) | |
| license_renewal_count | 免許の更新回数 | smallint | | CHECK (>= 1) | |
| license_number | 免許番号 | integer | | | |
| manager_last_name | 管理責任者の姓 | text | | | |
| manager_first_name | 管理責任者の名 | text | | | |
| manager_email | 管理責任者のメールアドレス | text | | | |
| status | 審査状態 | text | | CHECK (IN ('pending', 'approved', 'rejected')) | ほかの列との組み合わせは下表のとおり CHECK 制約で強制する |
| reviewer_id | 審査者ID | uuid | ○ | FK → admins | 審査したシステム管理者 |
| reviewed_at | 審査日時 | timestamptz | ○ | | |
| rejection_reason | 却下理由 | text | ○ | | |
| store_id | 店舗ID | uuid | ○ | UNIQUE, FK → stores | 承認で作成した店舗。承認後に店舗の情報が変わっても申請は書き換えない |
| created_at | 申請日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

| status | reviewer_id・reviewed_at | rejection_reason | store_id |
|---|---|---|---|
| pending | NULL | NULL | NULL |
| approved | NOT NULL | NULL | NOT NULL |
| rejected | NOT NULL | NOT NULL | NULL |

| インデックス | 用途 |
|---|---|
| (status, created_at) | 審査状態での絞り込みと申請日順の一覧（SC-14） |
| (license_authority, license_number) | 同じ免許番号の過去の申請（SC-15）。更新回数は含めない（免許は5年ごとの更新で更新回数だけが増えるため） |

## admins（システム管理者）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | uuid | | PK | 初期データで登録する |
| cognito_sub | Cognito ユーザーID | uuid | | UNIQUE | |
| email | メールアドレス | text | | UNIQUE | |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

## users（ユーザー）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | uuid | | PK | |
| cognito_sub | Cognito ユーザーID | uuid | | UNIQUE | |
| last_name | 姓 | text | | | |
| first_name | 名 | text | | | |
| email | メールアドレス | text | | UNIQUE | |
| phone | 電話番号 | text | | | 氏名・電話番号の正は DB で、Cognito にはメールアドレスだけを持たせる |
| created_at | 作成日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

## favorites（お気に入り）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| user_id | ユーザーID | uuid | | PK, FK → users | 解除したら行を物理削除する |
| property_id | 物件ID | uuid | | PK, FK → properties | |
| created_at | 登録日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

| インデックス | 用途 |
|---|---|
| (user_id, created_at) | 登録が新しい順の一覧（SC-04） |

## inquiries（問い合わせ）

| 物理名 | 論理名 | 型 | NULL | 制約 | 説明 |
|---|---|---|---|---|---|
| id | ID | uuid | | PK | |
| property_id | 物件ID | uuid | | FK → properties | |
| user_id | ユーザーID | uuid | ○ | FK → users | ログイン中に送ったユーザー |
| last_name | 姓 | text | | | 氏名・連絡先はユーザーの登録内容と別に送信時の値を持つ（ゲストも送れるため） |
| first_name | 名 | text | | | |
| email | メールアドレス | text | | | |
| phone | 電話番号 | text | ○ | | |
| body | 内容 | text | | | |
| created_at | 送信日時 | timestamptz | | DEFAULT now() | |
| updated_at | 更新日時 | timestamptz | | DEFAULT now() | |

| インデックス | 用途 |
|---|---|
| (property_id, created_at) | 自店舗の物件への問い合わせを送信日順に一覧（SC-11） |
