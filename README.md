# minidb

Go で作る B+tree + WAL の組み込み KVS。目的は「DBの中身を自分の手で説明できるようになること」。

```sh
go test ./...        # 実装前は panic で落ちる。全部 ok になったらマイルストーン達成
```

## ロードマップ

各マイルストーンは「テストが通る」＋「学んだことを1本のメモ/ブログにする」で完了。

| # | パッケージ | 作るもの | 学ぶこと | 目安 |
|---|---|---|---|---|
| M1 | `pager` | 固定長4KiBページの読み書き・確保 | ファイルI/O、fsync、メタページ | 〜1週 |
| M2 | `buffer` | バッファプール（pin/unpin、dirty、LRU→Clock） | なぜDBはOSのページキャッシュに任せないのか | 1〜2週 |
| M3 | `page` | スロット付きページ、B+treeノードのエンコード | 可変長データの詰め方、ページ内断片化 | 1週 |
| M4 | `btree` | Get / Put / ノード分割 → Delete / マージ → 範囲スキャン | B+treeの不変条件、ファンアウトと高さ | 2〜3週 |
| M5 | `wal` | WALの追記・fsync、ページのLSN、起動時のredo | クラッシュリカバリ（ARIESの考え方）、torn page | 2〜3週 |
| M6 | `wal` | クラッシュ注入テスト（書き込み途中で kill -9 → 再起動して検証） | 「永続化した」と言える条件 | 1週 |
| M7 | `btree` | ラッチ・クラビングで並行アクセス | 並行制御、デッドロックの回避 | 2週 |
| M8 | `txn` | トランザクションと MVCC | 分離レベル、PostgreSQLとの比較 | 3週〜 |
| M9 | `bench` | bbolt / SQLite とのベンチ比較、公開 | 計測の作法、外に出す | 随時 |

## 並走する教材

- CMU 15-445 Database Systems（講義動画・スライドが公開されている）
  - M1–M2 ↔ Storage / Buffer Pools、M4 ↔ B+Trees、M5 ↔ Logging & Recovery、M7–M8 ↔ Concurrency Control
- 『データ指向アプリケーションデザイン』3章（ストレージと検索）、7章（トランザクション）
- 読むと答え合わせになるコード: `go.etcd.io/bbolt`（Go製のB+tree KVS）、PostgreSQL の `src/backend/access/nbtree`

## ルール

- 先に実装を見ない。詰まったら教材 → bbolt の順で見る
- 「なぜそうするか」をコードコメントかメモに残す（あとで登壇ネタになる）
