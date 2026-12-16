package config

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestLearningsKeysAreObsoleteTombstones: learnings.enabled was renamed to
// memory.enabled and learnings.cap never had an effect, so in every layer each
// old key is one obsolete-setting warning, never a resolved value, and never a
// mutation blocker. The old learnings.enabled value is dropped, not carried
// over: docket memory stays on at its built-in default.
func TestLearningsKeysAreObsoleteTombstones(t *testing.T) {
	for _, tc := range []struct {
		path    string
		docs    []string
		remedy  func(Source) string
		message []string
	}{
		{
			path: "learnings.enabled",
			docs: []string{"learnings:\n  enabled: false\n", "learnings: {enabled: false}\n"},
			remedy: func(src Source) string {
				return "rename learnings.enabled to memory.enabled in " + src.Name
			},
			message: []string{
				"renamed to `memory.enabled` and is ignored",
				"docket memory is on unless you set `memory.enabled: false`",
			},
		},
		{
			path:   "learnings.cap",
			docs:   []string{"learnings:\n  cap: 300\n", "learnings: {cap: 300}\n"},
			remedy: func(src Source) string { return "remove learnings.cap from " + src.Name },
		},
	} {
		path := tc.path
		var sources []Source
		for _, doc := range tc.docs {
			sources = append(sources, srcR(doc), srcL(doc), srcG(doc))
		}
		for _, src := range sources {
			t.Run(path+"/"+string(src.Layer), func(t *testing.T) {
				res := mustResolve(t, []Source{src}, mainCtx)
				if _, ok := res.declared[path]; ok {
					t.Fatalf("%s resolved to a honored declaration; it must be excluded", path)
				}
				obs := diagsWithCode(res, CodeObsoleteSetting)
				if len(obs) != 1 || obs[0].Path != path {
					t.Fatalf("want exactly one obsolete-setting diagnostic on %s, got %v", path, diagSummary(res))
				}
				if obs[0].Severity != SeverityWarning || obs[0].Classification != Obsolete {
					t.Errorf("diagnostic = %s/%s, want warning/obsolete", obs[0].Severity, obs[0].Classification)
				}
				if want := tc.remedy(src); obs[0].Remedy != want {
					t.Errorf("remedy = %q, want %q", obs[0].Remedy, want)
				}
				for _, want := range tc.message {
					if !strings.Contains(obs[0].Message, want) {
						t.Errorf("message = %q, want it to contain %q", obs[0].Message, want)
					}
				}
				for _, code := range []string{CodeDeferredSetting, CodeDeferredCapRequested, CodeSharedSettingIgnored, CodeUnknownKey} {
					if got := diagsWithCode(res, code); len(got) != 0 {
						t.Errorf("unexpected %s diagnostic: %v", code, diagSummary(res))
					}
				}
				snap := mustSnapshot(t, src)
				if d := PreflightMutation(snap); !d.Allowed {
					t.Errorf("preflight blocked on an obsolete setting: %+v", d.Blockers)
				}
				for _, c := range snap.Capabilities {
					if c.Path == path && (c.Classification != Obsolete || c.Active || c.MutationBlock) {
						t.Errorf("capability = %+v, want inactive non-blocking obsolete", c)
					}
				}
				got := snap.Effective.Memory.Enabled
				if !got.Value || got.Explicit || got.Provenance.Layer != LayerBuiltIn {
					t.Errorf("memory.enabled = %+v, want the built-in true (the old value must be dropped)", got)
				}
			})
		}
	}
}

// TestMemoryEnabledIgnoresOldKey: the old key never overrides the new one, in
// either direction, and memory.enabled itself layers by ordinary precedence.
func TestMemoryEnabledIgnoresOldKey(t *testing.T) {
	t.Run("old key in a higher layer does not re-enable", func(t *testing.T) {
		snap := mustSnapshot(t,
			srcR("memory:\n  enabled: false\n"),
			srcL("learnings:\n  enabled: true\n"))
		got := snap.Effective.Memory.Enabled
		if got.Value || got.Provenance.Layer != LayerRepository {
			t.Errorf("memory.enabled = %+v, want false from the repository layer", got)
		}
	})
	t.Run("local memory.enabled beats repository", func(t *testing.T) {
		snap := mustSnapshot(t,
			srcR("memory:\n  enabled: true\n"),
			srcL("memory:\n  enabled: false\n"))
		got := snap.Effective.Memory.Enabled
		if got.Value || got.Provenance.Layer != LayerRepositoryLocal {
			t.Errorf("memory.enabled = %+v, want false from the repository-local layer", got)
		}
	})
}

// TestNoMemoryCap: the capacity key is retired, not renamed, so a guessed
// memory.cap is an ordinary unknown key, never a silent accept.
func TestNoMemoryCap(t *testing.T) {
	for _, p := range SettingPaths() {
		if p.Path == "memory.cap" {
			t.Fatalf("SettingPaths has a memory.cap row; there must be none")
		}
	}
	res, _ := resolve([]Source{srcR("memory:\n  cap: 300\n")}, mainCtx)
	unk := diagsWithCode(res, CodeUnknownKey)
	if len(unk) != 1 || unk[0].Path != "memory.cap" {
		t.Fatalf("want exactly one unknown-key diagnostic on memory.cap, got %v", diagSummary(res))
	}
}

// TestEffectiveJSONNamesMemory: the resolved config's wire name is memory.
func TestEffectiveJSONNamesMemory(t *testing.T) {
	snap := mustSnapshot(t)
	b, err := json.Marshal(snap.Effective)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	s := string(b)
	if !strings.Contains(s, `"memory":{"enabled"`) {
		t.Errorf("effective JSON lacks \"memory\":{\"enabled\": %s", s)
	}
	if strings.Contains(s, `"learnings"`) {
		t.Errorf("effective JSON still names \"learnings\": %s", s)
	}
}

// TestMemoryNotice: docket memory itself is supported but its automation is
// deferred, so an effective true carries one standing notice on memory.enabled
// and an explicit false carries none.
func TestMemoryNotice(t *testing.T) {
	t.Run("built-in true carries the notice", func(t *testing.T) {
		snap := mustSnapshot(t)
		var got []Diagnostic
		for _, d := range snap.Diagnostics {
			if d.Code == CodeDeferredSetting {
				got = append(got, d)
			}
		}
		if len(got) != 1 || got[0].Path != "memory.enabled" {
			t.Fatalf("deferred-setting notices = %+v, want exactly one on memory.enabled", got)
		}
		for _, want := range []string{
			"docket memory", "memories", "automatic harvest",
		} {
			if !strings.Contains(got[0].Message, want) {
				t.Errorf("notice message = %q, want it to contain %q", got[0].Message, want)
			}
		}
		for _, banned := range []string{"index rendering", "capacity checks", "promotion"} {
			if strings.Contains(got[0].Message, banned) {
				t.Errorf("notice message = %q, must not contain %q", got[0].Message, banned)
			}
		}
	})
	t.Run("memory.enabled false drops the notice", func(t *testing.T) {
		snap := mustSnapshot(t, srcR("memory:\n  enabled: false\n"))
		for _, d := range snap.Diagnostics {
			if d.Code == CodeDeferredSetting {
				t.Errorf("unexpected deferred-setting notice with docket memory off: %+v", d)
			}
		}
	})
}
