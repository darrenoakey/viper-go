// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2022 ETH Zurich.

// Sources: Silicon src/test/scala/SiliconTests.scala
//          Silver src/test/scala/{SilSuite,AnnotationBasedTestSuite,TestAnnotationParser}.scala
//
// SCOPE: exactly two fixtures of the pinned Silver checkout, all/basic/assert.vpr and all/basic/fold.vpr.
// This is neither the Silicon test suite nor a port of the ScalaTest infrastructure: there is no directory
// discovery, project filtering, tagging or cancellation, and ExpectedOutput is the only annotation supported.
// Any other annotation fails the test. A pass is evidence for these two files and the selected prover only.
//
// The comparison is stricter than Silver's OutputMatcher: actual errors and annotations must correspond one to
// one, both ID components must be equal, and the file must agree for every kind of source position. As
// upstream, an annotation determines a line but no column.
//
// Paths are given by flags. There are no defaults, and missing or invalid values fail rather than skip:
//
//	go test ./silicon -run '^TestUpstreamCoreFixtures$' -count=1 -timeout 1300s -v \
//	    -viper.fixture-root=/abs/silver/src/test/resources/all/basic \
//	    -viper.z3-exe=/abs/bin/z3 \
//	    -viper.prover=Z3        # or Z3-API; one prover per invocation

package silicon_test

import (
	"crypto/sha1"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/darrenoakey/viper-go/rt"
	"github.com/darrenoakey/viper-go/silicon"
	"github.com/darrenoakey/viper-go/silver"
)

var (
	upstreamFixtureRoot = flag.String("viper.fixture-root", "",
		"absolute path of the pinned Silver directory src/test/resources/all/basic (required)")
	upstreamZ3Exe = flag.String("viper.z3-exe", "",
		"absolute path of the stock Z3 executable (required)")
	upstreamProver = flag.String("viper.prover", silicon.Z3ProverStdIOObj.Name(),
		"prover to test: Z3 (stdio) or Z3-API")
)

// upstreamOutput is an expected or actual output: a full error ID at a line of the fixture.
type upstreamOutput struct {
	line int
	id   string
}

func (o upstreamOutput) String() string { return fmt.Sprintf("line %d: %s", o.line, o.id) }

// upstreamFixtures pins the content of the fixtures. The expectations are read from the files' annotations;
// want only guards against the annotation parser below overlooking or misplacing one of them.
var upstreamFixtures = []struct {
	name string
	blob string // git blob ID at Silver 0fc31d20b3e1ed40fc0bc39680f97e594be1dc74
	want []upstreamOutput
}{
	{"assert.vpr", "4c758cfc57b56e4374c5f48fe88c4396f5fc5d34", nil},
	{"fold.vpr", "6a76048c8ba0e2592d897511eb5e9d64e97928f9", []upstreamOutput{
		{18, "assert.failed:assertion.false"},
		{26, "fold.failed:assertion.false"},
		{34, "unfold.failed:insufficient.permission"},
	}},
}

func TestUpstreamCoreFixtures(t *testing.T) {
	root, z3 := *upstreamFixtureRoot, *upstreamZ3Exe
	if !filepath.IsAbs(root) {
		t.Fatalf("-viper.fixture-root must be given as an absolute path, got %q", root)
	}
	if !filepath.IsAbs(z3) {
		t.Fatalf("-viper.z3-exe must be given as an absolute path, got %q", z3)
	}
	if info, err := os.Stat(z3); err != nil {
		t.Fatalf("-viper.z3-exe: %v", err)
	} else if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("-viper.z3-exe: %s is not an executable file", z3)
	}
	prover := *upstreamProver
	if prover != silicon.Z3ProverStdIOObj.Name() && prover != silicon.Z3ProverAPIObj.Name() {
		t.Fatalf("-viper.prover must be %s or %s, got %q",
			silicon.Z3ProverStdIOObj.Name(), silicon.Z3ProverAPIObj.Name(), prover)
	}

	// Check all inputs before starting a prover.
	expected := make([][]upstreamOutput, len(upstreamFixtures))
	for i, fixture := range upstreamFixtures {
		content := readUpstreamFixture(t, filepath.Join(root, fixture.name), fixture.blob)
		outputs, err := parseUpstreamAnnotations(content)
		if err != nil {
			t.Fatalf("%s: %v", fixture.name, err)
		}
		if !slices.Equal(outputs, fixture.want) {
			t.Fatalf("%s: parsed annotations %v, but the pinned file has %v", fixture.name, outputs, fixture.want)
		}
		expected[i] = outputs
	}

	// As in SiliconTests, a single instance is configured with a dummy file, started once and used for all files.
	verifier := silicon.NewSilicon(silver.NoopReporter,
		[]rt.Tuple2[string, any]{rt.T2[string, any]("startedBy", "upstream_core_test.go")})
	verifier.ParseCommandLine([]string{
		"--timeout", "600", /* seconds */
		"--z3Exe", z3,
		"--prover", prover,
		"--tempDirectory", t.TempDir(),
		silicon.SiliconObj.DummyInputFilename(),
	})
	if message, failed := verifier.Config().Error().Unpack(); failed {
		t.Fatalf("Silicon rejected its command line: %s", message)
	}
	if verifier.Config().Exit() {
		t.Fatal("Silicon's configuration asks to exit without verifying")
	}
	if actual := verifier.Config().Prover().Apply(); actual != prover {
		t.Fatalf("Silicon is configured with prover %q instead of %q", actual, prover)
	}
	t.Cleanup(verifier.Stop)
	verifier.Start()

	for i, fixture := range upstreamFixtures {
		t.Run(fixture.name, func(t *testing.T) {
			path := filepath.Join(root, fixture.name)
			actual := runUpstreamFixture(t, verifier, path)
			compareUpstreamOutputs(t, expected[i], actual)
			// The frontend reads the file itself, so make sure that it is still the pinned one.
			readUpstreamFixture(t, path, fixture.blob)
		})
	}
}

// readUpstreamFixture returns the content of a fixture, provided that it has the given git blob ID.
func readUpstreamFixture(t *testing.T, path, blob string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	hash := sha1.New()
	fmt.Fprintf(hash, "blob %d\x00", len(content))
	hash.Write(content)
	if actual := fmt.Sprintf("%x", hash.Sum(nil)); actual != blob {
		t.Fatalf("fixture %s has git blob ID %s, but %s is pinned", path, actual, blob)
	}
	return string(content)
}

var upstreamExpectedOutput = regexp.MustCompile(`^ExpectedOutput\(([^:]+:[^:]+)\)$`)

// parseUpstreamAnnotations is TestAnnotationParser.parseAnnotations restricted to ExpectedOutput with a full ID:
// an annotation refers to the next line that is neither an annotation nor a comment.
func parseUpstreamAnnotations(content string) ([]upstreamOutput, error) {
	var outputs []upstreamOutput
	var pending []string
	for i, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if annotation, ok := strings.CutPrefix(line, "//::"); ok {
			match := upstreamExpectedOutput.FindStringSubmatch(strings.TrimPrefix(annotation, " "))
			if match == nil || !strings.HasPrefix(annotation, " ") {
				return nil, fmt.Errorf("line %d: unsupported test annotation %q", i+1, line)
			}
			pending = append(pending, match[1])
		} else if !strings.HasPrefix(line, "//") {
			for _, id := range pending {
				outputs = append(outputs, upstreamOutput{i + 1, id})
			}
			pending = nil
		}
	}
	if len(pending) != 0 {
		return nil, fmt.Errorf("test annotations %v do not refer to any line", pending)
	}
	return outputs, nil
}

// runUpstreamFixture is SiliconTests.frontend followed by SilSuite's VerifierUnderTest.run.
func runUpstreamFixture(t *testing.T, verifier *silicon.Silicon, path string) []upstreamOutput {
	t.Helper()
	file := rt.NewPath(path)
	frontend := silicon.NewSiliconFrontend(silver.NoopReporter,
		silver.ViperStdOutLogger.Apply("SiliconFrontend", "INFO").Get())
	frontend.Init(verifier)
	frontend.Reset([]*rt.Path{file})
	for _, phase := range frontend.Phases() {
		phase.F()()
	}

	var errors []silver.AbstractError
	switch result := frontend.Result().(type) {
	case *silver.SuccessT:
		return nil
	case *silver.Failure:
		errors = result.Errors()
	default:
		t.Fatalf("unexpected verification result %T", result)
	}
	if len(errors) == 0 {
		t.Fatal("verification failed without reporting an error")
	}

	var outputs []upstreamOutput
	for _, e := range errors {
		if verificationError, ok := e.(silver.AbstractVerificationError); ok {
			e = verificationError.TransformedError()
		}
		var position silver.AbstractSourcePosition
		switch p := e.Pos().(type) {
		case *silver.SourcePosition:
			position = p
		case *silver.TranslatedPosition:
			position = p
		default:
			t.Errorf("error without source position (%T): [%s] %s", p, e.FullId(), e)
			continue
		}
		if !file.Equals(position.File()) {
			t.Errorf("error in file %v instead of %v: [%s] %s", position.File(), file, e.FullId(), e)
			continue
		}
		t.Logf("reported: [%s] %s", e.FullId(), e)
		outputs = append(outputs, upstreamOutput{position.Line(), e.FullId()})
	}
	return outputs
}

// compareUpstreamOutputs matches every actual output with exactly one annotation, irrespective of their order.
func compareUpstreamOutputs(t *testing.T, expected, actual []upstreamOutput) {
	t.Helper()
	missing := slices.Clone(expected)
	for _, output := range actual {
		if i := slices.Index(missing, output); i >= 0 {
			missing = slices.Delete(missing, i, i+1)
		} else {
			t.Errorf("unexpected output at %v", output)
		}
	}
	for _, output := range missing {
		t.Errorf("missing output at %v", output)
	}
}
