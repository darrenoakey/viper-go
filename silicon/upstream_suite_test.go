// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2022 ETH Zurich.

// Sources: Silicon src/test/scala/SiliconTests.scala
//          Silver src/test/scala/{SilSuite,AnnotationBasedTestSuite,TestAnnotationParser,TestAnnotations}.scala
//
// TestUpstreamSuite runs unchanged upstream test programs with the rules of upstream's suites: all annotations,
// the same matching of errors and annotations, and the same reasons to ignore or cancel a test. It is started by
// tools/run_upstream_suite.py, which finds the programs, divides them and restarts it if the process dies.

package silicon_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/darrenoakey/viper-go/rt"
	"github.com/darrenoakey/viper-go/silicon"
	"github.com/darrenoakey/viper-go/silver"
)

var (
	suiteList      = flag.String("viper.suite-list", "", "file with one test program per line: name, tab, absolute path")
	suiteReport    = flag.String("viper.suite-report", "", "file to which one JSON object per event is appended")
	suiteResources = flag.String("viper.suite-resources", "", "Silver's src/test/resources, on upstream's class path in tests")
	suiteArgs      = flag.String("viper.suite-args", "--timeout 600", "Silicon options of the suite, separated by spaces")
)

// suiteProjects are the project names of SiliconTests: ProjectInfo(List("Silver")).update(Silicon.name).
var suiteProjects = []string{"silicon", "Silver"}

const (
	expectedOutput   = "ExpectedOutput"
	unexpectedOutput = "UnexpectedOutput"
	missingOutput    = "MissingOutput"
	ignoreOthers     = "IgnoreOthers"
	ignoreFile       = "IgnoreFile"
	ignoreFileList   = "IgnoreFileList"
)

// suiteAnnotation is a TestAnnotation. Two of them are equal if they are the same case class instance in Scala.
type suiteAnnotation struct {
	kind           string
	key, value     string
	hasValue       bool
	project, issue string
	line           int // the line it refers to
	at             int // the line it is on
}

func (a suiteAnnotation) id() string {
	if a.hasValue {
		return a.key + ":" + a.value
	}
	return a.key
}

func (a suiteAnnotation) String() string {
	return fmt.Sprintf("%s(%s) at line %d", a.kind, a.id(), a.line)
}

// matches is OutputAnnotationId.matches.
func (a suiteAnnotation) matches(fullID string) bool {
	ids := strings.Split(fullID, ":")
	if len(ids) == 1 {
		return a.key == fullID && !a.hasValue
	}
	return a.key == ids[0] && (!a.hasValue || a.value == ids[1])
}

var suiteAnnotationPatterns = []struct {
	kind    string
	pattern *regexp.Regexp
}{
	{expectedOutput, regexp.MustCompile(`^ExpectedOutput\((?P<key>[^:]*)(?P<colon>:(?P<value>.*))?\)$`)},
	{unexpectedOutput, regexp.MustCompile(`^UnexpectedOutput\((?P<key>[^:]*)(?P<colon>:(?P<value>.*))?, /(?P<project>.*)/issue/(?P<issue>[0-9]+)/\)$`)},
	{missingOutput, regexp.MustCompile(`^MissingOutput\((?P<key>[^:]*)(?P<colon>:(?P<value>.*))?, /(?P<project>.*)/issue/(?P<issue>[0-9]+)/\)$`)},
	{ignoreOthers, regexp.MustCompile(`^IgnoreOthers$`)},
	{ignoreFile, regexp.MustCompile(`^IgnoreFile\(/(?P<project>.*)/issue/(?P<issue>[0-9]+)/\)$`)},
	{ignoreFileList, regexp.MustCompile(`^IgnoreFileList\(/(?P<project>.*)/issue/(?P<issue>[0-9]+)/\)$`)},
}

// parseSuiteAnnotations is TestAnnotationParser.parseAnnotations. It also returns the lines it cannot parse.
func parseSuiteAnnotations(content string) (annotations []suiteAnnotation, unparsed []string) {
	var pending []suiteAnnotation
	// As with String.split, empty strings at the end do not count, so annotations there are lost.
	for i, line := range strings.Split(strings.TrimRight(content, "\n"), "\n") {
		line = strings.TrimFunc(line, func(r rune) bool { return r <= ' ' }) // String.trim
		switch {
		case strings.HasPrefix(line, "//::"):
			annotation, ok := suiteAnnotation{}, false
			if text, spaced := strings.CutPrefix(line, "//:: "); spaced {
				annotation, ok = parseSuiteAnnotation(text)
			}
			if !ok {
				unparsed = append(unparsed, fmt.Sprintf("line %d: %s", i+1, line))
				continue
			}
			annotation.at = i + 1
			pending = append(pending, annotation)
		case strings.HasPrefix(line, "//"):
		default:
			for _, annotation := range pending {
				annotation.line = i + 1
				annotations = append(annotations, annotation)
			}
			pending = nil
		}
	}
	return annotations, unparsed
}

func parseSuiteAnnotation(text string) (suiteAnnotation, bool) {
	for _, p := range suiteAnnotationPatterns {
		match := p.pattern.FindStringSubmatch(text)
		if match == nil {
			continue
		}
		group := func(name string) string {
			if i := p.pattern.SubexpIndex(name); i >= 0 {
				return match[i]
			}
			return ""
		}
		return suiteAnnotation{kind: p.kind, key: group("key"), value: group("value"), hasValue: group("colon") != "",
			project: group("project"), issue: group("issue")}, true
	}
	return suiteAnnotation{}, false
}

// forSuiteProjects tells whether an annotation concerns one of the tested projects (projectNameMatches).
func (a suiteAnnotation) forSuiteProjects() bool {
	pattern := regexp.MustCompile(`(?i)^(?:(.*?-)?` + a.project + `(-.*?)?)$`)
	return slices.ContainsFunc(suiteProjects, pattern.MatchString)
}

// matchSuiteOutputs is OutputMatcher.errors.
func matchSuiteOutputs(actual []silver.AbstractError, file *rt.Path, expected []suiteAnnotation) []string {
	var problems []string
	remaining := slices.Clone(expected)
	for _, e := range actual {
		var candidates []suiteAnnotation
		for _, a := range expected {
			if suiteSameLine(e, file, a.line) && (a.kind == ignoreOthers || a.matches(e.FullId())) {
				candidates = append(candidates, a)
			}
		}
		is := func(kinds ...string) func(suiteAnnotation) bool {
			return func(a suiteAnnotation) bool { return slices.Contains(kinds, a.kind) }
		}
		if i := slices.IndexFunc(candidates, is(missingOutput)); i >= 0 {
			problems = append(problems, fmt.Sprintf("declared missing, but present: %v", candidates[i]))
		} else if i := slices.IndexFunc(candidates, is(expectedOutput, unexpectedOutput)); i >= 0 {
			if j := slices.Index(remaining, candidates[i]); j >= 0 {
				remaining = slices.Delete(remaining, j, j+1)
			}
		} else if len(candidates) == 0 {
			problems = append(problems, fmt.Sprintf("additional output: [%s] %s", e.FullId(), rt.Str(e)))
		}
	}
	for _, a := range remaining {
		switch a.kind {
		case expectedOutput:
			declaredMissing := slices.ContainsFunc(remaining, func(m suiteAnnotation) bool {
				return m.kind == missingOutput && m.line == a.line && m.key == a.key && m.value == a.value && m.hasValue == a.hasValue
			})
			if !declaredMissing {
				problems = append(problems, fmt.Sprintf("expected, but missing: %v", a))
			}
		case unexpectedOutput:
			problems = append(problems, fmt.Sprintf("declared unexpected, but missing: %v", a))
		}
	}
	return problems
}

// suiteSameLine is SilOutput.isSameLine.
func suiteSameLine(e silver.AbstractError, file *rt.Path, line int) bool {
	switch p := e.Pos().(type) {
	case *silver.SourcePosition:
		return p.Line() == line
	case *silver.TranslatedPosition:
		return file.Equals(p.File()) && p.Line() == line
	}
	return false
}

// suiteEvent is a line of the report. Status is empty when a test starts.
//
//	passed     all outputs match
//	cancelled  all outputs match, but the program declares a known upstream issue, so upstream does not count it as passed
//	ignored    the program is excluded from Silicon's suite by an annotation; it is not run
//	failed     an output does not match, or the verifier threw an exception
//	unsupported  an annotation could not be read
type suiteEvent struct {
	Name     string   `json:"name"`
	Status   string   `json:"status,omitempty"`
	Millis   int64    `json:"ms,omitempty"`
	Problems []string `json:"problems,omitempty"`
}

func TestUpstreamSuite(t *testing.T) {
	if *suiteList == "" {
		t.Skip("started by tools/run_upstream_suite.py")
	}
	list, err := os.ReadFile(*suiteList)
	if err != nil {
		t.Fatal(err)
	}
	report, err := os.OpenFile(*suiteReport, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer report.Close()
	record := func(event suiteEvent) {
		line, err := json.Marshal(event)
		if err == nil {
			_, err = report.Write(append(line, '\n'))
		}
		if err != nil {
			t.Fatalf("report: %v", err)
		}
	}

	if !filepath.IsAbs(*suiteResources) {
		t.Fatalf("-viper.suite-resources must be an absolute path, got %q", *suiteResources)
	}
	silver.AddImportResources(os.DirFS(*suiteResources))

	// As in SiliconTests, the input file of the command line does not exist. Silicon notes that as an error, which the
	// suites ignore, and skips its remaining checks of option combinations. One of these has no case for --maskHeapMode
	// or --parallelizeBranches without --dependencyAnalysis: with an existing file, Silicon throws a MatchError for them.
	dummy := silicon.SiliconObj.DummyInputFilename()
	t.Chdir(t.TempDir())
	verifier := silicon.NewSilicon(silver.NoopReporter,
		[]rt.Tuple2[string, any]{rt.T2[string, any]("startedBy", "upstream_suite_test.go")})
	verifier.ParseCommandLine(append(strings.Fields(*suiteArgs),
		"--z3Exe", *upstreamZ3Exe, "--prover", *upstreamProver, "--tempDirectory", t.TempDir(), dummy))
	missingFile := fmt.Sprintf("Cannot find file '%s' from 'file' argument", dummy)
	if message, _ := verifier.Config().Error().Unpack(); !strings.Contains(message, missingFile) {
		t.Fatalf("Silicon reported %q for its command line, expected %q", message, missingFile)
	}
	t.Cleanup(verifier.Stop)
	verifier.Start()

	for line := range strings.Lines(string(list)) {
		name, path, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		if !ok || !filepath.IsAbs(path) {
			t.Fatalf("invalid line in the list: %q", line)
		}
		record(suiteEvent{Name: name})
		start := time.Now()
		status, problems := runSuiteProgram(verifier, path)
		record(suiteEvent{Name: name, Status: status, Millis: time.Since(start).Milliseconds(), Problems: problems})
		t.Logf("%s: %s", status, name)
	}
}

func runSuiteProgram(verifier *silicon.Silicon, path string) (status string, problems []string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "failed", []string{err.Error()}
	}
	all, unparsed := parseSuiteAnnotations(string(content))
	var annotations []suiteAnnotation
	cancelled := false
	for _, a := range all {
		concerned := a.kind == expectedOutput || a.kind == ignoreOthers || a.forSuiteProjects()
		switch {
		case a.kind == ignoreFileList, a.kind == ignoreFile && concerned:
			return "ignored", []string{fmt.Sprintf("%s, issue %s", a.kind, a.issue)}
		case a.kind == ignoreFile || !concerned:
			continue
		}
		annotations = append(annotations, a)
		// SiliconTests.annotationShouldLeadToTestCancel
		cancelled = cancelled || a.kind == unexpectedOutput || a.kind == missingOutput && strings.TrimLeft(a.issue, "0") != "34"
	}
	if len(unparsed) != 0 {
		return "unsupported", unparsed
	}

	defer func() {
		if r := recover(); r != nil {
			status, problems = "failed", []string{fmt.Sprintf("exception: %v", r), string(debug.Stack())}
		}
	}()
	file := rt.NewPath(path)
	errors, err := verifyUpstreamFile(verifier, file)
	if err != nil {
		return "failed", []string{err.Error()}
	}
	if problems = matchSuiteOutputs(errors, file, annotations); len(problems) != 0 {
		return "failed", problems
	}
	if cancelled {
		return "cancelled", nil
	}
	return "passed", nil
}
