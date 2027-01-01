package tui

type reviewDiffSplitLayout int

const (
	// reviewDiffSplitLayoutUnified is the fallback when a column cannot fit.
	reviewDiffSplitLayoutUnified reviewDiffSplitLayout = iota
	reviewDiffSplitLayoutSplit
	// reviewDiffSplitLayoutRightOnly renders added files on the right side.
	reviewDiffSplitLayoutRightOnly
	// reviewDiffSplitLayoutLeftOnly renders deleted files on the left side.
	reviewDiffSplitLayoutLeftOnly
)

// reviewDiffSplitMinimumContentWidth is the smallest readable column body.
const reviewDiffSplitMinimumContentWidth = 30

// reviewDiffSplitLayoutFor resolves the render layout for a file. numberWidth
// is the line-number width used at render time: the document-wide width for
// multi-file documents, so the fit decision matches the rendered columns.
func reviewDiffSplitLayoutFor(file reviewDiffFile, width int, numberWidth int) reviewDiffSplitLayout {
	switch file.ChangeType {
	case reviewDiffChangeTypeAdded, reviewDiffChangeTypeRemoved:
		// One cell is [number][border][sign][body], so a single column
		// needs numberWidth+3 plus the readable body minimum.
		if width < numberWidth+3+reviewDiffSplitMinimumContentWidth {
			return reviewDiffSplitLayoutUnified
		}
		if file.ChangeType == reviewDiffChangeTypeAdded {
			return reviewDiffSplitLayoutRightOnly
		}
		return reviewDiffSplitLayoutLeftOnly
	}

	// One split row is: left cell, '│', right cell. Each cell is
	// [number][space][sign][body], so the pair needs 2*(numberWidth+3)
	// plus the separator.
	requiredWidth := 2*(numberWidth+3) + 2*reviewDiffSplitMinimumContentWidth + 1
	if width < requiredWidth {
		return reviewDiffSplitLayoutUnified
	}
	return reviewDiffSplitLayoutSplit
}

// reviewDiffDocumentWordWrap keeps split diff rows on one screen row: the
// split renderer already wraps and clips bodies, so the document must not
// wrap them again.
func reviewDiffDocumentWordWrap(splitViewEnabled bool, wordWrapEnabled bool) bool {
	return !splitViewEnabled && wordWrapEnabled
}

// reviewDiffSplitRow is one screen row of a split diff. A row can carry a
// left line, a right line, or both. Index fields point into hunk.Lines for
// intraline range lookup. Index fields keep the zero value when the side is
// absent; HasLeft/HasRight guard every use.
type reviewDiffSplitRow struct {
	Left       reviewDiffLine
	HasLeft    bool
	LeftIndex  int
	Right      reviewDiffLine
	HasRight   bool
	RightIndex int
}

// reviewDiffSplitRows pairs a hunk for split rendering. Context lines stand
// alone. A run of deletions plus a run of additions pairs by position; the
// short side gets a blank row cell.
func reviewDiffSplitRows(hunk reviewDiffHunk) []reviewDiffSplitRow {
	rows := make([]reviewDiffSplitRow, 0, len(hunk.Lines))
	for lineIndex := 0; lineIndex < len(hunk.Lines); {
		line := hunk.Lines[lineIndex]
		if line.Kind == reviewDiffContextLine {
			rows = append(rows, reviewDiffSplitRow{
				Left:       line,
				HasLeft:    true,
				LeftIndex:  lineIndex,
				Right:      line,
				HasRight:   true,
				RightIndex: lineIndex,
			})
			lineIndex++
			continue
		}

		runEnd := lineIndex
		deletionIndexes := make([]int, 0)
		additionIndexes := make([]int, 0)
		for runEnd < len(hunk.Lines) && hunk.Lines[runEnd].Kind != reviewDiffContextLine {
			switch hunk.Lines[runEnd].Kind {
			case reviewDiffDeletionLine:
				deletionIndexes = append(deletionIndexes, runEnd)
			case reviewDiffAdditionLine:
				additionIndexes = append(additionIndexes, runEnd)
			}
			runEnd++
		}

		pairCount := minInt(len(deletionIndexes), len(additionIndexes))
		for pairIndex := range pairCount {
			deletionIndex := deletionIndexes[pairIndex]
			additionIndex := additionIndexes[pairIndex]
			rows = append(rows, reviewDiffSplitRow{
				Left:       hunk.Lines[deletionIndex],
				HasLeft:    true,
				LeftIndex:  deletionIndex,
				Right:      hunk.Lines[additionIndex],
				HasRight:   true,
				RightIndex: additionIndex,
			})
		}
		for _, deletionIndex := range deletionIndexes[pairCount:] {
			rows = append(rows, reviewDiffSplitRow{
				Left:      hunk.Lines[deletionIndex],
				HasLeft:   true,
				LeftIndex: deletionIndex,
			})
		}
		for _, additionIndex := range additionIndexes[pairCount:] {
			rows = append(rows, reviewDiffSplitRow{
				Right:      hunk.Lines[additionIndex],
				HasRight:   true,
				RightIndex: additionIndex,
			})
		}
		lineIndex = runEnd
	}
	return rows
}

// reviewDiffSplitAnchorLine picks the inline-comment target for a split row.
// The pair targets the new side when it carries an addition, else the old side.
func reviewDiffSplitAnchorLine(row reviewDiffSplitRow) reviewDiffLine {
	if row.HasRight && row.Right.Kind == reviewDiffAdditionLine {
		return row.Right
	}
	if row.HasLeft {
		return row.Left
	}
	return row.Right
}
