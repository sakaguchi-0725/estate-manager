---
name: commit
description: 変更を Conventional Commits 形式でコミットする。ユーザーがコミットを依頼したときに使う。
disable-model-invocation: true
allowed-tools: Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*)
---

# commit

## 手順

1. `git status` と `git diff`（ステージ済みは `git diff --staged`）で変更を確認する
2. コミット対象を決める
   - ステージ済みの変更があれば、それだけを対象にする
   - なければ変更全体を対象にする。ただし秘密情報を含みうるファイル（.env、認証情報、`*.local.*` など）は除く
3. 変更が複数の目的にまたがる場合は、目的ごとにコミットを分ける
4. [references/conventional-commits.md](references/conventional-commits.md) に従ってメッセージを決める
5. 作成するコミットを次のフォーマットで提示し、承認を得る
   - 承認されるまでコミットしない。修正を求められたら反映して再提示する

   ```
   以下のコミットを作成します。
   - <メッセージ>
   - <メッセージ>

   除外: <ファイル>（<理由>）
   ```

   - 除外がなければ「除外」の行を省く
6. 承認された内容でコミットする
7. `git log --oneline -n <コミット数>` で結果を示す
