package opencode

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/danielhanold/docket/internal/assets"
	"github.com/danielhanold/docket/internal/config"
	"github.com/danielhanold/docket/internal/harness"
	"github.com/danielhanold/docket/internal/install"
)

// -update rewrites the frozen goldens from the current renderer, exactly as in
// the claude, codex, and cursor adapters: a deliberate rendering change becomes
// a reviewable diff rather than a hand edit, and it is never set in CI.
var updateGolden = flag.Bool("update", false, "rewrite testdata/golden from the current renderer")

const (
	fakeHome   = "/home/u"
	fakeConfig = "/home/u/.config"
	assetsDir  = "/data/versions/sha256-x/assets"
)

// The fixed input table the goldens are frozen under: one agent pinned on both
// fields, one model-only, one carrying both no-pin sentinels. Every other agent
// resolves to no pin at all, which is the fourth case.
func fixtureAgents() config.AgentsTable {
	return config.AgentsTable{
		"opencode": {
			"build-standard": {
				Model:  config.Value[string]{Value: "openrouter/anthropic/claude-opus-5"},
				Effort: config.Value[string]{Value: "high"},
			},
			"status": {
				Model: config.Value[string]{Value: "openrouter/deepseek/deepseek-v4-flash-0731"},
			},
			"adr": {
				Model:  config.Value[string]{Value: "inherit"},
				Effort: config.Value[string]{Value: "auto"},
			},
		},
		// A sibling harness's pins must never leak into the opencode rendering.
		"claude": {
			"build-standard": {
				Model:  config.Value[string]{Value: "claude-opus-5[1m]"},
				Effort: config.Value[string]{Value: "low"},
			},
		},
	}
}

func fixtureRoots() install.UserRoots {
	return install.UserRoots{
		Home:       fakeHome,
		DataRoot:   fakeHome + "/.local/share/docket",
		ConfigHome: fakeConfig,
		BinDir:     fakeHome + "/.local/bin",
	}
}

func fixtureInput(t *testing.T) harness.PlanInput {
	t.Helper()
	c, err := assets.EmbeddedCatalog()
	if err != nil {
		t.Fatalf("EmbeddedCatalog: %v", err)
	}
	return harness.PlanInput{
		Assets:    c,
		Mode:      harness.ModeRelease,
		AssetsDir: assetsDir,
		Roots:     fixtureRoots(),
		Agents:    fixtureAgents(),
	}
}

func planFixture(t *testing.T) []install.Target {
	t.Helper()
	targets, err := New().Plan(fixtureInput(t))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	return targets
}

func TestOpencodeName(t *testing.T) {
	if got := New().Name(); got != "opencode" {
		t.Fatalf("Name = %q, want opencode", got)
	}
}

func TestOpencodePlanDeterministic(t *testing.T) {
	first := planFixture(t)
	second := planFixture(t)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("Plan is not deterministic")
	}
	for i, tg := range first {
		if i > 0 && !(first[i-1].Path < tg.Path) {
			t.Fatalf("plan not strictly sorted by Path at %d: %q then %q", i, first[i-1].Path, tg.Path)
		}
		if !filepath.IsAbs(tg.Path) {
			t.Errorf("target %d path %q is not absolute", i, tg.Path)
		}
	}
}

// Every opencode path roots on UserRoots.ConfigHome, never on ~/.config
// recomputed from Home: an XDG_CONFIG_HOME elsewhere must move the whole
// installation, and a target that quietly rooted on Home would install a tree
// opencode never reads.
func TestOpencodeXDGRoot(t *testing.T) {
	in := fixtureInput(t)
	in.Roots.ConfigHome = "/xdg/cfg"
	targets, err := New().Plan(in)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(targets) == 0 {
		t.Fatalf("Plan produced no targets")
	}
	want := filepath.Join("/xdg/cfg", "opencode")
	for _, tg := range targets {
		if !strings.HasPrefix(tg.Path, want+string(filepath.Separator)) {
			t.Errorf("target %q does not sit under the XDG root %q", tg.Path, want)
		}
		if strings.Contains(tg.Path, fakeHome) {
			t.Errorf("target %q leaks the home directory past the XDG override", tg.Path)
		}
	}
	// The plan under the override differs from the default plan only by root:
	// same count, same relative layout.
	def := planFixture(t)
	if len(def) != len(targets) {
		t.Fatalf("XDG override changed the target count: %d vs %d", len(targets), len(def))
	}
	for i := range def {
		gotRel := strings.TrimPrefix(targets[i].Path, want)
		wantRel := strings.TrimPrefix(def[i].Path, filepath.Join(fakeConfig, "opencode"))
		if gotRel != wantRel {
			t.Errorf("target %d relative path = %q, want %q", i, gotRel, wantRel)
		}
	}
	// Detect follows ConfigHome too.
	if root := New().Detect(install.UserRoots{Home: fakeHome, ConfigHome: "/xdg/cfg"}).Root; root != want {
		t.Errorf("Detect root = %q, want %q", root, want)
	}
}

func TestOpencodeSkillLinks(t *testing.T) {
	c, err := assets.EmbeddedCatalog()
	if err != nil {
		t.Fatalf("EmbeddedCatalog: %v", err)
	}
	dirs := harness.SkillDirs(c)
	if len(dirs) == 0 {
		t.Fatalf("the bundle carries no skill dirs; the fixture assumption is stale")
	}
	want := map[string]string{}
	for _, dir := range dirs {
		want[filepath.Join(fakeConfig, "opencode", "skills", dir)] = filepath.Join(assetsDir, "skills", dir)
	}
	got := map[string]string{}
	for _, tg := range planFixture(t) {
		if tg.Kind != install.KindSymlink {
			continue
		}
		got[tg.Path] = tg.LinkTarget
		if len(tg.Content) != 0 {
			t.Errorf("symlink %q carries content", tg.Path)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("skill links = %v, want %v", got, want)
	}
}

func TestOpencodeDetect(t *testing.T) {
	cfg := t.TempDir()
	roots := install.UserRoots{Home: t.TempDir(), ConfigHome: cfg}

	d := New().Detect(roots)
	if d.Present {
		t.Errorf("Detect reported present with no <ConfigHome>/opencode")
	}
	if d.Root != filepath.Join(cfg, "opencode") {
		t.Errorf("Detect root = %q", d.Root)
	}

	// A regular file at the root is not a harness installation.
	if err := os.WriteFile(filepath.Join(cfg, "opencode"), []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if New().Detect(roots).Present {
		t.Errorf("Detect reported present for a regular file at <ConfigHome>/opencode")
	}
	if err := os.Remove(filepath.Join(cfg, "opencode")); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if err := os.Mkdir(filepath.Join(cfg, "opencode"), 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if !New().Detect(roots).Present {
		t.Errorf("Detect did not report present with <ConfigHome>/opencode a directory")
	}

	// A home with no resolved config home resolves to no detection rather than
	// a bare-relative stat.
	if New().Detect(install.UserRoots{Home: roots.Home}).Present {
		t.Errorf("Detect reported present with no ConfigHome")
	}
	if New().Detect(install.UserRoots{}).Present {
		t.Errorf("Detect reported present for empty roots")
	}
}

// goldenPath is the frozen artifact for one rendered file.
func goldenPath(name string) string { return filepath.Join("testdata", "golden", name) }

func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	p := goldenPath(name)
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(p, got, 0o644); err != nil {
			t.Fatalf("WriteFile %s: %v", p, err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("reading golden %s (regenerate with -update): %v", p, err)
	}
	if string(got) != string(want) {
		t.Errorf("%s does not match its golden.\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
	}
}

// agentFiles is every rendered agent definition, keyed by basename.
func agentFiles(t *testing.T) map[string]string {
	t.Helper()
	byName := map[string]string{}
	agentsRoot := filepath.Join(fakeConfig, "opencode", "agents")
	for _, tg := range planFixture(t) {
		if tg.Kind == install.KindFile && filepath.Dir(tg.Path) == agentsRoot {
			byName[filepath.Base(tg.Path)] = string(tg.Content)
		}
	}
	return byName
}

func TestOpencodeGoldenAgents(t *testing.T) {
	in := fixtureInput(t)
	sources, err := harness.ParseInventory(in.Assets)
	if err != nil {
		t.Fatalf("ParseInventory: %v", err)
	}
	byName := agentFiles(t)
	if len(byName) != len(sources) {
		t.Fatalf("plan rendered %d agent files for %d agent sources", len(byName), len(sources))
	}

	for _, s := range sources {
		content, ok := byName[s.Name+".md"]
		if !ok {
			t.Fatalf("no rendered agent file for %s", s.Name)
		}
		// The effort lives in the model value; the v1 key must appear nowhere,
		// body included.
		if strings.Contains(content, "reasoningEffort") {
			t.Errorf("%s mentions reasoningEffort:\n%s", s.Name, content)
		}
		checkGolden(t, s.Name+".md", []byte(content))
	}

	// The golden set must not outlive its inventory.
	entries, err := os.ReadDir(filepath.Join("testdata", "golden"))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	frozen := map[string]bool{}
	for _, e := range entries {
		frozen[e.Name()] = true
	}
	for _, s := range sources {
		delete(frozen, s.Name+".md")
	}
	if len(frozen) != 0 {
		names := make([]string, 0, len(frozen))
		for n := range frozen {
			names = append(names, n)
		}
		sort.Strings(names)
		t.Errorf("goldens with no agent source: %v", names)
	}

	// The four pin cases, asserted against the emitted frontmatter rather than
	// the golden bytes, so a golden regenerated by mistake cannot quietly
	// redefine what "pinned" means.
	cases := []struct {
		file      string
		wantModel string // model plus any #effort; "" means no model line
	}{
		{"docket-build-standard.md", "openrouter/anthropic/claude-opus-5#high"},
		{"docket-status.md", "openrouter/deepseek/deepseek-v4-flash-0731"},
		{"docket-adr.md", ""},                   // inherit / auto sentinels
		{"docket-review-lean.md", ""},           // no table entry at all
		{"docket-brainstorm-consultant.md", ""}, // no table entry, no skills
		{"docket-memory-reader.md", ""},         // no table entry, no skills
		{"docket-memory-writer.md", ""},         // no table entry, no skills
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			content, ok := byName[tc.file]
			if !ok {
				t.Fatalf("no rendered file %s", tc.file)
			}
			fm := frontmatterOf(content)
			if tc.wantModel == "" {
				if strings.Contains(fm, "\nmodel:") {
					t.Errorf("%s emits a model line for an unpinned agent:\n%s", tc.file, content)
				}
			} else if want := "\nmodel: " + tc.wantModel + "\n"; !strings.Contains(fm, want) {
				t.Errorf("%s does not carry %q", tc.file, strings.TrimSpace(want))
			}
			// Constant for every docket agent: they are dispatched, never primary.
			if !strings.Contains(fm, "\nmode: subagent") {
				t.Errorf("%s does not declare mode: subagent:\n%s", tc.file, content)
			}
			// opencode identifies an agent by FILENAME; a name: key is not part
			// of its schema.
			if strings.Contains(fm, "name:") {
				t.Errorf("%s emits a name key, which opencode does not read:\n%s", tc.file, content)
			}
			if strings.Contains(fm, "\neffort:") {
				t.Errorf("%s emits a bare effort key, which opencode does not read:\n%s", tc.file, content)
			}
			if !strings.HasPrefix(content, "---\ndescription: '") {
				t.Errorf("%s does not open with its description field: %.60q", tc.file, content)
			}
		})
	}
}

// frontmatterOf returns the text between the two fences, so a frontmatter
// assert cannot be satisfied — or defeated — by the agent's prose body.
func frontmatterOf(content string) string {
	rest, ok := strings.CutPrefix(content, "---\n")
	if !ok {
		return ""
	}
	fm, _, _ := strings.Cut(rest, "\n---\n")
	// Fenced on both sides so a `\n<key>: <value>\n` assert matches the first
	// and last frontmatter lines exactly as it does the middle ones.
	return "\n" + fm + "\n"
}

// The rendered document must carry the source's description, its skills
// preamble, and its body verbatim — the mapping that mirrors emit_opencode_md.
func TestOpencodeAgentMirrorsSource(t *testing.T) {
	in := fixtureInput(t)
	sources, err := harness.ParseInventory(in.Assets)
	if err != nil {
		t.Fatalf("ParseInventory: %v", err)
	}
	byName := agentFiles(t)
	for _, s := range sources {
		content, ok := byName[s.Name+".md"]
		if !ok {
			t.Fatalf("no rendered file for %s", s.Name)
		}
		// The self-recursion guard is the first paragraph after the frontmatter;
		// the skills preamble, when present, follows it. Both anchors move down by
		// the guard paragraph, so they are re-anchored on it here.
		guard := harness.RecursionGuard(s.Name)
		if !strings.Contains(content, "---\n\n"+guard+"\n\n") {
			t.Errorf("%s does not carry the recursion guard right after its frontmatter", s.Name)
		}
		preamble := "Before acting, load these docket skills from your opencode skills directory: " +
			strings.Join(s.Skills, ", ") + "."
		if len(s.Skills) == 0 {
			if strings.Contains(content, "Before acting, load these docket skills") {
				t.Errorf("%s carries a skills preamble for an agent that preloads none", s.Name)
			}
		} else if !strings.Contains(content, guard+"\n\n"+preamble+"\n\n") {
			t.Errorf("%s does not carry the skills preamble %q after the guard", s.Name, preamble)
		}
		if !strings.Contains(content, strings.TrimRight(s.Body, "\n")) {
			t.Errorf("%s does not carry its source body verbatim", s.Name)
		}
	}
}

// The effort is a suffix on the model. A model that already carries one keeps
// it: OpenCode skips a file with two suffixes, so the agent would not exist.
func TestOpencodeModelSuffix(t *testing.T) {
	cases := []struct{ agent, model, effort, want string }{ // want "" means no model line
		{"build-max", "openrouter/x/y", "high", "openrouter/x/y#high"},
		{"status", "openrouter/x/y:tee", "low", "openrouter/x/y:tee#low"},
		{"adr", "openrouter/x/y#low", "high", "openrouter/x/y#low"},
		{"auto-groom", "openrouter/x/y", "", "openrouter/x/y"},
		{"build-economy", "openrouter/x/y", "auto", "openrouter/x/y"},
		{"build-standard", "inherit", "high", ""},
		{"review-lean", "", "high", ""},
	}
	in := fixtureInput(t)
	table := map[string]config.AgentSetting{}
	for _, tc := range cases {
		table[tc.agent] = config.AgentSetting{
			Model:  config.Value[string]{Value: tc.model},
			Effort: config.Value[string]{Value: tc.effort},
		}
	}
	in.Agents = config.AgentsTable{"opencode": table}
	targets, err := New().Plan(in)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	byBase := map[string]string{}
	for _, tg := range targets {
		byBase[filepath.Base(tg.Path)] = string(tg.Content)
	}
	for _, tc := range cases {
		content, ok := byBase["docket-"+tc.agent+".md"]
		if !ok {
			t.Fatalf("no rendered file for %s", tc.agent)
		}
		fm := frontmatterOf(content)
		if tc.want == "" {
			if strings.Contains(fm, "\nmodel:") || strings.Contains(fm, "#") {
				t.Errorf("%s: model %q effort %q left a trace:\n%s", tc.agent, tc.model, tc.effort, fm)
			}
		} else if !strings.Contains(fm, "\nmodel: "+tc.want+"\n") {
			t.Errorf("%s: model %q effort %q, want model: %s, got:\n%s", tc.agent, tc.model, tc.effort, tc.want, fm)
		}
	}
}

// An effort with no model is dropped: docket refuses to pin an effort it
// cannot attribute to a resolved model. The drop is silent — a rendering fact,
// not a stream warning, since an adapter is pure computation.
func TestOpencodeEffortDrop(t *testing.T) {
	in := fixtureInput(t)
	in.Agents = config.AgentsTable{
		"opencode": {
			"status": {Effort: config.Value[string]{Value: "xhigh"}},
			// The `inherit` sentinel is a no-pin model, so its effort drops too.
			"adr": {
				Model:  config.Value[string]{Value: "inherit"},
				Effort: config.Value[string]{Value: "high"},
			},
			// A model with an `auto` effort keeps its model and drops nothing else.
			"build-max": {
				Model:  config.Value[string]{Value: "openrouter/x/y"},
				Effort: config.Value[string]{Value: "auto"},
			},
		},
	}
	targets, err := New().Plan(in)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	agentsRoot := filepath.Join(fakeConfig, "opencode", "agents")
	seen := 0
	for _, tg := range targets {
		if tg.Kind != install.KindFile || filepath.Dir(tg.Path) != agentsRoot {
			continue
		}
		name := filepath.Base(tg.Path)
		content := string(tg.Content)
		fm := frontmatterOf(content)
		switch name {
		case "docket-status.md", "docket-adr.md":
			seen++
			if strings.Contains(fm, "\nmodel:") {
				t.Errorf("%s emits a model line for an effort-only pin:\n%s", name, content)
			}
			for _, token := range []string{"reasoningEffort", "xhigh", "high"} {
				if strings.Contains(fm, token) {
					t.Errorf("%s leaks the dropped effort (%q) into its frontmatter:\n%s", name, token, content)
				}
			}
		case "docket-build-max.md":
			seen++
			if !strings.Contains(fm, "\nmodel: openrouter/x/y\n") {
				t.Errorf("%s dropped a model pinned alongside an auto effort:\n%s", name, content)
			}
			if strings.Contains(fm, "reasoningEffort") {
				t.Errorf("%s emits reasoningEffort for the auto sentinel:\n%s", name, content)
			}
		}
	}
	if seen != 3 {
		t.Fatalf("checked %d of the 3 effort-drop cases; the fixture inventory is stale", seen)
	}
}

// Change 0351 retired the user-global dispatch surface: Plan no longer emits a
// managed block into <ConfigHome>/opencode/AGENTS.md. Parent-facing routing now
// lives in a repository's own AGENTS.md, never a personal global one.
func TestOpencodePlanHasNoGlobalDispatch(t *testing.T) {
	for _, tg := range planFixture(t) {
		if tg.Role == "dispatch" {
			t.Errorf("plan still carries a dispatch-role target at %q", tg.Path)
		}
		if tg.Kind == install.KindManagedBlock {
			t.Errorf("plan still carries a managed-block target at %q", tg.Path)
		}
	}
}

// GlobalDispatchTarget still names the historical destination — under the XDG
// config root, not the home directory — so the installer can retire a leftover a
// prior install owns. Location and identity only, no Content.
func TestOpencodeGlobalDispatchTarget(t *testing.T) {
	tg := GlobalDispatchTarget(fixtureRoots())
	if want := filepath.Join(fakeConfig, "opencode", "AGENTS.md"); tg.Path != want {
		t.Errorf("dispatch path = %q, want %q", tg.Path, want)
	}
	if tg.Kind != install.KindManagedBlock {
		t.Errorf("dispatch kind = %v, want a managed block", tg.Kind)
	}
	if tg.BlockName != "dispatch" {
		t.Errorf("block name = %q, want dispatch", tg.BlockName)
	}
	if tg.Role != "dispatch" {
		t.Errorf("role = %q, want dispatch", tg.Role)
	}
	if tg.Content != nil {
		t.Errorf("historical target carries content: %q", tg.Content)
	}
}

// A hostile description must survive its own serialization: the rendered
// document reparses and every field reads back as the value it was rendered
// from, or the plan fails rather than shipping a file that parses into
// something else.
func TestOpencodeYAMLEscaping(t *testing.T) {
	const short = "hostile"
	const name = "docket-" + short
	files := map[string]string{
		"agents/" + name + ".md": "---\nname: " + name +
			"\ndescription: 'a: b # c ''quoted'' and a back\\slash'\nskills: [docket-build-task]\nworktree-scope: metadata\n---\nBody line.\n",
	}
	targets, err := New().Plan(harness.PlanInput{
		Assets:    syntheticAgentCatalog(files),
		Mode:      harness.ModeRelease,
		AssetsDir: assetsDir,
		Roots:     fixtureRoots(),
		Agents:    fixtureAgents(),
	})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	var content string
	for _, tg := range targets {
		if filepath.Base(tg.Path) == name+".md" {
			content = string(tg.Content)
		}
	}
	if content == "" {
		t.Fatalf("no rendered agent file")
	}
	want := "description: 'a: b # c ''quoted'' and a back\\slash'\n"
	if !strings.Contains(content, want) {
		t.Errorf("description not quoted as a single-quoted YAML scalar.\ngot:\n%s\nwant line:\n%s", content, want)
	}
}

// syntheticAgentCatalog carries hand-written agent sources plus the dispatch
// assets the plan needs, so a rendering case can be driven by inputs the real
// bundle can never exhibit.
func syntheticAgentCatalog(agentFiles map[string]string) assets.Catalog {
	payload := map[string][]byte{}
	m := assets.Manifest{FormatVersion: assets.ManifestFormatVersion, AssetProtocol: assets.AssetProtocol}

	add := func(p string, role assets.Role, body string) {
		payload[p] = []byte(body)
		m.Entries = append(m.Entries, assets.Entry{Path: p, Role: role, Mode: 0o644, Size: int64(len(body))})
	}
	paths := make([]string, 0, len(agentFiles))
	for p := range agentFiles {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		add(p, assets.RoleAgentSource, agentFiles[p])
	}
	add("cursor-rules/run-tracker.md", assets.RoleDispatch, "## Run tracker — verify a dispatched implement-next run before you relay it\n\nRead git.\n")
	add("skills/docket-build-task/SKILL.md", assets.RoleSkill, "skill")
	sort.Slice(m.Entries, func(i, j int) bool { return m.Entries[i].Path < m.Entries[j].Path })

	return assets.NewCatalog(m, func(p string) ([]byte, error) {
		b, ok := payload[p]
		if !ok {
			return nil, fmt.Errorf("no such payload %q", p)
		}
		return b, nil
	})
}

func TestOpencodePlanRejectsUnusableInput(t *testing.T) {
	in := fixtureInput(t)

	t.Run("relative assets dir", func(t *testing.T) {
		bad := in
		bad.AssetsDir = "relative/assets"
		if _, err := New().Plan(bad); err == nil {
			t.Fatalf("Plan accepted a relative AssetsDir")
		}
	})
	t.Run("empty config home", func(t *testing.T) {
		bad := in
		bad.Roots = install.UserRoots{Home: fakeHome}
		if _, err := New().Plan(bad); err == nil {
			t.Fatalf("Plan accepted roots with no ConfigHome")
		}
	})
	t.Run("relative config home", func(t *testing.T) {
		bad := in
		bad.Roots.ConfigHome = "cfg"
		if _, err := New().Plan(bad); err == nil {
			t.Fatalf("Plan accepted a relative ConfigHome")
		}
	})
}

// Adding an agent source to the bundle must grow the plan by exactly one agent
// file with no adapter edit. Since change 0351 the plan carries no global
// dispatch surface, so the growth is purely the added agent wrapper. The claude
// adapter carries the same probe; each adapter needs its own because each
// derives its own destinations.
func TestOpencodeInventoryAdditionPropagates(t *testing.T) {
	in := fixtureInput(t)
	before := planFixture(t)

	const extraPath = "agents/docket-zzz-synthetic.md"
	const extraBody = "---\nname: docket-zzz-synthetic\ndescription: A synthetic extra agent.\nworktree-scope: metadata\n---\nSynthetic body.\n"

	base := in.Assets
	m := base.Manifest
	m.Entries = append(append([]assets.Entry(nil), m.Entries...), assets.Entry{
		Path: extraPath, Role: assets.RoleAgentSource, Mode: 0o644, Size: int64(len(extraBody)),
	})
	sort.Slice(m.Entries, func(i, j int) bool { return m.Entries[i].Path < m.Entries[j].Path })
	grown := assets.NewCatalog(m, func(p string) ([]byte, error) {
		if p == extraPath {
			return []byte(extraBody), nil
		}
		return base.Bytes(p)
	})

	in.Assets = grown
	after, err := New().Plan(in)
	if err != nil {
		t.Fatalf("Plan over the grown catalog: %v", err)
	}
	if len(after) != len(before)+1 {
		t.Fatalf("plan grew from %d to %d targets, want exactly one more", len(before), len(after))
	}

	wantPath := filepath.Join(fakeConfig, rootDir, agentsDir, "docket-zzz-synthetic.md")
	var found bool
	for _, tg := range after {
		if tg.Path == wantPath && tg.Kind == install.KindFile {
			found = true
		}
		if tg.Role == "dispatch" || tg.Kind == install.KindManagedBlock {
			t.Errorf("the grown plan carries a global dispatch surface at %q", tg.Path)
		}
	}
	if !found {
		t.Errorf("the grown plan carries no agent file at %s", wantPath)
	}
}

// The plan carries exactly one trigger: the system-prompt plugin under the XDG
// config root, at the exact target harness.OpenCodePluginTarget names.
func TestOpencodePlanTrigger(t *testing.T) {
	want := harness.OpenCodePluginTarget(filepath.Join(fakeConfig, "opencode", "plugins", "dckt-instructions.js"))
	var got []install.Target
	for _, tg := range planFixture(t) {
		if tg.Role == harness.TriggerRole {
			got = append(got, tg)
		}
	}
	if len(got) != 1 {
		t.Fatalf("plan carries %d trigger-role targets, want 1: %+v", len(got), got)
	}
	if !reflect.DeepEqual(got[0], want) {
		t.Errorf("trigger = %+v, want %+v", got[0], want)
	}
}
