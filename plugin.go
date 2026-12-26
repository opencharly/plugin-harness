// Package harness serves the kind `harness`, an AI command-line tool that a step gives a prompt, and the capability
// type `harness`, with which a node names the tools it works with.
//
// Core calls NewServer in its own process for the copy its binary carries, and cmd/serve starts the
// same server as a process of its own (D-CORE-4, D-PROTO-3).
package harness

import (
	"context"
	"embed"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema cue.mod
var schema embed.FS

const module = "github.com/opencharly/plugin-harness"

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	kind := sdk.NewKindRow(schema, "schema", map[string]sdk.KindRules{"harness": nil})
	d := spec.DescribeOutput{Module: module}
	d.Method.Kind = kind.Method()
	d.Method.Type = map[string][]spec.Word{"harness": {"bind"}}
	return server{sdk.NewMeta(d), kind, sdk.NewTypeServer(module, "harness", sdk.BindName)}
}

type server struct {
	*sdk.Meta
	*sdk.KindRow
	capability pb.CharlyServer
}

// Bind answers the binding of a need or a use of a harness, which carries nothing beyond its name.
func (s server) Bind(ctx context.Context, in *pb.BindInput) (*pb.BindOutput, error) {
	return s.capability.Bind(ctx, in)
}
