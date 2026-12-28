# Peerfold NFSv4.0 adapter

Based on [willscott/go-nfs v0.1.1](https://github.com/willscott/go-nfs/tree/v0.1.1). Keep the original module path and pin a tagged fork version with a Go module replacement. Run `go test -race ./...` and the Peerfold macOS mount tests before updating the pin.

* FileInfo can provide ChangeID() uint64 and ChangeTime() time.Time independently of ModTime(). GETATTR and READDIR encode a single snapshot. Plain file systems retain the hash and timestamp fallbacks.
* Guarded and exclusive OPEN use atomic create. EXCLUSIVE4 verifier replay remains unsupported. A filesystem may implement RevalidateOpen(string) error to refresh an existing file before OPEN. A writable file may expose CommittedFileID() uint64 after atomic replacement. Zero keeps the original ID. Implementations must commit writes before returning success because WRITE advertises FILE_SYNC.
* SupportsSymlinks() bool enables symbolic link creation for file systems which validate link targets and prevent traversal outside the export. Common filesystem errors retain their NFS status.
* The outermost handler may implement AllowNFS4(flavor uint32, body []byte) bool to restrict COMPOUND calls. AUTH_SYS credentials require a trusted transport. Peerfold uses a private Unix socket and enables only NFSv4.
