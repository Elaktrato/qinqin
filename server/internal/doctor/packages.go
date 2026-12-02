package doctor

import (
	"context"
	"path/filepath"

	"qinqin/internal/datapkg"
	"qinqin/internal/search"
)

// Registry is the data package registry of a data directory.
func Registry(env Env) datapkg.Registry {
	return datapkg.Registry{DB: env.DB, Dir: filepath.Join(env.DataDir, "packages"), AudioDir: filepath.Join(env.DataDir, "audio")}
}

// reasonText words a datapkg.Check reason for the CLI.
var reasonText = map[string]string{
	datapkg.ReasonMissing:   "was never built",
	datapkg.ReasonBuilding:  "is waiting for its first build",
	datapkg.ReasonChanged:   "is older than its packs",
	datapkg.ReasonFormat:    "was built for an older format",
	datapkg.ReasonFile:      "has no file of the right size",
	datapkg.ReasonUnplanned: "belongs to a pack that is gone",
}

func checkPackages(ctx context.Context, env Env, r *Report) {
	troubles, err := Registry(env).Check(ctx, env.Mode == Full)
	rebuild := &Fix{Repair: RepairRebuildPackages}
	check(r, CheckPackagesState, "Every data package is built for the current format and up to date with its packs.", nil, func(c *collector) error {
		if err != nil {
			return err
		}
		for _, t := range troubles {
			switch t.Reason {
			case datapkg.ReasonDamaged:
			case datapkg.ReasonFailed:
				c.add("failed", Problem, map[string]any{"package": t.ID}, rebuild,
					"The last build of data package %s failed (administrators see the error in the catalogue).", t.ID)
			default:
				c.add("stale", Warning, map[string]any{"package": t.ID, "reason": t.Reason}, rebuild,
					"Data package %s %s.", t.ID, reasonText[t.Reason])
			}
		}
		return nil
	})
	okMsg := "Every ready data package file passes the four verification steps."
	if env.Mode == Quick {
		okMsg = "Every ready data package file has the size the catalogue lists."
	}
	check(r, CheckPackagesFiles, okMsg, nil, func(c *collector) error {
		if err != nil {
			return nil // reported by packages.state
		}
		for _, t := range troubles {
			if t.Reason == datapkg.ReasonDamaged {
				c.add("damaged", Problem, map[string]any{"package": t.ID, "detail": short(t.Detail)}, rebuild,
					"The file of data package %s is damaged (%s); clients refuse it.", t.ID, short(t.Detail))
			}
		}
		return nil
	})
}

func checkSearch(ctx context.Context, env Env, r *Report) {
	reindex := &Fix{Repair: RepairReindexSearch}
	check(r, CheckSearchIndex, "", nil, func(c *collector) error {
		h, err := search.Check(ctx, env.DB)
		if err != nil {
			return err
		}
		if h.Damaged != "" {
			c.add("damaged", Problem, map[string]any{"detail": short(h.Damaged)}, reindex,
				"The search index does not match its content (%s).", short(h.Damaged))
		}
		if h.Missing > 0 {
			c.add("missing", Warning, map[string]any{"count": h.Missing}, reindex,
				"%d journal entries or own sentences are missing from the search index.", h.Missing)
		}
		if len(c.out) == 0 {
			msg := "The search index is complete (%d piece(s) waiting to be indexed)."
			if !h.FTSChecked {
				msg = "No piece is missing from the search index (%d waiting); its full-text check needs a writable database."
			}
			c.add("ok", OK, map[string]any{"queued": h.Queued, "ftsChecked": h.FTSChecked}, nil, msg, h.Queued)
		}
		return nil
	})
}
