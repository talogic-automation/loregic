package workspacesettings

import (
	"strings"
	"testing"
)

func valid() Settings {
	output := defaultOutput()
	output.BaseURL, output.Space, output.ParentPageID, output.TitlePrefix = "https://acme.atlassian.net/wiki", "ENG", "1", "MNCI"

	return Settings{Version: 1, Outputs: []Output{output}}
}

func TestValidate(t *testing.T) {
	if err := Validate(valid()); err != nil {
		t.Fatalf("valid settings refused: %v", err)
	}
	twoWay := valid()
	twoWay.Outputs[0].Direction = "two-way"
	if err := Validate(twoWay); err != nil {
		t.Fatalf("two-way direction refused: %v", err)
	}
	blankTemplate := valid()
	blankTemplate.Outputs[0].Content[0].Template = ""
	if err := Validate(blankTemplate); err != nil {
		t.Fatalf("an empty template (meaning default) was refused: %v", err)
	}
	cases := []struct {
		name   string
		change func(*Settings)
		want   string
	}{
		{"future version", func(s *Settings) { s.Version = 2 }, "version 2 is not supported; this version of LoreMaster reads version 1"},
		{"no outputs", func(s *Settings) { s.Outputs = nil }, "outputs is empty; add at least one output"},
		{"unknown platform", func(s *Settings) { s.Outputs[0].Platform = "wiki" }, `outputs[0].platform "wiki" is not one of confluence, github-pages, github-wiki`},
		{"reserved platform", func(s *Settings) { s.Outputs[0].Platform = "notion" }, `outputs[0].platform "notion" is planned but not available yet (#166); use confluence or github-pages or github-wiki`},
		{"bad direction", func(s *Settings) { s.Outputs[0].Direction = "sideways" }, `outputs[0].direction "sideways" is not one of to-platform, two-way`},
		{"marketplace macro reserved", func(s *Settings) { s.Outputs[0].MermaidMode = "marketplace-macro" }, `outputs[0].mermaidMode "marketplace-macro" is planned but not available yet (#40); use image or code or html-macro`},
		{"diagram width that is not CSS", func(s *Settings) { s.Outputs[0].MermaidMaxWidth = "50%; color: red" }, `outputs[0].mermaidMaxWidth "50%; color: red" must be a CSS length such as 800px, 50% or min(800px, 100%)`},
		{"test results reserved", func(s *Settings) { s.Outputs[0].Content[0].Type = "test-results" }, `outputs[0].content[0].type "test-results" is planned but not available yet (#96); use markdown`},
		{"custom template reserved", func(s *Settings) { s.Outputs[0].Content[0].Template = "fancy" }, `outputs[0].content[0].template "fancy": a content entry only takes default; set the template on the output (outputs[].template)`},
		{"template of another platform", func(s *Settings) { s.Outputs[0].Template = "minimal" }, `outputs[0].template "minimal" is not a built-in template of confluence; use default, or a path`},
		{"template outside the workspace", func(s *Settings) { s.Outputs[0].Template = "../layout.xhtml" }, `outputs[0].template "../layout.xhtml" is not a built-in name, a page id or address, or a path inside the workspace`},
		{"bad collision mode", func(s *Settings) { s.Outputs[0].TitleCollision = "overwrite" }, `outputs[0].titleCollision "overwrite" is not one of fail, adopt`},
		{"bad link mode", func(s *Settings) { s.Outputs[0].LinkMode = "url" }, `outputs[0].linkMode "url" is not one of title, id`},
		{"http address", func(s *Settings) { s.Outputs[0].BaseURL = "http://acme.com" }, `outputs[0].baseUrl "http://acme.com" must be an https address`},
		{"root outside", func(s *Settings) { s.Outputs[0].Content[0].Roots = []string{"../other"} }, `outputs[0].content[0].roots entry "../other" must be a path inside the workspace`},
		{"include outside", func(s *Settings) { s.Outputs[0].Include = []string{"../private.md"} }, `outputs[0].include[0] "../private.md" must be a non-empty path or pattern inside the workspace`},
		{"exclude empty", func(s *Settings) { s.Outputs[0].Exclude = []string{" "} }, `outputs[0].exclude[0] " " must be a non-empty path or pattern inside the workspace`},
		{"in both lists", func(s *Settings) {
			s.Outputs[0].Include, s.Outputs[0].Exclude = []string{"docs/"}, []string{"docs/"}
		}, `outputs[0] lists "docs/" in both include and exclude; keep it in one`},
		{"no content", func(s *Settings) { s.Outputs[0].Content = nil }, "outputs[0].content is empty; add at least one content entry"},
		{"same destination twice", func(s *Settings) { s.Outputs = append(s.Outputs, s.Outputs[0]) }, "outputs[1] syncs to the same space and parent page as outputs[0]; two outputs would overwrite each other's pages"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings := valid()
			tc.change(&settings)
			if err := Validate(settings); err == nil || err.Error() != tc.want {
				t.Fatalf("\n got: %v\nwant: %s", err, tc.want)
			}
		})
	}
}

func validPagesOutput() Output {
	return Output{
		Platform:  "github-pages",
		Direction: "to-platform",
		Content:   []Content{{Type: "markdown", Roots: []string{"."}, Template: "default"}},
	}
}

func TestValidateGitHubPages(t *testing.T) {
	valid := func() Settings { return Settings{Version: 1, Outputs: []Output{validPagesOutput()}} }

	if err := Validate(valid()); err != nil {
		t.Fatalf("a minimal github-pages output (own repo, gh-pages) was refused: %v", err)
	}
	explicit := valid()
	explicit.Outputs[0].Repo, explicit.Outputs[0].Branch = "russoedu/LoreMaster", "docs"
	if err := Validate(explicit); err != nil {
		t.Fatalf("an explicit repo and branch were refused: %v", err)
	}

	cases := []struct {
		name   string
		change func(*Settings)
		want   string
	}{
		{"two-way refused", func(s *Settings) { s.Outputs[0].Direction = "two-way" }, `outputs[0].direction "two-way" is not one of to-platform`},
		{"confluence field refused", func(s *Settings) { s.Outputs[0].Space = "ENG" }, "outputs[0].space is not used by a github-pages output; remove it"},
		{"base url refused", func(s *Settings) { s.Outputs[0].BaseURL = "https://x.atlassian.net/wiki" }, "outputs[0].baseUrl is not used by a github-pages output; remove it"},
		{"bad branch", func(s *Settings) { s.Outputs[0].Branch = "feature branch" }, `outputs[0].branch "feature branch" is not a valid branch name`},
		{"repo with spaces", func(s *Settings) { s.Outputs[0].Repo = "owner name" }, `outputs[0].repo "owner name" must not contain spaces`},
		{"same destination twice", func(s *Settings) { s.Outputs = append(s.Outputs, validPagesOutput()) }, "outputs[1] publishes to the same repo and branch as outputs[0]; two outputs would overwrite each other"},
		{"absolute path", func(s *Settings) { s.Outputs[0].Path = "/docs" }, `outputs[0].path "/docs" must be relative to the branch root, without a leading slash`},
		{"path climbs out", func(s *Settings) { s.Outputs[0].Path = "../docs" }, `outputs[0].path "../docs" must be a plain folder path inside the branch, without "..", ".", ".git" or empty segments`},
		{"path with a backslash", func(s *Settings) { s.Outputs[0].Path = `docs\site` }, `outputs[0].path "docs\\site" must not contain spaces or backslashes; use forward slashes`},
		{"same destination and path twice", func(s *Settings) {
			s.Outputs[0].Path = "docs"
			second := validPagesOutput()
			second.Path = "docs/"
			s.Outputs = append(s.Outputs, second)
		}, "outputs[1] publishes to the same repo and branch as outputs[0]; two outputs would overwrite each other"},
		{"content still checked", func(s *Settings) { s.Outputs[0].Content[0].Template = "fancy" }, `outputs[0].content[0].template "fancy": a content entry only takes default; set the template on the output (outputs[].template)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings := valid()
			tc.change(&settings)
			if err := Validate(settings); err == nil || err.Error() != tc.want {
				t.Fatalf("\n got: %v\nwant: %s", err, tc.want)
			}
		})
	}
}

func TestValidateAllowsTwoPagesOutputsInDifferentFoldersOfOneBranch(t *testing.T) {
	first, second := validPagesOutput(), validPagesOutput()
	first.Path, second.Path = "docs", "api"

	if err := Validate(Settings{Version: 1, Outputs: []Output{first, second}}); err != nil {
		t.Fatalf("two folders of one branch were refused: %v", err)
	}
}

func TestValidateAcceptsAWikiBesideASiteOfTheSameRepo(t *testing.T) {
	site, wiki := validPagesOutput(), validPagesOutput()
	wiki.Platform = "github-wiki"

	if err := Validate(Settings{Version: 1, Outputs: []Output{site, wiki}}); err != nil {
		t.Fatalf("a wiki and a site of one repo were refused: %v", err)
	}
}

func TestValidateRefusesAPathOnAWiki(t *testing.T) {
	wiki := validPagesOutput()
	wiki.Platform = "github-wiki"
	wiki.Path = "docs"

	err := Validate(Settings{Version: 1, Outputs: []Output{wiki}})

	want := "outputs[0].path is not used by a github-wiki output; a wiki is a flat folder of pages"
	if err == nil || err.Error() != want {
		t.Fatalf("\n got: %v\nwant: %s", err, want)
	}
}

func TestValidateReportsEveryProblemAtOnce(t *testing.T) {
	settings := valid()
	settings.Version = 9
	settings.Outputs[0].LinkMode = "x"
	want := "version 9 is not supported; this version of LoreMaster reads version 1\n" + `outputs[0].linkMode "x" is not one of title, id`
	if err := Validate(settings); err == nil || err.Error() != want {
		t.Fatalf("\n got: %v\nwant: %s", err, want)
	}
}

func settingsWith(generators ...Generator) Settings {
	return Settings{Version: CurrentVersion, Outputs: []Output{defaultOutput()}, Generators: generators}
}

func TestValidateAcceptsABuiltGenerator(t *testing.T) {
	err := Validate(settingsWith(Generator{Type: "test-results", Input: []string{"**/junit*.xml", "!vendor/"}, Output: "docs/tests", Title: "Results"}))
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateAcceptsAGeneratorWithoutATypeWhenItHasInput(t *testing.T) {
	if err := Validate(settingsWith(Generator{Input: []string{"build/reports/"}, Output: "docs/x"})); err != nil {
		t.Fatal(err)
	}
}

func TestValidateAnExecuteOnlyGeneratorNeedsACommandButNoType(t *testing.T) {
	if err := Validate(settingsWith(Generator{ExecuteOnly: true, Prepare: "make docs", Output: "docs/x"})); err != nil {
		t.Fatal(err)
	}
	err := Validate(settingsWith(Generator{ExecuteOnly: true, Output: "docs/x"}))
	if err == nil || !strings.Contains(err.Error(), "generators[0].executeOnly needs prepare") {
		t.Fatalf("err %v, want executeOnly without prepare refused", err)
	}
}

func TestValidateAcceptsAStorybookFromAFolderOrAURL(t *testing.T) {
	for _, source := range []string{"storybook-static", "https://ui.example.test/storybook/"} {
		if err := Validate(settingsWith(Generator{Type: "storybook-docs", Source: source, Output: "docs/ui", Input: []string{"Components/"}})); err != nil {
			t.Fatalf("source %q: %v", source, err)
		}
	}
}

func TestValidateRefusesAGeneratorThatCannotBeUsed(t *testing.T) {
	cases := []struct {
		name      string
		generator Generator
		want      string
	}{
		{"unknown type", Generator{Type: "crayon", Output: "docs/x"}, `generators[0].type "crayon" is not one of test-results, coverage, markdown-docs, notes, go-docs, openapi-docs, ts-docs, python-docs, csharp-docs, dart-docs`},
		{"no output", Generator{Type: "test-results"}, "generators[0].output is empty"},
		{"output is the workspace", Generator{Type: "test-results", Output: "."}, "must be a folder inside the workspace"},
		{"output escapes", Generator{Type: "test-results", Output: "../out"}, "must be a folder inside the workspace"},
		{"absolute output", Generator{Type: "test-results", Output: "/out"}, "must be a folder inside the workspace"},
		{"empty input pattern", Generator{Type: "test-results", Output: "docs/x", Input: []string{" "}}, "generators[0].input[0]"},
		{"input escapes", Generator{Type: "test-results", Output: "docs/x", Input: []string{"../reports"}}, "generators[0].input[0]"},
		{"no type and nothing to recognise it from", Generator{Output: "docs/x"}, "has no type and nothing to recognise it from"},
		{"storybook without a source", Generator{Type: "storybook-docs", Output: "docs/ui"}, "storybook-docs needs the Storybook to read"},
		{"blank source", Generator{Type: "storybook-docs", Output: "docs/ui", Source: "  "}, "generators[0].source is blank"},
		{"source escapes", Generator{Type: "storybook-docs", Output: "docs/ui", Source: "../storybook"}, "must be an http(s) URL or a folder inside the workspace"},
		{"source with another scheme", Generator{Type: "storybook-docs", Output: "docs/ui", Source: "file:///c:/sb"}, "must be an http(s) URL or a folder inside the workspace"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(settingsWith(tc.generator))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestValidateRefusesGeneratorsThatWriteIntoTheSameFolder(t *testing.T) {
	for _, outputs := range [][2]string{{"docs/tests", "docs/tests"}, {"docs", "docs/tests"}, {"docs/tests/", "docs"}} {
		err := Validate(settingsWith(Generator{Type: "test-results", Output: outputs[0]}, Generator{Type: "test-results", Output: outputs[1]}))
		if err == nil || !strings.Contains(err.Error(), "overlapping folders") {
			t.Fatalf("%v: got %v", outputs, err)
		}
	}
	if err := Validate(settingsWith(Generator{Type: "test-results", Output: "docs/tests"}, Generator{Type: "test-results", Output: "docs/testing"})); err != nil {
		t.Fatalf("sibling folders with a shared prefix are fine: %v", err)
	}
}
