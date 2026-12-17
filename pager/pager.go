// Package pager は、ファイルを固定長ページの配列として扱う最下層のレイヤ。
//
// DBファイルのレイアウト:
//
//	offset 0         : page 0（メタページ。今はページ数だけ持つ）
//	offset PageSize  : page 1
//	offset PageSize*n: page n
//
// 上位レイヤ（バッファプール・B+tree）は「ページIDで読み書きする」ことだけを知っていればよく、
// ファイルのオフセット計算や fsync はここに閉じ込める。
package pager

import (
	"encoding/binary"
	"errors"
	"os"
)

// PageSize は1ページのバイト数。OSのページサイズ・SSDのブロックに合わせて 4KiB。
const PageSize = 4096

// PageID はページの番号。0 はメタページ用に予約する。
type PageID uint32

// InvalidPageID は「ページが無い」ことを表す。B+treeの子ポインタ等で使う。
const InvalidPageID PageID = 0

var (
	ErrPageOutOfRange = errors.New("pager: page id out of range")
	ErrBadBufferSize  = errors.New("pager: buffer must be exactly PageSize bytes")
)

// Pager はDBファイルへのページ単位のアクセスを提供する。
type Pager struct {
	file     *os.File
	numPages uint32 // メタページを含む総ページ数
}

// Open はDBファイルを開く。存在しなければ作成し、メタページ（page 0）を書き込む。
// 既存ファイルならメタページからページ数を復元する。
//
// TODO(M1):
//   - os.OpenFile で O_RDWR|O_CREATE で開く
//   - ファイルサイズが0なら新規: numPages=1 としてメタページを書き、Sync する
//   - そうでなければ page 0 を読み、先頭4バイト（little endian）から numPages を復元する
//   - ヒント: encoding/binary.LittleEndian
func Open(path string) (*Pager, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	if info.Size() == 0 {
		// 新規: メタページ（page 0）だけを持つ状態にする。
		meta := make([]byte, PageSize)
		binary.LittleEndian.PutUint32(meta[0:4], 1) // numPages = 1（メタページ自身）
		if _, err := file.WriteAt(meta, 0); err != nil {
			file.Close()
			return nil, err
		}
		if err := file.Sync(); err != nil {
			file.Close()
			return nil, err
		}
		return &Pager{file: file, numPages: 1}, nil
	}

	panic("TODO(M1): implement Open (残り: ④既存ファイルの復元)")
}

// NumPages はメタページを含む総ページ数を返す。
func (p *Pager) NumPages() uint32 { return p.numPages }

// ReadPage は id のページを buf に読み込む。buf は PageSize バイトでなければならない。
//
// TODO(M1):
//   - len(buf) != PageSize なら ErrBadBufferSize
//   - id >= numPages なら ErrPageOutOfRange
//   - ReadAt(buf, int64(id)*PageSize)
func (p *Pager) ReadPage(id PageID, buf []byte) error {
	panic("TODO(M1): implement ReadPage")
}

// WritePage は buf を id のページに書き込む。永続化は Sync を呼ぶまで保証しない。
//
// TODO(M1): ReadPage と同じチェックをして WriteAt する。
func (p *Pager) WritePage(id PageID, buf []byte) error {
	panic("TODO(M1): implement WritePage")
}

// AllocatePage は新しいページを末尾に確保し、そのIDを返す。中身はゼロ埋め。
//
// TODO(M1):
//   - id = numPages; numPages++
//   - ゼロ埋めのページを書き込む（ファイルを伸ばす）
//   - メタページの numPages も更新する
//
// 考えてみよう: ページを書いた後、メタページを書く前にクラッシュしたら何が起きる？
// （→ M5 の WAL で解決する問題。今はメモしておくだけでOK）
func (p *Pager) AllocatePage() (PageID, error) {
	panic("TODO(M1): implement AllocatePage")
}

// Sync はOSのページキャッシュをディスクへ書き出す（fsync）。
func (p *Pager) Sync() error {
	return p.file.Sync()
}

// Close はメタページを書いてから Sync し、ファイルを閉じる。
//
// TODO(M1)
func (p *Pager) Close() error {
	return p.file.Close() // 仮実装: メタページの書き戻しと Sync は後で
}
