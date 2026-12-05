package main

const (
	indexPath    = "docs/README.md"
	docsRoot     = "docs/"
	archiveDir   = "docs/archive/"
	archiveIndex = "docs/archive/README.md"

	lineCap      = 400
	tableRowCap  = 1200
	contentsFrom = 60000

	budgetDoc     = "docs/patterns.md"
	sectionBudget = 2000

	invariantsHome = "docs/invariants.md"
	identPrefix    = "INV"

	trackerPrefix = "GOMONO"
	repository    = "foae/monorepo-template"

	rulesRef  = "docs/README.md, Writing docs"
	configRef = "backend/tools/docscheck/config.go"
)

var (
	abbreviations  = []string{"e.g.", "i.e.", "vs.", "cf.", "etc.", "approx.", "resp.", "no.", "fig.", "sec."}
	rootDocs       = map[string]bool{"README.md": true, "AGENTS.md": true}
	contentsExempt = map[string]bool{"docs/decisions.md": true}
)
