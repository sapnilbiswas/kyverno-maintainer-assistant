// Package github provides GitHub App authentication and event handling.
// This file contains the Dependabot PR classifier stub.
//
// The classifier will categorise Dependabot PRs as patch/minor/major based
// on the version bump in the PR title and the dependency's position in the
// import graph (using pkg/mapper). This information drives the bot's
// auto-merge vs. human-review decision.
//
// This will be built out in a later phase of the LFX mentorship.
package github

// Classification represents the severity of a dependency update.
type Classification string

const (
	ClassificationPatch Classification = "patch"
	ClassificationMinor Classification = "minor"
	ClassificationMajor Classification = "major"
)

// ClassifyDependabotPR is a placeholder for the Dependabot PR classifier.
// It will parse the PR title to extract the version bump and classify it.
func ClassifyDependabotPR( /* prTitle string */ ) Classification {
	// TODO: implement in a later phase.
	return ClassificationPatch
}
