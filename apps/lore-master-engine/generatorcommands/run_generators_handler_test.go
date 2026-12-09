package generatorcommands

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sourcegraph/jsonrpc2"

	"lore-master/apps/lore-master-engine/rpcprotocol"
	"lore-master/apps/lore-master-engine/rpcserver"
	"lore-master/libs/content-generation/generatorregistry"
	"lore-master/libs/documentation-sync/documentloading"
	"lore-master/libs/documentation-sync/editorsettings"
	"lore-master/libs/documentation-sync/workspacesettings"
	"lore-master/libs/markdown-workspace/documenttree"
	"lore-master/libs/documentation-sync/settingsfixture"
)

func connect(t *testing.T) *jsonrpc2.Conn {
	t.Helper()
	engineEnd, editorEnd := net.Pipe()
	go func() {
		_ = rpcserver.Serve(context.Background(), engineEnd, rpcserver.Methods{
			rpcprotocol.MethodGeneratorsRun: RunGenerators(),
		}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	conn := jsonrpc2.NewConn(context.Background(), jsonrpc2.NewBufferedStream(editorEnd, jsonrpc2.VSCodeObjectCodec{}), jsonrpc2.AsyncHandler(jsonrpc2.HandlerWithError(func(context.Context, *jsonrpc2.Conn, *jsonrpc2.Request) (any, error) { return nil, nil })))
	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

func code(err error) int64 {
	var wire *jsonrpc2.Error
	if errors.As(err, &wire) {
		return wire.Code
	}

	return 0
}

// settingsFixture is the name a test gives the project's configuration among its files: described as YAML, written as the
// editor's .vscode/settings.json.
const settingsFixture = "loreMaster-settings.yaml"

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for relative, content := range files {
		if relative == settingsFixture {
			settingsfixture.Write(t, root, content)

			continue
		}
		full := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const junit = `<testsuites>
  <testsuite name="Pages view" tests="2" failures="1">
    <testcase classname="Pages view" name="nests children"/>
    <testcase classname="Pages view" name="sorts"><failure message="expected a, got b">stack</failure></testcase>
  </testsuite>
  <testsuite name="Status policy" tests="1"><testcase classname="Status" name="combines"/></testsuite>
</testsuites>`

const settingsYAML = `version: 1
generators:
  - type: test-results
    output: docs/tests
    title: CI results
  - type: test-results
    input: [ci/]
    output: docs/ci-tests
outputs:
  - platform: github-pages
    content:
      - type: markdown
        roots: ["docs"]
`

func call(t *testing.T, conn *jsonrpc2.Conn, root string, generators ...int) (rpcprotocol.GeneratorsRunResult, error) {
	t.Helper()
	var result rpcprotocol.GeneratorsRunResult
	err := conn.Call(context.Background(), rpcprotocol.MethodGeneratorsRun, rpcprotocol.GeneratorsRunParams{WorkspaceRoot: root, Generators: generators}, &result)

	return result, err
}

func TestRunWritesPagesThenLeavesThemAloneWhenNothingChanged(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{settingsFixture: settingsYAML, "reports/junit.xml": junit})
	conn := connect(t)

	first, err := call(t, conn, root, 0)
	if err != nil {
		t.Fatal(err)
	}

	if len(first.Runs) != 1 || first.Runs[0].Index != 0 || first.Runs[0].Type != "test-results" || first.Runs[0].Output != "docs/tests" || first.Runs[0].Error != "" {
		t.Fatalf("run %+v", first.Runs)
	}
	want := []string{"docs/tests/README.md", "docs/tests/pages-view.md", "docs/tests/status-policy.md"}
	if !slices.Equal(first.Runs[0].Written, want) {
		t.Fatalf("written %q, want %q", first.Runs[0].Written, want)
	}
	index, err := os.ReadFile(filepath.Join(root, "docs", "tests", "README.md"))
	if err != nil || !strings.Contains(string(index), "# CI results") || !strings.Contains(string(index), "generated: test-results") {
		t.Fatalf("index %s (%v)", index, err)
	}

	second, err := call(t, conn, root, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Runs[0].Written) != 0 || !slices.Equal(second.Runs[0].Unchanged, want) {
		t.Fatalf("a rerun rewrote files: %+v", second.Runs[0])
	}
}

func TestGeneratedPagesJoinTheTreeLikeAnyOtherMarkdown(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{settingsFixture: settingsYAML, "reports/junit.xml": junit, "docs/README.md": "# Docs\n"})
	if _, err := call(t, connect(t), root, 0); err != nil {
		t.Fatal(err)
	}

	loaded, err := editorsettings.LoadConfiguration(root)
	if err != nil {
		t.Fatal(err)
	}
	documents, err := documentloading.LoadOutputDocuments(context.Background(), root, loaded.Settings.Outputs[0], loaded.Settings.DiscoveryScope())
	if err != nil || len(documents.Problems) != 0 {
		t.Fatalf("load: %v %q", err, documents.Problems)
	}
	if len(documents.Warnings) != 0 {
		t.Fatalf("generated pages should not make the loader warn: %q", documents.Warnings)
	}
	tree, err := documenttree.BuildTree(documents.Documents)
	if err != nil {
		t.Fatal(err)
	}

	parents := map[string]string{}
	tree.Walk(func(node *documenttree.TreeNode, _ int) {
		parent := ""
		if node.Decision.Parent != nil {
			parent = string(*node.Decision.Parent)
		}
		parents[string(node.Document.Path)] = parent
	})
	if parents["docs/tests/README.md"] != "docs/README.md" || parents["docs/tests/pages-view.md"] != "docs/tests/README.md" || parents["docs/tests/status-policy.md"] != "docs/tests/README.md" {
		t.Fatalf("nesting %v", parents)
	}
}

func TestRunWithNoIndexesRunsEveryGeneratorAndOneFailureDoesNotStopTheRest(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{settingsFixture: settingsYAML, "reports/junit.xml": junit, "docs/ci-tests/README.md": "# Hand-written\n"})

	result, err := call(t, connect(t), root)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Runs) != 2 || len(result.Runs[0].Written) != 3 {
		t.Fatalf("runs %+v", result.Runs)
	}
	second := result.Runs[1]
	if len(second.Warnings) == 0 || !strings.Contains(second.Warnings[0], "was not generated by test-results") {
		t.Fatalf("the hand-written page was not protected: %+v", second)
	}
	if content, _ := os.ReadFile(filepath.Join(root, "docs", "ci-tests", "README.md")); string(content) != "# Hand-written\n" {
		t.Fatalf("a hand-written file was overwritten: %q", content)
	}
}

func TestRunRefusesBadParamsAndSettings(t *testing.T) {
	conn, root := connect(t), t.TempDir()
	write(t, root, map[string]string{settingsFixture: settingsYAML})

	if _, err := call(t, conn, "relative"); code(err) != rpcprotocol.CodeInvalidParams {
		t.Fatalf("relative root: %v", err)
	}
	if _, err := call(t, conn, root, 7); code(err) != rpcprotocol.CodeInvalidParams {
		t.Fatalf("missing generator: %v", err)
	}
	write(t, root, map[string]string{settingsFixture: "version: 1\ngenerators:\n  - type: crayon\n    output: docs/x\n"})
	if _, err := call(t, conn, root); code(err) != rpcprotocol.CodeInvalidSettings || !strings.Contains(err.Error(), "crayon") {
		t.Fatalf("bad settings: %v", err)
	}
}

func TestRunWithoutGeneratorsDoesNothing(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"README.md": "# Home\n"})

	result, err := call(t, connect(t), root)
	if err != nil || result.Runs == nil || len(result.Runs) != 0 {
		t.Fatalf("result %+v, err %v", result, err)
	}
}

func TestEveryBuiltGeneratorTypeHasAGenerator(t *testing.T) {
	for _, kind := range workspacesettings.BuiltGeneratorTypes {
		if _, found := generatorregistry.For(kind); !found {
			t.Errorf("the settings accept %q but no generator is registered for it", kind)
		}
	}
	for _, kind := range generatorregistry.Types() {
		if !slices.Contains(workspacesettings.BuiltGeneratorTypes, kind) {
			t.Errorf("a generator is registered for %q but the settings refuse it", kind)
		}
	}
}

func TestRunGeneratesGoPackageDocumentation(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		settingsFixture: "version: 1\ngenerators:\n  - type: go-docs\n    input: [pkg/, '!pkg/internal/']\n    output: docs/api\n    title: API\noutputs:\n  - platform: github-pages\n    content:\n      - type: markdown\n        roots: [\"docs\"]\n",
		"go.mod":                   "module example.com/m\n\ngo 1.24\n",
		"pkg/a/a.go":               "// Package a does a.\npackage a\n\n// Do does it.\nfunc Do() {}\n",
		"pkg/internal/b/b.go":      "// Package b is hidden.\npackage b\n",
		"other/c.go":               "// Package c is not selected.\npackage c\n",
	})

	result, err := call(t, connect(t), root, 0)
	if err != nil {
		t.Fatal(err)
	}

	entry := result.Runs[0]
	if want := []string{"docs/api/README.md", "docs/api/pkg/a/README.md"}; entry.Error != "" || !slices.Equal(entry.Written, want) {
		t.Fatalf("run %+v, want %q", entry, want)
	}
	page, err := os.ReadFile(filepath.Join(root, "docs", "api", "pkg", "a", "README.md"))
	if err != nil || !strings.Contains(string(page), "# example.com/m/pkg/a") || !strings.Contains(string(page), "generated: go-docs") || !strings.Contains(string(page), "### func Do") {
		t.Fatalf("page %s (%v)", page, err)
	}
}

const prepareSettingsYAML = `version: 1
generators:
  - type: test-results
    output: docs/tests
    prepare: echo ran > prepared.txt
  - type: test-results
    input: [ci/]
    output: docs/ci-tests
    prepare: exit 3
outputs:
  - platform: github-pages
    content:
      - type: markdown
        roots: ["docs"]
`

func callPrepare(t *testing.T, conn *jsonrpc2.Conn, root string, prepare bool, generators ...int) rpcprotocol.GeneratorsRunResult {
	t.Helper()
	var result rpcprotocol.GeneratorsRunResult
	params := rpcprotocol.GeneratorsRunParams{WorkspaceRoot: root, Generators: generators, Prepare: prepare}
	if err := conn.Call(context.Background(), rpcprotocol.MethodGeneratorsRun, params, &result); err != nil {
		t.Fatal(err)
	}

	return result
}

func TestPrepareCommandsRunOnlyWhenAsked(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{settingsFixture: prepareSettingsYAML, "reports/junit.xml": junit})
	conn := connect(t)

	without := callPrepare(t, conn, root, false, 0)
	if without.Runs[0].Prepared {
		t.Fatal("a prepare command ran although the run did not ask for it")
	}
	if _, err := os.Stat(filepath.Join(root, "prepared.txt")); !os.IsNotExist(err) {
		t.Fatal("the prepare command had an effect without being asked")
	}

	with := callPrepare(t, conn, root, true, 0)
	if !with.Runs[0].Prepared || with.Runs[0].Error != "" {
		t.Fatalf("run %+v, want the prepare command to have run", with.Runs[0])
	}
	if _, err := os.Stat(filepath.Join(root, "prepared.txt")); err != nil {
		t.Fatalf("the prepare command did not run in the workspace: %v", err)
	}
}

func TestAFailingPrepareCommandStopsOnlyItsGenerator(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{settingsFixture: prepareSettingsYAML, "reports/junit.xml": junit, "ci/junit.xml": junit})

	result := callPrepare(t, connect(t), root, true)
	if len(result.Runs) != 2 {
		t.Fatalf("runs %+v", result.Runs)
	}
	if result.Runs[0].Error != "" || len(result.Runs[0].Written) == 0 {
		t.Fatalf("the first generator should have run: %+v", result.Runs[0])
	}
	if !strings.HasPrefix(result.Runs[1].Error, "prepare failed:") || len(result.Runs[1].Written) != 0 {
		t.Fatalf("the second generator should have stopped on its prepare command: %+v", result.Runs[1])
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "ci-tests")); !os.IsNotExist(err) {
		t.Fatal("a generator whose prepare command failed still wrote pages")
	}
}

const untypedSettingsYAML = `version: 1
generators:
  - input: [reports/]
    output: docs/tests
  - input: [unknown/]
    output: docs/unknown
outputs:
  - platform: github-pages
    content:
      - type: markdown
        roots: ["docs"]
`

func TestRunRecognisesTheFormatOfAGeneratorWithoutAType(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{settingsFixture: untypedSettingsYAML, "reports/junit.xml": junit, "unknown/pom.xml": "<project/>"})

	result, err := call(t, connect(t), root)
	if err != nil {
		t.Fatal(err)
	}

	known, unknown := result.Runs[0], result.Runs[1]
	if known.Type != "test-results" || known.Error != "" || len(known.Written) != 3 {
		t.Fatalf("the report was not recognised: %+v", known)
	}
	if unknown.Written != nil || !strings.Contains(unknown.Error, "could not identify the output") || !strings.Contains(unknown.Error, "unknown/pom.xml") {
		t.Fatalf("an unrecognised output is not reported as a problem: %+v", unknown)
	}
}

const executeOnlySettingsYAML = `version: 1
generators:
  - type: test-results
    input: [reports/]
    output: docs
    prepare: cd docs && echo Built> page.md
    executeOnly: true
`

func TestAnExecuteOnlyGeneratorRunsItsCommandAndCopiesNothing(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{settingsFixture: executeOnlySettingsYAML, "reports/junit.xml": junit, "docs/old.md": "# Old\n"})
	conn := connect(t)

	without := callPrepare(t, conn, root, false)
	if without.Runs[0].Prepared || len(without.Runs[0].Warnings) == 0 || !slices.Equal(without.Runs[0].Unchanged, []string{"docs/old.md"}) {
		t.Fatalf("run %+v, want the command not run, a warning and the old page reported", without.Runs[0])
	}

	with := callPrepare(t, conn, root, true)
	run := with.Runs[0]
	if !run.Prepared || run.Error != "" || len(run.Written) != 0 || !slices.Equal(run.Unchanged, []string{"docs/old.md", "docs/page.md"}) {
		t.Fatalf("run %+v, want the command run and its page reported in place", run)
	}
	entries, _ := os.ReadDir(filepath.Join(root, "docs"))
	if len(entries) != 2 {
		t.Fatalf("the test report was converted or copied: %v", entries)
	}
}

const inPlaceSettingsYAML = `version: 1
generators:
  - type: markdown-docs
    input: [documentation/structure]
    output: documentation/structure
`

func TestMarkdownWrittenStraightIntoTheOutputFolderIsLeftWhereItIs(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{settingsFixture: inPlaceSettingsYAML, "documentation/structure/tree.md": "# Tree\n"})

	result, err := call(t, connect(t), root, 0)
	if err != nil {
		t.Fatal(err)
	}

	run := result.Runs[0]
	if run.Error != "" || len(run.Written) != 0 || !slices.Equal(run.Unchanged, []string{"documentation/structure/tree.md"}) {
		t.Fatalf("run %+v", run)
	}
	body, _ := os.ReadFile(filepath.Join(root, "documentation", "structure", "tree.md"))
	if string(body) != "# Tree\n" {
		t.Fatalf("the page was changed: %q", body)
	}
}
