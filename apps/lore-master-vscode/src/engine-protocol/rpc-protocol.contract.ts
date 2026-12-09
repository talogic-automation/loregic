// The TypeScript mirror of the engine's JSON-RPC contract (#57). The source of truth is
// the Go package apps/lore-master-engine/rpcprotocol; rpc-protocol.contract.spec.ts fails
// if a method here drifts from there. Every slice that speaks to the engine imports these
// names rather than re-declaring them, so the wire shape lives in one place.

// ---- methods -------------------------------------------------------------------------

export const PING_METHOD = 'ping'
export const EDITION_DETECT_METHOD = 'edition/detect'
export const SESSION_OPEN_METHOD = 'session/open'
export const SESSION_CLOSE_METHOD = 'session/close'
export const SPACE_LIST_METHOD = 'space/list'
export const PAGE_CHILDREN_METHOD = 'page/children'
export const PAGE_SEARCH_METHOD = 'page/search'
export const SYNC_PLAN_METHOD = 'sync/plan'
export const SYNC_EXECUTE_METHOD = 'sync/execute'
export const SYNC_JOURNALS_METHOD = 'sync/journals'
export const SYNC_ROLLBACK_METHOD = 'sync/rollback'
export const CREDENTIAL_STORE_METHOD = 'credential/store'
export const CREDENTIAL_GET_METHOD = 'credential/get'
export const CREDENTIAL_DELETE_METHOD = 'credential/delete'
export const CREDENTIAL_LIST_METHOD = 'credential/list'
export const SETTINGS_READ_METHOD = 'settings/read'
export const SETTINGS_SAVE_METHOD = 'settings/save'
export const PAGES_PUBLISH_METHOD = 'pages/publish'
export const PAGES_BUILD_METHOD = 'pages/build'
export const PAGES_CHECK_METHOD = 'pages/check'
export const WORKSPACE_TREE_METHOD = 'workspace/tree'
export const GENERATORS_RUN_METHOD = 'generators/run'
export const AGENT_INSTRUCTIONS_METHOD = 'agent/instructions'
export const WATCH_ROUTE_METHOD = 'watch/route'
export const FILES_PLAN_MOVE_METHOD = 'files/planMove'
export const EXPORT_FORMATS_METHOD = 'export/formats'
export const EXPORT_RUN_METHOD = 'export/run'
export const DIAGRAM_RENDER_METHOD = 'diagram/render'
export const DIAGRAM_CHECK_METHOD = 'diagram/check'
export const NOTES_SCAN_METHOD = 'notes/scan'
export const CONFIG_DESCRIBE_METHOD = 'config/describe'
export const HOST_PROGRESS_METHOD = 'host/progress'
export const HOST_RENDER_DIAGRAM_METHOD = 'host/renderDiagram'
export const CANCEL_REQUEST_METHOD = '$/cancelRequest'

// ---- shared vocabulary ---------------------------------------------------------------

/** A Confluence edition. */
export type Edition = 'cloud' | 'datacenter' | 'server'

/** How a user signs in; `kind` decides which fields are read: `apitoken` (Cloud) reads
 *  email + token, `pat` (Data Center/Server) reads token, `basic` reads user + password. */
export type CredentialKind = 'apitoken' | 'pat' | 'basic'

export interface Credential {
  kind:      CredentialKind
  email?:    string
  token?:    string
  user?:     string
  password?: string
}

// ---- ping ----------------------------------------------------------------------------

export interface PingResult {
  pong:    string
  version: string
}

// ---- edition/detect ------------------------------------------------------------------

export interface EditionDetectParams {
  baseUrl: string
}

export interface EditionDetectResult {
  baseUrl:  string
  edition:  Edition
  version?: string
}

// ---- session/open, session/close -----------------------------------------------------

export interface SessionOpenParams {
  baseUrl:    string
  edition?:   Edition
  credential: Credential
}

export interface SessionUser {
  displayName: string
  accountId?:  string
  username?:   string
}

export interface SessionOpenResult {
  sessionId: string
  baseUrl:   string
  edition:   Edition
  version?:  string
  user:      SessionUser
}

export interface SessionCloseParams {
  sessionId: string
}

// ---- space/list, page/children, page/search ------------------------------------------

export interface Space {
  id:          string
  key:         string
  name:        string
  homepageId?: string
}

export interface SpaceListParams {
  sessionId: string
}

export interface SpaceListResult {
  spaces: Space[]
}

export interface Page {
  id:        string
  title:     string
  parentId?: string
  url?:      string
}

export interface PagesResult {
  pages: Page[]
}

export interface PageChildrenParams {
  sessionId: string
  pageId:    string
}

export interface PageSearchParams {
  sessionId: string
  spaceKey:  string
  query:     string
  limit?:    number
}

// ---- settings/read, settings/save ----------------------------------------------------

export interface Content {
  type:      string
  roots:     string[]
  excludes?: string[]
  template:  string
}

export interface Output {
  /** What the editor calls this storage; absent means a name made from where it goes. */
  name?:            string
  platform:         string
  baseUrl:          string
  space:            string
  parentPageId:     string
  titlePrefix:      string
  direction:        string
  content:          Content[]
  mermaidMode:      string
  /** The CSS max-width of an inline diagram (html-macro mode): 800px, 50%, min(800px, 100%); absent means the engine's default. */
  mermaidMaxWidth?: string
  titleCollision:   string
  linkMode:         string
  /** github-pages: the repo ("owner/name" or a URL; empty = the workspace's own origin),
   *  the branch to publish to (empty = gh-pages) and the folder inside it (empty = the root,
   *  which the publish owns entirely; a path leaves the rest of the branch alone). */
  repo?:            string
  branch?:          string
  path?:            string
  /** Gitignore-syntax entries (files, or folders ending in "/") this storage reads although the
   *  top-level ignore list or its own exclude leaves them out; the most specific entry wins. */
  include?:         string[]
  /** Entries this storage leaves out, on top of the top-level ignore list. */
  exclude?:         string[]
  /** How the storage's pages are laid out: a built-in's name, a workspace path or (confluence)
   *  a page id or address; absent is the default layout. */
  template?:        string
  /** Confluence: a full sync moves the pages it made whose file is gone to the trash; absent means off. */
  prune?:           boolean
}

/** One generator of the loreMaster.generators setting: what it reads and the folder it writes its pages to. */
export interface Generator {
  /** test-results (JUnit XML); other types are reserved. */
  type:         string
  /** Gitignore-style patterns selecting what to read; absent means the type's default. */
  input?:       string[]
  /** Where a generator reads from when that is not a set of files: a URL, or a workspace-relative
   *  folder (storybook-docs: a Storybook's build). */
  source?:      string
  /** Workspace-relative folder the pages are written to. */
  output:       string
  title?:       string
  /** A shell command that produces what the generator reads (a build, a test run); it runs only
   *  when a run asks for it. */
  prepare?:     string
  /** Only run `prepare`: the command writes the pages into `output` itself, nothing is copied. */
  executeOnly?: boolean
}

export interface Settings {
  version:         number
  /** Leave out Markdown the workspace's .gitignore files ignore; absent means true. */
  skipGitignored?: boolean
  /** Gitignore-syntax patterns every output leaves out of the scan. */
  ignore?:         string[]
  /** Write Markdown into the workspace from test reports and other artifacts. */
  generators?:     Generator[]
  outputs:         Output[]
}

export interface SettingsReadParams {
  workspaceRoot: string
}

export interface SettingsReadResult {
  exists:       boolean
  firstSync:    boolean
  settings:     Settings
  /** What each output is called, in the order of `settings.outputs`: its name or one the engine made up. */
  displayNames: string[]
  /** Where each output goes (the site address, the repository), in the same order. */
  summaries:    string[]
}

export interface SettingsSaveParams {
  workspaceRoot: string
  settings:      Settings
}

// ---- workspace/tree ------------------------------------------------------------------

export interface WorkspaceTreeParams {
  workspaceRoot: string
  /** Index of the output in the settings' outputs list; ignored when scope is "local". */
  output:        number
  /** "local" asks for every Markdown file of the workspace, whatever the storages leave out. */
  scope?:        'local'
}

/** What the files alone say about a page; the remote half comes from a read-only sync/plan. */
export type TreeStatus = 'new' | 'synced' | 'local-changes'

export interface TreeNode {
  /** Workspace-relative file, '/'-separated. */
  path:        string
  /** The title from the file (H1, front-matter or annotation title, else the file name). */
  title:       string
  /** What the platform shows: the title with the output's prefix. */
  pageTitle:   string
  /** The file this page nests under; absent means directly under the configured parent. */
  parent?:     string
  rule:        string
  depth:       number
  /** Absent for an output that does not track pages in the files (github-pages). */
  status?:     TreeStatus
  pageId?:     string
  warnings?:   string[]
  /** Local scope only: git ignores the file, so no storage ever syncs it. */
  gitIgnored?: boolean
  /** Local scope only: the indexes of the storages that sync the file. */
  syncedTo?:   number[]
}

/** A Markdown file the scan did not read, and the rule that left it out. */
export interface LeftOutFile {
  path:     string
  /** ignore | excludes | gitignore | outside-roots */
  rule:     string
  /** The line that matched, and the .gitignore it is in (empty for the settings' own lists). */
  pattern?: string
  source?:  string
}

export interface WorkspaceTreeResult {
  /** Parents first. */
  nodes:         TreeNode[]
  warnings?:     string[]
  problems?:     string[]
  /** Files the scan skipped, sorted, capped; leftOutTotal counts them all. */
  leftOut?:      LeftOutFile[]
  leftOutTotal?: number
}

// ---- generators/run ------------------------------------------------------------------

export interface GeneratorsRunParams {
  workspaceRoot: string
  /** Indexes into the settings' generators list; absent runs them all. */
  generators?:   number[]
  /** Run each selected generator's prepare command first; without it no command is executed. */
  prepare?:      boolean
}

export interface GeneratorRun {
  index:      number
  type:       string
  output:     string
  /** True when the generator's prepare command ran before it. */
  prepared?:  boolean
  written?:   string[]
  unchanged?: string[]
  removed?:   string[]
  warnings?:  string[]
  /** Why the generator could not run at all. */
  error?:     string
}

export interface GeneratorsRunResult {
  runs: GeneratorRun[]
}

// ---- agent/instructions --------------------------------------------------------------

export interface AgentInstructionsParams {
  workspaceRoot: string
}

export interface AgentInstructionsResult {
  /** Markdown without a top-level heading, composed from the live rules and the workspace. */
  instructions: string
  /** False when the workspace has no LoreMaster configuration yet. */
  hasConfig:    boolean
}

// ---- sync/plan, sync/execute ---------------------------------------------------------

export interface SyncPlanParams {
  sessionId:     string
  workspaceRoot: string
  output:        number
  scope?:        string[]
  rewrite?:      boolean
}

export interface PlanAction {
  kind:        string
  path?:       string
  title:       string
  pageId?:     string
  url?:        string
  parentPath?: string
  changes?:    string[]
  reason?:     string
}

export interface SyncPlanResult {
  planId:    string
  actions:   PlanAction[]
  counts:    Record<string, number>
  warnings?: string[]
  errors?:   string[]
}

export interface SyncExecuteParams {
  planId: string
  force?: boolean
  prune?: boolean
}

export interface PageOutcome {
  path?:    string
  title:    string
  planned:  string
  outcome:  string
  pageId?:  string
  version?: number
  url?:     string
  error?:   string
}

export interface SyncExecuteResult {
  pages:      PageOutcome[]
  rewritten?: string[]
  warnings?:  string[]
  /** The record of what this sync changed, for sync/rollback; absent when it changed nothing. */
  journalId?: string
}

// ---- credential/* --------------------------------------------------------------------

/** A connection remembered in the operating system's keychain. */
export interface VaultEntry {
  baseUrl:      string
  edition?:     string
  displayName?: string
  user?:        string
  credential:   Credential
}

export interface CredentialListResult {
  entries: VaultEntry[]
}

// ---- sync/journals, sync/rollback ----------------------------------------------------

export interface SyncJournalsParams {
  workspaceRoot: string
}

/** One sync that can still be rolled back. */
export interface JournalSummary {
  id:            string
  startedAt:     string
  /** The storage's name, when it had one. */
  name?:         string
  baseUrl:       string
  space:         string
  parentPageId?: string
  created:       number
  updated:       number
  trashed:       number
  files:         number
}

export interface SyncJournalsResult {
  journals: JournalSummary[]
}

export interface SyncRollbackParams {
  sessionId:     string
  workspaceRoot: string
  /** Empty means the latest. */
  journalId?:    string
  dryRun?:       boolean
  /** Also roll back pages and files edited since the sync. */
  force?:        boolean
}

export interface RollbackPage {
  pageId:  string
  title:   string
  /** What the sync did: created, updated or trashed. */
  kind:    string
  /** trashed, restored, would-trash, would-restore, gone, skipped, failed or irreversible. */
  result:  string
  reason?: string
}

export interface RollbackFile {
  path:    string
  result:  string
  reason?: string
}

export interface SyncRollbackResult {
  journalId: string
  startedAt: string
  dryRun?:   boolean
  pages:     RollbackPage[]
  files:     RollbackFile[]
  /** True when nothing was skipped or failed; the journal is then dropped. */
  complete:  boolean
}

// ---- pages/build ---------------------------------------------------------------------

export interface PagesBuildParams {
  workspaceRoot: string
  output:        number
  /** An absolute folder; created, replaced when an earlier build wrote it, refused otherwise. */
  outDir:        string
}

export interface PagesBuildResult {
  outDir?:   string
  files:     number
  warnings?: string[]
  errors?:   string[]
}

// ---- pages/check ---------------------------------------------------------------------

export interface PagesCheckParams {
  workspaceRoot: string
  output:        number
}

export interface PagesChange {
  path: string
  /** added, modified or removed. */
  kind: string
}

export interface PagesCheckResult {
  branch?:       string
  remote?:       string
  /** True when a publish would change nothing. */
  upToDate:      boolean
  changes?:      PagesChange[]
  changesTotal:  number
  /** Pages a publish would make public for the first time, and the first few of them. */
  newPages?:     number
  newPagePaths?: string[]
  files:         number
  warnings?:     string[]
  errors?:       string[]
}

// ---- pages/publish -------------------------------------------------------------------

export interface PagesPublishParams {
  workspaceRoot: string
  output:        number
}

export interface PagesPublishResult {
  branch?:   string
  remote?:   string
  commit?:   string
  changed:   boolean
  files:     number
  url?:      string
  warnings?: string[]
  errors?:   string[]
}

// ---- notifications -------------------------------------------------------------------

export interface ProgressParams {
  planId:  string
  message: string
  done:    number
  total:   number
}

export interface RenderDiagramParams {
  language: string
  source:   string
}

export interface RenderDiagramResult {
  svg: string
}

export interface CancelParams {
  id: number | string
}

// ---- files/planMove ------------------------------------------------------------------

export interface FileMove {
  from: string
  to:   string
}

export interface FilesPlanMoveParams {
  workspaceRoot: string
  /** Workspace-relative, '/'-separated; a file or a folder. */
  moves:         FileMove[]
}

export interface FileLineEdit {
  /** Where the file is before any move. */
  path: string
  /** Zero-based. */
  line: number
  /** The new line, without its line ending. */
  text: string
}

export interface FilesPlanMoveResult {
  /** Files to move along with the user's own moves; each from is where the file is now. */
  renames:  FileMove[]
  edits:    FileLineEdit[]
  /** Renames that were skipped, and why. */
  warnings: string[]
}

// ---- watch/route ---------------------------------------------------------------------

export interface WatchRouteParams {
  workspaceRoot: string
  /** Workspace-relative, '/'-separated paths. */
  changed:       string[]
}

export interface WatchRouteResult {
  /** True when the settings file changed: run every generator and sync everything. */
  everything: boolean
  /** Indexes into the settings' generators list that read a changed file. */
  generators: number[]
  /** The changed Markdown files. */
  markdown:   string[]
}

// ---- export/formats and export/run -----------------------------------------------------

export interface ExportFormat {
  id:        string
  label:     string
  /** The file ending, with its dot. */
  extension: string
  /** Not text: it can be written to a file but not copied. */
  binary?:   boolean
}

/** Everything that can be configured, as `config/describe` returns it (the engine's configcatalog.Description). */
export interface ConfigDescription {
  platforms:       PlatformDescriptor[]
  outputFields:    FieldDescriptor[]
  /** The settings of the Markdown an output reads (`roots`, `excludes`). */
  contentFields:   FieldDescriptor[]
  generators:      GeneratorTypeDescriptor[]
  generatorFields: FieldDescriptor[]
  sections:        SectionDescriptor[]
}

export interface PlatformDescriptor {
  id:              string
  label:           string
  description:     string
  icon:            string
  /** `pages` syncs page by page (plan, execute, rollback, page tree); `site` publishes as one unit. */
  delivery:        'pages' | 'site'
  nameTemplate:    string
  /** Where an output goes, in the same syntax as `nameTemplate`. */
  summaryTemplate: string
  connection?:     ConnectionDescriptor
  fields:          FieldDescriptor[]
}

export interface ConnectionDescriptor {
  /** The key of the output field holding the site address. */
  field:         string
  detectMethod?: string
  /** A site whose host ends in `hostSuffix` is of this edition, known without asking it. */
  editionHints?: Array<{ edition: string, hostSuffix: string }>
  kinds:         CredentialKindDescriptor[]
}

export interface CredentialKindDescriptor {
  id:        string
  label:     string
  help?:     string
  editions?: string[]
  fields:    Array<{ key: string, label: string, help?: string, /** The environment variable the command line and a pipeline read it from. */ env: string, secret?: boolean }>
}

export interface FieldDescriptor {
  key:          string
  label:        string
  help?:        string
  type:         'text' | 'choice' | 'list' | 'bool' | 'number' | 'path'
  placeholder?: string
  required?:    boolean
  default?:     string
  choices?:     Array<{ value: string, label: string, help?: string }>
  suggestions?: string[]
  min?:         number
  max?:         number
  pathKind?:    'file' | 'folder'
  /** A regular expression a non-empty value must match, and what to tell the user when it does not. */
  pattern?:     string
  patternHelp?: string
  advanced?:    boolean
  /** The editors that honour the setting; absent means every editor. */
  shells?:      string[]
  lookup?:      { kind: string, needs?: string[], fills?: Array<{ field: string, from: string }> }
}

export interface GeneratorTypeDescriptor {
  id:          string
  label:       string
  description: string
  fields?:     FieldDescriptor[]
}

export interface SectionDescriptor {
  id:       string
  label:    string
  scope:    'project' | 'user'
  settings: FieldDescriptor[]
}

/** A diagram for the engine to draw: only D2 (Mermaid is drawn by the editor). */
export interface DiagramRenderParams {
  language: string
  source:   string
}

export interface DiagramRenderResult {
  /** The complete SVG document. */
  svg: string
}

/** Diagrams whose source the engine checks without drawing them (`diagram/check`). */
export interface DiagramCheckParams {
  diagrams: { language: string, source: string }[]
}

/** One thing wrong with a diagram: 1-based line and column inside its source, absent when the language does not say. */
export interface DiagramProblem {
  line?:   number
  column?: number
  message: string
}

export interface DiagramCheckResult {
  /** One answer per diagram asked about, in order; `unavailable` says why a diagram could not be checked at all. */
  results: { problems: DiagramProblem[], unavailable?: string }[]
}

/** Where to look for notes (tagged comments) and for which tags; `tags` empty means the engine's default list. */
export interface NotesScanParams {
  workspaceRoot: string
  tags?:         string[]
}

/** One tagged comment: 1-based line and column, the tag's text, and what was written in its brackets. */
export interface NoteEntry {
  path:   string
  line:   number
  column: number
  tag:    string
  text:   string
  owner?: string
  issue?: string
  due?:   string
}

export interface NotesScanResult {
  notes:        NoteEntry[]
  filesScanned: number
  filesSkipped: number
  /** The tags that were looked for. */
  tags:         string[]
}

export interface ExportFormatsResult {
  formats: ExportFormat[]
}

export interface ExportRunParams {
  /** The Markdown file, absolute; its folder is where relative images are read from. */
  path:           string
  /** The editor's unsaved text; the file on disk is read when absent. */
  content?:       string
  format:         string
  /** An absolute folder; created when missing. Defaults to the document's own folder. */
  outDir?:        string
  /** Return the result as text instead of writing a file. Text formats only. */
  inline?:        boolean
  /** A template for docx or odt, absolute: the document takes its styles, headers, footers and page setup. */
  referencePath?: string
  /** The Mermaid library (mermaid.min.js) pdf and png draw diagrams with; they are printed as code without one. */
  mermaidPath?:   string
  /** Make html for a preview pane: links to other Markdown files are left as they are. */
  preview?:       boolean
  /** The Chrome, Edge or Chromium that prints pdf and png; the engine looks for one when absent. */
  browserPath?:   string
  /** The paper of a pdf: A4, A3, A5, Letter or Legal. */
  pageSize?:      string
  /** The width of a png in pixels. */
  imageWidth?:    number
}

export interface ExportRunResult {
  name:  string
  /** Where the file was written; absent with `inline`. */
  path?: string
  text?: string
}
