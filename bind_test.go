package harness

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

func TestABindingOfAHarnessCarriesOnlyItsName(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	reply, err := plugin.Describe(t.Context(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	var says spec.DescribeOutput
	if err := json.Unmarshal(reply.GetDescribe(), &says); err != nil {
		t.Fatal(err)
	}
	if offers := says.Method.Type["harness"]; !slices.Equal(offers, []spec.Word{"bind"}) {
		t.Errorf("the type offers %v, want bind: core calls no other method", offers)
	}
	got, refusal := plugintest.Bind(t.Context(), t, plugin, spec.BindInput{
		Need:    spec.BindNeed{Type: "harness", Name: "reviewer", Config: spec.Opaque{}},
		Provide: &spec.BindProvide{Node: "reviewer", Config: spec.Opaque{}}, Deployment: "desk",
	})
	want := spec.Binding{"harness": map[string]any{}, "name": "reviewer"}
	if refusal != "" || !reflect.DeepEqual(got, want) {
		t.Errorf("the binding is %v, %q; want %v", got, refusal, want)
	}
}
