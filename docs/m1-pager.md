# M1: pager の仕組み

`pager` は DB の最下層。「ファイルを固定長ページの配列として扱う」ことだけを担当する。
上位レイヤ（バッファプール・B+tree）は「ページ番号で読み書きする」ことだけ知っていればよく、
ファイルのオフセット計算や fsync はここに閉じ込める。

```mermaid
flowchart TB
    BT["B+tree（M4）"] --> BP["buffer pool（M2）"]
    BP --> PG["pager（M1）← ここ"]
    PG --> FILE[("test.db<br/>普通のファイル1個")]
```

## DB ファイルは「4096バイトの箱が並んだ1本のファイル」

minidb が作るのは `test.db` のような普通のファイル1個。これを 4096 バイト（4KiB）ごとに区切り、**ページ**と呼ぶ。

```mermaid
flowchart LR
    subgraph FILE["test.db"]
        direction LR
        P0["page 0<br/>メタページ<br/>offset 0"]
        P1["page 1<br/>offset 4096"]
        P2["page 2<br/>offset 8192"]
        PN["page N<br/>offset N × 4096"]
        P0 --- P1 --- P2 --- PN
    end
    style P0 fill:#fde68a,stroke:#b45309,color:#000
```

- page N の位置は `N × PageSize` バイト目。`ReadAt` / `WriteAt` に渡すオフセットがこれ。
- なぜ 4KiB か: OS のページサイズや SSD のブロックに合わせると、1ページの読み書きが無駄なく1回の I/O に収まるため。

## メタページ（page 0）

page 0 だけは特別扱いで、データではなく「このファイル自体の情報」を入れる。今は1つだけ持つ。

```mermaid
block-beta
    columns 5
    A["page 0（メタページ）4096バイト"]:5
    B["先頭 4バイト<br/>numPages<br/>(uint32 / LE)"]:1
    C["残り 4092バイト<br/>今は未使用（ゼロ）<br/>将来: 空きページ一覧、B+tree の根 など"]:4
    style A fill:#fde68a,stroke:#b45309,color:#000
```

- 先頭4バイト: ファイル内の総ページ数（メタページ自身を含む）。リトルエンディアンの uint32。
- ページ数はファイルサイズからも計算できるが、メタページに持たせておけば、将来
  「空きページの一覧」「B+tree の根のページ番号」などを同じ場所に足せる。
- `PageID` の 0 はメタページ用に予約されているので、B+tree の「子ポインタなし」を `InvalidPageID = 0` で表せる。

## 新規ファイルと既存ファイル

`Open(path)` は `O_CREATE` 付きで開くので、ファイルが無ければ空のファイルが作られる。
新規か既存かは**ファイルサイズが 0 かどうか**で判定する。

```mermaid
flowchart TD
    A["Open(path)"] --> B["os.OpenFile<br/>O_RDWR | O_CREATE"]
    B --> C["file.Stat() でサイズを取得"]
    C --> D{"サイズ == 0 ?"}
    D -- "はい（新規）" --> E["メタページを作る<br/>numPages = 1"]
    E --> F["WriteAt(meta, 0)"]
    F --> G["file.Sync()"]
    G --> R["Pager{file, numPages: 1} を返す"]
    D -- "いいえ（既存）" --> H["ReadAt で page 0 を読む"]
    H --> I["先頭4バイトから<br/>numPages を復元"]
    I --> R2["Pager{file, numPages} を返す"]
    style E fill:#bbf7d0,stroke:#15803d,color:#000
    style F fill:#bbf7d0,stroke:#15803d,color:#000
    style G fill:#bbf7d0,stroke:#15803d,color:#000
    style H fill:#e5e7eb,stroke:#6b7280,color:#000
    style I fill:#e5e7eb,stroke:#6b7280,color:#000
```

緑が実装済み（③）、灰色がこれから（④）。

## Open の実装メモ

| 手順 | 内容 | 状態 |
|---|---|---|
| ① | `os.OpenFile(path, O_RDWR\|O_CREATE, 0o644)` で開く | 済 |
| ② | `file.Stat()` でサイズを見て新規か判定 | 済 |
| ③ | 新規: メタページを書いて `Sync` | 済 |
| ④ | 既存: page 0 を読んで numPages を復元 | これから |

### 要点

- `O_RDWR`: ページを読むことも書くこともあるので読み書き両用。
- `O_CREATE`: 無ければ作る。これが無いと存在しないパスで `Open` が失敗する。
- `0o644`: 新規作成時のパーミッション（自分は読み書き、他は読み取りのみ）。
- エラーで途中離脱するときは `file.Close()` を忘れない。閉じないとファイルディスクリプタが溜まり、OS の上限に達する。

## なぜ Sync が要るのか

`WriteAt` は OS のキャッシュに載せただけで、ディスクには届いていない。`Sync`（fsync）で初めてディスクへの書き出しを要求する。

```mermaid
sequenceDiagram
    participant App as minidb
    participant OS as OS ページキャッシュ
    participant Disk as ディスク
    App->>OS: WriteAt(meta, 0)
    Note over OS: ここで電源断 → 書いたはずのメタページが消える
    App->>OS: file.Sync()
    OS->>Disk: キャッシュを書き出す
    Disk-->>App: 完了（この後は電源が落ちても残る）
```

## 用語

| 用語 | 意味 |
|---|---|
| ページ | ファイルを `PageSize`（4096）バイトで区切った1区画 |
| PageID | ページの番号。page N は offset `N × PageSize` |
| メタページ | page 0。ファイル自体の情報（今はページ数）を持つ |
| numPages | メタページを含む総ページ数 |
| fsync / Sync | OS のキャッシュをディスクへ書き出させる |

## あとで考えること

`AllocatePage` で、ページを書いた後にメタページを書く前にクラッシュしたら何が起きるか。
→ M5 の WAL で解決する。今はメモしておくだけでよい。

```mermaid
sequenceDiagram
    participant P as pager
    participant F as test.db
    P->>F: 新しいページ（page 1）を書く
    Note over P,F: ここでクラッシュ
    P--xF: メタページの numPages を更新（実行されない）
    Note over F: ファイルは 2 ページ分あるのに<br/>メタページは「1ページ」のまま
```
