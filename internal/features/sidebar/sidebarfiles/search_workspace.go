package sidebarfiles

import (
	"sort"
	"strings"
)

// WorkspaceSearchRequest is what one search asks the Host for
// (search-workspace.ts:12-22).
type WorkspaceSearchRequest struct {
	// Query is the query without surrounding whitespace; never empty.
	Query string
	// ExcludedPaths are the enabled exclusion rules' paths, in list order.
	ExcludedPaths []string
	// IncludeHidden says hidden entries may match.
	IncludeHidden bool
	// RespectGitignore says entries the workspace's `.gitignore` files ignore
	// are left out.
	RespectGitignore bool
}

// WorkspaceSearchAnswer is one settled search's matches
// (search-workspace.ts:24-35).
type WorkspaceSearchAnswer struct {
	// Matches are the matches, in the Host's order.
	Matches []SearchMatch
	// Truncated says the Host returned only its first matches because more
	// matched than it returns.
	Truncated bool
	// Incomplete says part of the workspace was not searched: the Host's search
	// passed its file limit, or a directory could not be read.
	Incomplete bool
}

// SearchWorkspace runs one workspace search (search-workspace.ts:37-50).
//
// The session travels with the call because the Host resolves the workspace
// root from it. A failure returns the failure; closing `canceled` lets the
// caller drop the answer.
type SearchWorkspace func(sessionID string, request WorkspaceSearchRequest, canceled <-chan struct{}) (WorkspaceSearchAnswer, *RemoteFailure)

// SearchRequestOf builds the request one pane's search sends, from its query
// and the workspace's preferences (face.ts:520-522).
func SearchRequestOf(query string, preferences SearchPreferences) WorkspaceSearchRequest {
	return WorkspaceSearchRequest{
		Query:            query,
		ExcludedPaths:    EnabledPaths(preferences.Rules),
		IncludeHidden:    preferences.ShowHidden,
		RespectGitignore: preferences.RespectGitignore,
	}
}

// SearchMatchList applies the Host's name/path matching to one bounded set of
// listed workspace files (packages/api/workspace-files/src/search.ts:44-71,112-120):
// a query without "/" matches entry names, a query with "/" matches
// /-joined workspace-relative paths, case-insensitively; every ancestor
// directory of a listed file is considered the same way. The result is ordered
// by depth, then path, as the Host returns it.
func SearchMatchList(query string, files []string) []SearchMatch {
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		return nil
	}
	byPath := strings.Contains(needle, "/")
	seen := map[string]EntryKind{}
	add := func(path string, kind EntryKind) {
		if path == "" {
			return
		}
		subject := path
		if !byPath {
			subject = path[strings.LastIndex(path, "/")+1:]
		}
		if !strings.Contains(strings.ToLower(subject), needle) {
			return
		}
		if _, known := seen[path]; !known {
			seen[path] = kind
		}
	}
	for _, file := range files {
		file = strings.Trim(file, "/")
		if file == "" {
			continue
		}
		add(file, KindFile)
		for end := strings.LastIndex(file, "/"); end > 0; end = strings.LastIndex(file[:end], "/") {
			add(file[:end], KindDirectory)
		}
	}
	matches := make([]SearchMatch, 0, len(seen))
	for path, kind := range seen {
		matches = append(matches, SearchMatch{Path: path, Kind: kind})
	}
	sort.Slice(matches, func(i, j int) bool {
		left, right := matches[i].Path, matches[j].Path
		if depth := strings.Count(left, "/") - strings.Count(right, "/"); depth != 0 {
			return depth < 0
		}
		return left < right
	})
	return matches
}

// SearchResultOf builds the pane's settled result from one search answer
// (face.ts:532-539).
//
// hiddenLeftOut, excluded, and ignored record what the search was asked to
// leave out, not what it did leave out: an empty result uses them to explain
// itself from the filters it applied.
func SearchResultOf(query, root string, answer WorkspaceSearchAnswer, preferences SearchPreferences) FilesSearchResult {
	return FilesSearchResult{
		Kind:          SearchFound,
		Query:         query,
		Tree:          searchTreePointer(BuildSearchTree(root, answer.Matches)),
		Count:         len(answer.Matches),
		Truncated:     answer.Truncated,
		Incomplete:    answer.Incomplete,
		HiddenLeftOut: !preferences.ShowHidden,
		Excluded:      len(EnabledPaths(preferences.Rules)) > 0,
		Ignored:       preferences.RespectGitignore,
	}
}

// SearchFailureOf builds the pane's settled result for a search the Host could
// not run (face.ts:540-544).
func SearchFailureOf(query string, failure RemoteFailure) FilesSearchResult {
	failed := failure
	return FilesSearchResult{Kind: SearchFailed, Query: query, Failure: &failed}
}

// searchTreePointer returns a pointer to a copy of the tree.
func searchTreePointer(tree FilesTreeState) *FilesTreeState { return &tree }
