package generatorcommands

import (
	"context"
	"path/filepath"
	"slices"

	"lore-master/apps/lore-master-engine/rpcprotocol"
	"lore-master/apps/lore-master-engine/rpcserver"
	"lore-master/libs/content-generation/generatedfile"
	"lore-master/libs/content-generation/formatdetection"
	"lore-master/libs/content-generation/generatorpreparing"
	"lore-master/libs/content-generation/generatorregistry"
	"lore-master/libs/content-generation/generatorrunning"
	"lore-master/libs/content-generation/markdowndocs"
	"lore-master/libs/documentation-sync/editorsettings"
	"lore-master/libs/documentation-sync/workspacesettings"
)

// RunGenerators handles generators/run. Settings that are not valid are an invalid-settings
// error naming each problem; a generator that fails is reported in its own entry so the others
// still run.
func RunGenerators() rpcserver.Method {
	return func(ctx context.Context, call rpcserver.Call) (any, error) {
		var params rpcprotocol.GeneratorsRunParams
		if err := call.Decode(&params); err != nil {
			return nil, err
		}
		if !filepath.IsAbs(params.WorkspaceRoot) {
			return nil, rpcprotocol.Errorf(rpcprotocol.CodeInvalidParams, "workspaceRoot must be an absolute path, got %q", params.WorkspaceRoot)
		}
		loaded, err := editorsettings.LoadConfiguration(params.WorkspaceRoot)
		if err != nil {
			return nil, rpcprotocol.Errorf(rpcprotocol.CodeInvalidSettings, "%s", err.Error())
		}
		configured := loaded.Settings.Generators

		indexes, err := selected(params.Generators, len(configured))
		if err != nil {
			return nil, err
		}
		result := rpcprotocol.GeneratorsRunResult{Runs: []rpcprotocol.GeneratorRun{}}
		for _, index := range indexes {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			result.Runs = append(result.Runs, run(ctx, params.WorkspaceRoot, index, configured[index], params.Prepare))
		}

		return result, nil
	}
}

// selected is the generator indexes to run: the requested ones, each checked, or all.
func selected(requested []int, count int) ([]int, error) {
	if len(requested) == 0 {
		all := make([]int, count)
		for i := range all {
			all[i] = i
		}

		return all, nil
	}
	indexes := slices.Clone(requested)
	slices.Sort(indexes)
	indexes = slices.Compact(indexes)
	for _, index := range indexes {
		if index < 0 || index >= count {
			return nil, rpcprotocol.Errorf(rpcprotocol.CodeInvalidParams, "generator %d does not exist; %s has %d", index, workspacesettings.GeneratorsSetting, count)
		}
	}

	return indexes, nil
}

func run(ctx context.Context, workspaceRoot string, index int, generator workspacesettings.Generator, prepare bool) rpcprotocol.GeneratorRun {
	entry := rpcprotocol.GeneratorRun{Index: index, Type: generator.Type, Output: generator.Output}
	if prepare && generator.Prepare != "" {
		if err := generatorpreparing.Run(ctx, workspaceRoot, generator.Prepare, 0); err != nil {
			entry.Error = "prepare failed: " + err.Error()

			return entry
		}
		entry.Prepared = true
	}
	spec := generatedfile.Spec{Type: generator.Type, Input: generator.Input, Source: generator.Source, Output: generator.Output, Title: generator.Title}
	// Execute only: the command is the whole generator. Without approval to run it, the pages are
	// left as the last run wrote them.
	if generator.ExecuteOnly {
		if !entry.Prepared {
			entry.Warnings = append(entry.Warnings, "the command did not run (it runs only when prepare commands are allowed); the pages in "+generator.Output+" were left as they are")
		}
		return runInPlace(ctx, workspaceRoot, spec, entry)
	}
	// The command already wrote the pages where they are wanted: nothing to import or copy.
	if (spec.Type == "" || spec.Type == "markdown-docs") && markdowndocs.IsInPlace(spec) {
		return runInPlace(ctx, workspaceRoot, spec, entry)
	}
	// No type: recognise the format from what the input selects, after the command wrote it.
	if spec.Type == "" {
		detected, err := formatdetection.Detect(ctx, workspaceRoot, spec)
		if err != nil {
			entry.Error = err.Error()

			return entry
		}
		spec.Type, spec.Source = detected.Type, detected.Source
		entry.Type = detected.Type
	}
	generate, found := generatorregistry.For(spec.Type)
	if !found {
		entry.Error = "there is no generator for type " + spec.Type
		return entry
	}
	outcome, err := generatorrunning.Run(ctx, workspaceRoot, spec, generate)
	if err != nil {
		entry.Error = err.Error()
		return entry
	}
	entry.Written, entry.Unchanged, entry.Removed, entry.Warnings = outcome.Written, outcome.Unchanged, outcome.Removed, outcome.Warnings

	return entry
}

// runInPlace reports the Markdown the command left in the output folder and writes nothing.
func runInPlace(ctx context.Context, workspaceRoot string, spec generatedfile.Spec, entry rpcprotocol.GeneratorRun) rpcprotocol.GeneratorRun {
	entry.Type = "markdown-docs"
	files, err := markdowndocs.InPlaceFiles(ctx, workspaceRoot, spec)
	if err != nil {
		entry.Error = err.Error()

		return entry
	}
	entry.Unchanged = files
	if len(files) == 0 {
		entry.Warnings = append(entry.Warnings, "no Markdown file in "+spec.Output+": the command wrote none there")
	}

	return entry
}
