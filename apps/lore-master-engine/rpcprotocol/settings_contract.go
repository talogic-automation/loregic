package rpcprotocol

// MethodSettingsRead reads the LoreMaster configuration (the loreMaster.* editor settings), with defaults applied: what the editor's
// first-sync wizard starts from. A file that is not valid settings is an
// invalid-settings error naming each problem.
const MethodSettingsRead = "settings/read"

// MethodSettingsSave validates and saves the configuration into the editor's settings, keeping the author's
// comments and key order. Result: null.
const MethodSettingsSave = "settings/save"

// SettingsReadParams names the workspace.
type SettingsReadParams struct {
	// WorkspaceRoot is the workspace folder, as an absolute path.
	WorkspaceRoot string `json:"workspaceRoot"`
}

// SettingsReadResult is the file as the engine understands it.
type SettingsReadResult struct {
	// Exists is false when there is no file yet and Settings are the defaults.
	Exists bool `json:"exists"`
	// FirstSync is true while an output lacks its site, space, parent page or prefix.
	FirstSync bool     `json:"firstSync"`
	Settings  Settings `json:"settings"`
	// DisplayNames is what each output is called, in the order of Settings.Outputs: its name, or one
	// the platform's descriptor makes up. A shell shows these and builds no names of its own.
	DisplayNames []string `json:"displayNames"`
	// Summaries say where each output goes, in the same order: the site address, the repository.
	Summaries []string `json:"summaries"`
}

// SettingsSaveParams is the whole file's content.
type SettingsSaveParams struct {
	WorkspaceRoot string   `json:"workspaceRoot"`
	Settings      Settings `json:"settings"`
}

// Settings mirrors the loreMaster.* editor settings.
type Settings struct {
	Version int `json:"version"`
	// SkipGitignored leaves out Markdown the workspace's .gitignore files ignore; absent means true.
	SkipGitignored *bool `json:"skipGitignored,omitempty"`
	// Ignore is gitignore-syntax patterns every output leaves out of the scan.
	Ignore []string `json:"ignore,omitempty"`
	// Generators write Markdown into the workspace from test reports and other artifacts.
	Generators []Generator `json:"generators,omitempty"`
	Outputs    []Output    `json:"outputs"`
}

// Generator is one generator of the loreMaster.generators setting.
type Generator struct {
	Type   string   `json:"type"`
	Input  []string `json:"input,omitempty"`
	// Source is where a generator reads from when that is not a set of files: a base URL or a
	// workspace-relative folder.
	Source string `json:"source,omitempty"`
	Output string   `json:"output"`
	Title  string   `json:"title,omitempty"`
	// Prepare is the shell command that produces what the generator reads; it runs only when a
	// generators/run asks for it.
	Prepare string `json:"prepare,omitempty"`
	// ExecuteOnly makes the generator only run Prepare, which writes the pages itself.
	ExecuteOnly bool `json:"executeOnly,omitempty"`
}

// Output is one place the lore goes.
type Output struct {
	// Name is what the editor calls this output; empty means a name made from where it goes.
	Name         string    `json:"name,omitempty"`
	Platform     string    `json:"platform"`
	BaseURL      string    `json:"baseUrl"`
	Space        string    `json:"space"`
	ParentPageID string    `json:"parentPageId"`
	TitlePrefix  string    `json:"titlePrefix"`
	Direction    string    `json:"direction"`
	Content      []Content `json:"content"`
	// MermaidMode is image, code or html-macro.
	MermaidMode string `json:"mermaidMode"`
	// MermaidMaxWidth is the CSS max-width of an inline diagram (html-macro): 800px, 50%, min(800px, 100%).
	MermaidMaxWidth string `json:"mermaidMaxWidth,omitempty"`
	// TitleCollision is fail or adopt.
	TitleCollision string `json:"titleCollision"`
	// LinkMode is title or id.
	LinkMode string `json:"linkMode"`
	// Repo is the GitHub repository of a github-pages output ("owner/name" or a clone URL);
	// empty means the workspace's own origin remote.
	Repo string `json:"repo,omitempty"`
	// Branch is the branch a github-pages output publishes to; empty means gh-pages.
	Branch string `json:"branch,omitempty"`
	// Path is the folder inside the branch the site is published to; empty means the root.
	Path string `json:"path,omitempty"`
	// Include is gitignore-syntax patterns this output reads even though the ignore list or an
	// exclude leaves them out; the most specific entry wins.
	Include []string `json:"include,omitempty"`
	// Exclude is gitignore-syntax patterns this output leaves out, on top of the ignore list.
	Exclude []string `json:"exclude,omitempty"`
	// Template is the layout of the output's pages: a built-in's name, a workspace path or, for
	// Confluence, a page id or address; empty is the default.
	Template string `json:"template,omitempty"`
	// Prune moves the pages a full sync made whose file is gone to the trash; false only reports them.
	Prune bool `json:"prune,omitempty"`
}

// Content is one kind of lore an output syncs.
type Content struct {
	Type     string   `json:"type"`
	Roots    []string `json:"roots"`
	Excludes []string `json:"excludes,omitempty"`
	Template string   `json:"template"`
}
