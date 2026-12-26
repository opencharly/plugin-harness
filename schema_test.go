package harness

import (
	"os"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/schemacompose"
)

func TestTheSchemaTakesAHarnessAndNothingElse(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#Harness": {
			`{"description":"d","argv":["claude","-p"]}`: true,
			`{"description":"d","argv":["codex"],"model":"m","tool":["read"],"permission":"bounded","prompt_via":"file","version_command":["codex","--version"],"timeout":"30m","env":{"LANG":"C"},"working_dir":"~/work","output_format":"jsonl","progress":{"interval":"10s","no_improvement":"5m"}}`: true,
			`{"description":"d"}`:                                                                           false,
			`{"argv":["claude"]}`:                                                                           false,
			`{"description":"d","argv":"claude -p"}`:                                                        false,
			`{"description":"d","argv":["claude"],"permission":"all"}`:                                      false,
			`{"description":"d","argv":["claude"],"permission":["bounded"]}`:                                false,
			`{"description":"d","argv":["claude"],"prompt_via":"stdin"}`:                                    false,
			`{"description":"d","argv":["claude"],"timeout":"soon"}`:                                        false,
			`{"description":"d","argv":["claude"],"working_dir":"work"}`:                                    false,
			`{"description":"d","argv":["claude"],"env":{"a b":"c"}}`:                                       false,
			`{"description":"d","argv":["claude"],"progress":{"every":"10s"}}`:                              false,
			`{"description":"d","argv":["claude"],"need":{"env":{"API_KEY":{}}},"use":{"env":{"LANG":{}}}}`: true,
			`{"description":"d","argv":["claude"],"need":["API_KEY"]}`:                                      false,
			`{"description":"d","argv":["claude"],"use":["LANG"]}`:                                          false,
			`{"description":"d","argv":["claude"],"tool":"read"}`:                                           false,
			`{"description":"d","argv":["claude"],"model":["m"]}`:                                           false,
			`{"description":"d","argv":["claude"],"output_format":["jsonl"]}`:                               false,
			`{"description":"d","argv":["claude"],"version_command":"claude --version"}`:                    false,
			`{"description":"d","argv":["claude"],"env":{"LANG":["C"]}}`:                                    false,
			`{"description":"d","argv":["claude"],"progress":{"interval":"soon"}}`:                          false,
			`{"description":"d","argv":["claude"],"progress":{"no_improvement":"soon"}}`:                    false,
			`{"description":"d","command":"claude"}`:                                                        false,
		},
	})
}

func TestANodeNamesItsHarnessesAndNothingMore(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#HarnessType.key":  {`"reviewer"`: true, `"tools.reviewer"`: true, `"Claude Code"`: false},
		"#HarnessType.need": {`{}`: true, `{"model":"m"}`: false, `{"exclusive":true}`: false},
		"#HarnessType.use":  {`{}`: true, `{"default":"reviewer"}`: false},
	})
}

// TestAHarnessThatSaysNoMoreOnlyObserves: the schema gives it the least permission, and its prompt on argv.
func TestAHarnessThatSaysNoMoreOnlyObserves(t *testing.T) {
	ctx := cuecontext.New()
	module, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	node := module.LookupPath(cue.ParsePath("#Harness")).Unify(ctx.CompileString(`{"description":"d","argv":["claude"]}`))
	for field, want := range map[string]string{"permission": "standard", "prompt_via": "argv"} {
		if got, err := node.LookupPath(cue.ParsePath(field)).String(); err != nil || got != want {
			t.Errorf("%s is %q, %v; want %q", field, got, err, want)
		}
	}
}
