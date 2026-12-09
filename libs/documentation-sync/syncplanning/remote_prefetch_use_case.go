package syncplanning

import (
	"sync"

	"lore-master/libs/documentation-sync/platformport"
	"lore-master/libs/markdown-workspace/documentdiscovery"
	"lore-master/libs/markdown-workspace/documenttree"
)

// prefetchWorkers is how many page lookups are in flight at once: enough to hide a slow server's
// round trips, few enough not to hammer it.
const prefetchWorkers = 8

// remoteLookup is what the platform said about one document: its page when it has an annotation
// for this output, otherwise the pages already holding its title.
type remoteLookup struct {
	page  platformport.RemotePage
	found []platformport.RemotePage
	err   error
}

// prefetch looks up every document's remote state before the walk, so the walk reads the answers
// instead of waiting on one request per file. Errors are kept per document and surface when the
// walk reaches it, so the first failure in tree order wins.
//
// Most answers need no request. An annotated page that the one search of marked pages returned at
// the version the file records is taken from that search. Only a page the search did not return,
// or returned at another version (the search index can lag behind an edit), is read on its own.
// A scoped plan looks up only the scoped files and their ancestors: the other actions are dropped
// afterwards, so asking about them would only load the server.
func (run *planner) prefetch() {
	run.lookups = map[documentdiscovery.DocumentPath]*remoteLookup{}
	needed := run.neededPaths()

	var group sync.WaitGroup
	slots := make(chan struct{}, prefetchWorkers)
	run.input.Tree.Walk(func(node *documenttree.TreeNode, _ int) {
		lookup := &remoteLookup{}
		run.lookups[node.Document.Path] = lookup
		if needed != nil && !needed[node.Document.Path] {
			return
		}
		annotation := node.Document.Annotation
		annotated := annotation != nil && annotation.PageID != "" && sameTarget(annotation, run.input.Output)
		if annotated {
			if page, ok := run.markedPages[annotation.PageID]; ok && page.Version == annotation.Version {
				lookup.page = page

				return
			}
		}

		group.Add(1)
		slots <- struct{}{}
		go func() {
			defer group.Done()
			defer func() { <-slots }()
			if !annotated {
				lookup.found, lookup.err = run.platform.FindPagesByTitle(run.ctx, run.space, run.titles[node.Document.Path])

				return
			}
			lookup.page, lookup.err = run.platform.GetPage(run.ctx, annotation.PageID)
		}()
	})
	group.Wait()
}

// neededPaths is, for a scoped plan, the scoped files and every ancestor they hang under; nil
// for a full plan, which needs every file.
func (run *planner) neededPaths() map[documentdiscovery.DocumentPath]bool {
	if len(run.input.Scope) == 0 {
		return nil
	}
	parents := map[documentdiscovery.DocumentPath]documentdiscovery.DocumentPath{}
	run.input.Tree.Walk(func(node *documenttree.TreeNode, _ int) {
		for _, child := range node.Children {
			parents[child.Document.Path] = node.Document.Path
		}
	})
	needed := map[documentdiscovery.DocumentPath]bool{}
	for _, path := range run.input.Scope {
		for current, ok := path, true; ok && !needed[current]; current, ok = parents[current] {
			needed[current] = true
		}
	}

	return needed
}
