# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

- Uploads now have deadlines (#324): an upload that sends nothing for 60 s, or runs past 2 to 30 minutes depending on
  its kind, is stopped with 408 `upload_timeout`. Install very large packs over a slow link with `qinqin seed`
  ([Upload limits](../wiki/Admin-upload-limits.md)).

## Security

- One upload intake for every upload (#324): sizes stopped while the file arrives, the type judged by the content,
  every zip checked for bombs, unsafe names, duplicates and links before a file in it is read, file names kept only
  for display; every parser has a fuzz test.
