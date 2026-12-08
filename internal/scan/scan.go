// Package scan runs the pipeline on a project: detect what it uses, match it to deadlines, sort by date.
package scan

import (
	"cmp"
	"context"
	"io/fs"
	"slices"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/detect"
	"github.com/FarukValjevac/stackexpiry/internal/match"
)

// Scan returns every result in fsys that exclude leaves in, with fixes as of now, soonest end of life first, results without a date last. Problems are files
// that could not be read; the scan goes on without them.
func Scan(ctx context.Context, fsys fs.FS, products match.Products, now time.Time, exclude detect.Exclude) ([]match.Result, []error) {
	findings, problems := detect.Find(fsys, exclude)
	results := match.Match(ctx, products, findings, now)
	Sort(results)
	return results, problems
}

// Sort orders results soonest end of life first, results without a date last, then by file and line.
func Sort(results []match.Result) {
	slices.SortStableFunc(results, func(a, b match.Result) int {
		if a.EOL.IsZero() != b.EOL.IsZero() {
			if a.EOL.IsZero() {
				return 1
			}
			return -1
		}
		return cmp.Or(a.EOL.Compare(b.EOL.Time), cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
}
