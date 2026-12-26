package main

const (
	indexPath    = "docs/README.md"
	docsRoot     = "docs/"
	archiveDir   = "docs/archive/"
	archiveIndex = "docs/archive/README.md"

	lineCap      = 400
	tableRowCap  = 1200
	contentsFrom = 60000

	agentsPath = "AGENTS.md"
	agentsCap  = 8000

	budgetDoc     = "docs/patterns.md"
	sectionBudget = 2000

	invariantsHome = "docs/invariants.md"
	identPrefix    = "INV"

	trackerPrefix = "GOMONO"
	repository    = "foae/monorepo-template"

	rulesRef  = "docs/writing.md"
	configRef = "backend/tools/docscheck/config.go"
)

var (
	abbreviations     = []string{"e.g.", "i.e.", "vs.", "cf.", "etc.", "approx.", "resp.", "fig.", "sec."}
	rootDocs          = map[string]bool{"README.md": true, "AGENTS.md": true}
	contentsExempt    = map[string]bool{"docs/decisions.md": true}
	historyPhrases    = []string{`(?i)\bused to be\b`, `(?i)\bformerly (?:known as|called|named)\b`, `\bFormerly,`, `\bPreviously,`}
	historyExceptions = []string{`(?i)\b(?:is|are|be|been|being|was|were)(?:\s+[a-z]+)?\s+used to be\b`}
	historyExempt     = map[string]bool{"docs/decisions.md": true}
)
