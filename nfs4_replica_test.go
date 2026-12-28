package nfs

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"

	"github.com/go-git/go-billy/v5"
	"github.com/willscott/go-nfs-client/nfs/xdr"
)

type versionedInfo struct{ os.FileInfo }

func (versionedInfo) ChangeID() uint64      { return 42 }
func (versionedInfo) ChangeTime() time.Time { return time.Unix(100, 500) }
func (versionedInfo) ModTime() time.Time    { return time.Unix(88, 333) }
func TestNFSv4IndependentChangeAttributes(t *testing.T) {
	_, h, fs := newNFS4TestServer(t)
	info, err := fs.Lstat("/")
	if err != nil {
		t.Fatal(err)
	}
	bm := nfs4BitmapOf(nfs4AttrChange, nfs4AttrTimeMetadata, nfs4AttrTimeModify)
	for _, in := range []os.FileInfo{versionedInfo{info}, info} {
		attrs, status := nfs4BuildAttrs(context.Background(), h, &nfs4FileHandle{fs: fs}, in, bm)
		if status != nfs4OK {
			t.Fatal(status)
		}
		var got struct {
			Change           uint64
			Metadata, Modify nfs4Time
		}
		if err := xdr.Read(bytes.NewReader(attrs.Vals), &got); err != nil {
			t.Fatal(err)
		}
		if in == info {
			if got.Change != nfs4ChangeID(fs, nil) || got.Metadata != got.Modify {
				t.Fatalf("fallback: %+v", got)
			}
		} else if got.Change != 42 || got.Metadata != (nfs4Time{100, 500}) || got.Modify != (nfs4Time{88, 333}) {
			t.Fatalf("replica: %+v", got)
		}
	}
}

type guardedFS struct {
	billy.Filesystem
	flags int
}

func (fs *guardedFS) OpenFile(name string, flags int, mode os.FileMode) (billy.File, error) {
	fs.flags = flags
	return nil, os.ErrExist
}
func TestNFSv4GuardedOpenIsAtomic(t *testing.T) {
	srv, h, fs := newNFS4TestServer(t)
	guard := &guardedFS{Filesystem: fs}
	h.fs = guard
	id := nfs4TestCompoundClient(t, srv, h, "creator")
	for _, mode := range []uint32{nfs4CreateGuarded, nfs4CreateExclusive} {
		guard.flags = 0
		status, _ := nfs4RunCompound(t, srv, h, nfs4TestOp{nfs4OpPutRootFH, nil}, nfs4OpenFile(id, "index.lock", "writer", &nfs4CreateHow{Mode: mode}))
		const required = os.O_CREATE | os.O_EXCL
		if status != nfs4ErrExist || guard.flags&required != required {
			t.Fatalf("mode %d flags %x status %d", mode, guard.flags, status)
		}
	}
}

type denyHandler struct{ Handler }

func (denyHandler) AllowNFS4(uint32, []byte) bool { return false }
func TestNFSv4RestrictCompound(t *testing.T) {
	srv, h, _ := newNFS4TestServer(t)
	status, _ := nfs4RunCompound(t, srv, denyHandler{h}, nfs4TestOp{nfs4OpPutRootFH, nil})
	if status != nfs4ErrAccess || len(h.handles) != 0 {
		t.Fatalf("status %d, handles %v", status, h.handles)
	}
}
