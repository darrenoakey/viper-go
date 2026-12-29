// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silver src/test/scala/CfgTests.scala; MockSilFrontend is from src/test/scala/TestHelpers.scala.
//
// The programs are read unchanged from a Silver checkout. There is no default path, and a missing one fails:
//
//	go test ./silver -run '^TestUpstreamCfg$' -viper.silver-root=/abs/silver

package silver

import (
	"crypto/sha1"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/darrenoakey/viper-go/rt"
)

var upstreamSilverRoot = flag.String("viper.silver-root", "", "absolute path of a checkout of the pinned Silver commit")

type mockSilFrontend struct{ SilFrontendBase }

func newMockSilFrontend() *mockSilFrontend {
	x := &mockSilFrontend{}
	x.InitSelf(x)
	x.InitSilFrontend(x, NoopReporter)
	return x
}

func (*mockSilFrontend) CreateVerifier(string) Verifier               { panic("not implemented") }
func (*mockSilFrontend) ConfigureVerifier([]string) SilFrontendConfig { panic("not implemented") }

func (x *mockSilFrontend) translate(silverFile *rt.Path) (*Program, []AbstractError) {
	x.SetVerifier_(rt.None[Verifier]())
	x.SetState(DefaultStates.Initialized())

	x.Reset3(silverFile)
	x.RunTo(x.Translation())

	return x.Program_().GetOrElse(func() *Program { return nil }), x.Errors()
}

func TestUpstreamCfg(t *testing.T) {
	const count = 100
	files := []struct{ name, blob string }{
		{"if", "d914d0d757acf2a2c6e595e415e54d139b38f045"},
		{"while", "619764f582277caa7495716a17c50fcf2ad94e9d"},
	}
	if !filepath.IsAbs(*upstreamSilverRoot) {
		t.Fatalf("-viper.silver-root must be an absolute path, got %q", *upstreamSilverRoot)
	}
	for _, file := range files {
		t.Run(file.name, func(t *testing.T) {
			path := filepath.Join(*upstreamSilverRoot, "src/test/resources/cfgtests/determinism", file.name+".vpr")
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if blob := fmt.Sprintf("%x", sha1.Sum(append(fmt.Appendf(nil, "blob %d\x00", len(content)), content...))); blob != file.blob {
				t.Fatalf("%s has git blob %s, want the upstream file %s", path, blob, file.blob)
			}
			for range count {
				program, errors := newMockSilFrontend().translate(rt.NewPath(path))
				if program == nil {
					t.Fatalf("Problem with program: %v", errors)
				}
				for _, method := range program.Methods() {
					cfg := method.ToCfg(true, true)
					for _, block := range cfg.Blocks() {
						checkEdgeOrder(t, cfg.OutEdges(block))
					}
				}
			}
		})
	}
}

func checkEdgeOrder(t *testing.T, edges []SilverEdge) {
	t.Helper()
	if len(edges) < 2 {
		return
	}
	if len(edges) == 2 {
		left, ok1 := edges[0].(*ConditionalEdge[Stmt, Exp])
		right, ok2 := edges[1].(*ConditionalEdge[Stmt, Exp])
		if ok1 && ok2 {
			if !ordered(left.Condition(), right.Condition()) {
				t.Fatal("Wrong order of conditional edges")
			}
			return
		}
	}
	t.Fatal("Problem with control flow graph structure")
}

func ordered(left, right Exp) bool {
	r, ok := right.(*Not)
	if !ok {
		return false
	}
	if l, ok := left.(*Not); ok {
		return ordered(l.Exp(), r.Exp())
	}
	return rt.Equal(left, r.Exp())
}
