# How to continue

This work stopped before it was complete. Five Korean packs are complete. The other packs are in `plugins/data/*-grammar-*/authored/`.

- `state.json`: the state of each part. `none` is not written, `new` has no review, `half` needs one more review, `done` is complete.
- `state.py`: makes `state.json` again. Run it from the root of the repository.
- `packs2.js`: the script that writes and reviews the open parts. Its list comes from `state.json`. Update the list before you start it again.
- `save.sh`: commits, pushes and copies the work.
- `drafts/`: text that is newer than the merged JSON file. A review stopped before it merged this text, or the part is not complete.

The scripts read the text files from `/home/user/gw/out`. If that folder does not exist, copy the text files there first.
When all parts of a pack are `done`, run `register.py <pack>` and then build the pack.
