# Profile storage and recovery

This package owns source bytes and durable selection. The
[controller](../control/local_selection.go) owns session policy. Keep imported
exports and saved local definitions on separate admission and recovery paths.

## Imported exports

- [Prepare](prepare.go) captures the exact input and its text or reader route
  only after decoding, raw validation and normalization succeed. Treat shared
  views of prepared data as read-only. Validation alone never commits.
- [Store](store.go) reads the current index under the stable writer lock.
  Preserve the immutable original and first-import metadata. Publish the
  ordered index with the one-based selected ordinal only after the required
  files are ready. Roll back only files owned by the failed transaction.
- [Load](load.go) requires the verified saved original even on a cache hit.
  Recover missing or incompatible derived data in memory from that original
  using the saved route. Never reopen the origin path, repair files or change
  selection while reading. Keep [codec](codec.go) compatibility checks in
  sync with changes to the normalized model.

## Saved local definitions

- Resolve the selected userData root, device and file. Read only the bounded,
  regular, root-contained JSON definition. Do not accept encoded exports here,
  infer the official UI's active profile or write into Azeron storage.
- [LoadCandidate](local_read.go) checks descriptor and path stability during
  each read and requires two independently admitted, byte-identical reads.
  This limits exposure to partial writes without proving a writer committed.
- [Watch](local_watch.go) follows the selected definition across replacement.
  Save a complete candidate in Azerlay's private [last-good state](local_state.go)
  before activation. Failed reads, watches or saves must not discard usable
  state. On restart match the configured selection and revalidate saved bytes.

Use the colocated store, load, local read, watch and state tests with isolated
XDG roots. Keep failure cases on the appropriate side of the publication point.
