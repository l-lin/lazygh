package tui

// detailTabID identifies one detail-pane tab. Fixed tabs keep the existing
// DetailTab values. Raw tabs point at one file path inside the raw-tab list,
// which is scoped to a single pull request key.
type detailTabID struct {
	kind        detailTabKind
	tab         DetailTab // valid when kind == fixedDetailTabKind
	rawFilePath string    // valid when kind == rawFileDetailTabKind
}

type detailTabKind int

const (
	fixedDetailTabKind detailTabKind = iota
	rawFileDetailTabKind
)

func fixedDetailTab(tab DetailTab) detailTabID {
	return detailTabID{kind: fixedDetailTabKind, tab: tab}
}

func rawFileDetailTab(filePath string) detailTabID {
	return detailTabID{kind: rawFileDetailTabKind, rawFilePath: filePath}
}

func (id detailTabID) isRawFile() bool {
	return id.kind == rawFileDetailTabKind
}

func (id detailTabID) isFixed(tab DetailTab) bool {
	return id.kind == fixedDetailTabKind && id.tab == tab
}

func (id detailTabID) fixedTabOrZero() DetailTab {
	if id.kind != fixedDetailTabKind {
		return DescriptionDetailTab
	}
	return id.tab
}
